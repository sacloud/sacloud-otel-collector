package sacloudexporter

import (
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/component/componenttest"
	"go.opentelemetry.io/collector/consumer"
	"go.opentelemetry.io/collector/consumer/consumererror"
	"go.opentelemetry.io/collector/exporter"
	"go.opentelemetry.io/collector/pdata/plog"
	"go.opentelemetry.io/collector/pdata/plog/plogotlp"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// newTestLogs builds logs with the given number of records per scope, one
// resource per element of the outer slice. Record bodies are numbered in order.
func newTestLogs(resources ...[]int) plog.Logs {
	ld := plog.NewLogs()
	i := 0
	for r, scopes := range resources {
		rl := ld.ResourceLogs().AppendEmpty()
		rl.Resource().Attributes().PutInt("resource", int64(r))
		for s, n := range scopes {
			sl := rl.ScopeLogs().AppendEmpty()
			sl.Scope().SetName(fmt.Sprintf("scope-%d", s))
			for range n {
				sl.LogRecords().AppendEmpty().Body().SetInt(int64(i))
				i++
			}
		}
	}
	return ld
}

// logBodies returns the bodies of all log records in order, checking that
// every record is still under the resource and the scope it was created in.
func logBodies(t *testing.T, ld plog.Logs) []int64 {
	t.Helper()
	var bodies []int64
	for _, rl := range ld.ResourceLogs().All() {
		if _, ok := rl.Resource().Attributes().Get("resource"); !ok {
			t.Error("resource attributes were lost")
		}
		for _, sl := range rl.ScopeLogs().All() {
			if sl.Scope().Name() == "" {
				t.Error("scope was lost")
			}
			for _, lr := range sl.LogRecords().All() {
				bodies = append(bodies, lr.Body().Int())
			}
		}
	}
	return bodies
}

func assertSequence(t *testing.T, got []int64, from, to int) {
	t.Helper()
	if len(got) != to-from {
		t.Fatalf("got %d log records, want %d", len(got), to-from)
	}
	for i, v := range got {
		if v != int64(from+i) {
			t.Fatalf("log record %d = %d, want %d", i, v, from+i)
		}
	}
}

func TestExtractLogRecords(t *testing.T) {
	// 2 resources: scopes of 3 and 4 records, then a scope of 5 records.
	layout := [][]int{{3, 4}, {5}}

	for n := 1; n <= 12; n++ {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			src := newTestLogs(layout...)
			dest := extractLogRecords(src, n)
			if got := dest.LogRecordCount(); got != n {
				t.Errorf("extracted %d log records, want %d", got, n)
			}
			assertSequence(t, logBodies(t, dest), 0, n)
			assertSequence(t, logBodies(t, src), n, 12)
		})
	}
}

// fakeLogsConsumer records the bodies of every batch it receives and fails
// the calls listed in errs (by call index).
type fakeLogsConsumer struct {
	t     *testing.T
	calls [][]int64
	errs  map[int]error
}

func (c *fakeLogsConsumer) Capabilities() consumer.Capabilities {
	return consumer.Capabilities{}
}

func (c *fakeLogsConsumer) ConsumeLogs(_ context.Context, ld plog.Logs) error {
	c.calls = append(c.calls, logBodies(c.t, ld))
	return c.errs[len(c.calls)-1]
}

func newTestLogsExporter(next consumer.Logs, maxRecords int) *logsExporter {
	return &logsExporter{
		next:       next,
		limiter:    newRateLimiter(maxRecords, 100, time.Millisecond),
		maxRecords: maxRecords,
		maxBytes:   defaultBatchMaxSize,
		logger:     zap.NewNop(),
		stopped:    make(chan struct{}),
	}
}

func TestPushLogs_SplitsByMaxRecords(t *testing.T) {
	next := &fakeLogsConsumer{t: t}
	e := newTestLogsExporter(next, 10)

	if err := e.pushLogs(context.Background(), newTestLogs([]int{7, 8}, []int{10})); err != nil {
		t.Fatalf("pushLogs() error = %v", err)
	}

	if len(next.calls) != 3 {
		t.Fatalf("sent %d requests, want 3", len(next.calls))
	}
	assertSequence(t, next.calls[0], 0, 10)
	assertSequence(t, next.calls[1], 10, 20)
	assertSequence(t, next.calls[2], 20, 25)
}

