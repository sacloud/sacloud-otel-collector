# SAKURA Cloud Exporter

<!-- status autance added by mdatagen. Do not edit. -->
| Status                   |                                              |
| ------------------------ | -------------------------------------------- |
| Stability                | [alpha]: metrics, logs, traces               |
| Distributions            | [sacloud-otel-collector]                     |

[alpha]: https://github.com/open-telemetry/opentelemetry-collector/blob/main/docs/component-stability.md#alpha
[sacloud-otel-collector]: https://github.com/sacloud/sacloud-otel-collector

<!-- end autance added section -->

## Overview

This exporter sends telemetry data to [SAKURA Cloud Monitoring Suite](https://manual.sakura.ad.jp/cloud/appliance/monitoring-suite/).

Internally, it uses the following exporters:
- **Metrics**: [prometheusremotewriteexporter](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/exporter/prometheusremotewriteexporter) (Prometheus Remote Write protocol)
- **Logs/Traces**: [otlphttpexporter](https://github.com/open-telemetry/opentelemetry-collector/tree/main/exporter/otlphttpexporter) (OTLP/HTTP protocol)

## Configuration

### Required Settings

At least one of the following signal configurations must be specified:

| Field | Description |
|-------|-------------|
| `metrics.endpoint` | Endpoint identifier or full URL for metrics |
| `metrics.token` | Bearer token for metrics authentication |
| `logs.endpoint` | Endpoint identifier or full URL for logs |
| `logs.token` | Bearer token for logs authentication |
| `traces.endpoint` | Endpoint identifier or full URL for traces |
| `traces.token` | Bearer token for traces authentication |

The `endpoint` field accepts either:
- An endpoint identifier from SAKURA Cloud control panel (e.g., `"123456789012"`)
- A full URL starting with `http://` or `https://` (e.g., `"https://123456789012.metrics.monitoring.global.api.sacloud.jp/prometheus/api/v1/write"`)

If only an identifier is provided, it will be expanded to the full URL (with `https://`) automatically, as `https://<identifier>.<signal>.<endpoint_domain>`.

### Optional Settings

| Field | Default | Description |
|-------|---------|-------------|
| `endpoint_domain` | `monitoring.global.api.sacloud.jp` | Domain the endpoint identifiers are expanded with, optionally with a port. Endpoints given as a full URL are not affected |
| `timeout` | `30s` | Timeout for each HTTP request. The total time including retries is bounded by `retry_on_failure.max_elapsed_time` |
| `retry_on_failure.enabled` | `true` | Enable retry on failure |
| `retry_on_failure.initial_interval` | `5s` | Initial retry interval |
| `retry_on_failure.max_interval` | `30s` | Maximum retry interval |
| `retry_on_failure.max_elapsed_time` | `5m` | Maximum elapsed time for retries |
| `logs.max_lines_per_second` | `1000` | Maximum number of log records sent per second (1 to 1000). See [Rate limiting of logs](#rate-limiting-of-logs) |
| `sending_queue.storage` | (none) | ID of a storage extension (e.g. `file_storage`) to persist the sending queue for logs and traces. If unset, an in-memory queue is used. Not supported for metrics (the underlying prometheusremotewrite exporter has no storage support). |

Other sending queue settings (queue size, batch size, number of consumers) are intentionally not configurable: they are fixed to values that operate safely within SAKURA Cloud Monitoring Suite limits.

## Example

### Basic configuration with endpoint identifiers

```yaml
exporters:
  sacloud:
    metrics:
      endpoint: "123456789012"
      token: "${SACLOUD_METRICS_TOKEN}"
    logs:
      endpoint: "123456789012"
      token: "${SACLOUD_LOGS_TOKEN}"
    traces:
      endpoint: "123456789012"
      token: "${SACLOUD_TRACES_TOKEN}"
```

### Metrics only

```yaml
exporters:
  sacloud:
    metrics:
      endpoint: "123456789012"
      token: "${SACLOUD_METRICS_TOKEN}"
```

### With custom timeout and retry settings

```yaml
exporters:
  sacloud:
    timeout: 60s
    retry_on_failure:
      enabled: true
      initial_interval: 10s
      max_interval: 60s
      max_elapsed_time: 10m
    metrics:
      endpoint: "123456789012"
      token: "${SACLOUD_METRICS_TOKEN}"
```

### With a persistent sending queue (logs/traces)

Configure a [file_storage](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/extension/storage/filestorage) extension and reference it from `sending_queue.storage`. Queued logs and traces then survive collector restarts. Metrics are not affected by this setting.

```yaml
extensions:
  file_storage:
    directory: /var/lib/otelcol/storage

exporters:
  sacloud:
    sending_queue:
      storage: file_storage
    logs:
      endpoint: "123456789012"
      token: "${SACLOUD_LOGS_TOKEN}"
    traces:
      endpoint: "123456789012"
      token: "${SACLOUD_TRACES_TOKEN}"

service:
  extensions: [file_storage]
```

### Sharing a log storage between collectors

The rate limits of a log storage apply to the storage as a whole. When several collectors (or several `sacloud` exporters) send to the same log storage, give each of them a share of the 1000 lines/second limit:

```yaml
exporters:
  sacloud:
    logs:
      endpoint: "123456789012"
      token: "${SACLOUD_LOGS_TOKEN}"
      max_lines_per_second: 500 # two collectors send to this log storage
```

## Internal Behavior

### Metrics
- Uses Prometheus Remote Write protocol with Snappy compression
- Resource attributes are converted to metric labels (`resource_constant_labels.included: ["*"]`)
- Default queue size: 10,000 items
- Default batch size: 4 MiB per request

### Logs and Traces
- Uses OTLP/HTTP protocol with gzip compression
- Default queue size: 10 MiB buffer
- Default batch size: 4 MiB per request for traces; `logs.max_lines_per_second` log records for logs, split into requests of at most 4 MiB
- Default batch flush timeout: 1 second. Data is held for up to this time to be merged into a single request, unless the batch size is reached first

These defaults are configured to operate safely within SAKURA Cloud Monitoring Suite limits (5 MB per request, 50 requests/second).

### Internal telemetry

The metrics of the exporter (`otelcol_exporter_*`) are reported with the ID written in the collector config, e.g. `exporter="sacloud/logs"`, although the data is sent by the wrapped `otlp_http` and `prometheus_remote_write` exporters.

### Rate limiting of logs

A log storage accepts up to 1000 lines/second and 50 requests/second. The exporter stays within these limits by itself:

- A request carries at most `logs.max_lines_per_second` log records
- Requests wait until both the line rate and the request rate allow them to be sent. The request rate limit is the same share of 50 requests/second as `logs.max_lines_per_second` is of 1000 lines/second
- How the server measures the rates is not documented, so the limiter is conservative: log records count against the limit until one second after the response to their request is received. The sustained throughput is therefore slightly below the configured rate

The limits are enforced per exporter instance. Logs produced faster than the limit accumulate in the sending queue, and are dropped once the queue is full.

On shutdown, the exporter keeps sending the queued logs under the rate limit for up to 45 seconds, to deliver as much of them as possible. What is still waiting after that is kept by a persistent queue (`sending_queue.storage`) for the next start, and lost with the in-memory queue.

Whatever stops the collector has to wait that long, or the collector is killed with logs left in the queue. Allow 90 seconds, which also covers a request being sent when the 45 seconds are over:

| Environment | Default stop timeout | Setting to raise |
|-------------|----------------------|------------------|
| systemd | 90 seconds | None needed (`TimeoutStopSec` if it was lowered) |
| Docker | 10 seconds | `docker stop --time 90`, or `docker run --stop-timeout 90` |
| Docker Compose | 10 seconds | `stop_grace_period: 90s` |
| Kubernetes | 30 seconds | `terminationGracePeriodSeconds: 90` |
