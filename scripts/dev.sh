#!/usr/bin/env bash
# superApp 本地一键启停脚本
#
# 默认只拉「日常可联调」的核心链路（业务已在用）：
#   admin-api :9001  |  photo-api :9002
#   admin-ui  :5174  |  client-uniapp H5 :3001
#
# 平台中心（auth/payment/storage/notification）和 ai-engine 目前大多还没接进
# 业务服务，用 --with-platform / --with-ai 或 profile=all 显式打开。
#
# 用法:
#   ./scripts/dev.sh                 # 等同 start core
#   ./scripts/dev.sh start [core|ai|platform|all]
#   ./scripts/dev.sh stop
#   ./scripts/dev.sh restart [profile]
#   ./scripts/dev.sh status
#   ./scripts/dev.sh doctor          # 只检查依赖，不启动
#
# 环境变量（可选）:
#   PG_HOST PG_PORT REDIS_HOST REDIS_PORT
#   SKIP_DEPS=1          跳过 npm/pnpm install
#   SKIP_INFRA_CHECK=1   跳过 PG/Redis 探测
#   WITH_DOCKER_INFRA=1  PG/Redis 不可达时用 docker 拉起（端口对齐本地 yaml）

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DEV_DIR="$ROOT/.dev"
RUN_DIR="$DEV_DIR/run"
LOG_DIR="$DEV_DIR/logs"
BIN_DIR="$DEV_DIR/bin"

: "${PG_HOST:=127.0.0.1}"
: "${PG_PORT:=5432}"
: "${REDIS_HOST:=127.0.0.1}"
: "${REDIS_PORT:=6379}"
: "${SKIP_DEPS:=0}"
: "${SKIP_INFRA_CHECK:=0}"
: "${WITH_DOCKER_INFRA:=0}"
: "${GOPROXY:=https://goproxy.cn,direct}"
# 国内环境 sum.golang.org 经常不通，默认关掉校验（可用 GOSUMDB=sum.golang.google.cn 覆盖）
: "${GOSUMDB:=off}"
export GOPROXY GOSUMDB
# 若本机有常见本地代理端口，自动挂上（不影响已手动设置的代理）
if [ -z "${https_proxy:-}${HTTPS_PROXY:-}" ] && command -v nc >/dev/null 2>&1; then
  if nc -z 127.0.0.1 7890 2>/dev/null; then
    export http_proxy=http://127.0.0.1:7890
    export https_proxy=http://127.0.0.1:7890
    export HTTP_PROXY="$http_proxy" HTTPS_PROXY="$https_proxy"
  fi
fi
# 优先用用户真实模块缓存，避免落进沙盒临时目录
export GOPATH="${GOPATH:-$HOME/go}"
export GOMODCACHE="${GOMODCACHE:-$GOPATH/pkg/mod}"

mkdir -p "$RUN_DIR" "$LOG_DIR" "$BIN_DIR"

# ---------- 工具 ----------

log()  { printf '[dev] %s\n' "$*"; }
warn() { printf '[dev][warn] %s\n' "$*" >&2; }
die()  { printf '[dev][error] %s\n' "$*" >&2; exit 1; }

need_cmd() {
  command -v "$1" >/dev/null 2>&1 || die "缺少命令: $1"
}

port_listen() {
  local port="$1"
  if command -v lsof >/dev/null 2>&1; then
    lsof -nP -iTCP:"$port" -sTCP:LISTEN >/dev/null 2>&1
  else
    (echo >"/dev/tcp/127.0.0.1/${port}") >/dev/null 2>&1
  fi
}

tcp_ok() {
  local host="$1" port="$2"
  if command -v nc >/dev/null 2>&1; then
    nc -z -w 2 "$host" "$port" >/dev/null 2>&1
  else
    (echo >"/dev/tcp/${host}/${port}") >/dev/null 2>&1
  fi
}

wait_http() {
  local url="$1" name="$2" retries="${3:-30}"
  local i
  for ((i = 1; i <= retries; i++)); do
    if curl -fsS -m 2 -o /dev/null "$url" 2>/dev/null; then
      log "就绪 $name  $url"
      return 0
    fi
    sleep 0.5
  done
  warn "$name 启动超时（仍在跑的话看日志: $LOG_DIR/${name}.log）"
  return 1
}