func TestPushLogs_Empty(t *testing.T) {
	next := &fakeLogsConsumer{t: t}
	e := newTestLogsExporter(next, 10)

	if err := e.pushLogs(context.Background(), plog.NewLogs()); err != nil {
		t.Fatalf("pushLogs() error = %v", err)
	}
	if len(next.calls) != 0 {
		t.Errorf("sent %d requests, want 0", len(next.calls))
	}
}

func TestPushLogs_RetryableErrorReturnsUnsentRecords(t *testing.T) {
	errUnavailable := errors.New("unavailable")
	next := &fakeLogsConsumer{t: t, errs: map[int]error{1: errUnavailable}}
	e := newTestLogsExporter(next, 10)

	err := e.pushLogs(context.Background(), newTestLogs([]int{25}))
	if !errors.Is(err, errUnavailable) {
		t.Fatalf("pushLogs() error = %v, want %v", err, errUnavailable)
	}
	if consumererror.IsPermanent(err) {
		t.Error("error must be retryable")
	}
	if len(next.calls) != 2 {
		t.Fatalf("sent %d requests, want 2: must stop at the failed one", len(next.calls))
	}

	var logsErr consumererror.Logs
	if !errors.As(err, &logsErr) {
		t.Fatalf("pushLogs() error = %v, want a consumererror.Logs", err)
	}
	// The first request succeeded: only the failed one and the rest remain.
	assertSequence(t, logBodies(t, logsErr.Data()), 10, 25)
}

func TestPushLogs_PermanentErrorDoesNotStopTheBatch(t *testing.T) {
	errRejected := consumererror.NewPermanent(errors.New("bad request"))
	next := &fakeLogsConsumer{t: t, errs: map[int]error{0: errRejected}}
	e := newTestLogsExporter(next, 10)

	err := e.pushLogs(context.Background(), newTestLogs([]int{25}))
	if !consumererror.IsPermanent(err) {
		t.Fatalf("pushLogs() error = %v, want a permanent error", err)
	}
	if len(next.calls) != 3 {
		t.Errorf("sent %d requests, want 3", len(next.calls))
	}
}

func TestPushLogs_RateLimiterCanceled(t *testing.T) {
	next := &fakeLogsConsumer{t: t}
	e := newTestLogsExporter(next, 10)
	e.limiter = newRateLimiter(10, 100, time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	err := e.pushLogs(ctx, newTestLogs([]int{15}))
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("pushLogs() error = %v, want %v", err, context.DeadlineExceeded)
	}
	var logsErr consumererror.Logs
	if !errors.As(err, &logsErr) {
		t.Fatalf("pushLogs() error = %v, want a consumererror.Logs", err)
	}
	assertSequence(t, logBodies(t, logsErr.Data()), 10, 15)
}

func TestPushLogs_SplitsByMaxBytes(t *testing.T) {
	next := &fakeLogsConsumer{t: t}
	e := newTestLogsExporter(next, 1000)

	ld := newTestLogs([]int{20, 20}, []int{24})
	// About a third of the batch fits in a request.
	e.maxBytes = logsSizer.LogsSize(ld) / 3

	if err := e.pushLogs(context.Background(), ld); err != nil {
		t.Fatalf("pushLogs() error = %v", err)
	}

	if len(next.calls) < 3 {
		t.Fatalf("sent %d requests, want at least 3", len(next.calls))
	}
	// All the log records are sent once, in order.
	var all []int64
	for _, call := range next.calls {
		all = append(all, call...)
	}
	assertSequence(t, all, 0, 64)
}

func TestNextRequest_FitsInMaxBytes(t *testing.T) {
	e := newTestLogsExporter(&fakeLogsConsumer{t: t}, 1000)
	ld := newTestLogs([]int{20, 20}, []int{24})
	e.maxBytes = logsSizer.LogsSize(ld) / 3

	for requests := 0; ld.LogRecordCount() > 0; requests++ {
		if requests > 64 {
			t.Fatal("nextRequest makes no progress")
		}
		var request plog.Logs
		request, ld = e.nextRequest(ld)
		if request.LogRecordCount() == 0 {
			t.Fatal("empty request")
		}
		if size := logsSizer.LogsSize(request); size > e.maxBytes {
			t.Errorf("request of %d bytes, want at most %d", size, e.maxBytes)
		}
	}
}

