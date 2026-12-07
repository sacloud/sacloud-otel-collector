package sacloudexporter

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/config/configopaque"
	"go.opentelemetry.io/collector/config/configoptional"
	"go.opentelemetry.io/collector/config/configretry"
	"go.opentelemetry.io/collector/config/configstorage"
	"go.opentelemetry.io/collector/exporter/exporterhelper"
)

const (
	// Default domain of the SAKURA Cloud Monitoring Suite endpoints
	defaultEndpointDomain = "monitoring.global.api.sacloud.jp"

	// Endpoint URL patterns for SAKURA Cloud Monitoring Suite: the endpoint
	// identifier, then the endpoint domain.
	metricsEndpointPattern = "https://%s.metrics.%s/prometheus/api/v1/write"
	logsEndpointPattern    = "https://%s.logs.%s"
	tracesEndpointPattern  = "https://%s.traces.%s"

	// Default queue settings for logs/traces (QueueBatchConfig)
	// These defaults ensure safe operation within SAKURA Cloud Monitoring Suite limits:
	// - 5 MB per request limit (using 4 MiB to be safe)
	// - 50 requests/second, 1000 lines/second rate limits for logs, enforced
	//   by the rate limiter of the logs exporter
	defaultSendingQueueSize    = 10 * 1024 * 1024 // 10 MiB buffer
	defaultSendingNumConsumers = 2
	defaultBatchMaxSize        = 4 * 1024 * 1024 // 4 MiB per request (under 5 MB limit)
	defaultBatchFlushTimeout   = 1 * time.Second // maximum delay added to merge small requests

	// Default queue settings for metrics (RemoteWriteQueue)
	defaultRemoteWriteQueueSize          = 10000
	defaultRemoteWriteRequestParallelism = 2
	defaultRemoteWriteBatchSizeBytes     = 4 * 1024 * 1024 // 4 MiB per request (under 5 MB limit)

	// Rate limits of a SAKURA Cloud Monitoring Suite log storage. They apply
	// to the storage as a whole, whatever the number of senders.
	logLinesPerSecondLimit    = 1000
	logRequestsPerSecondLimit = 50

	// How long a shutdown keeps sending the queued logs under the rate limit,
	// to deliver as much of an in-memory queue as possible. Past it, requests
	// waiting for the rate limiter are abandoned, so that a shutdown ends
	// whatever the state of the server. A request already being sent may take
	// the default timeout (30s) on top of it, which still fits in the default
	// stop timeout of systemd (90s).
	logsShutdownGracePeriod = 45 * time.Second

	// Default timeout for HTTP requests
	defaultTimeout = 30 * time.Second
)

// Config defines configuration for the SAKURA Cloud exporter.
type Config struct {
	// TimeoutConfig for timeout. Default is 30 seconds.
	exporterhelper.TimeoutConfig `mapstructure:",squash"`

	// BackOffConfig for retry on failure. Default is enabled with exponential backoff.
	configretry.BackOffConfig `mapstructure:"retry_on_failure"`

	// EndpointDomain is the domain an endpoint identifier is expanded with:
	// https://<identifier>.<signal>.<endpoint_domain>. It may include a port.
	// Default is monitoring.global.api.sacloud.jp. Endpoints given as a full
	// URL are not affected.
	EndpointDomain string `mapstructure:"endpoint_domain"`

	// Metrics configuration for SAKURA Cloud Monitoring Suite metrics storage.
	Metrics MetricsEndpointConfig `mapstructure:"metrics"`

	// Logs configuration for SAKURA Cloud Monitoring Suite logs storage.
	Logs LogsEndpointConfig `mapstructure:"logs"`

	// Traces configuration for SAKURA Cloud Monitoring Suite traces storage.
	Traces EndpointConfig `mapstructure:"traces"`

	// SendingQueue configuration. Only the storage extension reference is
	// exposed; other queue settings are fixed to safe defaults for the
	// SAKURA Cloud Monitoring Suite limits.
	SendingQueue SendingQueueConfig `mapstructure:"sending_queue"`
}

// SendingQueueConfig defines the user-configurable subset of the sending queue.
type SendingQueueConfig struct {
	// Storage is the ID of a storage extension (e.g. file_storage) to enable
	// a persistent queue for logs and traces. If unset, an in-memory queue is
	// used. Metrics are not supported: the underlying prometheusremotewrite
	// exporter has no storage extension support.
	Storage *component.ID `mapstructure:"storage"`
}

// MetricsEndpointConfig defines configuration for metrics signal.
type MetricsEndpointConfig struct {
	// Endpoint can be either:
	// - An endpoint identifier from SAKURA Cloud control panel (e.g., "123456789012")
	// - A full URL (e.g., "https://123456789012.metrics.monitoring.global.api.sacloud.jp/prometheus/api/v1/write")
	// If only an identifier is provided, it will be expanded to full URL automatically.
	Endpoint string `mapstructure:"endpoint"`

	// Token is the Bearer token for authentication.
	Token configopaque.String `mapstructure:"token"`
}