pid_alive() {
  local pid="$1"
  [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null
}

stop_named() {
  local name="$1"
  local pidfile="$RUN_DIR/${name}.pid"
  if [ -f "$pidfile" ]; then
    local pid
    pid="$(cat "$pidfile" 2>/dev/null || true)"
    if pid_alive "${pid:-}"; then
      log "停止 $name pid=$pid"
      kill "$pid" 2>/dev/null || true
      local i
      for ((i = 0; i < 20; i++)); do
        pid_alive "$pid" || break
        sleep 0.2
      done
      pid_alive "$pid" && kill -9 "$pid" 2>/dev/null || true
    fi
    rm -f "$pidfile"
  fi
}

start_bg() {
  # start_bg <name> <workdir> <command...>
  # 新建会话脱离当前终端进程组，避免脚本/会话结束时子进程被一并杀掉
  local name="$1" workdir="$2"
  shift 2
  stop_named "$name"
  local pidfile="$RUN_DIR/${name}.pid"
  local logfile="$LOG_DIR/${name}.log"
  (
    cd "$workdir"
    # Python start_new_session=True ≈ setsid，macOS 无 setsid 命令也能用
    python3 - "$pidfile" "$logfile" "$@" <<'PY'
import os, sys, subprocess
pidfile, logfile, *cmd = sys.argv[1:]
with open(logfile, "a", encoding="utf-8") as log, open(os.devnull, "rb") as devnull:
    p = subprocess.Popen(
        cmd,
        stdin=devnull,
        stdout=log,
        stderr=subprocess.STDOUT,
        start_new_session=True,
        close_fds=True,
    )
with open(pidfile, "w", encoding="utf-8") as f:
    f.write(str(p.pid))
PY
  )
  log "启动 $name  pid=$(cat "$pidfile")  log=$logfile"
}

# ---------- doctor ----------

doctor() {
  log "ROOT=$ROOT"
  local ok=1

  if command -v go >/dev/null 2>&1; then
    log "OK  go  $(go version 2>/dev/null)"
  else
    warn "缺  go"; ok=0
  fi
  for c in node npm curl; do
    if command -v "$c" >/dev/null 2>&1; then
      log "OK  $c  $($c --version 2>/dev/null | head -1)"
    else
      warn "缺  $c"
      ok=0
    fi
  done
  if command -v pnpm >/dev/null 2>&1; then
    log "OK  pnpm  $(pnpm --version)"
  else
    warn "缺  pnpm（admin-ui 需要；可用: npm i -g pnpm）"
    ok=0
  fi
  if command -v python3 >/dev/null 2>&1; then
    log "OK  python3  $(python3 --version 2>/dev/null)"
  else
    warn "缺  python3（仅 --with-ai / profile=ai|all 需要）"
  fi
  if command -v docker >/dev/null 2>&1; then
    log "OK  docker  $(docker --version 2>/dev/null | head -1)"
  else
    warn "无 docker（WITH_DOCKER_INFRA=1 不可用）"
  fi

  if tcp_ok "$PG_HOST" "$PG_PORT"; then
    log "OK  PostgreSQL  ${PG_HOST}:${PG_PORT}"
  else
    warn "PostgreSQL 不可达  ${PG_HOST}:${PG_PORT}（admin-api/photo-api 等 yaml 默认这个地址）"
    ok=0
  fi
  if tcp_ok "$REDIS_HOST" "$REDIS_PORT"; then
    log "OK  Redis  ${REDIS_HOST}:${REDIS_PORT}"
  else
    warn "Redis 不可达  ${REDIS_HOST}:${REDIS_PORT}（admin-api 需要）"
    ok=0
  fi

  log "端口规划:"
  cat <<EOF
    9001  admin-api
    9002  photo-api
    9010  incense-wish api
    9011  health-recorder api
    9012  spin-decide api
    9013  gibberish-gen api
    9014  zodiac-fortune api
    9003  auth-center          (opt)
    9004  payment-center       (opt)
    9005  storage-center       (opt)
    9006  notification-center  (opt)
    8001  ai-engine            (opt)
    5174  admin-ui
    3001  photo-idphoto H5
    3010  incense-wish H5
    3020  health-recorder H5
    3030  spin-decide H5
    3040  gibberish-gen H5
    3050  zodiac-fortune H5
    9000  MinIO                (仅 storage-center 需要)
EOF

  [ "$ok" = 1 ] && log "doctor 通过" || warn "doctor 有缺口，按上面提示补齐后再 start"
  return 0
}

# ---------- infra ----------

ensure_infra() {
  [ "$SKIP_INFRA_CHECK" = 1 ] && { log "跳过 PG/Redis 探测"; return 0; }

  local need_pg=0 need_redis=0
  tcp_ok "$PG_HOST" "$PG_PORT" || need_pg=1
  tcp_ok "$REDIS_HOST" "$REDIS_PORT" || need_redis=1

  if [ "$need_pg" = 0 ] && [ "$need_redis" = 0 ]; then
    log "PG/Redis 已就绪"
    return 0
  fi

  if [ "$WITH_DOCKER_INFRA" != 1 ]; then
    [ "$need_pg" = 1 ] && warn "PostgreSQL ${PG_HOST}:${PG_PORT} 不可达"
    [ "$need_redis" = 1 ] && warn "Redis ${REDIS_HOST}:${REDIS_PORT} 不可达"
    die "请先启动 PG/Redis，或设置 WITH_DOCKER_INFRA=1 让脚本用 docker 拉起"
  fi

  need_cmd docker
  if [ "$need_pg" = 1 ]; then
    if docker ps -a --format '{{.Names}}' | grep -qx 'superapp-pg'; then
      docker start superapp-pg >/dev/null
    else
      log "docker 启动 PostgreSQL → ${PG_PORT}"
      docker run -d --name superapp-pg \
        -e POSTGRES_USER=jishijipu_admin \
        -e POSTGRES_PASSWORD=jishijipu_admin \
        -e POSTGRES_DB=jishijipu_admin \
        -p "${PG_PORT}:5432" \
        postgres:16 >/dev/null
    fi
  fi
  if [ "$need_redis" = 1 ]; then
    if docker ps -a --format '{{.Names}}' | grep -qx 'superapp-redis'; then
      docker start superapp-redis >/dev/null
    else
      log "docker 启动 Redis → ${REDIS_PORT}"
      docker run -d --name superapp-redis -p "${REDIS_PORT}:6379" redis:7 >/dev/null
    fi
  fi

  local i
  for ((i = 1; i <= 40; i++)); do
    tcp_ok "$PG_HOST" "$PG_PORT" && tcp_ok "$REDIS_HOST" "$REDIS_PORT" && break
    sleep 0.5
  done
  tcp_ok "$PG_HOST" "$PG_PORT" || die "PostgreSQL 仍未就绪"
  tcp_ok "$REDIS_HOST" "$REDIS_PORT" || die "Redis 仍未就绪"
  log "docker infra 就绪"
}

# ---------- build / deps ----------

ensure_frontend_deps() {
  [ "$SKIP_DEPS" = 1 ] && return 0
  local dir="$1" manager="$2"
  if [ -d "$dir/node_modules" ]; then
    return 0
  fi
  log "安装依赖: $dir ($manager)"
  (
    cd "$dir"
    if [ "$manager" = pnpm ]; then
      need_cmd pnpm
      pnpm install
    else
      need_cmd npm
      npm install
    fi
  )
}

build_go_svc() {
  # build_go_svc <name> <dir> [extra go build args...]
  local name="$1" dir="$2"
  shift 2
  need_cmd go
  log "编译 $name ..."
  (
    cd "$dir"
    export GOPROXY
    # photo-api 需要 CGO（onnxruntime）；其它服务默认也开着无害
    export CGO_ENABLED="${CGO_ENABLED:-1}"
    go build -o "$BIN_DIR/$name" "$@" .
  )
}

# ---------- services ----------

start_admin_api() {
  build_go_svc admin-api "$ROOT/platform-core/admin-console/admin-api"
  start_bg admin-api "$ROOT/platform-core/admin-console/admin-api" \
    "$BIN_DIR/admin-api" -f etc/admin-api.yaml
  wait_http "http://127.0.0.1:9001/health" admin-api || true
}

start_photo_api() {
  build_go_svc photo-api "$ROOT/apps/photo-idphoto/api"
  mkdir -p "$ROOT/apps/photo-idphoto/api/uploads"
  start_bg photo-api "$ROOT/apps/photo-idphoto/api" \
    "$BIN_DIR/photo-api" -f etc/photo-api.yaml
  wait_http "http://127.0.0.1:9002/health" photo-api || true
}

start_admin_ui() {
  need_cmd pnpm
  ensure_frontend_deps "$ROOT/platform-core/admin-console/admin-ui" pnpm
  # 显式绑 127.0.0.1，避免只听 ::1 导致 127.0.0.1 探活失败
  start_bg admin-ui "$ROOT/platform-core/admin-console/admin-ui" \
    pnpm exec vite --host 127.0.0.1 --port 5174
  wait_http "http://127.0.0.1:5174/" admin-ui 60 || true
}

start_uniapp() {
  need_cmd npm
  ensure_frontend_deps "$ROOT/apps/photo-idphoto/client-uniapp" npm
  start_bg uniapp-h5 "$ROOT/apps/photo-idphoto/client-uniapp" npm run dev:h5
  wait_http "http://127.0.0.1:3001/" uniapp-h5 90 || true
}

start_incense_api() {
  build_go_svc incense-wish "$ROOT/apps/incense-wish/api"
  start_bg incense-wish "$ROOT/apps/incense-wish/api" \
    "$BIN_DIR/incense-wish" -f etc/incense-wish.yaml
  wait_http "http://127.0.0.1:9010/health" incense-wish || true
}

start_incense_h5() {
  need_cmd npm
  ensure_frontend_deps "$ROOT/apps/incense-wish/client-uniapp" npm
  start_bg incense-h5 "$ROOT/apps/incense-wish/client-uniapp" \
    npm run dev:h5 -- --port 3010 --host 127.0.0.1
  wait_http "http://127.0.0.1:3010/" incense-h5 90 || true
}

start_health_api() {
  build_go_svc health-recorder "$ROOT/apps/health-recorder/api"
  start_bg health-recorder "$ROOT/apps/health-recorder/api" \
    "$BIN_DIR/health-recorder" -f etc/health-recorder.yaml
  wait_http "http://127.0.0.1:9011/health" health-recorder || true
}

start_health_h5() {
  need_cmd npm
  ensure_frontend_deps "$ROOT/apps/health-recorder/client-uniapp" npm
  start_bg health-h5 "$ROOT/apps/health-recorder/client-uniapp" \
    npm run dev:h5 -- --port 3020 --host 127.0.0.1
  wait_http "http://127.0.0.1:3020/" health-h5 90 || true
}

start_spin_api() {
  build_go_svc spin-decide "$ROOT/apps/spin-decide/api"
  start_bg spin-decide "$ROOT/apps/spin-decide/api" \
    "$BIN_DIR/spin-decide" -f etc/spin-decide.yaml
  wait_http "http://127.0.0.1:9012/health" spin-decide || true
}

start_spin_h5() {
  need_cmd npm
  ensure_frontend_deps "$ROOT/apps/spin-decide/client-uniapp" npm
  start_bg spin-h5 "$ROOT/apps/spin-decide/client-uniapp" \
    npm run dev:h5 -- --port 3030 --host 127.0.0.1
  wait_http "http://127.0.0.1:3030/" spin-h5 90 || true
}

start_gibberish_api() {
  build_go_svc gibberish-gen "$ROOT/apps/gibberish-gen/api"
  start_bg gibberish-gen "$ROOT/apps/gibberish-gen/api" \
    "$BIN_DIR/gibberish-gen" -f etc/gibberish-gen.yaml
  wait_http "http://127.0.0.1:9013/health" gibberish-gen || true
}

start_gibberish_h5() {
  need_cmd npm
  ensure_frontend_deps "$ROOT/apps/gibberish-gen/client-uniapp" npm
  start_bg gibberish-h5 "$ROOT/apps/gibberish-gen/client-uniapp" \
    npm run dev:h5 -- --port 3040 --host 127.0.0.1
  wait_http "http://127.0.0.1:3040/" gibberish-h5 90 || true
}

start_zodiac_api() {
  build_go_svc zodiac-fortune "$ROOT/apps/zodiac-fortune/api"
  start_bg zodiac-fortune "$ROOT/apps/zodiac-fortune/api" \
    "$BIN_DIR/zodiac-fortune" -f etc/zodiac-fortune.yaml
  wait_http "http://127.0.0.1:9014/health" zodiac-fortune || true
}

start_zodiac_h5() {
  need_cmd npm
  ensure_frontend_deps "$ROOT/apps/zodiac-fortune/client-uniapp" npm
  start_bg zodiac-h5 "$ROOT/apps/zodiac-fortune/client-uniapp" \
    npm run dev:h5 -- --port 3050 --host 127.0.0.1
  wait_http "http://127.0.0.1:3050/" zodiac-h5 90 || true
}

start_ai_engine() {
  local dir="$ROOT/platform-core/ai-engine"
  need_cmd python3
  if [ ! -d "$dir/.venv" ]; then
    log "创建 ai-engine venv ..."
    python3 -m venv "$dir/.venv"
    # shellcheck disable=SC1091
    source "$dir/.venv/bin/activate"
    pip install -r "$dir/requirements.txt"
  fi
  start_bg ai-engine "$dir" \
    "$dir/.venv/bin/uvicorn" app.main:app --host 127.0.0.1 --port 8001 --workers 1
  wait_http "http://127.0.0.1:8001/internal/v1/health" ai-engine || true
}

start_auth_center() {
  build_go_svc auth-center "$ROOT/platform-core/auth-center"
  start_bg auth-center "$ROOT/platform-core/auth-center" \
    "$BIN_DIR/auth-center" -f etc/auth-center.yaml
  wait_http "http://127.0.0.1:9003/health" auth-center || true
}

start_payment_center() {
  build_go_svc payment-center "$ROOT/platform-core/payment-center"
  start_bg payment-center "$ROOT/platform-core/payment-center" \
    "$BIN_DIR/payment-center" -f etc/payment-center.yaml
  wait_http "http://127.0.0.1:9004/health" payment-center || true
}

start_storage_center() {
  if ! tcp_ok 127.0.0.1 9000; then
    warn "MinIO 127.0.0.1:9000 不可达；storage-center 仍会启动，但上传/下载会失败"
    warn "示例: docker run -d --name superapp-minio -p 9000:9000 -p 9007:9001 \\"
    warn "  -e MINIO_ROOT_USER=minioadmin -e MINIO_ROOT_PASSWORD=minioadmin \\"
    warn "  minio/minio server /data --console-address :9001"
  fi
  build_go_svc storage-center "$ROOT/platform-core/storage-center"
  start_bg storage-center "$ROOT/platform-core/storage-center" \
    "$BIN_DIR/storage-center" -f etc/storage-center.yaml
  wait_http "http://127.0.0.1:9005/health" storage-center || true
}

start_notification_center() {
  build_go_svc notification-center "$ROOT/platform-core/notification-center"
  start_bg notification-center "$ROOT/platform-core/notification-center" \
    "$BIN_DIR/notification-center" -f etc/notification-center.yaml
  wait_http "http://127.0.0.1:9006/health" notification-center || true
}

# ---------- profiles ----------

start_profile() {
  local profile="${1:-core}"
  case "$profile" in
    core|ai|platform|all) ;;
    *) die "未知 profile: $profile（可用: core|ai|platform|all）" ;;
  esac

  log "profile=$profile"
  ensure_infra

  # 核心（业务已在用，P0 验收链路）
  start_admin_api
  start_photo_api
  start_admin_ui
  start_uniapp

  # 第二个 App：上柱香许愿助手
  start_incense_api
  start_incense_h5
  start_health_api
  start_health_h5
  start_spin_api
  start_spin_h5
  start_gibberish_api
  start_gibberish_h5
  start_zodiac_api
  start_zodiac_h5

  if [ "$profile" = ai ] || [ "$profile" = all ]; then
    start_ai_engine
  fi

  if [ "$profile" = platform ] || [ "$profile" = all ]; then
    warn "平台中心尚未接入 photo-api/admin-api；仅用于单独联调/验证编译"
    start_auth_center
    start_payment_center
    start_storage_center
    start_notification_center
  fi

  echo
  status
  cat <<EOF

