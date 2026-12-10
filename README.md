[한국어](README.ko.md)

# Monit Exporter for Prometheus

> **Forked from** [commercetools/monit_exporter](https://github.com/commercetools/monit_exporter)

## Introduction

Monit Exporter reads Monit status in XML and exposes Prometheus metrics over HTTP.

## Features

- Logs HTTP requests and scrape errors.
- Exposes metrics for services that Monit monitors.
- Uses command-line flags to configure the exporter and its Monit target.

## Installation

1. Install [Go](https://golang.org/dl/) 1.27.4 or later.

2. Clone the repository and build the exporter.

    ```bash
    git clone https://github.com/ririnto/monit-exporter.git
    cd monit-exporter
    go build -o monit-exporter
    ```

## Usage

### Commands

`monit-exporter serve` starts the exporter.

### Flags

[`cmd/root.go`](cmd/root.go) defines these flags.

| Flag | Default | Description |
| --- | --- | --- |
| `--listen-address` | `localhost:9388` | Address and port where the exporter listens, such as `0.0.0.0:9388`. |
| `--metrics-path` | `/metrics` | HTTP path that serves metrics. |
| `--ignore-ssl` | `false` | Skip TLS certificate verification for the Monit endpoint. |
| `--monit-scrape-uri` | `http://localhost:2812/_status?format=xml&level=full` | Monit status URL that returns XML. |
| `--monit-user` | Empty | Basic Auth username for Monit. |
| `--monit-password` | Empty | Basic Auth password for Monit. |
| `--log-level` | `info` | `trace`, `debug`, `info`, `warn` or `warning`, `error`, `fatal`, or `panic`. |

For a Monit HTTP server that allows access from loopback, start the exporter with the following command.

```bash
./monit-exporter serve \
  --listen-address=127.0.0.1:9388 \
  --monit-scrape-uri='http://127.0.0.1:2812/_status?format=xml&level=full'
```

If Monit requires Basic Auth, set `--monit-user` and `--monit-password`.
Fetch all metrics from the exporter in another terminal.

```bash
curl --fail --silent --show-error http://127.0.0.1:9388/metrics
```

### Example metrics

The following command selects three samples from a live scrape of Monit 6.1.0 with a process check named `sample-worker`.

```bash
curl --fail --silent --show-error http://127.0.0.1:9388/metrics |
  grep -E '^monit_(daemon_info\{|exporter_up )|^monit_exporter_service_check\{.*service_name="sample-worker"'
```

```text
monit_daemon_info{version="6.1.0"} 1
monit_exporter_service_check{service_monitor_status="1",service_name="sample-worker",service_type="Process"} 0
monit_exporter_up 1
```

### Process resource metrics

These gauges use `check_name` for the Monit process service name.
CPU and memory gauges also use `type` to identify the processes included.

| Metric | `type` | Value |
| --- | --- | --- |
| `monit_service_cpu_perc` | `percentage` | CPU usage by the process, as a percentage |
| `monit_service_cpu_perc` | `percentage_total` | CPU usage by the process and its children, as a percentage |
| `monit_service_mem_bytes` | `process` | Memory used by the process, in bytes |
| `monit_service_mem_bytes` | `process_and_children` | Memory used by the process and its children, in bytes |
| `monit_service_write_bytes_per_second` | | Disk write rate in bytes per second |
| `monit_service_write_cumulative_bytes` | | Cumulative disk bytes written as reported by Monit |

The exporter converts Monit's memory values to bytes and emits each series only when Monit reports its value.

### Process restarts

`monit_service_process_pid` is a gauge labeled by `service_name`.
The exporter emits it only when Monit reports a valid PID for a process service.
Use `changes(monit_service_process_pid[1h])` to count observed PID changes per series over the past hour as an estimate of restarts.
Gaps between Monit polls or Prometheus scrapes can hide restarts, and the operating system can reuse a PID.

### Troubleshooting Monit scrapes

If Monit returns HTTP 401, check that `--monit-user` and `--monit-password` match the credentials configured for Monit's HTTP server.
Older exporter releases could report Monit's HTML error page as an XML syntax error.

Use `/_status?format=xml&level=full` in `--monit-scrape-uri`.
Without `format=xml`, Monit serves the status as plain text.

## Metrics inventory

The exporter targets Monit 5.x and 6.x. Use `/_status?format=xml&level=full` (the default) across both major versions.
Use `/_status2?format=xml&level=full` only on releases that provide it; the earliest 5.x releases have only `/_status`.
Both XML layouts use the same metric names. Each scrape emits only the values and labels available in that response.
An absent or empty measurement produces no series; an explicit zero is reported. No version switch is needed.

### Core gauges

**Service labels** are `service_name`, `service_type`, and `service_monitor_status`.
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
Monit 6.1.0 computes the legacy `<status>` and `<status_hint>` bitmaps from detailed events. See `src/event.h` and `src/event.c` in the [6.1.0 source][inventory-monit-610] for the bit and event definitions.

### Service coverage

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

### Coverage limits and version differences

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

### Conventions and compatibility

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

## Upgrade to v0.2.0

Use the [v0.2.0 upgrade notes][v020-upgrade-notes] to update metric names, units, labels, and thresholds in queries, dashboards, and alert rules.

## Upstream decisions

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

## Running tests and lint

Run the pull-request checks locally.

```bash
go test ./...
go tool golangci-lint run --config .golangci.yaml ./...
```

## Building a release snapshot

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

## Project structure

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
├── README.md           (English README)
├── README.ko.md        (Korean README)
└── LICENSE             (MIT License)
```

## License

This project is licensed under the [MIT License](LICENSE).

[upstream-issue-8]: https://github.com/commercetools/monit_exporter/issues/8
[upstream-issue-9]: https://github.com/commercetools/monit_exporter/issues/9
[upstream-pr-7]: https://github.com/commercetools/monit_exporter/pull/7
[upstream-pr-10]: https://github.com/commercetools/monit_exporter/pull/10
[upstream-issue-12]: https://github.com/commercetools/monit_exporter/issues/12
[fork-pr-13]: https://github.com/ririnto/monit-exporter/pull/13
[fork-pr-14]: https://github.com/ririnto/monit-exporter/pull/14
[fork-pr-15]: https://github.com/ririnto/monit-exporter/pull/15
[v020-upgrade-notes]: https://github.com/ririnto/monit-exporter/releases/tag/v0.2.0#upgrade-notes
