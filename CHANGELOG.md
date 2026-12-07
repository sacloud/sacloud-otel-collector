# Changelog

## [v0.9.0](https://github.com/sacloud/sacloud-otel-collector/compare/v0.8.4...v0.9.0) - 2026-12-07

### ⚠️ Breaking Changes
- Report exporter metrics with the sacloud exporter ID by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/177
- Upgrade OpenTelemetry Collector to v0.166.0 by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/168
### 🚀 Enhancements
- Add endpoint_domain option to the sacloud exporter by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/178

## [v0.8.4](https://github.com/sacloud/sacloud-otel-collector/compare/v0.8.3...v0.8.4) - 2026-12-02

### 🐛 Bug Fixes
- Fix num_consumers warning of the metrics exporter by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/175

## [v0.8.3](https://github.com/sacloud/sacloud-otel-collector/compare/v0.8.2...v0.8.3) - 2026-12-01

### 🚀 Enhancements
- Rate limit logs sent by the sacloud exporter by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/173
### 📝 Documentation
- Require an upgrade guide for every minor version bump by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/166
### 🔧 Maintenance
- Build release binaries in per-target matrix jobs by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/169
- Update sakumock to v0.16.0 in the e2e test by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/174
- build(deps): bump goreleaser/goreleaser-action from 7.2.3 to 7.3.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/163
- build(deps): bump docker/login-action from 4.6.0 to 4.8.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/170
- build(deps): bump Songmu/tagpr from 1.21.0 to 1.22.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/171
- build(deps): bump actions/setup-go from 7.0.0 to 7.1.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/172

## [v0.8.2](https://github.com/sacloud/sacloud-otel-collector/compare/v0.8.1...v0.8.2) - 2026-10-06

### 🐛 Bug Fixes
- Fix sacloud exporter not sending metrics to the configured endpoint by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/160
### 🔧 Maintenance
- Cover metrics exporter timeout in e2e with sakumock data plane latency by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/162

## [v0.8.1](https://github.com/sacloud/sacloud-otel-collector/compare/v0.8.0...v0.8.1) - 2026-10-02

### 🧩 New Components
- Add span_metrics, count and routing connectors by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/155
- Add syslog receiver by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/156
- Add load_balancing exporter by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/157
### 🔧 Maintenance
- Fix Go version in Windows CI cache key by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/149
- Link upgrading guide from release notes automatically by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/148
- Generate README component tables from builder-config.yaml by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/151
- build(deps): bump Songmu/tagpr from 1.20.2 to 1.21.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/154
- build(deps): bump docker/setup-qemu-action from 4.2.0 to 4.4.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/153
- build(deps): bump docker/setup-buildx-action from 4.3.0 to 4.4.1 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/152
- Fix Go cache sharing between main and pull request CI by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/158
- Group release notes by PR labels by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/159

## [v0.8.0](https://github.com/sacloud/sacloud-otel-collector/compare/v0.7.6...v0.8.0) - 2026-09-19

- Add sending_queue.storage support to sacloud exporter by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/137
- Drop synthetic scrape metrics from selfmetrics receiver by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/138
- Rename CLAUDE.md to AGENTS.md by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/146
- build(deps): bump Songmu/tagpr from 1.20.0 to 1.20.2 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/145
- build(deps): bump docker/setup-buildx-action from 4.1.0 to 4.3.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/144
- build(deps): bump docker/login-action from 4.2.0 to 4.6.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/140
- build(deps): bump docker/setup-qemu-action from 4.1.0 to 4.2.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/139
- Upgrade OpenTelemetry Collector to v0.161.0 by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/147

## [v0.7.6](https://github.com/sacloud/sacloud-otel-collector/compare/v0.7.5...v0.7.6) - 2026-07-28

- Remove standard exporters config example from README by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/134
- Update mackerelotlpexporter to v0.15.1 by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/136

## [v0.7.5](https://github.com/sacloud/sacloud-otel-collector/compare/v0.7.4...v0.7.5) - 2026-07-26

- Bump google.golang.org/grpc to 1.82.1 in sacloudexporter by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/131
- build(deps): bump actions/checkout from 7.0.0 to 7.0.1 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/111
- Use actions/cache with restore-keys for Go caches by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/133

## [v0.7.4](https://github.com/sacloud/sacloud-otel-collector/compare/v0.7.3...v0.7.4) - 2026-07-26

- Add selfmetrics receiver for collector self-monitoring by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/124
- Enable Go build cache in test and release workflows by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/127
- build(deps): bump Songmu/tagpr from 1.19.0 to 1.20.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/112
- build(deps): bump google.golang.org/grpc from 1.82.0 to 1.82.1 in /cmd/sacloud-otel-collector by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/125
- Unify Go cache key across workflows by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/128
- build(deps): bump GitHub Actions (checkout v7, setup-go v7, goreleaser-action v7.2.3) by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/129
- build(deps): bump google.golang.org/grpc from 1.81.1 to 1.82.1 in /receiver/selfmetricsreceiver by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/130

