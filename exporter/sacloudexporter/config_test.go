package sacloudexporter

import (
	"testing"
	"time"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/config/configretry"
	"go.opentelemetry.io/collector/exporter/exporterhelper"
)

func TestConfig_Validate(t *testing.T) {
	storageID := component.MustNewID("file_storage")

	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{
			name:    "all endpoints empty",
			cfg:     Config{},
			wantErr: true,
		},
		{
			name: "metrics endpoint without token",
			cfg: Config{
				Metrics: MetricsEndpointConfig{
					Endpoint: "123456789012",
				},
			},
			wantErr: true,
		},
		{
			name: "logs endpoint without token",
			cfg: Config{
				Logs: LogsEndpointConfig{
					Endpoint: "123456789012",
				},
			},
			wantErr: true,
		},
		{
			name: "traces endpoint without token",
			cfg: Config{
				Traces: EndpointConfig{
					Endpoint: "123456789012",
				},
			},
			wantErr: true,
		},
		{
			name: "valid metrics config",
			cfg: Config{
				Metrics: MetricsEndpointConfig{
					Endpoint: "123456789012",
					Token:    "test-token",
				},
			},
			wantErr: false,
		},
		{
			name: "valid logs config",
			cfg: Config{
				Logs: LogsEndpointConfig{
					Endpoint: "123456789012",
					Token:    "test-token",
				},
			},
			wantErr: false,
		},
		{
			name: "valid traces config",
			cfg: Config{
				Traces: EndpointConfig{
					Endpoint: "123456789012",
					Token:    "test-token",
				},
			},
			wantErr: false,
		},
		{
			name: "valid all signals config",
			cfg: Config{
				Metrics: MetricsEndpointConfig{
					Endpoint: "123456789012",
					Token:    "met-token",
				},
				Logs: LogsEndpointConfig{
					Endpoint: "123456789012",
					Token:    "log-token",
				},
				Traces: EndpointConfig{
					Endpoint: "123456789012",
					Token:    "trc-token",
				},
			},
			wantErr: false,
		},
		{
			name: "valid full URL endpoint",
			cfg: Config{
				Metrics: MetricsEndpointConfig{
					Endpoint: "https://custom.endpoint.example.com",
					Token:    "test-token",
				},
			},
			wantErr: false,
		},
		{
			name: "valid full URL endpoint - http",
			cfg: Config{
				Metrics: MetricsEndpointConfig{
					Endpoint: "http://example.com",
					Token:    "test-token",
				},
			},
			wantErr: false,
		},
		{
			name: "valid config with sending_queue storage",
			cfg: Config{
				Logs: LogsEndpointConfig{
					Endpoint: "123456789012",
					Token:    "test-token",
				},
				SendingQueue: SendingQueueConfig{
					Storage: &storageID,
				},
			},
			wantErr: false,
		},
		{
			name: "invalid endpoint - bare hostname",
			cfg: Config{
				Logs: LogsEndpointConfig{
					Endpoint: "example.com",
					Token:    "test-token",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid endpoint - alphanumeric mix",
			cfg: Config{
				Traces: EndpointConfig{
					Endpoint: "abc123",
					Token:    "test-token",
				},
			},
			wantErr: true,
		},
		{
			name: "logs max_lines_per_second within the limit",
			cfg: Config{
				Logs: LogsEndpointConfig{Endpoint: "123456789012", Token: "token", MaxLinesPerSecond: 1000},
			},
			wantErr: false,
		},
		{
			name: "logs max_lines_per_second over the limit",
			cfg: Config{
				Logs: LogsEndpointConfig{Endpoint: "123456789012", Token: "token", MaxLinesPerSecond: 1001},
			},
			wantErr: true,
		},
		{
			name: "logs max_lines_per_second negative",
			cfg: Config{
				Logs: LogsEndpointConfig{Endpoint: "123456789012", Token: "token", MaxLinesPerSecond: -1},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Config.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateEndpoint(t *testing.T) {
	tests := []struct {
		endpoint string
		wantErr  bool
	}{
		{"", false},
		{"123456789012", false},
		{"0", false},
		{"https://example.com", false},
		{"https://123456789012.metrics.monitoring.global.api.sacloud.jp/prometheus/api/v1/write", false},
		{"http://example.com", false},
		{"example.com", true},
		{"abc123", true},
		{"abc", true},
		{"123abc", true},
		{"12345 6789", true},
	}

	for _, tt := range tests {
		t.Run(tt.endpoint, func(t *testing.T) {
			err := validateEndpoint(tt.endpoint, "test")
			if (err != nil) != tt.wantErr {
				t.Errorf("validateEndpoint(%q) error = %v, wantErr %v", tt.endpoint, err, tt.wantErr)
			}
		})
	}
}

func TestIsFullURL(t *testing.T) {
	tests := []struct {
		endpoint string
		want     bool
	}{
		{"https://example.com", true},
		{"https://123456789012.logs.monitoring.global.api.sacloud.jp", true},
		{"123456789012", false},
		{"example.com", false},
		{"http://example.com", true},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.endpoint, func(t *testing.T) {
			if got := isFullURL(tt.endpoint); got != tt.want {
				t.Errorf("isFullURL(%q) = %v, want %v", tt.endpoint, got, tt.want)
			}
		})
	}
}

func TestMetricsEndpointURL(t *testing.T) {
	tests := []struct {
		name     string
		endpoint string
		want     string
	}{
		{
			name:     "empty endpoint",
			endpoint: "",
			want:     "",
		},
		{
			name:     "ID only",
			endpoint: "123456789012",
			want:     "https://123456789012.metrics.monitoring.global.api.sacloud.jp/prometheus/api/v1/write",
		},
		{
			name:     "full URL",
			endpoint: "https://123456789012.metrics.monitoring.global.api.sacloud.jp/prometheus/api/v1/write",
			want:     "https://123456789012.metrics.monitoring.global.api.sacloud.jp/prometheus/api/v1/write",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{
				Metrics: MetricsEndpointConfig{
					Endpoint: tt.endpoint,
				},
			}
			if got := cfg.MetricsEndpointURL(); got != tt.want {
				t.Errorf("MetricsEndpointURL() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLogsEndpointURL(t *testing.T) {
	tests := []struct {
		name     string
		endpoint string
		want     string
	}{
		{
			name:     "empty endpoint",
			endpoint: "",
			want:     "",
		},
		{
			name:     "ID only",
			endpoint: "123456789012",
			want:     "https://123456789012.logs.monitoring.global.api.sacloud.jp",
		},
		{
			name:     "full URL",
			endpoint: "https://123456789012.logs.monitoring.global.api.sacloud.jp",
			want:     "https://123456789012.logs.monitoring.global.api.sacloud.jp",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{
				Logs: LogsEndpointConfig{
					Endpoint: tt.endpoint,
				},
			}
			if got := cfg.LogsEndpointURL(); got != tt.want {
				t.Errorf("LogsEndpointURL() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTracesEndpointURL(t *testing.T) {
	tests := []struct {
		name     string
		endpoint string
		want     string
	}{
		{
			name:     "empty endpoint",
			endpoint: "",
			want:     "",
		},
		{
			name:     "ID only",
			endpoint: "123456789012",
			want:     "https://123456789012.traces.monitoring.global.api.sacloud.jp",
		},
		{
			name:     "full URL",
			endpoint: "https://123456789012.traces.monitoring.global.api.sacloud.jp",
			want:     "https://123456789012.traces.monitoring.global.api.sacloud.jp",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{
				Traces: EndpointConfig{
					Endpoint: tt.endpoint,
				},
			}
			if got := cfg.TracesEndpointURL(); got != tt.want {
				t.Errorf("TracesEndpointURL() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConfig_GetTimeout(t *testing.T) {
	tests := []struct {
		name    string
		timeout time.Duration
		want    time.Duration
	}{
		{
			name:    "zero value returns default",
			timeout: 0,
			want:    30 * time.Second,
		},
		{
			name:    "custom timeout",
			timeout: 60 * time.Second,
			want:    60 * time.Second,
		},
		{
			name:    "short timeout",
			timeout: 5 * time.Second,
			want:    5 * time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{
				TimeoutConfig: exporterhelper.TimeoutConfig{Timeout: tt.timeout},
			}
			if got := cfg.GetTimeout(); got != tt.want {
				t.Errorf("Config.GetTimeout() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsZeroBackOffConfig(t *testing.T) {
	tests := []struct {
		name string
		cfg  configretry.BackOffConfig
		want bool
	}{
		{
			name: "zero value",
			cfg:  configretry.BackOffConfig{},
			want: true,
		},
		{
			name: "enabled only",
			cfg: configretry.BackOffConfig{
				Enabled: true,
			},
			want: false,
		},
		{
			name: "initial_interval only",
			cfg: configretry.BackOffConfig{
				InitialInterval: 5 * time.Second,
			},
			want: false,
		},
		{
			name: "max_interval only",
			cfg: configretry.BackOffConfig{
				MaxInterval: 30 * time.Second,
			},
			want: false,
		},
		{
			name: "max_elapsed_time only",
			cfg: configretry.BackOffConfig{
				MaxElapsedTime: 5 * time.Minute,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isZeroBackOffConfig(tt.cfg); got != tt.want {
				t.Errorf("isZeroBackOffConfig() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConfig_GetRetryConfig(t *testing.T) {
	defaultCfg := configretry.NewDefaultBackOffConfig()

	tests := []struct {
		name       string
		cfg        configretry.BackOffConfig
		wantEnable bool
	}{
		{
			name:       "zero value returns default (enabled)",
			cfg:        configretry.BackOffConfig{},
			wantEnable: true,
		},
		{
			name: "custom config with enabled=false",
			cfg: configretry.BackOffConfig{
				Enabled:         false,
				InitialInterval: 10 * time.Second, // non-zero to avoid being treated as zero config
			},
			wantEnable: false,
		},
		{
			name: "custom config with enabled=true",
			cfg: configretry.BackOffConfig{
				Enabled:         true,
				InitialInterval: 10 * time.Second,
			},
			wantEnable: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{
				BackOffConfig: tt.cfg,
			}
			got := cfg.GetRetryConfig()
			if got.Enabled != tt.wantEnable {
				t.Errorf("Config.GetRetryConfig().Enabled = %v, want %v", got.Enabled, tt.wantEnable)
			}
			// For zero config, verify it returns the actual default values
			if isZeroBackOffConfig(tt.cfg) {
				if got.InitialInterval != defaultCfg.InitialInterval {
					t.Errorf("Config.GetRetryConfig().InitialInterval = %v, want %v", got.InitialInterval, defaultCfg.InitialInterval)
				}
				if got.MaxInterval != defaultCfg.MaxInterval {
					t.Errorf("Config.GetRetryConfig().MaxInterval = %v, want %v", got.MaxInterval, defaultCfg.MaxInterval)
				}
				if got.MaxElapsedTime != defaultCfg.MaxElapsedTime {
					t.Errorf("Config.GetRetryConfig().MaxElapsedTime = %v, want %v", got.MaxElapsedTime, defaultCfg.MaxElapsedTime)
				}
			}
		})
	}
}

func TestConfig_SendingQueueConfig(t *testing.T) {
	storageID := component.MustNewID("file_storage")

	tests := []struct {
		name    string
		storage *component.ID
	}{
		{
			name:    "no storage uses in-memory queue",
			storage: nil,
		},
		{
			name:    "storage is propagated to the queue config",
			storage: &storageID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{
				SendingQueue: SendingQueueConfig{Storage: tt.storage},
			}
			got := cfg.sendingQueueConfig()
			if tt.storage == nil {
				if got.StorageID.HasValue() {
					t.Errorf("sendingQueueConfig().StorageID = %v, want none", got.StorageID.Get())
				}
			} else if id := got.StorageID.Get(); id == nil || id.ComponentID() != *tt.storage {
				t.Errorf("sendingQueueConfig().StorageID = %v, want %v", id, tt.storage)
			}
			// Fixed defaults must not change regardless of storage
			if got.QueueSize != defaultSendingQueueSize {
				t.Errorf("sendingQueueConfig().QueueSize = %v, want %v", got.QueueSize, defaultSendingQueueSize)
			}
			if got.NumConsumers != defaultSendingNumConsumers {
				t.Errorf("sendingQueueConfig().NumConsumers = %v, want %v", got.NumConsumers, defaultSendingNumConsumers)
			}
			batch := got.Batch.Get()
			if batch == nil {
				t.Fatal("sendingQueueConfig().Batch is not set")
			}
			if batch.MaxSize != defaultBatchMaxSize {
				t.Errorf("sendingQueueConfig().Batch.MaxSize = %v, want %v", batch.MaxSize, defaultBatchMaxSize)
			}
			if batch.MinSize != defaultBatchMaxSize {
				t.Errorf("sendingQueueConfig().Batch.MinSize = %v, want %v", batch.MinSize, defaultBatchMaxSize)
			}
			if batch.FlushTimeout != defaultBatchFlushTimeout {
				t.Errorf("sendingQueueConfig().Batch.FlushTimeout = %v, want %v", batch.FlushTimeout, defaultBatchFlushTimeout)
			}
		})
	}
}

func TestLogsEndpointConfig_RateLimits(t *testing.T) {
	tests := []struct {
		maxLinesPerSecond int
		wantLines         int
		wantRequests      int
	}{
		{maxLinesPerSecond: 0, wantLines: 1000, wantRequests: 50},
		{maxLinesPerSecond: 1000, wantLines: 1000, wantRequests: 50},
		{maxLinesPerSecond: 500, wantLines: 500, wantRequests: 25},
		{maxLinesPerSecond: 250, wantLines: 250, wantRequests: 12},
		{maxLinesPerSecond: 1, wantLines: 1, wantRequests: 1},
	}

	for _, tt := range tests {
		cfg := LogsEndpointConfig{MaxLinesPerSecond: tt.maxLinesPerSecond}
		if got := cfg.maxLinesPerSecond(); got != tt.wantLines {
			t.Errorf("max_lines_per_second=%d: maxLinesPerSecond() = %d, want %d", tt.maxLinesPerSecond, got, tt.wantLines)
		}
		if got := cfg.maxRequestsPerSecond(); got != tt.wantRequests {
			t.Errorf("max_lines_per_second=%d: maxRequestsPerSecond() = %d, want %d", tt.maxLinesPerSecond, got, tt.wantRequests)
		}
	}
}

func TestConfig_LogsSendingQueueConfig(t *testing.T) {
	storageID := component.MustNewID("file_storage")

	tests := []struct {
		name              string
		maxLinesPerSecond int
		wantBatchSize     int64
	}{
		{name: "default", maxLinesPerSecond: 0, wantBatchSize: 1000},
		{name: "lowered limit", maxLinesPerSecond: 200, wantBatchSize: 200},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{
				Logs:         LogsEndpointConfig{MaxLinesPerSecond: tt.maxLinesPerSecond},
				SendingQueue: SendingQueueConfig{Storage: &storageID},
			}
			got := cfg.logsSendingQueueConfig()

			// The queue itself is the same as for traces.
			want := cfg.sendingQueueConfig()
			if got.StorageID != want.StorageID || got.Sizer != want.Sizer || got.QueueSize != want.QueueSize || got.NumConsumers != want.NumConsumers {
				t.Errorf("logsSendingQueueConfig() queue = %+v, want the same as sendingQueueConfig() %+v", got, want)
			}

			// A batch is what the line rate limit allows in a request.
			batch := got.Batch.Get()
			if batch == nil {
				t.Fatal("logsSendingQueueConfig().Batch is not set")
			}
			if batch.Sizer != exporterhelper.RequestSizerTypeItems {
				t.Errorf("logsSendingQueueConfig().Batch.Sizer = %v, want items", batch.Sizer)
			}
			if batch.MinSize != tt.wantBatchSize || batch.MaxSize != tt.wantBatchSize {
				t.Errorf("logsSendingQueueConfig().Batch size = [%d, %d], want [%d, %d]", batch.MinSize, batch.MaxSize, tt.wantBatchSize, tt.wantBatchSize)
			}
			if batch.FlushTimeout != defaultBatchFlushTimeout {
				t.Errorf("logsSendingQueueConfig().Batch.FlushTimeout = %v, want %v", batch.FlushTimeout, defaultBatchFlushTimeout)
			}
		})
	}
}

func TestConfig_EndpointDomain(t *testing.T) {
	cfg := &Config{
		EndpointDomain: "monitoring.example.com",
		Metrics:        MetricsEndpointConfig{Endpoint: "123456789012"},
		Logs:           LogsEndpointConfig{Endpoint: "123456789012"},
		Traces:         EndpointConfig{Endpoint: "https://traces.example.org"},
	}
	if got, want := cfg.MetricsEndpointURL(), "https://123456789012.metrics.monitoring.example.com/prometheus/api/v1/write"; got != want {
		t.Errorf("MetricsEndpointURL() = %v, want %v", got, want)
	}
	if got, want := cfg.LogsEndpointURL(), "https://123456789012.logs.monitoring.example.com"; got != want {
		t.Errorf("LogsEndpointURL() = %v, want %v", got, want)
	}
	// A full URL is used as it is.
	if got, want := cfg.TracesEndpointURL(), "https://traces.example.org"; got != want {
		t.Errorf("TracesEndpointURL() = %v, want %v", got, want)
	}

	cfg.Traces.Endpoint = "123456789012"
	if got, want := cfg.TracesEndpointURL(), "https://123456789012.traces.monitoring.example.com"; got != want {
		t.Errorf("TracesEndpointURL() = %v, want %v", got, want)
	}
}

func TestConfig_ValidateEndpointDomain(t *testing.T) {
	tests := []struct {
		domain  string
		wantErr bool
	}{
		{"", false},
		{"monitoring.global.api.sacloud.jp", false},
		{"monitoring.example.com:8443", false},
		{"localhost", false},
		{"https://monitoring.example.com", true},
		{"monitoring.example.com/", true},
		{"monitoring.example.com/path", true},
		{".example.com", true},
		{"example..com", true},
		{"example.com:", true},
		{"exa mple.com", true},
	}
	for _, tt := range tests {
		t.Run(tt.domain, func(t *testing.T) {
			cfg := &Config{
				EndpointDomain: tt.domain,
				Logs:           LogsEndpointConfig{Endpoint: "123456789012", Token: "token"},
			}
			if err := cfg.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
