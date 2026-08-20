#!/usr/bin/env bash
# 远端：启动/重启 photo 业务服务（依赖已有 PG:6001 / Redis:6066）
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
mkdir -p logs run uploads www/h5 www/admin-ui

if [ -x "$ROOT/scripts/bootstrap.sh" ]; then
  bash "$ROOT/scripts/bootstrap.sh"
fi

# AI 运行时（gcc / Go 工具链 / onnxruntime 动态库 / 分割模型，幂等）
if [ -x "$ROOT/scripts/setup-ai-runtime.sh" ] || [ -f "$ROOT/scripts/setup-ai-runtime.sh" ]; then
  bash "$ROOT/scripts/setup-ai-runtime.sh" || echo "[warn] AI 运行时准备未全部成功，抠图能力可能降级"
fi

# photo-api 在服务器本机编译（onnxruntime_go 需要 CGO）；源码无变化且二进制存在则跳过
build_photo_api() {
  local src="$ROOT/src/photo-api"
  [ -d "$src" ] || { echo "[skip] 无 photo-api 源码包，沿用现有 bin/photo-api"; return 0; }
  if [ -x "$ROOT/bin/photo-api" ] && [ -z "$(find "$src" -name '*.go' -newer "$ROOT/bin/photo-api" 2>/dev/null | head -1)" ]; then
    echo "[skip] photo-api 已是最新"
    return 0
  fi
  local gobin
  gobin="$(command -v go || true)"
  [ -n "$gobin" ] || gobin="$ROOT/toolchain/go/bin/go"
  [ -x "$gobin" ] || { echo "[warn] 无 Go 工具链，沿用现有 bin/photo-api"; return 0; }
  echo "[build] photo-api (CGO) ..."
  (
    cd "$src"
    export CGO_ENABLED=1
    export GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"
    export GOFLAGS=-mod=mod
    export GOCACHE="$ROOT/.gocache"
    export GOPATH="$ROOT/.gopath"
    "$gobin" mod tidy
    "$gobin" build -trimpath -o "$ROOT/bin/photo-api.new" .
  )
  mv -f "$ROOT/bin/photo-api.new" "$ROOT/bin/photo-api"
  echo "[build] photo-api 完成"
}
build_photo_api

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
  echo "[start] $name pid=$(cat run/${name}.pid) conf=$conf"
}

start_one admin-api etc/admin-api.yaml
start_one photo-api etc/photo-api.yaml

if [ -f nginx/photo.conf ]; then
  sudo cp -f nginx/photo.conf /etc/nginx/conf.d/photo.conf
  sudo nginx -t
  sudo systemctl reload nginx || sudo nginx -s reload
  echo "[nginx] 3001=H5  9003=admin-ui"
fi

sleep 1
echo "---- listening ----"
ss -lntp 2>/dev/null | grep -E ':(3001|9001|9002|9003|6001|6066)\s' || true
echo "---- health ----"
curl -sS -m 3 -o /dev/null -w "admin-api=%{http_code}\n" http://127.0.0.1:9001/health || true
curl -sS -m 3 -o /dev/null -w "photo-api=%{http_code}\n" http://127.0.0.1:9002/health || true
curl -sS -m 3 -o /dev/null -w "h5=%{http_code}\n" http://127.0.0.1:3001/health || true
curl -sS -m 3 -o /dev/null -w "admin-ui=%{http_code}\n" http://127.0.0.1:9003/ || true
echo "[restart-all] done"
