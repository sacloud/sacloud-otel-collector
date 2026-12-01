package sacloudexporter

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/config/configcompression"
	"go.opentelemetry.io/collector/config/configopaque"
	"go.opentelemetry.io/collector/config/configoptional"
	"go.opentelemetry.io/collector/consumer"
	"go.opentelemetry.io/collector/consumer/consumererror"
	"go.opentelemetry.io/collector/exporter"
	"go.opentelemetry.io/collector/exporter/exporterhelper"
	"go.opentelemetry.io/collector/exporter/otlphttpexporter"
	"go.opentelemetry.io/collector/pdata/plog"
	"go.opentelemetry.io/otel/metric/noop"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// rejectingDataMessage is how the log messages of exporterhelper start when a
// request fails with neither a queue nor retries left to handle the failure.
const rejectingDataMessage = "Exporting failed. Rejecting data."

// dropMessageCore drops the log entries whose message starts with prefix.
type dropMessageCore struct {
	zapcore.Core
	prefix string
}

func (c dropMessageCore) With(fields []zapcore.Field) zapcore.Core {
	return dropMessageCore{Core: c.Core.With(fields), prefix: c.prefix}
}

func (c dropMessageCore) Check(entry zapcore.Entry, checked *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if strings.HasPrefix(entry.Message, c.prefix) {
		return checked
	}
	return c.Core.Check(entry, checked)
}

// logsExporter sends logs through an otlphttpexporter while keeping every
// request and the overall send rate within the SAKURA Cloud Monitoring Suite
// limits.
type logsExporter struct {
	next       consumer.Logs
	limiter    *rateLimiter
	maxRecords int
	maxBytes   int
	logger     *zap.Logger

	// stopped is closed to abandon the requests waiting for the rate limiter.
	stopped chan struct{}
}

// logsComponent is the exporter.Logs of a logsExporter.
type logsComponent struct {
	exporter.Logs
	stop        func()
	gracePeriod time.Duration
}

// Shutdown flushes the queue, sending as much of it as the rate limit allows
// within the grace period. Requests still waiting for the rate limiter once
// the grace period, or ctx, is over are abandoned. A persistent queue keeps
// their logs for the next start; an in-memory queue loses them.
func (c *logsComponent) Shutdown(ctx context.Context) error {
	timer := time.AfterFunc(c.gracePeriod, c.stop)
	defer timer.Stop()
	defer context.AfterFunc(ctx, c.stop)()
	return c.Logs.Shutdown(ctx)
}

// newLogsExporter creates a new logs exporter using otlphttpexporter.
//
// The queue, batching and retries are owned by this exporter rather than by
// the otlphttpexporter, so that requests can be rate limited right before
// they are sent.
func newLogsExporter(ctx context.Context, set exporter.Settings, cfg *Config) (exporter.Logs, error) {
	return newLogsExporterWithGracePeriod(ctx, set, cfg, logsShutdownGracePeriod)
}

func newLogsExporterWithGracePeriod(ctx context.Context, set exporter.Settings, cfg *Config, gracePeriod time.Duration) (exporter.Logs, error) {
	factory := otlphttpexporter.NewFactory()
	defaultCfg := factory.CreateDefaultConfig()
	otlpCfg, ok := defaultCfg.(*otlphttpexporter.Config)
	if !ok {
		return nil, fmt.Errorf("failed to cast to otlphttpexporter.Config")
	}

	// Configure endpoint
	otlpCfg.ClientConfig.Endpoint = cfg.LogsEndpointURL()

	// Configure timeout
	otlpCfg.ClientConfig.Timeout = cfg.GetTimeout()

	// Configure authentication header
	otlpCfg.ClientConfig.Headers.Set("Authorization", configopaque.String("Bearer "+string(cfg.Logs.Token)))

	// Enable compression
	otlpCfg.ClientConfig.Compression = configcompression.TypeGzip

	// The queue and retries are handled by the wrapping exporter below.
	otlpCfg.QueueConfig = configoptional.None[exporterhelper.QueueBatchConfig]()
	otlpCfg.RetryConfig.Enabled = false

	// Create new settings with the correct component type.
	// The rewritten ID is part of the persistent queue's storage key;
	// changing it would orphan data already queued in a storage extension.
	otlpSet := exporter.Settings{
		ID:                component.NewIDWithName(factory.Type(), set.ID.Name()),
		TelemetrySettings: set.TelemetrySettings,
		BuildInfo:         set.BuildInfo,
	}

	// The wrapping exporter reports the exporter metrics under the same ID.
	// Disable the metrics of the wrapped one so that nothing is counted twice.
	innerSet := otlpSet
	innerSet.MeterProvider = noop.NewMeterProvider()
	// Without retries of its own, the wrapped exporter reports every failed
	// request as rejected data and suggests enabling retry_on_failure, while
	// the wrapping exporter is about to retry it.
	innerSet.Logger = set.Logger.WithOptions(zap.WrapCore(func(core zapcore.Core) zapcore.Core {
		return dropMessageCore{Core: core, prefix: rejectingDataMessage}
	}))
	inner, err := factory.CreateLogs(ctx, innerSet, otlpCfg)
	if err != nil {
		return nil, err
	}

	maxLines := cfg.Logs.maxLinesPerSecond()
	e := &logsExporter{
		next:       inner,
		limiter:    newRateLimiter(maxLines, cfg.Logs.maxRequestsPerSecond(), rateLimitWindow),
		maxRecords: maxLines,
		maxBytes:   defaultBatchMaxSize,
		logger:     set.Logger,
		stopped:    make(chan struct{}),
	}

	helper, err := exporterhelper.NewLogs(ctx, otlpSet, cfg, e.pushLogs,
		// pushLogs moves log records out of the batch when it splits it.
		exporterhelper.WithCapabilities(consumer.Capabilities{MutatesData: true}),
		// A request may wait for the rate limiter longer than it takes to
		// send it. Sending is bounded by the HTTP client timeout.
		exporterhelper.WithTimeout(exporterhelper.TimeoutConfig{Timeout: 0}),
		exporterhelper.WithRetry(cfg.GetRetryConfig()),
		exporterhelper.WithQueue(configoptional.Some(cfg.logsSendingQueueConfig())),
		exporterhelper.WithStart(inner.Start),
		exporterhelper.WithShutdown(inner.Shutdown),
	)
	if err != nil {
		return nil, err
	}
	return &logsComponent{
		Logs:        helper,
		stop:        sync.OnceFunc(func() { close(e.stopped) }),
		gracePeriod: gracePeriod,
	}, nil
}

