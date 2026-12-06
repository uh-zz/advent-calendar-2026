#!/usr/bin/env bash
# route.ts と route.go を同じ条件で計測する。
#
#   npm run build && npm run bench
#
# 環境変数:
#   PORT (3000) / CONCURRENCY (32) / DURATION (15s) / N (20000) / PRIMES_N (2000000)
#   SERVER_FLAGS  next start に渡す追加フラグ（例: --experimental-new-server）
#   ROUTES        計測するルートを空白区切りで指定（既定は全ルート）
set -euo pipefail
cd "$(dirname "$0")/.."

PORT="${PORT:-3000}"
CONCURRENCY="${CONCURRENCY:-32}"
DURATION="${DURATION:-15s}"
N="${N:-20000}"
PRIMES_N="${PRIMES_N:-2000000}"
SERVER_FLAGS="${SERVER_FLAGS:-}"
BASE="http://localhost:${PORT}"

mkdir -p bench/results

# 別のサーバーが同じポートで動いていると、そちらを計測してしまうので先に確認する
if curl -s -o /dev/null -m 2 "$BASE/"; then
  echo "ポート $PORT はすでに使われています。動いているサーバーを止めてから実行してください。" >&2
  echo "  例: pkill -f 'next dev'; pkill -f 'next start'; pkill -f next-server" >&2
  exit 1
fi

go build -o bench/results/bench ./bench

# shellcheck disable=SC2086
node node_modules/next/dist/bin/next start -p "$PORT" $SERVER_FLAGS >bench/results/server.log 2>&1 &
SERVER_PID=$!
trap 'kill "$SERVER_PID" 2>/dev/null || true' EXIT

for _ in $(seq 1 50); do
  curl -sf -o /dev/null "$BASE/api/ts/hello" && break
  sleep 0.2
done
curl -sf -o /dev/null "$BASE/api/go/hello" # Go プロセスを起動しておく

if ! kill -0 "$SERVER_PID" 2>/dev/null; then
  echo "サーバーの起動に失敗しました。bench/results/server.log を確認してください。" >&2
  exit 1
fi

# サーバーのプロセスツリー全体（Node.js + Go 実行ファイル）の累積 CPU 時間を秒で返す
cpu_seconds() {
  local pids ticks=0 t
  pids="$SERVER_PID $(pgrep -P "$SERVER_PID" || true)"
  for pid in $pids; do
    if [ -r "/proc/$pid/stat" ]; then
      # comm に空白が入っても壊れないように ")" より後ろを読む（utime, stime）
      t=$(sed 's/^.*) //' "/proc/$pid/stat" | awk '{print $12 + $13}')
      ticks=$((ticks + t))
    fi
  done
  awk -v t="$ticks" -v hz="$(getconf CLK_TCK)" 'BEGIN { printf "%.2f", t / hz }'
}

printf '%-28s %10s %10s %10s %12s %14s\n' route req/s p50_ms p99_ms cpu_s cpu_ms/req
# ROUTES で計測対象を絞れる（例: ROUTES="ts/aggregate?n=20000 go/aggregate?n=20000"）
ROUTES="${ROUTES:-ts/hello go/hello ts/aggregate?n=$N go/aggregate?n=$N ts/primes?n=$PRIMES_N go/primes?n=$PRIMES_N}"
for path in $ROUTES; do
  before=$(cpu_seconds)
  json=$(bench/results/bench -url "$BASE/api/$path" -c "$CONCURRENCY" -d "$DURATION" -json)
  after=$(cpu_seconds)
  node -e '
    const r = JSON.parse(process.argv[1]);
    const cpu = Number(process.argv[3]) - Number(process.argv[2]);
    // CPU 時間にはウォームアップ分も含まれるので、1 リクエストあたりは参考値
    const perReq = r.requests ? (cpu * 1000) / r.requests : 0;
    const cols = [r.rps.toFixed(0), r.p50_ms.toFixed(2), r.p99_ms.toFixed(2), cpu.toFixed(2), perReq.toFixed(3)];
    console.log(process.argv[4].padEnd(28), cols[0].padStart(10), cols[1].padStart(10), cols[2].padStart(10), cols[3].padStart(12), cols[4].padStart(14), r.errors ? `errors=${r.errors}` : "");
  ' "$json" "$before" "$after" "/api/$path"
done