// LogsEndpointConfig defines configuration for logs signal.
type LogsEndpointConfig struct {
	// Endpoint can be either:
	// - An endpoint identifier from SAKURA Cloud control panel (e.g., "123456789012")
	// - A full URL (e.g., "https://123456789012.logs.monitoring.global.api.sacloud.jp")
	// If only an identifier is provided, it will be expanded to full URL automatically.
	Endpoint string `mapstructure:"endpoint"`

	// Token is the Bearer token for authentication.
	Token configopaque.String `mapstructure:"token"`

	// MaxLinesPerSecond is the maximum number of log records this exporter
	// sends per second. The default, and the maximum, is 1000: the limit of
	// a log storage. The limit applies to the storage as a whole, so lower
	// it when several exporters or collectors send to the same log storage.
	MaxLinesPerSecond int `mapstructure:"max_lines_per_second"`
}

// maxLinesPerSecond returns the configured line rate limit or the default if not set.
func (cfg *LogsEndpointConfig) maxLinesPerSecond() int {
	if cfg.MaxLinesPerSecond == 0 {
		return logLinesPerSecondLimit
	}
	return cfg.MaxLinesPerSecond
}

// maxRequestsPerSecond returns the request rate limit: the same share of the
// storage limit as the line rate limit.
func (cfg *LogsEndpointConfig) maxRequestsPerSecond() int {
	return max(1, logRequestsPerSecondLimit*cfg.maxLinesPerSecond()/logLinesPerSecondLimit)
}

// EndpointConfig defines configuration for traces signal.
type EndpointConfig struct {
	// Endpoint can be either:
	// - An endpoint identifier from SAKURA Cloud control panel (e.g., "123456789012")
	// - A full URL (e.g., "https://123456789012.traces.monitoring.global.api.sacloud.jp")
	// If only an identifier is provided, it will be expanded to full URL automatically.
	Endpoint string `mapstructure:"endpoint"`

	// Token is the Bearer token for authentication.
	Token configopaque.String `mapstructure:"token"`
}

var numericIDPattern = regexp.MustCompile(`^[0-9]+$`)

