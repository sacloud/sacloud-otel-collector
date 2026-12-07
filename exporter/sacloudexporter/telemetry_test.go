package sacloudexporter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/component/componenttest"
	"go.opentelemetry.io/collector/exporter"
	"go.opentelemetry.io/collector/extension/xextension/storage"
	"go.opentelemetry.io/collector/pdata/pcommon"
	"go.opentelemetry.io/collector/pdata/pmetric"
	"go.opentelemetry.io/collector/pdata/ptrace"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

// recordingStorage is a storage extension recording who gets its clients.
type recordingStorage struct {
	component.StartFunc
	component.ShutdownFunc

	mu     sync.Mutex
	owners []string
}

func (s *recordingStorage) GetClient(_ context.Context, _ component.Kind, id component.ID, _ string) (storage.Client, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.owners = append(s.owners, id.String())
	return &memoryStorageClient{data: map[string][]byte{}}, nil
}

type memoryStorageClient struct {
	mu   sync.Mutex
	data map[string][]byte
}

func (c *memoryStorageClient) Get(ctx context.Context, key string) ([]byte, error) {
	op := storage.GetOperation(key)
	err := c.Batch(ctx, op)
	return op.Value, err
}

func (c *memoryStorageClient) Set(ctx context.Context, key string, value []byte) error {
	return c.Batch(ctx, storage.SetOperation(key, value))
}

func (c *memoryStorageClient) Delete(ctx context.Context, key string) error {
	return c.Batch(ctx, storage.DeleteOperation(key))
}

func (c *memoryStorageClient) Batch(_ context.Context, ops ...*storage.Operation) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, op := range ops {
		switch op.Type {
		case storage.Get:
			op.Value = c.data[op.Key]
		case storage.Set:
			c.data[op.Key] = op.Value
		case storage.Delete:
			delete(c.data, op.Key)
		}
	}
	return nil
}

func (c *memoryStorageClient) Close(context.Context) error { return nil }

type extensionsHost struct {
	component.Host
	exts map[component.ID]component.Component
}

func (h extensionsHost) GetExtensions() map[component.ID]component.Component {
	return h.exts
}

// exporterAttributes collects the metrics and returns the values of their
// exporter attribute by metric name.
func exporterAttributes(t *testing.T, reader *sdkmetric.ManualReader) map[string][]string {
	t.Helper()
	var rm metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &rm); err != nil {
		t.Fatalf("Collect() error = %v", err)
	}
	got := map[string][]string{}
	add := func(name string, set attribute.Set) {
		if v, ok := set.Value(exporterAttributeKey); ok {
			got[name] = append(got[name], v.AsString())
		}
	}
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			switch data := m.Data.(type) {
			case metricdata.Sum[int64]:
				for _, dp := range data.DataPoints {
					add(m.Name, dp.Attributes)
				}
			case metricdata.Sum[float64]:
				for _, dp := range data.DataPoints {
					add(m.Name, dp.Attributes)
				}
			case metricdata.Gauge[int64]:
				for _, dp := range data.DataPoints {
					add(m.Name, dp.Attributes)
				}
			case metricdata.Gauge[float64]:
				for _, dp := range data.DataPoints {
					add(m.Name, dp.Attributes)
				}
			case metricdata.Histogram[int64]:
				for _, dp := range data.DataPoints {
					add(m.Name, dp.Attributes)
				}
			case metricdata.Histogram[float64]:
				for _, dp := range data.DataPoints {
					add(m.Name, dp.Attributes)
				}
			default:
				t.Fatalf("unexpected data type %T of metric %s", data, m.Name)
			}
		}
	}
	return got
}