[dev] 访问入口
  admin-ui       http://127.0.0.1:5174/
  uniapp H5      http://127.0.0.1:3001/
  admin-api      http://127.0.0.1:9001/health
  photo-api      http://127.0.0.1:9002/health
  incense-wish   http://127.0.0.1:9010/health
  incense H5     http://127.0.0.1:3010/
  health-recorder http://127.0.0.1:9011/health
  health H5      http://127.0.0.1:3020/
  spin-decide    http://127.0.0.1:9012/health
  spin H5        http://127.0.0.1:3030/
  gibberish-gen  http://127.0.0.1:9013/health
  gibberish H5   http://127.0.0.1:3040/
  zodiac-fortune http://127.0.0.1:9014/health
  zodiac H5      http://127.0.0.1:3050/
  登录验证码     任意手机号 + 123456（见各服务 etc/*.yaml Dev.SmsCode）

  日志目录       $LOG_DIR
  停止全部       $ROOT/scripts/dev.sh stop
EOF
}

stop_all() {
  local name
  for name in \
    incense-h5 health-h5 spin-h5 gibberish-h5 zodiac-h5 uniapp-h5 admin-ui \
    incense-wish health-recorder spin-decide gibberish-gen zodiac-fortune photo-api admin-api \
    ai-engine \
    auth-center payment-center storage-center notification-center
  do
    stop_named "$name"
  done
  log "全部已停止"
}

status_one() {
  local name="$1" url="${2:-}"
  local pidfile="$RUN_DIR/${name}.pid"
  local pid="" state="stopped"
  if [ -f "$pidfile" ]; then
    pid="$(cat "$pidfile" 2>/dev/null || true)"
    if pid_alive "${pid:-}"; then
      state="running"
    else
      state="dead"
    fi
  fi
  local http=""
  if [ -n "$url" ] && [ "$state" = running ]; then
    if curl -fsS -m 2 -o /dev/null "$url" 2>/dev/null; then
      http=" ok"
    else
      http=" (http fail)"
    fi
  fi
  printf '  %-22s %-8s %s%s\n' "$name" "$state" "${pid:+pid=$pid}" "$http"
}

status() {
  log "状态 ($RUN_DIR)"
  status_one admin-api            http://127.0.0.1:9001/health
  status_one photo-api            http://127.0.0.1:9002/health
  status_one admin-ui             http://127.0.0.1:5174/
  status_one uniapp-h5            http://127.0.0.1:3001/
  status_one incense-wish         http://127.0.0.1:9010/health
  status_one incense-h5           http://127.0.0.1:3010/
  status_one health-recorder      http://127.0.0.1:9011/health
  status_one health-h5            http://127.0.0.1:3020/
  status_one spin-decide          http://127.0.0.1:9012/health
  status_one spin-h5              http://127.0.0.1:3030/
  status_one gibberish-gen        http://127.0.0.1:9013/health
  status_one gibberish-h5         http://127.0.0.1:3040/
  status_one zodiac-fortune       http://127.0.0.1:9014/health
  status_one zodiac-h5            http://127.0.0.1:3050/
  status_one ai-engine            http://127.0.0.1:8001/internal/v1/health
  status_one auth-center          http://127.0.0.1:9003/health
  status_one payment-center       http://127.0.0.1:9004/health
  status_one storage-center       http://127.0.0.1:9005/health
  status_one notification-center  http://127.0.0.1:9006/health
}

usage() {
  sed -n '2,24p' "$0" | sed 's/^# \{0,1\}//'
}

# ---------- main ----------

# 兼容: ./scripts/dev.sh | start [profile] | all | --with-ai | stop | status | doctor
raw="${1:-start}"
case "$raw" in
  core|ai|platform|all|--with-ai|--with-platform|--all)
    cmd="start"
    ;;
  *)
    cmd="$raw"
    shift || true
    ;;
esac

PROFILE="core"
while [ $# -gt 0 ]; do
  case "$1" in
    core|ai|platform|all) PROFILE="$1" ;;
    --with-ai) PROFILE="ai" ;;
    --with-platform) PROFILE="platform" ;;
    --all) PROFILE="all" ;;
    -h|--help) usage; exit 0 ;;
    *) die "未知参数: $1" ;;
  esac
  shift
done

# ./scripts/dev.sh all 这种写法：第一个 token 本身就是 profile
case "$raw" in
  core|ai|platform|all) PROFILE="$raw" ;;
  --with-ai) PROFILE="ai" ;;
  --with-platform) PROFILE="platform" ;;
  --all) PROFILE="all" ;;
esac

case "$cmd" in
  start|"")
    start_profile "$PROFILE"
    ;;
  stop|down)
    stop_all
    ;;
  restart)
    stop_all
    start_profile "$PROFILE"
    ;;
  status|ps)
    status
    ;;
  doctor|check)
    doctor
    ;;
  help|-h|--help)
    usage
    ;;
  *)
    die "未知命令: $cmd（start|stop|restart|status|doctor）"
    ;;
esac
