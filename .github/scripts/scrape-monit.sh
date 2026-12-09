#!/usr/bin/env bash
set -euo pipefail
umask 077
cd "$(mktemp -d)"
case "$MONIT_VERSION" in
  5.0)
    curl -fsSL --retry 3 https://centos.hi.no/repoforge/redhat/el5/en/source/monit-5.0-1.rf.src.rpm -o source.rpm
    echo 'a1a4a71c5e2ed7ae1179c8b12b9e747daaff61f183425535f0d4781bad8c1f3a  source.rpm' | sha256sum -c -
    bsdtar -xOf source.rpm monit-5.0.tar.gz > source.tar.gz
    digest=009cab24f006c6ae7cb002b2f2e40b0b6f8563c184613c83e61e449818c3ea14 ;;
  5.0.3)
    url=https://old-releases.ubuntu.com/ubuntu/pool/universe/m/monit/monit_5.0.3.orig.tar.gz
    digest=5dd2539b3c61d109fa75efaa599168eb91bd59f20eba889e4c8b1990cac587d3 ;;
  5.29.0) digest=f665e6dd1f26a74b5682899a877934167de2b2582e048652ecf036318477885f ;;
  6.0.0) digest=ddacd2a8120aeb2351e4486ee04a17782b5004aee99f2041d829bc4dcf2a5b3b ;;
  6.1.0) digest=c28406dc922e64560095ec3ec99feb8eddd3f96e7b6eed22309a5865d1eab226 ;;
  *) exit 2 ;;
esac
if [[ ! -f source.tar.gz ]]; then
  curl -fsSL --retry 3 "${url:-https://mmonit.com/monit/dist/monit-$MONIT_VERSION.tar.gz}" -o source.tar.gz
fi
printf '%s  source.tar.gz\n' "$digest" | sha256sum -c -
tar -xzf source.tar.gz
(
  cd "monit-$MONIT_VERSION"
  case "$MONIT_VERSION" in
    5.0|5.0.3) YACC=bison ./configure --without-ssl LIBS=-lresolv CFLAGS='-O2 -fcommon -Wno-implicit-function-declaration' ;;
    *) ./configure --without-ssl --without-pam ;;
  esac
  make -j2
)
monit="$PWD/monit-$MONIT_VERSION/monit"
cat > monitrc <<RC
set daemon 1
set pidfile $PWD/monit.pid
set idfile $PWD/monit.id
set statefile $PWD/monit.state
set httpd port 2812 and use address 127.0.0.1 allow 127.0.0.1
check filesystem sample-fs with path /
  if space usage > 99% then alert
check process sample-worker with pidfile $PWD/worker.pid
RC
echo "$$" > worker.pid
"$monit" -I -c "$PWD/monitrc" &
monit_pid=$!
trap 'kill "$monit_pid" ${exporter_pid:-} 2>/dev/null || true' EXIT
endpoints=(_status)
case "$MONIT_VERSION" in 5.0|5.0.3) ;; *) endpoints+=(_status2) ;; esac
for endpoint in "${endpoints[@]}"; do
  uri="http://127.0.0.1:2812/$endpoint?format=xml&level=full"
  "$RUNNER_TEMP/monit-exporter" serve --listen-address=127.0.0.1:9388 --monit-scrape-uri="$uri" &
  exporter_pid=$!
  for ((i=0; i<30; i++)); do
    if curl -fsS --max-time 5 http://127.0.0.1:9388/metrics -o metrics && grep -Fxq "monit_service_process_pid{service_name=\"sample-worker\"} $$" metrics; then break; fi
    sleep 1
  done
  grep -Fx 'monit_exporter_up 1' metrics
  grep -Fx "monit_daemon_info{version=\"$MONIT_VERSION\"} 1" metrics
  grep -Fx "monit_service_process_pid{service_name=\"sample-worker\"} $$" metrics
  curl -fsS "$uri" -o status.xml
  python3 - <<'PY'
import math
from pathlib import Path
import xml.etree.ElementTree as ET

report = ET.parse('status.xml')
fs = next(s for s in report.findall('service') + report.findall('services/service')
          if (s.get('name') or s.findtext('name')) == 'sample-fs')
capacity = float(fs.findtext('block/total').removesuffix(' MB')) * 1048576
metrics = Path('metrics').read_text().splitlines()
key = 'monit_service_filesystem_capacity_bytes{service_name="sample-fs"} '
assert capacity > 0 and math.isclose(float(next(s.removeprefix(key) for s in metrics if s.startswith(key))), capacity)
assert any(s.startswith('monit_service_system_swap_usage_bytes{') for s in metrics) == (report.find('.//system/swap/kilobyte') is not None)
PY
  kill "$exporter_pid"
  wait "$exporter_pid" || true
  unset exporter_pid
done
