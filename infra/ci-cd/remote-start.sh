#!/usr/bin/env bash
# 远端：启动/重启 superApp 业务进程 + 装 nginx 配置
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
mkdir -p logs run uploads www
chmod -R a+rX www nginx 2>/dev/null || true

if [ -f "$ROOT/etc/.infra.env" ]; then
  # shellcheck disable=SC1091
  set -a; source "$ROOT/etc/.infra.env"; set +a
fi

export LD_LIBRARY_PATH="$ROOT/lib:${LD_LIBRARY_PATH:-}"

# 可选：本机编译 photo-api（CGO）
if [ "${DEPLOY_PHOTO:-1}" = 1 ] && [ -d "$ROOT/src/photo-api" ]; then
  if [ -x "$ROOT/scripts/setup-ai-runtime.sh" ]; then
    bash "$ROOT/scripts/setup-ai-runtime.sh" || echo "[warn] AI 运行时未就绪，抠图将降级"
  fi
  if [ -d "$ROOT/src/photo-api/assets" ]; then
    mkdir -p "$ROOT/assets"
    cp -a "$ROOT/src/photo-api/assets/." "$ROOT/assets/" 2>/dev/null || true
  fi
  gobin="$(command -v go || true)"
  [ -n "$gobin" ] || gobin="$ROOT/toolchain/go/bin/go"
  if [ -x "$gobin" ]; then
    echo "[build] photo-api ..."
    (
      cd "$ROOT/src/photo-api"
      export CGO_ENABLED=1 GOPROXY="${GOPROXY:-https://goproxy.cn,direct}" GOSUMDB=off
      export GOCACHE="$ROOT/.gocache" GOPATH="$ROOT/.gopath" GOFLAGS=-mod=mod
      "$gobin" mod tidy
      "$gobin" build -trimpath -o "$ROOT/bin/photo-api.new" .
    )
    if [ -x "$ROOT/bin/photo-api.new" ]; then
      mv -f "$ROOT/bin/photo-api.new" "$ROOT/bin/photo-api"
      echo "[build] photo-api 完成"
    else
      echo "[warn] photo-api 编译失败，跳过启动"
    fi
  else
    echo "[skip] 无 Go，沿用现有 bin/photo-api"
  fi
fi

stop_one() {
  local name="$1"
  if [ -f "run/${name}.pid" ]; then
    local pid
    pid="$(cat "run/${name}.pid" 2>/dev/null || true)"
    if [ -n "${pid:-}" ] && kill -0 "$pid" 2>/dev/null; then
      kill "$pid" 2>/dev/null || true
      sleep 0.4
      kill -9 "$pid" 2>/dev/null || true
    fi
    rm -f "run/${name}.pid"
  fi
  pkill -f "$ROOT/bin/${name}" 2>/dev/null || true
}

start_one() {
  local name="$1"
  local conf="$2"
  stop_one "$name"
  if [ ! -x "bin/$name" ]; then
    echo "[skip] missing bin/$name"
    return 0
  fi
  if [ ! -f "$conf" ]; then
    echo "[skip] missing $conf"
    return 0
  fi
  nohup "bin/$name" -f "$conf" >>"logs/${name}.log" 2>&1 &
  echo $! >"run/${name}.pid"
  echo "[start] $name pid=$(cat run/${name}.pid)"
}

# payment-center 要在 admin-api 之前起（admin-api 配了 Payment.CenterURL 时会调它）；
# auth-center 要在各 App api 之前起（health-recorder 登录经它签发）；
# notification-center 要在 photo-api/auth-center 之前起（生产短信验证码经它送达）
start_one payment-center   etc/payment-center.yaml
start_one auth-center      etc/auth-center.yaml
start_one notification-center etc/notification-center.yaml
start_one admin-api        etc/admin-api.yaml
start_one photo-api        etc/photo-api.yaml
start_one incense-wish     etc/incense-wish.yaml
start_one health-recorder  etc/health-recorder.yaml
start_one spin-decide      etc/spin-decide.yaml
start_one gibberish-gen    etc/gibberish-gen.yaml
start_one zodiac-fortune   etc/zodiac-fortune.yaml

if [ -f nginx/superapp.conf ]; then
  sudo cp -f nginx/superapp.conf /etc/nginx/sites-available/superapp.conf
  sudo ln -sfn /etc/nginx/sites-available/superapp.conf /etc/nginx/sites-enabled/superapp.conf
  sudo rm -f /etc/nginx/sites-enabled/default
  sudo nginx -t
  sudo systemctl reload nginx || sudo nginx -s reload
  echo "[nginx] reloaded"
fi

sleep 2
if command -v psql >/dev/null 2>&1 && [ -f "$ROOT/etc/h5-urls.sql" ]; then
  export PGPASSWORD="${PG_PASSWORD:-}"
  psql -h "${PG_HOST:-127.0.0.1}" -p "${PG_PORT:-5432}" -U "${PG_USER:-jishijipu_admin}" -d "${PG_DB_ADMIN:-jishijipu_admin}" \
    -f "$ROOT/etc/h5-urls.sql" || true
fi

sleep 1
echo "---- health ----"
for u in \
  http://127.0.0.1:9001/health \
  http://127.0.0.1:9002/health \
  http://127.0.0.1:9003/health \
  http://127.0.0.1:9004/health \
  http://127.0.0.1:9006/health \
  http://127.0.0.1:9010/health \
  http://127.0.0.1:9011/health \
  http://127.0.0.1:9012/health \
  http://127.0.0.1:9013/health \
  http://127.0.0.1:9014/health
do
  curl -sS -m 3 -o /dev/null -w "%{url} %{http_code}\n" "$u" || echo "$u fail"
done
echo "[restart-all] done"