// pushLogs sends a batch, each request admitted by the rate limiter.
//
// The batcher makes batches of at most maxRecords log records, so a batch is
// normally a single request. It is split only when it is larger than maxBytes.
func (e *logsExporter) pushLogs(ctx context.Context, ld plog.Logs) error {
	var permanent error
	for ld.LogRecordCount() > 0 {
		var chunk plog.Logs
		chunk, ld = e.nextRequest(ld)

		err := e.send(ctx, chunk)
		if err == nil {
			continue
		}
		if consumererror.IsPermanent(err) {
			// Retrying cannot help this request, but the rest of the
			// batch may still be accepted.
			permanent = errors.Join(permanent, err)
			continue
		}
		if permanent != nil {
			// The retryable error below hides the permanent ones.
			e.logger.Error("Dropping log records rejected by the endpoint.", zap.Error(permanent))
		}
		// Hand back only what has not been sent, so that a retry does not
		// duplicate the requests that already succeeded.
		ld.ResourceLogs().MoveAndAppendTo(chunk.ResourceLogs())
		return consumererror.NewLogs(err, chunk)
	}
	return permanent
}

// nextRequest takes the log records of the next request out of ld: as many
// of the first ones as fit in maxRecords and maxBytes. A single log record
// larger than maxBytes is a request of its own. It returns the request and
// the rest of ld, in order.
func (e *logsExporter) nextRequest(ld plog.Logs) (request, rest plog.Logs) {
	request, rest = ld, plog.NewLogs()
	if request.LogRecordCount() > e.maxRecords {
		request, rest = extractLogRecords(ld, e.maxRecords), ld
	}
	for n := request.LogRecordCount(); n > 1 && logsSizer.LogsSize(request) > e.maxBytes; n = request.LogRecordCount() {
		head := extractLogRecords(request, n/2)
		rest.ResourceLogs().MoveAndAppendTo(request.ResourceLogs())
		request, rest = head, request
	}
	return request, rest
}

var logsSizer = &plog.ProtoMarshaler{}

func (e *logsExporter) send(ctx context.Context, ld plog.Logs) error {
	release, err := e.acquire(ctx, ld.LogRecordCount())
	if err != nil {
		return err
	}
	defer release()
	return e.next.ConsumeLogs(ctx, ld)
}

// acquire waits for the rate limiter, unless the exporter is stopped.
func (e *logsExporter) acquire(ctx context.Context, lines int) (func(), error) {
	select {
	case <-e.stopped:
		return nil, errStopped
	default:
	}

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	go func() {
		select {
		case <-e.stopped:
			cancel(errStopped)
		case <-ctx.Done():
		}
	}()
	release, err := e.limiter.acquire(ctx, lines)
	if err != nil {
		return nil, fmt.Errorf("waiting for the rate limiter: %w", context.Cause(ctx))
	}
	return release, nil
}

var errStopped = errors.New("exporter is shutting down")

// extractLogRecords moves the first n log records of src into a new plog.Logs,
// keeping their resource and scope.
func extractLogRecords(src plog.Logs, n int) plog.Logs {
	dest := plog.NewLogs()
	src.ResourceLogs().RemoveIf(func(rl plog.ResourceLogs) bool {
		if n == 0 {
			return false
		}
		if count := resourceLogRecordCount(rl); count <= n {
			n -= count
			rl.MoveTo(dest.ResourceLogs().AppendEmpty())
			return true
		}

		destRl := dest.ResourceLogs().AppendEmpty()
		rl.Resource().CopyTo(destRl.Resource())
		destRl.SetSchemaUrl(rl.SchemaUrl())
		rl.ScopeLogs().RemoveIf(func(sl plog.ScopeLogs) bool {
			if n == 0 {
				return false
			}
			if count := sl.LogRecords().Len(); count <= n {
				n -= count
				sl.MoveTo(destRl.ScopeLogs().AppendEmpty())
				return true
			}

			destSl := destRl.ScopeLogs().AppendEmpty()
			sl.Scope().CopyTo(destSl.Scope())
			destSl.SetSchemaUrl(sl.SchemaUrl())
			sl.LogRecords().RemoveIf(func(lr plog.LogRecord) bool {
				if n == 0 {
					return false
				}
				n--
				lr.MoveTo(destSl.LogRecords().AppendEmpty())
				return true
			})
			return false
		})
		return false
	})
	return dest
}

func resourceLogRecordCount(rl plog.ResourceLogs) int {
	count := 0
	for _, sl := range rl.ScopeLogs().All() {
		count += sl.LogRecords().Len()
	}
	return count
}
