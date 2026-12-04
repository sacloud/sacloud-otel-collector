package sacloudexporter

import (
	"context"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/exporter"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// exporterAttributeKey is the attribute of the exporter metrics holding the
// ID of the exporter.
const exporterAttributeKey = attribute.Key("exporter")

// wrappedSettings returns the settings to create an exporter of the type
// wrapped by this exporter.
//
// A factory only accepts an ID of its own type, so the wrapped exporter runs
// as e.g. otlp_http/name. That ID is also part of the key of the persistent
// queue in a storage extension: changing it would orphan the data already
// queued. The metrics are reported with the ID of this exporter instead
// (exporter="sacloud/name"), as it is written in the collector config.
func wrappedSettings(set exporter.Settings, typ component.Type) exporter.Settings {
	id := component.NewIDWithName(typ, set.ID.Name())
	telemetry := set.TelemetrySettings
	telemetry.MeterProvider = exporterIDMeterProvider{
		MeterProvider: set.MeterProvider,
		rewriter:      exporterIDRewriter{from: id.String(), to: set.ID.String()},
	}
	return exporter.Settings{
		ID:                id,
		TelemetrySettings: telemetry,
		BuildInfo:         set.BuildInfo,
	}
}

// exporterIDRewriter replaces the exporter ID in the attributes of the
// measurements.
type exporterIDRewriter struct {
	from, to string
}

func (r exporterIDRewriter) rewrite(set attribute.Set) attribute.Set {
	v, ok := set.Value(exporterAttributeKey)
	if !ok || v.Type() != attribute.STRING || v.AsString() != r.from {
		return set
	}
	// The last value of a key wins.
	return attribute.NewSet(append(set.ToSlice(), exporterAttributeKey.String(r.to))...)
}

func (r exporterIDRewriter) add(opts []metric.AddOption) metric.AddOption {
	c := metric.NewAddConfig(opts)
	return metric.WithAttributeSet(r.rewrite(c.Attributes()))
}

func (r exporterIDRewriter) record(opts []metric.RecordOption) metric.RecordOption {
	c := metric.NewRecordConfig(opts)
	return metric.WithAttributeSet(r.rewrite(c.Attributes()))
}

func (r exporterIDRewriter) observe(opts []metric.ObserveOption) metric.ObserveOption {
	c := metric.NewObserveConfig(opts)
	return metric.WithAttributeSet(r.rewrite(c.Attributes()))
}

// exporterIDMeterProvider provides meters whose instruments rewrite the
// exporter ID of their measurements.
type exporterIDMeterProvider struct {
	metric.MeterProvider
	rewriter exporterIDRewriter
}

func (p exporterIDMeterProvider) Meter(name string, opts ...metric.MeterOption) metric.Meter {
	return exporterIDMeter{Meter: p.MeterProvider.Meter(name, opts...), rewriter: p.rewriter}
}

type exporterIDMeter struct {
	metric.Meter
	rewriter exporterIDRewriter
}

func (m exporterIDMeter) RegisterCallback(f metric.Callback, instruments ...metric.Observable) (metric.Registration, error) {
	return m.Meter.RegisterCallback(func(ctx context.Context, o metric.Observer) error {
		return f(ctx, exporterIDObserver{Observer: o, rewriter: m.rewriter})
	}, instruments...)
}

type exporterIDObserver struct {
	metric.Observer
	rewriter exporterIDRewriter
}

func (o exporterIDObserver) ObserveInt64(obsrv metric.Int64Observable, value int64, opts ...metric.ObserveOption) {
	o.Observer.ObserveInt64(obsrv, value, o.rewriter.observe(opts))
}

func (o exporterIDObserver) ObserveFloat64(obsrv metric.Float64Observable, value float64, opts ...metric.ObserveOption) {
	o.Observer.ObserveFloat64(obsrv, value, o.rewriter.observe(opts))
}

type exporterIDInt64Counter struct {
	metric.Int64Counter
	rewriter exporterIDRewriter
}

func (i exporterIDInt64Counter) Add(ctx context.Context, value int64, opts ...metric.AddOption) {
	i.Int64Counter.Add(ctx, value, i.rewriter.add(opts))
}

func (m exporterIDMeter) Int64Counter(name string, opts ...metric.Int64CounterOption) (metric.Int64Counter, error) {
	i, err := m.Meter.Int64Counter(name, opts...)
	if err != nil {
		return nil, err
	}
	return exporterIDInt64Counter{Int64Counter: i, rewriter: m.rewriter}, nil
}

type exporterIDInt64UpDownCounter struct {
	metric.Int64UpDownCounter
	rewriter exporterIDRewriter
}

func (i exporterIDInt64UpDownCounter) Add(ctx context.Context, value int64, opts ...metric.AddOption) {
	i.Int64UpDownCounter.Add(ctx, value, i.rewriter.add(opts))
}

func (m exporterIDMeter) Int64UpDownCounter(name string, opts ...metric.Int64UpDownCounterOption) (metric.Int64UpDownCounter, error) {
	i, err := m.Meter.Int64UpDownCounter(name, opts...)
	if err != nil {
		return nil, err
	}
	return exporterIDInt64UpDownCounter{Int64UpDownCounter: i, rewriter: m.rewriter}, nil
}

type exporterIDInt64Histogram struct {
	metric.Int64Histogram
	rewriter exporterIDRewriter
}

func (i exporterIDInt64Histogram) Record(ctx context.Context, value int64, opts ...metric.RecordOption) {
	i.Int64Histogram.Record(ctx, value, i.rewriter.record(opts))
}

func (m exporterIDMeter) Int64Histogram(name string, opts ...metric.Int64HistogramOption) (metric.Int64Histogram, error) {
	i, err := m.Meter.Int64Histogram(name, opts...)
	if err != nil {
		return nil, err
	}
	return exporterIDInt64Histogram{Int64Histogram: i, rewriter: m.rewriter}, nil
}

type exporterIDInt64Gauge struct {
	metric.Int64Gauge
	rewriter exporterIDRewriter
}

func (i exporterIDInt64Gauge) Record(ctx context.Context, value int64, opts ...metric.RecordOption) {
	i.Int64Gauge.Record(ctx, value, i.rewriter.record(opts))
}

func (m exporterIDMeter) Int64Gauge(name string, opts ...metric.Int64GaugeOption) (metric.Int64Gauge, error) {
	i, err := m.Meter.Int64Gauge(name, opts...)
	if err != nil {
		return nil, err
	}
	return exporterIDInt64Gauge{Int64Gauge: i, rewriter: m.rewriter}, nil
}

type exporterIDInt64Observer struct {
	metric.Int64Observer
	rewriter exporterIDRewriter
}

func (o exporterIDInt64Observer) Observe(value int64, opts ...metric.ObserveOption) {
	o.Int64Observer.Observe(value, o.rewriter.observe(opts))
}

func (r exporterIDRewriter) int64Callback(f metric.Int64Callback) metric.Int64ObservableOption {
	return metric.WithInt64Callback(func(ctx context.Context, o metric.Int64Observer) error {
		return f(ctx, exporterIDInt64Observer{Int64Observer: o, rewriter: r})
	})
}

func (m exporterIDMeter) Int64ObservableCounter(name string, opts ...metric.Int64ObservableCounterOption) (metric.Int64ObservableCounter, error) {
	// The callbacks cannot be wrapped in place: build the options again.
	c := metric.NewInt64ObservableCounterConfig(opts...)
	opts = []metric.Int64ObservableCounterOption{metric.WithDescription(c.Description()), metric.WithUnit(c.Unit())}
	for _, f := range c.Callbacks() {
		opts = append(opts, m.rewriter.int64Callback(f))
	}
	return m.Meter.Int64ObservableCounter(name, opts...)
}

func (m exporterIDMeter) Int64ObservableUpDownCounter(name string, opts ...metric.Int64ObservableUpDownCounterOption) (metric.Int64ObservableUpDownCounter, error) {
	// The callbacks cannot be wrapped in place: build the options again.
	c := metric.NewInt64ObservableUpDownCounterConfig(opts...)
	opts = []metric.Int64ObservableUpDownCounterOption{metric.WithDescription(c.Description()), metric.WithUnit(c.Unit())}
	for _, f := range c.Callbacks() {
		opts = append(opts, m.rewriter.int64Callback(f))
	}
	return m.Meter.Int64ObservableUpDownCounter(name, opts...)
}

func (m exporterIDMeter) Int64ObservableGauge(name string, opts ...metric.Int64ObservableGaugeOption) (metric.Int64ObservableGauge, error) {
	// The callbacks cannot be wrapped in place: build the options again.
	c := metric.NewInt64ObservableGaugeConfig(opts...)
	opts = []metric.Int64ObservableGaugeOption{metric.WithDescription(c.Description()), metric.WithUnit(c.Unit())}
	for _, f := range c.Callbacks() {
		opts = append(opts, m.rewriter.int64Callback(f))
	}
	return m.Meter.Int64ObservableGauge(name, opts...)
}

type exporterIDFloat64Counter struct {
	metric.Float64Counter
	rewriter exporterIDRewriter
}

func (i exporterIDFloat64Counter) Add(ctx context.Context, value float64, opts ...metric.AddOption) {
	i.Float64Counter.Add(ctx, value, i.rewriter.add(opts))
}

func (m exporterIDMeter) Float64Counter(name string, opts ...metric.Float64CounterOption) (metric.Float64Counter, error) {
	i, err := m.Meter.Float64Counter(name, opts...)
	if err != nil {
		return nil, err
	}
	return exporterIDFloat64Counter{Float64Counter: i, rewriter: m.rewriter}, nil
}

type exporterIDFloat64UpDownCounter struct {
	metric.Float64UpDownCounter
	rewriter exporterIDRewriter
}

func (i exporterIDFloat64UpDownCounter) Add(ctx context.Context, value float64, opts ...metric.AddOption) {
	i.Float64UpDownCounter.Add(ctx, value, i.rewriter.add(opts))
}

func (m exporterIDMeter) Float64UpDownCounter(name string, opts ...metric.Float64UpDownCounterOption) (metric.Float64UpDownCounter, error) {
	i, err := m.Meter.Float64UpDownCounter(name, opts...)
	if err != nil {
		return nil, err
	}
	return exporterIDFloat64UpDownCounter{Float64UpDownCounter: i, rewriter: m.rewriter}, nil
}

type exporterIDFloat64Histogram struct {
	metric.Float64Histogram
	rewriter exporterIDRewriter
}

func (i exporterIDFloat64Histogram) Record(ctx context.Context, value float64, opts ...metric.RecordOption) {
	i.Float64Histogram.Record(ctx, value, i.rewriter.record(opts))
}

func (m exporterIDMeter) Float64Histogram(name string, opts ...metric.Float64HistogramOption) (metric.Float64Histogram, error) {
	i, err := m.Meter.Float64Histogram(name, opts...)
	if err != nil {
		return nil, err
	}
	return exporterIDFloat64Histogram{Float64Histogram: i, rewriter: m.rewriter}, nil
}

type exporterIDFloat64Gauge struct {
	metric.Float64Gauge
	rewriter exporterIDRewriter
}

func (i exporterIDFloat64Gauge) Record(ctx context.Context, value float64, opts ...metric.RecordOption) {
	i.Float64Gauge.Record(ctx, value, i.rewriter.record(opts))
}

func (m exporterIDMeter) Float64Gauge(name string, opts ...metric.Float64GaugeOption) (metric.Float64Gauge, error) {
	i, err := m.Meter.Float64Gauge(name, opts...)
	if err != nil {
		return nil, err
	}
	return exporterIDFloat64Gauge{Float64Gauge: i, rewriter: m.rewriter}, nil
}

type exporterIDFloat64Observer struct {
	metric.Float64Observer
	rewriter exporterIDRewriter
}

func (o exporterIDFloat64Observer) Observe(value float64, opts ...metric.ObserveOption) {
	o.Float64Observer.Observe(value, o.rewriter.observe(opts))
}

func (r exporterIDRewriter) float64Callback(f metric.Float64Callback) metric.Float64ObservableOption {
	return metric.WithFloat64Callback(func(ctx context.Context, o metric.Float64Observer) error {
		return f(ctx, exporterIDFloat64Observer{Float64Observer: o, rewriter: r})
	})
}

func (m exporterIDMeter) Float64ObservableCounter(name string, opts ...metric.Float64ObservableCounterOption) (metric.Float64ObservableCounter, error) {
	// The callbacks cannot be wrapped in place: build the options again.
	c := metric.NewFloat64ObservableCounterConfig(opts...)
	opts = []metric.Float64ObservableCounterOption{metric.WithDescription(c.Description()), metric.WithUnit(c.Unit())}
	for _, f := range c.Callbacks() {
		opts = append(opts, m.rewriter.float64Callback(f))
	}
	return m.Meter.Float64ObservableCounter(name, opts...)
}

func (m exporterIDMeter) Float64ObservableUpDownCounter(name string, opts ...metric.Float64ObservableUpDownCounterOption) (metric.Float64ObservableUpDownCounter, error) {
	// The callbacks cannot be wrapped in place: build the options again.
	c := metric.NewFloat64ObservableUpDownCounterConfig(opts...)
	opts = []metric.Float64ObservableUpDownCounterOption{metric.WithDescription(c.Description()), metric.WithUnit(c.Unit())}
	for _, f := range c.Callbacks() {
		opts = append(opts, m.rewriter.float64Callback(f))
	}
	return m.Meter.Float64ObservableUpDownCounter(name, opts...)
}

func (m exporterIDMeter) Float64ObservableGauge(name string, opts ...metric.Float64ObservableGaugeOption) (metric.Float64ObservableGauge, error) {
	// The callbacks cannot be wrapped in place: build the options again.
	c := metric.NewFloat64ObservableGaugeConfig(opts...)
	opts = []metric.Float64ObservableGaugeOption{metric.WithDescription(c.Description()), metric.WithUnit(c.Unit())}
	for _, f := range c.Callbacks() {
		opts = append(opts, m.rewriter.float64Callback(f))
	}
	return m.Meter.Float64ObservableGauge(name, opts...)
}