func TestNextRequest_OversizedLogRecord(t *testing.T) {
	e := newTestLogsExporter(&fakeLogsConsumer{t: t}, 1000)
	ld := newTestLogs([]int{3})
	// No log record fits: each one is sent alone rather than held forever.
	e.maxBytes = 1

	for i := range 3 {
		var request plog.Logs
		request, ld = e.nextRequest(ld)
		assertSequence(t, logBodies(t, request), i, i+1)
	}
	if got := ld.LogRecordCount(); got != 0 {
		t.Errorf("%d log records left, want 0", got)
	}
}

func TestPushLogs_StoppedWhileWaitingForRateLimiter(t *testing.T) {
	next := &fakeLogsConsumer{t: t}
	e := newTestLogsExporter(next, 10)
	e.limiter = newRateLimiter(10, 100, time.Hour)

	go func() {
		time.Sleep(50 * time.Millisecond)
		close(e.stopped)
	}()
	start := time.Now()
	err := e.pushLogs(context.Background(), newTestLogs([]int{15}))
	if !errors.Is(err, errStopped) {
		t.Fatalf("pushLogs() error = %v, want %v", err, errStopped)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("pushLogs() returned after %v", elapsed)
	}
	// The unsent log records are handed back: a persistent queue keeps them.
	var logsErr consumererror.Logs
	if !errors.As(err, &logsErr) {
		t.Fatalf("pushLogs() error = %v, want a consumererror.Logs", err)
	}
	assertSequence(t, logBodies(t, logsErr.Data()), 10, 15)

	// Once stopped, nothing more is sent, even if the rate limit allows it.
	e.limiter = newRateLimiter(10, 100, time.Millisecond)
	if err := e.pushLogs(context.Background(), newTestLogs([]int{1})); !errors.Is(err, errStopped) {
		t.Errorf("pushLogs() error = %v, want %v", err, errStopped)
	}
	if len(next.calls) != 1 {
		t.Errorf("sent %d requests, want 1", len(next.calls))
	}
}

// countLogRecords returns the number of log records in a gzipped OTLP/HTTP
// protobuf request.
func countLogRecords(r *http.Request) (int, error) {
	gz, err := gzip.NewReader(r.Body)
	if err != nil {
		return 0, err
	}
	body, err := io.ReadAll(gz)
	if err != nil {
		return 0, err
	}
	req := plogotlp.NewExportRequest()
	if err := req.UnmarshalProto(body); err != nil {
		return 0, err
	}
	return req.Logs().LogRecordCount(), nil
}

type receivedRequest struct {
	at      time.Time
	records int
}

func TestLogsExporter_SendsWithinRateLimit(t *testing.T) {
	const maxLines = 100
	const total = 250

	var mu sync.Mutex
	var received []receivedRequest
	failFirst := true
	done := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		records, err := countLogRecords(r)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		mu.Lock()
		defer mu.Unlock()
		if failFirst {
			// A throttled request must be retried without losing or
			// duplicating log records.
			failFirst = false
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		received = append(received, receivedRequest{at: time.Now(), records: records})
		sum := 0
		for _, rr := range received {
			sum += rr.records
		}
		if sum >= total {
			select {
			case <-done:
			default:
				close(done)
			}
		}
		w.Header().Set("Content-Type", "application/x-protobuf")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	set := exporter.Settings{
		ID:                component.NewID(component.MustNewType("sacloud")),
		TelemetrySettings: componenttest.NewNopTelemetrySettings(),
	}
	core, observed := observer.New(zapcore.InfoLevel)
	set.Logger = zap.New(core)
	cfg := &Config{
		Logs: LogsEndpointConfig{Endpoint: srv.URL, Token: "token", MaxLinesPerSecond: maxLines},
	}
	cfg.BackOffConfig.Enabled = true
	cfg.BackOffConfig.InitialInterval = 10 * time.Millisecond
	cfg.BackOffConfig.MaxInterval = 10 * time.Millisecond
	cfg.BackOffConfig.MaxElapsedTime = time.Minute

	exp, err := newLogsExporter(context.Background(), set, cfg)
	if err != nil {
		t.Fatalf("newLogsExporter() error = %v", err)
	}
	if err := exp.Start(context.Background(), componenttest.NewNopHost()); err != nil {
		t.Fatalf("Start() error = %v", err)
	}

	if err := exp.ConsumeLogs(context.Background(), newTestLogs([]int{total})); err != nil {
		t.Fatalf("ConsumeLogs() error = %v", err)
	}
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Error("not all log records were received by the endpoint")
	}
	if err := exp.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}

	// The throttled request is retried: it must be logged as such, not as
	// rejected data.
	if logs := observed.FilterMessageSnippet("Will retry the request").All(); len(logs) != 1 {
		t.Errorf("got %d retry logs, want 1: %v", len(logs), observed.All())
	}
	if logs := observed.FilterMessageSnippet("Rejecting data").All(); len(logs) != 0 {
		t.Errorf("unexpected rejected data logs: %v", logs)
	}

	mu.Lock()
	defer mu.Unlock()
	sum := 0
	for i, rr := range received {
		sum += rr.records
		if rr.records > maxLines {
			t.Errorf("request %d has %d log records, want at most %d", i, rr.records, maxLines)
		}
		// No window may contain more than maxLines log records.
		inWindow := 0
		for _, other := range received[i:] {
			if other.at.Sub(rr.at) < rateLimitWindow {
				inWindow += other.records
			}
		}
		if inWindow > maxLines {
			t.Errorf("%d log records received within %v from request %d, want at most %d", inWindow, rateLimitWindow, i, maxLines)
		}
	}
	if sum != total {
		t.Errorf("received %d log records, want %d", sum, total)
	}
}