## [v0.7.3](https://github.com/sacloud/sacloud-otel-collector/compare/v0.7.2...v0.7.3) - 2026-07-21
- Add component policy document by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/120
- Update mackerelotlpexporter to v0.15.0 by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/122
- Install sakumock release binary in e2e workflow by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/123

## [v0.7.2](https://github.com/sacloud/sacloud-otel-collector/compare/v0.7.1...v0.7.2) - 2026-07-14
- Limit goreleaser build parallelism to avoid runner OOM by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/117
- Add windowseventlogreceiver and Windows CI by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/119

## [v0.7.1](https://github.com/sacloud/sacloud-otel-collector/compare/v0.7.0...v0.7.1) - 2026-07-07
- Add kafka exporter by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/113
- Add Windows and macOS binaries to release builds by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/115
- Add e2e test against sakumock on Linux, macOS and Windows CI by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/116

## [v0.7.0](https://github.com/sacloud/sacloud-otel-collector/compare/v0.6.1...v0.7.0) - 2026-06-13
- build(deps): bump docker/setup-qemu-action from 4.0.0 to 4.1.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/98
- build(deps): bump Songmu/tagpr from 1.17.1 to 1.19.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/97
- build(deps): bump goreleaser/goreleaser-action from 7.0.0 to 7.2.2 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/96
- build(deps): bump docker/login-action from 4.0.0 to 4.2.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/95
- build(deps): bump docker/setup-buildx-action from 4.0.0 to 4.1.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/94
- build(deps): bump google.golang.org/grpc from 1.77.0 to 1.79.3 in /exporter/sacloudexporter by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/100
- Bump vulnerable transitive deps to patched versions by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/105
- Upgrade OpenTelemetry Collector to v0.154.0 by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/106
- Allow http:// endpoints in sacloud exporter by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/107
- Promote sacloud exporter stability to alpha by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/108

## [v0.6.1](https://github.com/sacloud/sacloud-otel-collector/compare/v0.6.0...v0.6.1) - 2026-04-08
- build(deps): bump actions/setup-go from 6.3.0 to 6.4.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/88
- build(deps): bump docker/login-action from 3.7.0 to 4.0.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/87
- build(deps): bump docker/setup-qemu-action from 3.7.0 to 4.0.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/86
- build(deps): bump docker/setup-buildx-action from 3.12.0 to 4.0.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/85
- Add groupbyattrs processor by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/90

## [v0.6.0](https://github.com/sacloud/sacloud-otel-collector/compare/v0.5.2...v0.6.0) - 2026-03-04
- Fix package download URL by @tar-xzvff in https://github.com/sacloud/sacloud-otel-collector/pull/79
- build(deps): bump actions/setup-go from 6.2.0 to 6.3.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/82
- build(deps): bump goreleaser/goreleaser-action from 6.4.0 to 7.0.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/81
- build(deps): bump Songmu/tagpr from 1.14.0 to 1.17.1 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/80
- Update Go versions: CI with 1.25/1.26, release with 1.26 by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/83

## [v0.5.2](https://github.com/sacloud/sacloud-otel-collector/compare/v0.5.1...v0.5.2) - 2026-02-20
- build(deps): bump docker/login-action from 3.6.0 to 3.7.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/75
- build(deps): bump actions/checkout from 6.0.1 to 6.0.2 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/74
- build(deps): bump actions/setup-go from 6.1.0 to 6.2.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/72
- build(deps): bump Songmu/tagpr from 1.10.0 to 1.14.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/73
- Validate endpoint format in sacloud exporter by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/78

## [v0.5.1](https://github.com/sacloud/sacloud-otel-collector/compare/v0.5.0...v0.5.1) - 2026-01-09
- Add README for sacloudexporter by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/69
- Fix packaging v0.5 by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/71
- build(deps): bump actions/checkout from 6.0.0 to 6.0.1 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/64
- build(deps): bump docker/setup-buildx-action from 3.11.1 to 3.12.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/63
- build(deps): bump Songmu/tagpr from 1.9.0 to 1.10.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/62

## [v0.5.0](https://github.com/sacloud/sacloud-otel-collector/compare/v0.4.0...v0.5.0) - 2026-01-06
- Add sacloud exporter for SAKURA Cloud Monitoring Suite by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/65
- Upgrade to OpenTelemetry Collector v0.142.0 by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/67
- Add mackerelotlpexporter by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/68

