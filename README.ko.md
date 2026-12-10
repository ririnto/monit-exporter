[English](README.md)

# Prometheus용 Monit Exporter

> [commercetools/monit_exporter](https://github.com/commercetools/monit_exporter)의 포크입니다.

## 소개

Monit Exporter는 Monit 상태를 XML로 읽고 HTTP로 Prometheus 메트릭을 제공합니다.

## 기능

- HTTP 요청과 수집 오류를 로그에 기록합니다.
- Monit이 감시하는 서비스의 메트릭을 제공합니다.
- 명령줄 플래그로 익스포터와 수집 대상 Monit을 설정합니다.

## 설치

1. [Go](https://golang.org/dl/) 1.27.4 이상을 설치합니다.

2. 저장소를 복제하고 익스포터를 빌드합니다.

    ```bash
    git clone https://github.com/ririnto/monit-exporter.git
    cd monit-exporter
    go build -o monit-exporter
    ```

## 사용법

### 명령어

`monit-exporter serve`는 익스포터를 시작합니다.

### 플래그

[`cmd/root.go`](cmd/root.go)에 다음 플래그가 정의되어 있습니다.

| 플래그 | 기본값 | 설명 |
| --- | --- | --- |
| `--listen-address` | `localhost:9388` | 익스포터가 수신할 주소와 포트. 예시는 `0.0.0.0:9388`입니다. |
| `--metrics-path` | `/metrics` | 메트릭을 제공하는 HTTP 경로. |
| `--ignore-ssl` | `false` | Monit 엔드포인트의 TLS 인증서 검증을 생략합니다. |
| `--monit-scrape-uri` | `http://localhost:2812/_status?format=xml&level=full` | XML을 반환하는 Monit 상태 URL. |
| `--monit-user` | 없음 | Monit 기본 인증에 사용할 사용자 이름. |
| `--monit-password` | 없음 | Monit 기본 인증에 사용할 비밀번호. |
| `--log-level` | `info` | `trace`, `debug`, `info`, `warn` 또는 `warning`, `error`, `fatal`, `panic` 중 하나. |

Monit HTTP 서버가 루프백 접속을 허용하면 다음 명령으로 익스포터를 시작합니다.

```bash
./monit-exporter serve \
  --listen-address=127.0.0.1:9388 \
  --monit-scrape-uri='http://127.0.0.1:2812/_status?format=xml&level=full'
```

Monit에 기본 인증이 필요하면 `--monit-user`와 `--monit-password`를 설정합니다.
다른 터미널에서 익스포터의 메트릭 전체를 조회합니다.

```bash
curl --fail --silent --show-error http://127.0.0.1:9388/metrics
```

### 메트릭 예시

다음 명령은 `sample-worker`라는 프로세스 검사를 설정한 Monit 6.1.0의 실제 스크레이프 응답에서 샘플 세 줄을 골라 출력합니다.

```bash
curl --fail --silent --show-error http://127.0.0.1:9388/metrics |
  grep -E '^monit_(daemon_info\{|exporter_up )|^monit_exporter_service_check\{.*service_name="sample-worker"'
```

```text
monit_daemon_info{version="6.1.0"} 1
monit_exporter_service_check{service_monitor_status="1",service_name="sample-worker",service_type="Process"} 0
monit_exporter_up 1
```

### 프로세스 리소스 메트릭

이 게이지는 `check_name` 라벨에 Monit 프로세스 서비스 이름을 표시합니다.
CPU와 메모리 게이지는 `type` 라벨로 집계에 포함된 프로세스의 범위도 표시합니다.

| 메트릭 | `type` | 값 |
| --- | --- | --- |
| `monit_service_cpu_perc` | `percentage` | 프로세스 CPU 사용률(%) |
| `monit_service_cpu_perc` | `percentage_total` | 프로세스와 자식 프로세스의 CPU 사용률(%) |
| `monit_service_mem_bytes` | `process` | 프로세스 메모리 사용량(바이트) |
| `monit_service_mem_bytes` | `process_and_children` | 프로세스와 자식 프로세스의 메모리 사용량(바이트) |
| `monit_service_write_bytes_per_second` | | 디스크 쓰기 속도(초당 바이트) |
| `monit_service_write_cumulative_bytes` | | Monit이 보고한 누적 디스크 쓰기 바이트 |

익스포터는 Monit의 메모리 값을 바이트로 변환하며, Monit이 값을 보고한 시계열만 노출합니다.

### 프로세스 재시작

`monit_service_process_pid`는 `service_name` 라벨이 있는 게이지입니다.
Monit이 프로세스 서비스의 유효한 PID를 보고할 때만 이 메트릭을 노출합니다.
`changes(monit_service_process_pid[1h])`로 지난 한 시간 동안 시계열별로 관측된 PID 변경 횟수를 세어 재시작 횟수를 추정할 수 있습니다.
Monit 폴링이나 Prometheus 스크레이프 사이에 발생한 재시작을 놓칠 수 있으며, 운영체제가 같은 PID를 재사용할 수도 있습니다.

### Monit 수집 오류 해결

Monit이 HTTP 401을 반환하면 `--monit-user`와 `--monit-password`가 Monit HTTP 서버에 설정된 인증 정보와 일치하는지 확인하세요.
이전 버전의 익스포터는 Monit의 HTML 오류 페이지를 XML 구문 오류로 보고할 수 있습니다.

`--monit-scrape-uri`에는 `/_status?format=xml&level=full`을 사용하세요.
`format=xml`을 생략하면 Monit은 상태를 일반 텍스트로 반환합니다.

## 메트릭 목록

익스포터는 Monit 5.x와 6.x를 지원합니다.
두 주요 버전 모두 기본값인 `/_status?format=xml&level=full`을 사용합니다.
`/_status2?format=xml&level=full`은 해당 엔드포인트를 제공하는 릴리스에서 사용할 수 있습니다.
초기 5.x 릴리스는 `/_status`만 제공합니다.
두 XML 형식에서 메트릭 이름은 같습니다.
익스포터는 각 응답에 들어 있는 값과 라벨만 노출합니다.
측정값이 없거나 비어 있으면 시계열이 생략됩니다.
Monit이 보고한 `0`은 그대로 노출합니다.
버전에 따라 설정을 바꿀 필요는 없습니다.

### 주요 게이지

**서비스 라벨**은 `service_name`, `service_type`, `service_monitor_status`입니다.
`service_name`과 `check_name`에는 XML의 서비스 이름이 들어갑니다.
`service_type`에는 서비스별 수집 범위 표의 유형 이름이 들어가며, 알 수 없는 유형 코드는 `unknown`으로 표시합니다.
`service_monitor_status`에는 `<monitor>`의 값을 10진수 문자열로 표시합니다.
Monit은 `src/monit.h`에서 `0`을 감시하지 않음, `1`을 감시 중, `2`를 초기화 중, `4`를 대기 플래그로 정의합니다.
Monit 상태를 가져오거나 파싱하지 못하면 Monit 메트릭 중 `monit_exporter_up`만 노출합니다.
[메트릭 정의 및 수집 코드](internal/exporter/exporter.go)

| 메트릭 | 라벨 | 값 |
| --- | --- | --- |
| `monit_exporter_up` | 없음 | 상태 가져오기와 XML 디코딩에 성공하면 `1`, 둘 중 하나라도 실패하면 `0`. |
| `monit_exporter_service_check` | 서비스 라벨 | `<status>`의 이벤트 유형 비트맵. |
| | | `0`은 설정된 비트가 없다는 뜻입니다. |
| | | `<status>`가 없으면 샘플을 생략합니다. |
| `monit_service_process_pid` | `service_name` | `Process`의 `<pid>` 값이며, 부호 있는 32비트 범위의 양의 10진수입니다. |
| | | PID가 없거나 유효하지 않으면 샘플을 생략합니다. |
| `monit_service_cpu_perc` | `check_name`, `type` | `percentage`는 `cpu/percent`, `percentage_total`은 `cpu/percenttotal`이며, 둘 다 Monit의 백분율 단위를 사용합니다. |
| `monit_service_mem_bytes` | `check_name`, `type` | `process`는 `memory/kilobyte`, `process_and_children`은 `memory/kilobytetotal`이며, 두 값에 모두 1024를 곱합니다. |
| `monit_service_write_bytes_per_second` | `check_name` | `write/bytes/count`의 초당 바이트 수. |
| `monit_service_write_cumulative_bytes` | `check_name` | `write/bytes/total`의 누적 바이트 수를 게이지로 노출합니다. |
| `monit_service_block_usage_percent` | 서비스 라벨 | `block/percent`의 값을 Monit 백분율 단위로 표시합니다. |
| `monit_service_inode_usage` | 서비스 라벨 | `inode/usage`의 사용 중인 inode 수. |
| `monit_service_inode_capacity` | 서비스 라벨 | `inode/total`의 전체 inode 수. |
| `monit_service_inode_usage_percent` | 서비스 라벨 | `inode/percent`의 값을 Monit 백분율 단위로 표시합니다. |
| `monit_service_port_response_seconds` | 서비스 라벨 | 검사에 성공했을 때 `port/responsetime`의 응답 시간을 초 단위로 표시합니다. |
| | | 검사를 수행할 수 없으면 지연 시간 샘플을 생략합니다. |
| | | `<port>`가 여러 개면 마지막 요소의 응답 시간을 사용합니다. |
| `monit_service_system_loadavg_01` | 서비스 라벨 | `system/load/avg01`의 1분 부하 평균. |
| `monit_service_system_loadavg_05` | 서비스 라벨 | `system/load/avg05`의 5분 부하 평균. |
| `monit_service_system_loadavg_15` | 서비스 라벨 | `system/load/avg15`의 15분 부하 평균. |
| `monit_service_system_cpu_user_percent` | 서비스 라벨 | `system/cpu/user`의 백분율. |
| `monit_service_system_cpu_system_percent` | 서비스 라벨 | `system/cpu/system`의 백분율. |
| `monit_service_system_cpu_wait_percent` | 서비스 라벨 | `system/cpu/wait`의 백분율. |
| `monit_service_system_memory_usage_percent` | 서비스 라벨 | `system/memory/percent`의 값. |
| `monit_service_system_memory_usage_bytes` | 서비스 라벨 | `system/memory/kilobyte`에 1024를 곱한 값. |
| `monit_service_system_swap_usage_percent` | 서비스 라벨 | `system/swap/percent`의 값. |
| `monit_service_system_swap_usage_bytes` | 서비스 라벨 | `system/swap/kilobyte`에 1024를 곱한 값. |

기존 프로세스 리소스 메트릭 네 종류는 서비스 유형이 `Process`일 때만 사용하며, 0을 포함한 유한한 음이 아닌 값만 노출합니다.
전체 CPU와 메모리 사용량에는 모든 하위 프로세스가 포함됩니다.
검토한 Monit 5.26.0 소스는 Linux와 macOS에서 프로세스의 물리 I/O를 `write/bytes`에 기록합니다.
이후 버전의 XML 생성 코드는 물리 I/O를 `write/bytes`에, 일반 I/O를 `write/bytesgeneric`에 기록합니다.
`<block>`, `<inode>`, `<port>`, `<system>` 요소 안에 측정값이 없으면 해당 샘플을 생략합니다.
**서비스 라벨**이 붙는 시계열에는 서비스 이름, 유형, 감시 상태가 모두 필요합니다.
`<monitor>0</monitor>`는 감시하지 않는다는 뜻이며, `<monitor>`가 없으면 감시 상태를 알 수 없습니다.
Monit 6.1.0은 상세 이벤트에서 기존 `<status>`와 `<status_hint>` 비트맵을 계산합니다.
비트와 이벤트 정의는 [6.1.0 소스][inventory-monit-610]의 `src/event.h`와 `src/event.c`를 참고합니다.

### 서비스별 수집 범위

별도 표기가 없으면 아래 메트릭에는 `service_name` 라벨이 붙습니다.
이 표에서는 메트릭 이름의 `monit_` 접두어를 생략합니다.
중괄호 안에는 메트릭 이름에 붙일 수 있는 접미사 후보만 나열합니다.
Prometheus 라벨은 위의 기본 규칙과 표의 마지막 열에서 확인할 수 있습니다.

| XML 범위 | 메트릭 계열 | 값 또는 라벨 |
| --- | --- | --- |
| 데몬 | `daemon_info`, `daemon_{start_timestamp_seconds,uptime_seconds,poll_interval_seconds,start_delay_seconds,http_port,http_tls_enabled}` | 서비스 라벨이 없으며, `daemon_info`에만 `version` 라벨이 붙습니다. |
| 플랫폼 | `platform_{cpus,memory_bytes,swap_bytes}` | CPU 수, 메모리와 스왑의 용량을 노출하며, 호스트를 식별하는 라벨은 붙이지 않습니다. |
| 모든 서비스 | `service_{collected_timestamp_seconds,status_hint,monitor_mode,on_reboot,pending_action}` | 수집 시각은 마이크로초 단위까지 포함하며, 나머지 값은 Monit의 숫자 코드입니다. |
| 기본값 이외의 실행 일정 | `service_schedule_{type,cycle_counter,cycles}` | 일정 유형과 주기를 건너뛰는 일정의 현재 주기 수 및 설정된 주기 수. |
| 상세 이벤트 | `service_event_state` | `errors/event`의 숫자 `event_id`마다 시계열 하나를 노출합니다. |
| | | Monit이 이벤트를 지우면 해당 시계열이 사라집니다. |
| 파일시스템 (0) | `service_filesystem_{used_bytes,capacity_bytes,flags,io_seconds_per_second}` | 사용량과 전체 용량은 바이트 단위이고, `flags`는 이전 Monit 릴리스가 보고하는 정수입니다. |
| 파일시스템 I/O 시간 | `service_filesystem_io_seconds_per_second` | `kind`는 `read`, `write`, `wait`, `run` 중 하나입니다. |
| | | XML은 1초당 I/O에 소요된 전체 시간을 밀리초 단위로 보고합니다. |
| | | 개별 I/O 작업의 지연 시간은 이 값의 측정 범위 밖입니다. |
| 파일시스템, 디렉터리 (1), 파일 (2), FIFO (6) | `service_{permission_mode,uid,gid}` | 권한 모드는 정수이므로 8진수 `750`은 10진수 `488`로 노출합니다. |
| 디렉터리, 파일, FIFO | `service_file_{hard_links,timestamp_seconds}` | 타임스탬프의 `kind`는 `access`, `change`, `modify` 또는 이전 단일 타임스탬프의 `legacy`입니다. |
| 파일 | `service_file_size_bytes` | 현재 파일 길이. |
| 프로세스 (3) | `service_{uptime_seconds,uid,gid}`, `service_process_{parent_pid,effective_uid,threads,children}` | 실행 시간, 소유권, 스레드 수, 자식 프로세스 수와 부모 PID. |
| 프로세스 리소스 | `service_process_{memory_ratio,open_fds,fd_limit}` | 메모리와 열린 파일 디스크립터의 `scope`는 `process` 또는 `process_and_children`이며, 제한의 `kind`는 `soft` 또는 `hard`입니다. |
| 프로세스와 파일시스템 I/O | `service_io_{bytes_per_second,bytes_total,operations_per_second,operations_total}` | `direction`은 `read` 또는 `write`이고, 바이트 메트릭의 `kind`는 프로세스의 경우 `physical` 또는 `generic`, 파일시스템의 경우 `device`입니다. |
| 연결, 원격 호스트 (4) 포함 | `service_probe_{available,response_seconds,port,certificate_validity_seconds}` | `kind`는 `port`, `icmp`, `unix` 중 하나입니다. |
| | | `probe`는 같은 서비스와 종류 안에서 XML에 나온 순서이며 1부터 시작합니다. |
| 시스템 (5) | `service_uptime_seconds`, `service_system_{boot_timestamp_seconds,file_descriptors,cpu_usage_ratio,swap_pages_per_second}` | 디스크립터의 `kind`는 `allocated`, `unused`, `maximum` 중 하나입니다. |
| | | CPU의 `mode`는 XML의 모드 이름이며, 페이징의 `direction`은 `in` 또는 `out`입니다. |
| 프로그램 (7) | `service_program_{started_timestamp_seconds,exit_status}` | Monit이 보고한 마지막 실행 정보이며, 종료 상태에는 0과 부호 있는 값이 포함됩니다. |
| 네트워크 (8) | `service_network_{link_up,speed_bytes_per_second,full_duplex}` | 링크 속도는 초당 바이트 단위입니다. |
| | | 링크가 끊겼거나 반이중으로 동작한다고 보고되면 해당 게이지 값은 `0`입니다. |
| | | 알 수 없는 링크 값은 생략합니다. |
| 네트워크 트래픽 | `service_network_{bytes,packets,errors}_per_second`, `service_network_{bytes,packets,errors}_total` | `direction`은 `download` 또는 `upload`입니다. |

새 I/O 및 트래픽 `_total` 메트릭은 카운터이며, 재시작 후 초기화될 수 있습니다.
초당 값은 Monit이 이미 계산한 게이지입니다.
이 게이지에는 `rate()`를 적용하지 않습니다.
검사 응답 값이 `-1`이면 `service_probe_available`을 `0`으로 표시하고 지연 시간 샘플을 생략합니다.
인증서 유효 기간은 Monit이 보고한 정수 일수에 86,400을 곱해 초로 표시합니다.
유효 기간 값이 없거나 확인할 수 없으면 샘플을 생략합니다.
같은 엔드포인트를 검사하는 두 항목은 요청 내용, 호스트 이름, 소켓 경로를 노출하지 않고도 구분됩니다.
설정에서 검사 순서를 바꾸면 각 번호가 가리키는 검사가 바뀔 수 있습니다.

### 수집 한계와 버전별 차이

XML 응답 형식은 [공식 릴리스 아카이브][inventory-monit-dist]의 `src/http/xml.c`에서 확인할 수 있습니다.
이전 릴리스의 파일은 `src/xml.c`입니다.
5.9부터 6.1.0까지 공개된 아카이브 44개에서 XML 요소 목록을 비교했습니다.
[초기 5.x 릴리스 소스][inventory-monit-early]에서는 `/metrics`에 영향을 주는 차이 두 가지를 확인했습니다.

| Monit XML | 익스포터 동작 |
| --- | --- |
| 5.0.3과 5.3.2 같은 초기 5.x는 파일시스템 사용량과 용량을 `1.5 MB`처럼 표기합니다. | 두 형식의 단위는 MiB이며, `1.5 MB`와 `1.5`는 모두 `1572864`바이트로 표시합니다. |
| 5.4부터는 단위 없이 숫자만 기록합니다. | |
| 5.0.x와 5.1.x는 시스템 스왑 사용량을 보고하지 않습니다. | 스왑 시계열을 생략합니다. |
| | 스왑 사용량을 0으로 보고하는 버전에서는 시계열 값이 `0`입니다. |

소스 검토와 [버전별 스크레이프 테스트](internal/exporter/testdata)의 범위에는 모든 패치 릴리스와 운영체제 조합의 실행 검증이 포함되지 않습니다.
Monit 5.27부터 5.29까지는 장치의 바이트 수를 `bytesgeneric`에 기록합니다.
익스포터는 이 값을 이후 릴리스의 `bytes`와 같은 `kind="device"` 시계열로 노출합니다.
Monit 6.1은 기존 상태 비트맵에 상세 서비스 이벤트를 추가합니다.

익스포터는 스크레이프마다 XML 응답 하나를 읽습니다.
수집 범위에는 Monit CLI의 상태 출력이나 HTML 대시보드가 포함되지 않습니다.
예를 들어 Monit은 파일시스템 블록 크기와 root용 예약 공간을 텍스트 출력에 표시하지만 XML에는 포함하지 않습니다.
링크 포화도는 바이트 전송률과 링크 속도로 계산할 수 있습니다.
프로그램 원본 출력, 요청 내용, 인증 정보, 경로, 다이제스트, cron 표현식, 마운트 옵션 문자열, 서비스 그룹 설정은 라벨로 노출하지 않습니다.
내용 일치 검사와 그 밖의 설정된 검사 결과는 상태 비트나 상세 이벤트 형태로만 노출됩니다.

[버전별 XML 및 Prometheus 테스트 데이터](internal/exporter/testdata)는 공개된 XML 형식을 바탕으로 만든 테스트용 서비스와 값을 사용합니다.
테스트는 연속된 `/metrics` 응답을 비교하며, 이벤트 해소, 검사 제거, 사용할 수 없는 링크, ISO-8859-1 서비스 이름, 성공한 프로그램 종료를 확인합니다.

### 동작과 호환성

- `monit-exporter serve`는 명령줄 플래그를 사용하고 기본적으로 `localhost:9388`에서 수신하며 `promhttp`로 `/metrics`를 제공합니다.
  스크레이프 요청마다 기본 인증을 사용해 Monit 대상 한 곳에서 상태를 가져옵니다.
  타임아웃은 5초이고 TLS 검증은 기본적으로 켜져 있습니다.
  HTTP 또는 XML 오류가 발생해도 익스포터는 스크레이프에 응답할 수 있으며, `monit_exporter_up`은 `0`으로 표시합니다.
  [CLI](cmd/root.go), [HTTP 서버](cmd/serve.go), [Monit 클라이언트](internal/monit/monit.go), [Prometheus 익스포터 안내][inventory-prom-exporters]
- SIGTERM 또는 인터럽트를 받으면 새 연결을 받지 않고 처리 중인 HTTP 요청이 끝날 때까지 최대 5초 동안 기다립니다.
- 레지스트리에는 클라이언트 라이브러리의 Go 런타임 메트릭도 포함됩니다.
  Darwin 이외의 플랫폼에서는 익스포터 자체 프로세스의 메트릭도 포함됩니다.
  `promhttp_metric_handler_requests_total`은 완료된 스크레이프를 HTTP 상태 코드인 `code` 라벨별로 집계합니다.
  `promhttp_metric_handler_requests_in_flight`는 현재 처리 중인 스크레이프 수를 라벨 없는 게이지로 표시합니다.
  [HTTP 서버](cmd/serve.go), [Prometheus 핸들러 계측][inventory-prom-handler]
- 스크레이프마다 최신 보고서를 가져오며 이전 샘플은 저장하지 않습니다.
  Monit 엔드포인트가 keep-alive를 지원하면 HTTP 연결을 재사용합니다.
  유휴 연결은 90초 후 만료됩니다.
- [Taskfile](Taskfile.yaml)은 빌드, 테스트, 린트 명령을 제공합니다.
  [풀 리퀘스트 CI](.github/workflows/test.yaml)는 Go 테스트와 버전이 고정된 `golangci-lint`를 실행합니다.
  CI는 버전이 고정된 Monit 5.0, 5.0.3, 5.29.0, 6.0.0, 6.1.0도 빌드하고, 익스포터 CLI로 각 데몬을 스크레이프합니다.
  Go 테스트는 `httptest`, Prometheus 응답 비교, 빌드한 CLI 하위 프로세스를 사용합니다.
  [Go 테스트 명령][inventory-go-test], [Prometheus 응답 형식][inventory-prom-formats]
- [릴리스 워크플로](.github/workflows/deploy.yaml)는 `v*` 태그를 푸시하면 GoReleaser를 실행합니다.
  [GoReleaser 설정](.goreleaser.yaml)은 `CGO_ENABLED=0`으로 Linux, macOS, Windows의 `amd64` 및 `arm64` 실행 파일을 빌드합니다.
  [GitHub Actions 워크플로 문법][inventory-actions]

[inventory-monit-early]: https://snapshot.debian.org/package/monit/
[inventory-monit-dist]: https://mmonit.com/monit/dist/
[inventory-monit-610]: https://mmonit.com/monit/dist/monit-6.1.0.tar.gz
[inventory-prom-exporters]: https://prometheus.io/docs/instrumenting/writing_exporters/
[inventory-prom-formats]: https://prometheus.io/docs/instrumenting/exposition_formats/
[inventory-prom-handler]: https://pkg.go.dev/github.com/prometheus/client_golang@v1.25.0/prometheus/promhttp#InstrumentMetricHandler
[inventory-go-test]: https://pkg.go.dev/cmd/go#hdr-Test_packages
[inventory-actions]: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax

## v0.2.0으로 업그레이드

[v0.2.0 업그레이드 안내][v020-upgrade-notes]에 따라 쿼리, 대시보드, 알림 규칙의 메트릭 이름, 단위, 라벨, 임계값을 수정합니다.

## 업스트림 항목에 대한 결정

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

## 테스트 및 린트 실행

풀 리퀘스트와 동일한 검사를 로컬에서 실행합니다.

```bash
go test ./...
go tool golangci-lint run --config .golangci.yaml ./...
```

## 릴리스 스냅샷 빌드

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

[goreleaser-version]: https://github.com/goreleaser/goreleaser/releases/tag/v2.20.3

## 프로젝트 구조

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
├── README.md           (영어 README)
├── README.ko.md        (한국어 README)
└── LICENSE             (MIT 라이선스)
```

## 라이선스

이 프로젝트는 [MIT License](LICENSE)에 따라 라이선스가 부여됩니다.

[upstream-issue-8]: https://github.com/commercetools/monit_exporter/issues/8
[upstream-issue-9]: https://github.com/commercetools/monit_exporter/issues/9
[upstream-pr-7]: https://github.com/commercetools/monit_exporter/pull/7
[upstream-pr-10]: https://github.com/commercetools/monit_exporter/pull/10
[upstream-issue-12]: https://github.com/commercetools/monit_exporter/issues/12
[fork-pr-13]: https://github.com/ririnto/monit-exporter/pull/13
[fork-pr-14]: https://github.com/ririnto/monit-exporter/pull/14
[fork-pr-15]: https://github.com/ririnto/monit-exporter/pull/15
[v020-upgrade-notes]: https://github.com/ririnto/monit-exporter/releases/tag/v0.2.0#upgrade-notes