func TestLogsExporter_MergesSmallRequests(t *testing.T) {
	const calls = 5
	const recordsPerCall = 10

	received := make(chan int, calls)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		records, err := countLogRecords(r)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		received <- records
		w.Header().Set("Content-Type", "application/x-protobuf")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	set := exporter.Settings{
		ID:                component.NewID(component.MustNewType("sacloud")),
		TelemetrySettings: componenttest.NewNopTelemetrySettings(),
	}
	cfg := &Config{
		Logs: LogsEndpointConfig{Endpoint: srv.URL, Token: "token"},
	}
	exp, err := newLogsExporter(context.Background(), set, cfg)
	if err != nil {
		t.Fatalf("newLogsExporter() error = %v", err)
	}
	if err := exp.Start(context.Background(), componenttest.NewNopHost()); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	defer func() {
		if err := exp.Shutdown(context.Background()); err != nil {
			t.Errorf("Shutdown() error = %v", err)
		}
	}()

	for range calls {
		if err := exp.ConsumeLogs(context.Background(), newTestLogs([]int{recordsPerCall})); err != nil {
			t.Fatalf("ConsumeLogs() error = %v", err)
		}
	}

	// All the calls fit in a batch: they are sent as a single request once
	// the flush timeout expires.
	select {
	case records := <-received:
		if records != calls*recordsPerCall {
			t.Errorf("request has %d log records, want %d", records, calls*recordsPerCall)
		}
	case <-time.After(10 * defaultBatchFlushTimeout):
		t.Fatal("no request received by the endpoint")
	}
	select {
	case records := <-received:
		t.Errorf("unexpected second request with %d log records", records)
	case <-time.After(200 * time.Millisecond):
	}
}

func TestLogsExporter_ShutdownAbandonsRateLimitedLogs(t *testing.T) {
	const gracePeriod = 300 * time.Millisecond

	var mu sync.Mutex
	received := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		records, err := countLogRecords(r)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		received += records
		mu.Unlock()
		w.Header().Set("Content-Type", "application/x-protobuf")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	set := exporter.Settings{
		ID:                component.NewID(component.MustNewType("sacloud")),
		TelemetrySettings: componenttest.NewNopTelemetrySettings(),
	}
	// At 1 line/second the 100 log records below would take 100 seconds.
	cfg := &Config{
		Logs: LogsEndpointConfig{Endpoint: srv.URL, Token: "token", MaxLinesPerSecond: 1},
	}
	exp, err := newLogsExporterWithGracePeriod(context.Background(), set, cfg, gracePeriod)
	if err != nil {
		t.Fatalf("newLogsExporter() error = %v", err)
	}
	if err := exp.Start(context.Background(), componenttest.NewNopHost()); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if err := exp.ConsumeLogs(context.Background(), newTestLogs([]int{100})); err != nil {
		t.Fatalf("ConsumeLogs() error = %v", err)
	}

	start := time.Now()
	if err := exp.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}
	if elapsed := time.Since(start); elapsed > 10*time.Second {
		t.Errorf("Shutdown() took %v with a grace period of %v", elapsed, gracePeriod)
	}

	mu.Lock()
	defer mu.Unlock()
	if received == 0 || received >= 100 {
		t.Errorf("received %d log records, want some but not all of them", received)
	}
}