// endpointDomainPattern matches a host name with an optional port.
var endpointDomainPattern = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?)*(:[0-9]{1,5})?$`)

// validateEndpoint checks that the endpoint is either a numeric ID or a full URL starting with "http://" or "https://".
func validateEndpoint(endpoint, field string) error {
	if endpoint == "" {
		return nil
	}
	if isFullURL(endpoint) {
		return nil
	}
	if numericIDPattern.MatchString(endpoint) {
		return nil
	}
	return fmt.Errorf(`%s.endpoint must be a numeric ID or a full URL starting with "http://" or "https://"`, field)
}

// Validate checks if the configuration is valid.
func (cfg *Config) Validate() error {
	var errs []error

	// At least one endpoint must be configured
	if cfg.Metrics.Endpoint == "" && cfg.Logs.Endpoint == "" && cfg.Traces.Endpoint == "" {
		errs = append(errs, errors.New("at least one of metrics, logs, or traces endpoint must be configured"))
	}

	if cfg.EndpointDomain != "" && !endpointDomainPattern.MatchString(cfg.EndpointDomain) {
		errs = append(errs, errors.New(`endpoint_domain must be a host name with an optional port, without a scheme or a path (e.g. "monitoring.global.api.sacloud.jp")`))
	}

	// Validate endpoint formats
	if err := validateEndpoint(cfg.Metrics.Endpoint, "metrics"); err != nil {
		errs = append(errs, err)
	}
	if err := validateEndpoint(cfg.Logs.Endpoint, "logs"); err != nil {
		errs = append(errs, err)
	}
	if err := validateEndpoint(cfg.Traces.Endpoint, "traces"); err != nil {
		errs = append(errs, err)
	}

	// Validate metrics config if endpoint is set
	if cfg.Metrics.Endpoint != "" && cfg.Metrics.Token == "" {
		errs = append(errs, errors.New("metrics.token is required when metrics.endpoint is set"))
	}

	// Validate logs config if endpoint is set
	if cfg.Logs.Endpoint != "" && cfg.Logs.Token == "" {
		errs = append(errs, errors.New("logs.token is required when logs.endpoint is set"))
	}

	if cfg.Logs.MaxLinesPerSecond < 0 || cfg.Logs.MaxLinesPerSecond > logLinesPerSecondLimit {
		errs = append(errs, fmt.Errorf("logs.max_lines_per_second must be between 1 and %d", logLinesPerSecondLimit))
	}

	// Validate traces config if endpoint is set
	if cfg.Traces.Endpoint != "" && cfg.Traces.Token == "" {
		errs = append(errs, errors.New("traces.token is required when traces.endpoint is set"))
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

// isFullURL returns true if the endpoint is a full URL (starts with http:// or https://).
func isFullURL(endpoint string) bool {
	return strings.HasPrefix(endpoint, "http://") || strings.HasPrefix(endpoint, "https://")
}

// endpointDomain returns the domain an endpoint identifier is expanded with.
func (cfg *Config) endpointDomain() string {
	if cfg.EndpointDomain == "" {
		return defaultEndpointDomain
	}
	return cfg.EndpointDomain
}

// MetricsEndpointURL returns the full URL for metrics endpoint.
func (cfg *Config) MetricsEndpointURL() string {
	if cfg.Metrics.Endpoint == "" {
		return ""
	}
	if isFullURL(cfg.Metrics.Endpoint) {
		// Full URL provided, use as-is
		return cfg.Metrics.Endpoint
	}
	// ID provided, expand to full URL
	return fmt.Sprintf(metricsEndpointPattern, cfg.Metrics.Endpoint, cfg.endpointDomain())
}

// LogsEndpointURL returns the full URL for logs endpoint.
func (cfg *Config) LogsEndpointURL() string {
	if cfg.Logs.Endpoint == "" {
		return ""
	}
	if isFullURL(cfg.Logs.Endpoint) {
		// Full URL provided, use as-is
		return cfg.Logs.Endpoint
	}
	// ID provided, expand to full URL
	return fmt.Sprintf(logsEndpointPattern, cfg.Logs.Endpoint, cfg.endpointDomain())
}

// TracesEndpointURL returns the full URL for traces endpoint.
func (cfg *Config) TracesEndpointURL() string {
	if cfg.Traces.Endpoint == "" {
		return ""
	}
	if isFullURL(cfg.Traces.Endpoint) {
		// Full URL provided, use as-is
		return cfg.Traces.Endpoint
	}
	// ID provided, expand to full URL
	return fmt.Sprintf(tracesEndpointPattern, cfg.Traces.Endpoint, cfg.endpointDomain())
}

// sendingQueueConfig returns the QueueBatchConfig for traces: fixed defaults
// that ensure safe operation within SAKURA Cloud Monitoring Suite limits,
// plus the user-configured storage extension if any.
func (cfg *Config) sendingQueueConfig() exporterhelper.QueueBatchConfig {
	storageID := configoptional.None[configstorage.ID]()
	if cfg.SendingQueue.Storage != nil {
		storageID = configoptional.Some(configstorage.ID(*cfg.SendingQueue.Storage))
	}
	return exporterhelper.QueueBatchConfig{
		Sizer:        exporterhelper.RequestSizerTypeBytes,
		QueueSize:    defaultSendingQueueSize,
		NumConsumers: defaultSendingNumConsumers,
		StorageID:    storageID,
		Batch: configoptional.Some(exporterhelper.BatchConfig{
			FlushTimeout: defaultBatchFlushTimeout,
			Sizer:        exporterhelper.RequestSizerTypeBytes,
			// A batch smaller than MinSize waits for FlushTimeout to be
			// merged with the data that follows. With no MinSize every
			// piece of incoming data would be sent as a request of its
			// own, wasting the requests/second limit.
			MinSize: defaultBatchMaxSize,
			MaxSize: defaultBatchMaxSize,
		}),
	}
}

// logsSendingQueueConfig returns the QueueBatchConfig for logs. It differs
// from sendingQueueConfig in the batch size: a batch holds the log records
// that may be sent in one request under the line rate limit, so that a batch
// is a request. Retries and the exporter metrics then apply to each request.
// The byte size of a request is limited when it is sent.
func (cfg *Config) logsSendingQueueConfig() exporterhelper.QueueBatchConfig {
	qCfg := cfg.sendingQueueConfig()
	maxLines := int64(cfg.Logs.maxLinesPerSecond())
	qCfg.Batch = configoptional.Some(exporterhelper.BatchConfig{
		FlushTimeout: defaultBatchFlushTimeout,
		Sizer:        exporterhelper.RequestSizerTypeItems,
		MinSize:      maxLines,
		MaxSize:      maxLines,
	})
	return qCfg
}

// GetTimeout returns the configured timeout or the default if not set.
func (cfg *Config) GetTimeout() time.Duration {
	if cfg.TimeoutConfig.Timeout == 0 {
		return defaultTimeout
	}
	return cfg.TimeoutConfig.Timeout
}

// GetRetryConfig returns the configured retry config or the default if not set.
func (cfg *Config) GetRetryConfig() configretry.BackOffConfig {
	if isZeroBackOffConfig(cfg.BackOffConfig) {
		return configretry.NewDefaultBackOffConfig()
	}
	return cfg.BackOffConfig
}

// isZeroBackOffConfig returns true if the BackOffConfig is not configured (zero value).
func isZeroBackOffConfig(cfg configretry.BackOffConfig) bool {
	return !cfg.Enabled && cfg.InitialInterval == 0 && cfg.MaxInterval == 0 && cfg.MaxElapsedTime == 0
}