## [v0.4.0](https://github.com/sacloud/sacloud-otel-collector/compare/v0.3.8...v0.4.0) - 2025-12-19
- build(deps): bump actions/setup-go from 5.5.0 to 6.1.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/58
- build(deps): bump docker/setup-qemu-action from 3.6.0 to 3.7.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/57
- build(deps): bump actions/checkout from 5.0.0 to 6.0.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/56
- build(deps): bump docker/login-action from 3.5.0 to 3.6.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/46
- build(deps): bump Songmu/tagpr from 1.7.0 to 1.9.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/45
- Change base image from scratch to distroless by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/60

## [v0.3.8](https://github.com/sacloud/sacloud-otel-collector/compare/v0.3.7...v0.3.8) - 2025-11-11
- Run collector with dedicated user by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/54

## [v0.3.7](https://github.com/sacloud/sacloud-otel-collector/compare/v0.3.6...v0.3.7) - 2025-11-10
- docs: add sakura monotoring suite config example by @kmikmy in https://github.com/sacloud/sacloud-otel-collector/pull/50
- Add RPM/DEB package build support by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/53

## [v0.3.6](https://github.com/sacloud/sacloud-otel-collector/compare/v0.3.5...v0.3.6) - 2025-10-06
- Add journaldreceiver component by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/47
- Add awss3exporter component by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/49

## [v0.3.5](https://github.com/sacloud/sacloud-otel-collector/compare/v0.3.4...v0.3.5) - 2025-09-26
- Add tailsamplingprocessor component by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/42

## [v0.3.4](https://github.com/sacloud/sacloud-otel-collector/compare/v0.3.3...v0.3.4) - 2025-09-11
- feat: add --version option by @hekki in https://github.com/sacloud/sacloud-otel-collector/pull/40

## [v0.3.3](https://github.com/sacloud/sacloud-otel-collector/compare/v0.3.2...v0.3.3) - 2025-09-05
- build(deps): bump actions/checkout from 4.2.2 to 5.0.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/36
- build(deps): bump goreleaser/goreleaser-action from 6.3.0 to 6.4.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/35
- build(deps): bump docker/login-action from 3.4.0 to 3.5.0 by @dependabot[bot] in https://github.com/sacloud/sacloud-otel-collector/pull/37
- fix workflow settings for immutable releases. by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/38

## [v0.3.2](https://github.com/sacloud/sacloud-otel-collector/compare/v0.3.1...v0.3.2) - 2025-08-20
- feat: add resourcedetection processor component by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/33

## [v0.3.1](https://github.com/sacloud/sacloud-otel-collector/compare/v0.3.0...v0.3.1) - 2025-08-14
- feat: add fluentforward receiver component by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/31

## [v0.3.0](https://github.com/sacloud/sacloud-otel-collector/compare/v0.2.1...v0.3.0) - 2025-08-12
- docs: update README to include deltatocumulative processor by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/27
- feat: add file_storage extension by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/29
- feat: upgrade OpenTelemetry Collector from v0.125.0 to v0.131.0 by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/30

## [v0.2.1](https://github.com/sacloud/sacloud-otel-collector/compare/v0.2.0...v0.2.1) - 2025-06-30
- feat: add deltatocumulative processor support by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/25

## [v0.2.0](https://github.com/sacloud/sacloud-otel-collector/compare/v0.1.5...v0.2.0) - 2025-06-27
- feat: add Kafka receiver support by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/20
- feat: add Elasticsearch exporter support by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/22
- feat: add Filter processor support by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/23
- feat: add Filelog receiver support by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/24

## [v0.1.5](https://github.com/sacloud/sacloud-otel-collector/compare/v0.1.4...v0.1.5) - 2025-06-25

## [v0.1.4](https://github.com/sacloud/sacloud-otel-collector/compare/v0.1.3...v0.1.4) - 2025-06-25
- move src/ to cmd/sacloud-otel-collector/ by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/17

## [v0.1.3](https://github.com/sacloud/sacloud-otel-collector/compare/v0.1.2...v0.1.3) - 2025-06-24
- update readme by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/16

## [v0.1.2](https://github.com/sacloud/sacloud-otel-collector/compare/v0.1.1...v0.1.2) - 2025-06-20

## [v0.1.1](https://github.com/sacloud/sacloud-otel-collector/compare/v0.1.0...v0.1.1) - 2025-06-20
- Add Docker image build and push to release workflow by @fujiwara in https://github.com/sacloud/sacloud-otel-collector/pull/11

## [v0.1.0](https://github.com/sacloud/sacloud-otel-collector/commits/v0.1.0) - 2025-06-20
- Bump golang.org/x/sys from 0.32.0 to 0.33.0 in /src by @dependabot in https://github.com/sacloud/sacloud-otel-collector/pull/9
