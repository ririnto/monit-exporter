# Monit Exporter for Prometheus

> **Forked from** [commercetools/monit_exporter](https://github.com/commercetools/monit_exporter)

## English

### Introduction

Monit Exporter is a Prometheus Exporter 
that scrapes Monit status in XML format and exposes the metrics via an HTTP endpoint.

### Features

- **Enhanced Logging:**
    - Detailed logs provide insights into HTTP requests, metric collection processes, and potential issues.

- **Exposes Prometheus-Compatible Metrics:**
    - Seamlessly integrates with Prometheus for monitoring Monit-managed services.

- **Fully Configurable via Command-Line Flags:**
    - Customize exporter behavior and Monit scraping parameters as needed.

### Installation

1. **Install [Go](https://golang.org/dl/) 1.27.4 or later.**

2. **Clone the repository and build:**

    ```bash
    git clone https://github.com/ririnto/monit-exporter.git
    cd monit-exporter
    go build -o monit-exporter
    ```

### Usage

#### Commands

- **serve**: Starts the Monit Exporter server.

#### Flags

Below is an overview of the flags defined in `cmd/root.go`:

| Flag               | Default                                               | Description                                                             |
|--------------------|-------------------------------------------------------|-------------------------------------------------------------------------|
| `listen-address`   | `localhost:9388`                                      | The address on which the exporter will listen (e.g., '0.0.0.0:9388').   |
| `metrics-path`     | `/metrics`                                            | The HTTP path at which metrics are served (e.g., '/metrics').           |
| `ignore-ssl`       | `false`                                               | Whether to skip SSL certificate verification for Monit endpoints.       |
| `monit-scrape-uri` | `http://localhost:2812/_status?format=xml&level=full` | The Monit status URL to scrape (XML format).                            |
| `monit-user`       | *(empty)*                                             | Basic auth username for accessing Monit.                                |
| `monit-password`   | *(empty)*                                             | Basic auth password for accessing Monit.                                |
| `log-level`        | `info`                                                | Log level for the application (debug, info, warn, error, fatal, panic). |

**Launch the exporter with desired flags:**

```bash
./monit-exporter serve \
  --listen-address="0.0.0.0:9388" \
  --monit-scrape-uri="http://localhost:2812/_status?format=xml&level=full" \
  --monit-user="admin" \
  --monit-password="monitpassword" \
  --log-level="info"
```

**Visit the metrics endpoint:**

```bash
curl http://localhost:9388/metrics
```

#### Process resource metrics

These gauges use `check_name` for the Monit process service name. CPU and memory gauges also use `type` to identify the processes included.

| Metric | `type` | Value |
| --- | --- | --- |
| `monit_service_cpu_perc` | `percentage` | CPU usage by the process, as a percentage |
| `monit_service_cpu_perc` | `percentage_total` | CPU usage by the process and its children, as a percentage |
| `monit_service_mem_bytes` | `process` | Memory used by the process, in bytes |
| `monit_service_mem_bytes` | `process_and_children` | Memory used by the process and its children, in bytes |
| `monit_service_write_bytes_per_second` | | Disk write rate in bytes per second |
| `monit_service_write_cumulative_bytes` | | Cumulative disk bytes written as reported by Monit |

The exporter converts Monit's memory values to bytes and emits each series only when Monit reports its value.

#### Process restarts

`monit_service_process_pid` is a gauge labeled by `service_name`.
The exporter emits it only when Monit reports a valid PID for a process service.
Use `changes(monit_service_process_pid[1h])` to count observed PID changes per series over the past hour as an estimate of restarts.
Gaps between Monit polls or Prometheus scrapes can hide restarts, and the operating system can reuse a PID.

#### Troubleshooting Monit scrapes

If Monit returns HTTP 401, check that `--monit-user` and `--monit-password` match the credentials configured for Monit's HTTP server.
Older exporter releases could report Monit's HTML error page as an XML syntax error.

Use `/_status?format=xml&level=full` in `--monit-scrape-uri`.
Without `format=xml`, Monit serves the status as plain text.

### Metrics inventory

The exporter targets Monit 5.x and 6.x. Use `/_status?format=xml&level=full` (the default) across both major versions.
Use `/_status2?format=xml&level=full` only on releases that provide it; the earliest 5.x releases have only `/_status`.
Both XML layouts use the same metric names. Each scrape emits only the values and labels available in that response.
An absent or empty measurement produces no series; an explicit zero is reported. No version switch is needed.

#### Breaking metric schema migration

The `monit_service_` prefix applies to both columns of metric names below.
Update PromQL queries, dashboards, and alert rules to use the replacement names and convert thresholds by the same factor as sample values.
All other metric names are unchanged.
In the tables below, **service labels** means `service_name`, `service_type`, and `service_monitor_status`.

| Old metric suffix | Replacement suffix | Value and threshold conversion | Labels |
| --- | --- | --- | --- |
| `network_speed_bits_per_second` | `network_speed_bytes_per_second` | Divide by 8 to convert bits per second to bytes per second | `service_name` |
| `permission_bits` | `permission_mode` | Same integer permission mode | `service_name` |
| `filesystem_flag_bits` | `filesystem_flags` | Same integer flags | `service_name` |
| `inode_total` | `inode_capacity` | Same inode count gauge | Service labels |
| `system_memory_usage_kilobytes` | `system_memory_usage_bytes` | Multiply by 1024 to convert 1024-byte units to bytes | Service labels |
| `system_swap_usage_kilobytes` | `system_swap_usage_bytes` | Multiply by 1024 to convert 1024-byte units to bytes | Service labels |
| `block_usage_bytes` (removed) | `filesystem_used_bytes` (existing) | Multiply by 1048576 to convert MiB to bytes | `service_name` only, previously service labels |
| `block_total_bytes` (removed) | `filesystem_capacity_bytes` (existing) | Multiply by 1048576 to convert MiB to bytes | `service_name` only, previously service labels |

Only the two block replacements change labels, so update selectors and joins that used `service_type` or `service_monitor_status` with those gauges.
The exporter omits each filesystem byte sample when Monit omits the corresponding `block/usage` or `block/total` XML value.

#### Core gauges

Both `service_name` and `check_name` carry the XML service name. `service_type` uses the names in the coverage table or `unknown` for an unrecognized type code.
`service_monitor_status` is the decimal string from `<monitor>`. Monit defines `0` as unmonitored, `1` as monitored, `2` as initializing, and `4` as the waiting flag in `src/monit.h`.
A failed fetch or parse leaves only `monit_exporter_up` among the Monit families. [Metric definitions and collection](internal/exporter/exporter.go)

| Metric | Labels | Value |
| --- | --- | --- |
| `monit_exporter_up` | None | `1` after a successful fetch and XML decode, `0` on fetch or decode failure. |
| `monit_exporter_service_check` | Service labels | Raw `<status>` event-class bitmap. `0` means no bits are set. If `<status>` is missing, no sample is emitted. |
| `monit_service_process_pid` | `service_name` | Positive signed 32-bit decimal `<pid>` for `Process`. Missing and invalid PIDs are omitted. |
| `monit_service_cpu_perc` | `check_name`, `type` | `cpu/percent` for `percentage`, `cpu/percenttotal` for `percentage_total`. Both use Monit's percentage scale. |
| `monit_service_mem_bytes` | `check_name`, `type` | `memory/kilobyte` for `process`, `memory/kilobytetotal` for `process_and_children`. Both are multiplied by 1024. |
| `monit_service_write_bytes_per_second` | `check_name` | `write/bytes/count`, in bytes per second. |
| `monit_service_write_cumulative_bytes` | `check_name` | `write/bytes/total`, in bytes, exposed as a gauge. |
| `monit_service_block_usage_percent` | Service labels | `block/percent`, on Monit's percentage scale. |
| `monit_service_inode_usage` | Service labels | `inode/usage`, the used inode count. |
| `monit_service_inode_capacity` | Service labels | `inode/total`, the total inode count. |
| `monit_service_inode_usage_percent` | Service labels | `inode/percent`, on Monit's percentage scale. |
| `monit_service_port_response_seconds` | Service labels | `port/responsetime` in seconds when the check succeeded; no latency sample for an unavailable check. The last `<port>` supplies the response time when several are present. |
| `monit_service_system_loadavg_01` | Service labels | `system/load/avg01`, the one-minute load average. |
| `monit_service_system_loadavg_05` | Service labels | `system/load/avg05`, the five-minute load average. |
| `monit_service_system_loadavg_15` | Service labels | `system/load/avg15`, the fifteen-minute load average. |
| `monit_service_system_cpu_user_percent` | Service labels | `system/cpu/user` percentage. |
| `monit_service_system_cpu_system_percent` | Service labels | `system/cpu/system` percentage. |
| `monit_service_system_cpu_wait_percent` | Service labels | `system/cpu/wait` percentage. |
| `monit_service_system_memory_usage_percent` | Service labels | `system/memory/percent`. |
| `monit_service_system_memory_usage_bytes` | Service labels | `system/memory/kilobyte` multiplied by 1024. |
| `monit_service_system_swap_usage_percent` | Service labels | `system/swap/percent`. |
| `monit_service_system_swap_usage_bytes` | Service labels | `system/swap/kilobyte` multiplied by 1024. |

The four legacy process resource families require `Process` and emit only finite, nonnegative values, including zero. The total CPU and memory series include descendants.
For Linux and macOS, the reviewed 5.26.0 sources use physical I/O for process `write/bytes`. The later serializers put physical I/O in `write/bytes` and generic I/O in `write/bytesgeneric`.
An enclosing `<block>`, `<inode>`, `<port>`, or `<system>` alone does not produce measurements.
Series with **service labels** also require the service name, type, and monitor state; a missing `<monitor>` is not the same as `<monitor>0</monitor>`.
If an alert previously relied on an unavailable metric being zero, check for absence explicitly (for example, with `absent()`), or use `monit_service_probe_available` for connection checks.
Monit 6.1.0 computes the legacy `<status>` and `<status_hint>` bitmaps from detailed events. See `src/event.h` and `src/event.c` in the [6.1.0 source][inventory-monit-610] for the bit and event definitions.

#### Service coverage

These families use `service_name` unless the table says otherwise.
The `monit_` prefix is implicit in this table.
Braces list alternative metric suffixes, not Prometheus labels.

| XML scope | Metric families | Values or labels |
| --- | --- | --- |
| Daemon | `daemon_info`, `daemon_{start_timestamp_seconds,uptime_seconds,poll_interval_seconds,start_delay_seconds,http_port,http_tls_enabled}` | No service label; only `daemon_info` has a `version` label. |
| Platform | `platform_{cpus,memory_bytes,swap_bytes}` | CPU count and capacity, without host identity labels. |
| Every service | `service_{collected_timestamp_seconds,status_hint,monitor_mode,on_reboot,pending_action}` | Collection time includes microseconds; the remaining values are Monit's numeric codes. |
| Nondefault schedules | `service_schedule_{type,cycle_counter,cycles}` | Schedule type and, for skip-cycle schedules, current and configured cycle counts. |
| Detailed events | `service_event_state` | One series per numeric `event_id` in `errors/event`; it disappears when Monit clears the event. |
| Filesystem (0) | `service_filesystem_{used_bytes,capacity_bytes,flags,io_seconds_per_second}` | Used and total capacity are in bytes, and `flags` is the integer reported by older Monit releases. |
| Filesystem timings | `service_filesystem_io_seconds_per_second` | `kind` is `read`, `write`, `wait`, or `run`; XML reports milliseconds per second, not latency per operation. |
| Filesystem, directory (1), file (2), FIFO (6) | `service_{permission_mode,uid,gid}` | The permission mode is an integer, so octal `750` is exposed as decimal `488`. |
| Directory, file, FIFO | `service_file_{hard_links,timestamp_seconds}` | Timestamp `kind` is `access`, `change`, `modify`, or `legacy` for the old single timestamp. |
| File | `service_file_size_bytes` | Current file length. |
| Process (3) | `service_{uptime_seconds,uid,gid}`, `service_process_{parent_pid,effective_uid,threads,children}` | Lifecycle, ownership, and counts. |
| Process resources | `service_process_{memory_ratio,open_fds,fd_limit}` | `scope` is `process` or `process_and_children` for memory and open descriptors; limit `kind` is `soft` or `hard`. |
| Process and filesystem I/O | `service_io_{bytes_per_second,bytes_total,operations_per_second,operations_total}` | `direction` is `read` or `write`; byte `kind` is `physical` or `generic` for processes and `device` for filesystems. |
| Connections, including remote host (4) | `service_probe_{available,response_seconds,port,certificate_validity_seconds}` | `kind` is `port`, `icmp`, or `unix`; `probe` is the 1-based XML position within that kind and service. |
| System (5) | `service_uptime_seconds`, `service_system_{boot_timestamp_seconds,file_descriptors,cpu_usage_ratio,swap_pages_per_second}` | Descriptor `kind` is `allocated`, `unused`, or `maximum`; CPU `mode` is the XML mode name; paging `direction` is `in` or `out`. |
| Program (7) | `service_program_{started_timestamp_seconds,exit_status}` | Last run reported by Monit, including zero and signed exit statuses. |
| Network (8) | `service_network_{link_up,speed_bytes_per_second,full_duplex}` | Link speed is in bytes per second. |
| | | A known down or half-duplex link reports `0` for the corresponding gauge. |
| | | The exporter omits unknown link values. |
| Network traffic | `service_network_{bytes,packets,errors}_per_second`, `service_network_{bytes,packets,errors}_total` | `direction` is `download` or `upload`. |

The new I/O and traffic `_total` families are counters and may reset after a restart.
Per-second values are gauges calculated by Monit, not counters for use with `rate()`.
A `-1` probe response sets `service_probe_available` to `0` and produces no latency sample.
Certificate validity is Monit's whole-day value multiplied by 86,400; a missing or unavailable validity produces no sample.
Two probes against the same endpoint remain distinct without exposing requests, hostnames, or socket paths.
Reordering configured checks can change what a probe number identifies.

#### Coverage limits and version differences

The wire reference is `src/http/xml.c` (`src/xml.c` in older releases) in the [official release archives][inventory-monit-dist].
The XML element inventory was compared across the 44 published archives from 5.9 through 6.1.0.
Earlier [5.x release sources][inventory-monit-early] show two differences that affect `/metrics`:

| Monit XML | Exporter behavior |
| --- | --- |
| Early 5.x (e.g. 5.0.3 and 5.3.2) writes filesystem usage and capacity as `1.5 MB`; 5.4 and later use a bare number. | Both values are MiB: `1.5 MB` and `1.5` each export as `1572864` bytes. |
| 5.0.x and 5.1.x do not report system swap usage. | No swap series; on versions that report zero swap usage, the series has value `0`. |

Source coverage and the [versioned scrape tests](internal/exporter/testdata) are not runtime certification of every patch release or operating system.
Monit 5.27 through 5.29 writes device bytes under `bytesgeneric`; the exporter maps them to the same `kind="device"` series as `bytes` in later releases.
Monit 6.1 adds detailed service events alongside the legacy status bitmaps.

The exporter reads one XML response per scrape, not the CLI's formatted status or the HTML dashboard.
For example, Monit displays filesystem block size and space reserved for root in its text output but does not include those quantities in the XML.
Link saturation can be calculated from byte rate and link speed instead of scraping the text display.
Raw program output, requests, credentials, paths, digests, cron expressions, mount option strings, and service group configuration are not exported as labels.
Content matches and other configured tests contribute status bits or detailed events rather than arbitrary text metrics.

The [versioned XML and Prometheus fixtures](internal/exporter/testdata) use synthetic services and values from the published layouts.
The tests compare successive `/metrics` responses, including a recovered event, removed probes, an unavailable link, ISO-8859-1 service names, and a successful program exit.

#### Conventions and compatibility

- `monit-exporter serve` uses CLI flags, listens on `localhost:9388` by default, and serves `/metrics` through `promhttp`.
  It fetches one Monit target on demand with Basic Auth, a five-second timeout, and TLS verification enabled by default.
  HTTP or XML failures set `monit_exporter_up` to `0` while the exporter can still answer the scrape. [CLI](cmd/root.go), [HTTP server](cmd/serve.go), [Monit client](internal/monit/monit.go), [Prometheus exporter guidance][inventory-prom-exporters]
- On SIGTERM or interrupt, the exporter stops accepting connections and waits up to five seconds for in-flight HTTP requests to finish.
- The registry also includes the client library's Go runtime metrics and, on non-Darwin platforms, process metrics for the exporter itself.
  `promhttp_metric_handler_requests_total` counts completed scrapes by `code` (HTTP status), and `promhttp_metric_handler_requests_in_flight` gauges current scrapes without labels. [HTTP server](cmd/serve.go), [Prometheus handler instrumentation][inventory-prom-handler]
- Each scrape fetches a fresh report without retaining previous samples. The exporter reuses HTTP connections when the Monit endpoint supports keep-alive; idle connections expire after 90 seconds.
- The [Taskfile](Taskfile.yaml) provides build, test, and lint commands. [Pull request CI](.github/workflows/test.yaml) runs the Go suite and pinned `golangci-lint`. CI also builds pinned Monit 5.0, 5.0.3, 5.29.0, 6.0.0, and 6.1.0 releases and scrapes each daemon with the exporter CLI. The Go suite uses `httptest`, Prometheus exposition comparisons, and a built CLI subprocess. [Go test command][inventory-go-test], [Prometheus exposition formats][inventory-prom-formats]
- The [release workflow](.github/workflows/deploy.yaml) runs GoReleaser on `v*` tag pushes. The [GoReleaser configuration](.goreleaser.yaml) builds with `CGO_ENABLED=0` for Linux, macOS, and Windows on `amd64` and `arm64`. [GitHub Actions workflow syntax][inventory-actions]

[inventory-monit-early]: https://snapshot.debian.org/package/monit/
[inventory-monit-dist]: https://mmonit.com/monit/dist/
[inventory-monit-610]: https://mmonit.com/monit/dist/monit-6.1.0.tar.gz
[inventory-prom-exporters]: https://prometheus.io/docs/instrumenting/writing_exporters/
[inventory-prom-formats]: https://prometheus.io/docs/instrumenting/exposition_formats/
[inventory-prom-handler]: https://pkg.go.dev/github.com/prometheus/client_golang@v1.25.0/prometheus/promhttp#InstrumentMetricHandler
[inventory-go-test]: https://pkg.go.dev/cmd/go#hdr-Test_packages
[inventory-actions]: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax

### Upstream decisions

- On Monit 5.25.3 and 5.26.0, omitting Basic Auth credentials reproduced the reported XML syntax error.
  Monit returned an HTTP 401 HTML page, and the historical exporter tried to parse it as XML.
  The fork documented the configuration error and added tests for scrape diagnostics.
  The original report omitted the response and Monit version, so its cause remains unconfirmed.
  [Upstream issue #8][upstream-issue-8], [Fork PR #13][fork-pr-13]
- The fork added the `monit_service_process_pid` gauge for process services with a valid PID.
  Monit polling gaps, Prometheus scrape gaps, and PID reuse can hide restarts.
  [Upstream issue #9][upstream-issue-9], [Fork PR #14][fork-pr-14]
- The fork implemented per-process CPU, memory, and disk-write metrics.
  A series disappears when Monit omits its value or service, or when the scrape fails.
  The upstream listen default change, metric renames, and release tooling fell outside that scope.
  [Upstream PR #7][upstream-pr-7], [Fork PR #15][fork-pr-15]
- The fork declined the PID patch because it can emit zero for a missing PID and emit PID series for non-process services.
  The fork already uses `promhttp` and accepts only valid PIDs from process services.
  [Upstream PR #10][upstream-pr-10], [Fork PR #14][fork-pr-14]
- The fork declined the `config.toml` setup routine because the exporter reads configuration from command-line flags.
  Adding setup for an unused file would introduce a second configuration interface without a demonstrated need.
  [Upstream issue #12][upstream-issue-12]

### Running tests and lint

Run the pull-request checks locally.

```bash
go test ./...
go tool golangci-lint run --config .golangci.yaml ./...
```

### Building a release snapshot

Install [GoReleaser v2.20.3][goreleaser-version], the version pinned in the release workflow, and run both commands in the repository root.

```bash
goreleaser check
goreleaser release --snapshot --clean
```

The snapshot writes raw binaries and one `.sha256` checksum file per binary under `dist/`.
In `dist/artifacts.json`, a release asset's `name` is the download filename, such as `monit-exporter-linux-amd64` or `monit-exporter-windows-arm64.exe`.
Use its `path` to find the local file.
Snapshot mode skips publication and needs no new tag or GitHub token.
To publish, the release workflow runs on a pushed semantic-version tag such as `v1.2.3`.

[goreleaser-version]: https://github.com/goreleaser/goreleaser/releases/tag/v2.20.3

### Project / Package Structure

```
.
├── cmd
│   ├── root.go       (Defines root command and flags)
│   └── serve.go      (Implements 'serve' command, server startup)
├── internal
│   ├── config
│   │   └── config.go (Holds the Config struct for the exporter)
│   ├── exporter
│   │   └── exporter.go (Implements the Prometheus Exporter logic)
│   └── monit
│       └── monit.go    (Fetches and parses Monit status data)
├── main.go             (Entrypoint: calls cmd.Execute())
├── README.md           (This file)
└── LICENSE             (MIT License)
```

### License

This project is licensed under the [MIT License](LICENSE).

## 한국어

### 소개

Monit Exporter는 Monit 상태 정보를 XML 형식으로 수집하고 이를 Prometheus 메트릭으로 변환하여 HTTP 엔드포인트로 노출하는 익스포터입니다.

### 기능

- **향상된 로깅:**
    - 자세한 로그를 통해 HTTP 요청, 메트릭 수집 과정 및 잠재적인 문제를 파악할 수 있습니다.

- **Prometheus 호환 메트릭 제공:**
    - Monit에서 관리하는 서비스를 Prometheus와 원활히 통합하여 모니터링할 수 있습니다.

- **커맨드라인 플래그로 완벽히 구성 가능:**
    - 익스포터의 동작과 Monit 스크래핑 매개변수를 필요에 따라 사용자 정의할 수 있습니다.

### 설치

1. **[Go](https://golang.org/dl/) 1.27.4 이상을 설치합니다.**

2. **레포지토리를 클론하고 빌드합니다:**

    ```bash
    git clone https://github.com/ririnto/monit-exporter.git
    cd monit-exporter
    go build -o monit-exporter
    ```

### 사용법

#### 명령어

- **serve**: Monit Exporter 서버를 시작합니다.

#### 플래그

`cmd/root.go`에 정의된 플래그는 다음과 같습니다:

| 플래그                | 기본값                                                   | 설명                                                      |
|--------------------|-------------------------------------------------------|---------------------------------------------------------|
| `listen-address`   | `localhost:9388`                                      | 익스포터가 수신할 주소 및 포트 (예: '0.0.0.0:9388').                  |
| `metrics-path`     | `/metrics`                                            | 메트릭을 제공할 HTTP 경로 (예: '/metrics').                       |
| `ignore-ssl`       | `false`                                               | Monit 엔드포인트에 대해 SSL 인증서 검증을 무시할지 여부.                    |
| `monit-scrape-uri` | `http://localhost:2812/_status?format=xml&level=full` | Monit 상태 정보를 수집할 XML URL.                               |
| `monit-user`       | *(없음)*                                                | Monit에 접근하기 위한 Basic auth 사용자 이름.                       |
| `monit-password`   | *(없음)*                                                | Monit에 접근하기 위한 Basic auth 비밀번호.                         |
| `log-level`        | `info`                                                | 애플리케이션의 로그 레벨 (debug, info, warn, error, fatal, panic). |

**익스포터를 실행하려면 다음 명령어를 사용합니다:**

```bash
./monit-exporter serve \
  --listen-address="0.0.0.0:9388" \
  --monit-scrape-uri="http://localhost:2812/_status?format=xml&level=full" \
  --monit-user="admin" \
  --monit-password="monitpassword" \
  --log-level="info"
```

**메트릭 엔드포인트를 확인하려면 다음 명령어를 사용합니다:**

```bash
curl http://localhost:9388/metrics
```

#### 수집 범위

Monit 5.x와 6.x에서는 기본 `/_status?format=xml&level=full`을 사용하세요. `/_status2`가 있는 버전에서는 두 XML 형식 모두 같은 지표명을 사용합니다.
버전·플랫폼·서비스 구성에 따라 XML에 없는 값이나 빈 값은 노출하지 않고, 실제로 보고된 `0`은 그대로 표시합니다.
예를 들어 스왑을 보고하지 않는 초기 5.x에서는 스왑 지표가 없고, `1.5 MB`로 보고된 파일시스템 용량은 `1572864`바이트로 표시됩니다.
파일시스템, 디렉터리, 파일, 프로세스, 원격 호스트, 시스템, FIFO, 프로그램, 네트워크의 숫자 상태와 데몬·플랫폼 정보를 수집합니다.
[지표 목록](#service-coverage)에서 이름, 단위, 라벨을 확인할 수 있습니다.
업그레이드할 때는 [메트릭 마이그레이션 표](#breaking-metric-schema-migration)에 따라 쿼리, 대시보드, 알림 규칙의 이름과 임계값을 바꾸세요.
삭제된 블록 사용량과 용량 지표는 각각 `monit_service_filesystem_used_bytes`와 `monit_service_filesystem_capacity_bytes`로 바꾸고 기존 MiB 임계값에 1048576을 곱하세요.
두 파일시스템 지표의 라벨은 `service_name`뿐이며, Monit XML에 해당 값이 없으면 샘플을 노출하지 않습니다.
포트·ICMP·Unix 소켓은 종류별 번호로 구분하며 실패한 검사는 지연 시간 대신 `monit_service_probe_available` 값 `0`으로 표시합니다.
프로그램 출력, 요청 내용, 자격 증명은 내보내지 않습니다.

#### 프로세스 리소스 메트릭

이 게이지는 `check_name` 라벨에 Monit 프로세스 서비스 이름을 표시합니다. CPU와 메모리 게이지는 `type` 라벨로 집계에 포함된 프로세스의 범위도 표시합니다.

| 메트릭 | `type` | 값 |
| --- | --- | --- |
| `monit_service_cpu_perc` | `percentage` | 프로세스 CPU 사용률(%) |
| `monit_service_cpu_perc` | `percentage_total` | 프로세스와 자식 프로세스의 CPU 사용률(%) |
| `monit_service_mem_bytes` | `process` | 프로세스 메모리 사용량(바이트) |
| `monit_service_mem_bytes` | `process_and_children` | 프로세스와 자식 프로세스의 메모리 사용량(바이트) |
| `monit_service_write_bytes_per_second` | | 디스크 쓰기 속도(초당 바이트) |
| `monit_service_write_cumulative_bytes` | | Monit이 보고한 누적 디스크 쓰기 바이트 |

익스포터는 Monit의 메모리 값을 바이트로 변환하며, Monit이 값을 보고한 시계열만 노출합니다.

#### 프로세스 재시작

`monit_service_process_pid`는 `service_name` 라벨이 있는 게이지입니다.
Monit이 프로세스 서비스의 유효한 PID를 보고할 때만 이 메트릭을 노출합니다.
`changes(monit_service_process_pid[1h])`로 지난 한 시간 동안 시계열별로 관측된 PID 변경 횟수를 세어 재시작 횟수를 추정할 수 있습니다.
Monit 폴링이나 Prometheus 스크레이프 사이에 발생한 재시작을 놓칠 수 있으며, 운영체제가 같은 PID를 재사용할 수도 있습니다.

#### Monit 수집 오류 해결

Monit이 HTTP 401을 반환하면 `--monit-user`와 `--monit-password`가 Monit HTTP 서버에 설정된 인증 정보와 일치하는지 확인하세요.
이전 버전의 익스포터는 Monit의 HTML 오류 페이지를 XML 구문 오류로 보고할 수 있습니다.

`--monit-scrape-uri`에는 `/_status?format=xml&level=full`을 사용하세요.
`format=xml`을 생략하면 Monit은 상태를 일반 텍스트로 반환합니다.

### 업스트림 항목에 대한 결정

- Monit 5.25.3과 5.26.0에서 Basic Auth 인증 정보를 생략했을 때 보고된 XML 구문 오류가 재현되었습니다.
  Monit은 HTTP 401 HTML 페이지를 반환했고, 이전 익스포터는 이 페이지를 XML로 파싱하려 했습니다.
  포크는 설정 오류를 문서화하고 수집 오류 진단을 검증하는 테스트를 추가했습니다.
  원래 보고에는 응답과 Monit 버전이 없어 정확한 원인은 확인되지 않았습니다.
  [업스트림 이슈 #8][upstream-issue-8], [포크 PR #13][fork-pr-13]
- 포크는 유효한 PID가 있는 프로세스 서비스를 위해 `monit_service_process_pid` 게이지를 추가했습니다.
  Monit 폴링이나 Prometheus 스크레이프 사이에 발생한 재시작을 놓칠 수 있으며, PID 재사용도 관측에 영향을 줍니다.
  [업스트림 이슈 #9][upstream-issue-9], [포크 PR #14][fork-pr-14]
- 포크는 프로세스별 CPU, 메모리, 디스크 쓰기 메트릭을 구현했습니다.
  Monit 응답에 값이나 서비스가 없거나 스크레이프에 실패하면 해당 시계열이 사라집니다.
  업스트림 PR의 수신 주소 기본값 변경, 기존 메트릭 이름 변경, 릴리스 도구 추가는 이 범위에서 제외했습니다.
  [업스트림 PR #7][upstream-pr-7], [포크 PR #15][fork-pr-15]
- 업스트림 PID 패치는 PID가 없을 때 0을 노출하거나 프로세스가 아닌 서비스의 PID 시계열을 생성할 수 있어 채택하지 않았습니다.
  포크는 이미 `promhttp`를 사용하며 프로세스 서비스의 유효한 PID만 노출합니다.
  [업스트림 PR #10][upstream-pr-10], [포크 PR #14][fork-pr-14]
- 익스포터는 커맨드라인 플래그로 설정을 읽으므로 포크는 `config.toml` 설정 절차를 도입하지 않기로 했습니다.
  사용하지 않는 파일의 설정 절차를 추가하면 필요성이 확인되지 않은 두 번째 설정 인터페이스가 생깁니다.
  [업스트림 이슈 #12][upstream-issue-12]

### 테스트 및 린트 실행

풀 리퀘스트와 동일한 검사를 로컬에서 실행합니다.

```bash
go test ./...
go tool golangci-lint run --config .golangci.yaml ./...
```

### 릴리스 스냅샷 빌드

릴리스 워크플로와 같은 [GoReleaser v2.20.3][goreleaser-version]을 설치하고 저장소 루트에서 두 명령을 실행합니다.

```bash
goreleaser check
goreleaser release --snapshot --clean
```

스냅샷은 `dist/` 아래에 실행 파일과 실행 파일별 `.sha256` 체크섬 파일을 생성합니다.
`dist/artifacts.json`에서 각 릴리스 에셋의 `name`은 `monit-exporter-linux-amd64` 또는 `monit-exporter-windows-arm64.exe`와 같은 다운로드 파일 이름입니다.
로컬 파일의 위치는 `path`에서 확인할 수 있습니다.
스냅샷은 게시하지 않으며 새 태그나 GitHub 토큰이 필요하지 않습니다.
릴리스 워크플로는 `v1.2.3`과 같은 시맨틱 버전 태그를 푸시할 때 실행됩니다.

### 프로젝트 / 패키지 구조

```
.
├── cmd
│   ├── root.go       (루트 명령어와 플래그 정의)
│   └── serve.go      (서버 실행 명령어 구현)
├── internal
│   ├── config
│   │   └── config.go (익스포터 설정 구조체 정의)
│   ├── exporter
│   │   └── exporter.go (Prometheus 익스포터 로직 구현)
│   └── monit
│       └── monit.go    (Monit 상태 수집 및 파싱)
├── main.go             (진입점: cmd.Execute() 호출)
├── README.md           (이 파일)
└── LICENSE             (MIT 라이선스)
```

### 라이선스

이 프로젝트는 [MIT License](LICENSE)에 따라 라이선스가 부여됩니다.

[upstream-issue-8]: https://github.com/commercetools/monit_exporter/issues/8
[upstream-issue-9]: https://github.com/commercetools/monit_exporter/issues/9
[upstream-pr-7]: https://github.com/commercetools/monit_exporter/pull/7
[upstream-pr-10]: https://github.com/commercetools/monit_exporter/pull/10
[upstream-issue-12]: https://github.com/commercetools/monit_exporter/issues/12
[fork-pr-13]: https://github.com/ririnto/monit-exporter/pull/13
[fork-pr-14]: https://github.com/ririnto/monit-exporter/pull/14
[fork-pr-15]: https://github.com/ririnto/monit-exporter/pull/15
