#!/usr/bin/env bash
# 远端：准备 photo-api AI 运行时（onnxruntime 动态库 / 分割模型 / Go 工具链 / gcc）
# 幂等：已存在且校验通过则跳过。由 restart-all.sh 在启动前调用。
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

GO_VERSION="${GO_VERSION:-1.25.0}"
ORT_VERSION="${ORT_VERSION:-1.26.0}"
MODEL_URL="${MODEL_URL:-https://github.com/danielgatis/rembg/releases/download/v0.0.0/u2net_human_seg.onnx}"
MODEL_MIN_BYTES="${MODEL_MIN_BYTES:-100000000}"   # u2net_human_seg ≈ 176MB
GO_MIN_VERSION="1.22"

mkdir -p lib models assets toolchain logs run uploads

log(){ printf '[ai-runtime] %s\n' "$*"; }

# ---------- gcc（CGO 需要；photo-api 在服务器上编译） ----------
ensure_gcc(){
  if command -v gcc >/dev/null 2>&1; then return 0; fi
  log "安装 gcc/build-essential ..."
  sudo apt-get update -y
  sudo DEBIAN_FRONTEND=noninteractive apt-get install -y build-essential
}

# ---------- Go 工具链（本机 /opt/photo/toolchain/go，无 sudo；版本不符自动更换） ----------
ensure_go(){
  if command -v go >/dev/null 2>&1; then
    GO_BIN="$(command -v go)"; export GO_BIN; return 0
  fi
  if [ -x "toolchain/go/bin/go" ]; then
    if "toolchain/go/bin/go" version 2>/dev/null | grep -q "go${GO_VERSION}"; then
      GO_BIN="$ROOT/toolchain/go/bin/go"; export GO_BIN; return 0
    fi
    log "工具链版本不符（需要 go${GO_VERSION}），重新下载"
    rm -rf toolchain/go
  fi
  log "下载 Go ${GO_VERSION} ..."
  local tgz="toolchain/go${GO_VERSION}.linux-amd64.tar.gz"
  curl -fL --retry 3 -o "$tgz" "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" \
    || curl -fL --retry 3 -o "$tgz" "https://golang.google.cn/dl/go${GO_VERSION}.linux-amd64.tar.gz"
  tar -C toolchain -xzf "$tgz"
  rm -f "$tgz"
  GO_BIN="$ROOT/toolchain/go/bin/go"; export GO_BIN
  log "Go 就绪: $($GO_BIN version)"
}

# ---------- onnxruntime 动态库 ----------
ensure_ort(){
  if [ -f "lib/libonnxruntime.so" ]; then return 0; fi
  log "下载 onnxruntime ${ORT_VERSION} (linux-x64) ..."
  local tgz="lib/onnxruntime-linux-x64-${ORT_VERSION}.tgz"
  curl -fL --retry 3 -o "$tgz" \
    "https://github.com/microsoft/onnxruntime/releases/download/v${ORT_VERSION}/onnxruntime-linux-x64-${ORT_VERSION}.tgz"
  tar -C lib -xzf "$tgz" "onnxruntime-linux-x64-${ORT_VERSION}/lib"
  cp -f "lib/onnxruntime-linux-x64-${ORT_VERSION}/lib/libonnxruntime.so.${ORT_VERSION}" lib/libonnxruntime.so
  rm -rf "$tgz" "lib/onnxruntime-linux-x64-${ORT_VERSION}"
  log "onnxruntime 就绪: $(ls -lh lib/libonnxruntime.so | awk '{print $5}')"
}

# ---------- 人像分割模型 ----------
ensure_model(){
  local f="models/u2net_human_seg.onnx"
  if [ -f "$f" ] && [ "$(stat -c%s "$f" 2>/dev/null || echo 0)" -ge "$MODEL_MIN_BYTES" ]; then
    return 0
  fi
  log "下载分割模型 u2net_human_seg.onnx（约 176MB，耐心等待）..."
  curl -fL --retry 3 --retry-delay 5 -o "$f.part" "$MODEL_URL"
  local sz; sz="$(stat -c%s "$f.part" 2>/dev/null || echo 0)"
  if [ "$sz" -lt "$MODEL_MIN_BYTES" ]; then
    echo "[ai-runtime] 模型文件过小（${sz}B），下载可能失败" >&2
    rm -f "$f.part"
    return 1
  fi
  mv "$f.part" "$f"
  log "模型就绪: $(ls -lh "$f" | awk '{print $5}')"
}

ensure_gcc
ensure_go
ensure_ort
ensure_model || echo "[ai-runtime] 警告：模型未就绪，抠图类接口将返回 503（其余接口不受影响）"
log "done"