// The exporters report their metrics with the ID written in the collector
// config (sacloud/name), not with the ID of the exporter they wrap. The
// persistent queue is still owned by the wrapped ID, to keep the data queued
// by the previous versions.
func TestExporters_ReportOwnID(t *testing.T) {
	const wantID = "sacloud/name"
	storageID := component.MustNewID("file_storage")

	received := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		select {
		case received <- struct{}{}:
		default:
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	tests := []struct {
		name       string
		wantOwners []string
		// wantMetrics must be reported, among others.
		wantMetrics []string
		newExporter func(context.Context, exporter.Settings, *Config) (component.Component, func() error, error)
	}{
		{
			name:        "metrics",
			wantMetrics: []string{"otelcol_exporter_sent_metric_points", "otelcol_exporter_prometheusremotewrite_translated_time_series"},
			newExporter: func(ctx context.Context, set exporter.Settings, cfg *Config) (component.Component, func() error, error) {
				cfg.Metrics = MetricsEndpointConfig{Endpoint: srv.URL, Token: "token"}
				exp, err := newMetricsExporter(ctx, set, cfg)
				return exp, func() error {
					md := pmetric.NewMetrics()
					m := md.ResourceMetrics().AppendEmpty().ScopeMetrics().AppendEmpty().Metrics().AppendEmpty()
					m.SetName("test_gauge")
					dp := m.SetEmptyGauge().DataPoints().AppendEmpty()
					dp.SetDoubleValue(1)
					dp.SetTimestamp(pcommon.NewTimestampFromTime(time.Now()))
					return exp.ConsumeMetrics(ctx, md)
				}, err
			},
		},
		{
			name:        "logs",
			wantOwners:  []string{"otlp_http/name"},
			wantMetrics: []string{"otelcol_exporter_sent_log_records", "otelcol_exporter_queue_capacity"},
			newExporter: func(ctx context.Context, set exporter.Settings, cfg *Config) (component.Component, func() error, error) {
				cfg.Logs = LogsEndpointConfig{Endpoint: srv.URL, Token: "token"}
				exp, err := newLogsExporter(ctx, set, cfg)
				return exp, func() error { return exp.ConsumeLogs(ctx, newTestLogs([]int{1})) }, err
			},
		},
		{
			name:        "traces",
			wantOwners:  []string{"otlp_http/name"},
			wantMetrics: []string{"otelcol_exporter_sent_spans", "otelcol_exporter_queue_capacity"},
			newExporter: func(ctx context.Context, set exporter.Settings, cfg *Config) (component.Component, func() error, error) {
				cfg.Traces = EndpointConfig{Endpoint: srv.URL, Token: "token"}
				exp, err := newTracesExporter(ctx, set, cfg)
				return exp, func() error {
					td := ptrace.NewTraces()
					td.ResourceSpans().AppendEmpty().ScopeSpans().AppendEmpty().Spans().AppendEmpty().SetName("span")
					return exp.ConsumeTraces(ctx, td)
				}, err
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			tel := componenttest.NewTelemetry()
			set := exporter.Settings{
				ID:                component.MustNewIDWithName("sacloud", "name"),
				TelemetrySettings: tel.NewTelemetrySettings(),
			}
			ext := &recordingStorage{}
			host := extensionsHost{
				Host: componenttest.NewNopHost(),
				exts: map[component.ID]component.Component{storageID: ext},
			}

			exp, send, err := tt.newExporter(ctx, set, &Config{SendingQueue: SendingQueueConfig{Storage: &storageID}})
			if err != nil {
				t.Fatalf("failed to create the exporter: %v", err)
			}
			if err := exp.Start(ctx, host); err != nil {
				t.Fatalf("Start() error = %v", err)
			}
			if err := send(); err != nil {
				t.Fatalf("failed to send: %v", err)
			}
			// The request is sent from the queue, asynchronously.
			select {
			case <-received:
			case <-time.After(10 * time.Second):
				t.Fatal("no request received by the endpoint")
			}
			// Observable metrics are gone once the exporter is shut down.
			got := exporterAttributes(t, tel.Reader)
			if err := exp.Shutdown(ctx); err != nil {
				t.Fatalf("Shutdown() error = %v", err)
			}
			// The request in flight is done once the exporter is shut down.
			for name, ids := range exporterAttributes(t, tel.Reader) {
				got[name] = append(got[name], ids...)
			}

			if !slices.Equal(ext.owners, tt.wantOwners) {
				t.Errorf("storage owners = %v, want %v", ext.owners, tt.wantOwners)
			}
			for _, name := range tt.wantMetrics {
				if len(got[name]) == 0 {
					t.Errorf("metric %s is not reported with an exporter attribute", name)
				}
			}
			for name, ids := range got {
				for _, id := range ids {
					if id != wantID {
						t.Errorf("metric %s has exporter = %q, want %q", name, id, wantID)
					}
				}
			}
		})
	}
}

// Every kind of instrument rewrites the exporter ID, and nothing else.
func TestExporterIDMeterProvider(t *testing.T) {
	ctx := context.Background()
	reader := sdkmetric.NewManualReader()
	set := wrappedSettings(exporter.Settings{
		ID: component.MustNewIDWithName("sacloud", "name"),
		TelemetrySettings: component.TelemetrySettings{
			MeterProvider: sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)),
		},
	}, component.MustNewType("otlp_http"))
	if got, want := set.ID.String(), "otlp_http/name"; got != want {
		t.Fatalf("ID = %q, want %q", got, want)
	}
	meter := set.MeterProvider.Meter("test")

	attrs := metric.WithAttributes(attribute.String("exporter", "otlp_http/name"), attribute.String("k", "v"))
	other := metric.WithAttributes(attribute.String("exporter", "otlp_http/other"))
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	ic, err := meter.Int64Counter("int64_counter")
	must(err)
	ic.Add(ctx, 1, attrs)
	ic.Add(ctx, 1, other)
	iu, err := meter.Int64UpDownCounter("int64_updown_counter")
	must(err)
	iu.Add(ctx, 1, attrs)
	ih, err := meter.Int64Histogram("int64_histogram")
	must(err)
	ih.Record(ctx, 1, attrs)
	ig, err := meter.Int64Gauge("int64_gauge")
	must(err)
	ig.Record(ctx, 1, attrs)
	fc, err := meter.Float64Counter("float64_counter")
	must(err)
	fc.Add(ctx, 1, attrs)
	fu, err := meter.Float64UpDownCounter("float64_updown_counter")
	must(err)
	fu.Add(ctx, 1, attrs)
	fh, err := meter.Float64Histogram("float64_histogram")
	must(err)
	fh.Record(ctx, 1, attrs)
	fg, err := meter.Float64Gauge("float64_gauge")
	must(err)
	fg.Record(ctx, 1, attrs)

	icb := metric.WithInt64Callback(func(_ context.Context, o metric.Int64Observer) error {
		o.Observe(1, attrs)
		return nil
	})
	fcb := metric.WithFloat64Callback(func(_ context.Context, o metric.Float64Observer) error {
		o.Observe(1, attrs)
		return nil
	})
	_, err = meter.Int64ObservableCounter("int64_observable_counter", icb)
	must(err)
	_, err = meter.Int64ObservableUpDownCounter("int64_observable_updown_counter", icb)
	must(err)
	_, err = meter.Int64ObservableGauge("int64_observable_gauge", icb, metric.WithUnit("By"), metric.WithDescription("desc"))
	must(err)
	_, err = meter.Float64ObservableCounter("float64_observable_counter", fcb)
	must(err)
	_, err = meter.Float64ObservableUpDownCounter("float64_observable_updown_counter", fcb)
	must(err)
	_, err = meter.Float64ObservableGauge("float64_observable_gauge", fcb)
	must(err)

	ri, err := meter.Int64ObservableGauge("int64_registered_gauge")
	must(err)
	rf, err := meter.Float64ObservableGauge("float64_registered_gauge")
	must(err)
	_, err = meter.RegisterCallback(func(_ context.Context, o metric.Observer) error {
		o.ObserveInt64(ri, 1, attrs)
		o.ObserveFloat64(rf, 1, attrs)
		return nil
	}, ri, rf)
	must(err)

	var rm metricdata.ResourceMetrics
	must(reader.Collect(ctx, &rm))
	for _, m := range rm.ScopeMetrics[0].Metrics {
		if m.Name == "int64_observable_gauge" && (m.Unit != "By" || m.Description != "desc") {
			t.Errorf("unit, description = %q, %q, want By, desc", m.Unit, m.Description)
		}
	}

	got := exporterAttributes(t, reader)
	want := map[string][]string{"int64_counter": {"otlp_http/other", "sacloud/name"}}
	for _, typ := range []string{"int64", "float64"} {
		for _, kind := range []string{"counter", "updown_counter", "histogram", "gauge", "observable_counter", "observable_updown_counter", "observable_gauge", "registered_gauge"} {
			if name := typ + "_" + kind; want[name] == nil {
				want[name] = []string{"sacloud/name"}
			}
		}
	}
	if len(got) != len(want) {
		t.Errorf("got %d metrics, want %d: %v", len(got), len(want), got)
	}
	for name, ids := range want {
		slices.Sort(got[name])
		if !slices.Equal(got[name], ids) {
			t.Errorf("metric %s has exporter = %v, want %v", name, got[name], ids)
		}
	}
}
