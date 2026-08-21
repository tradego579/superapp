#!/usr/bin/env bash
# superApp 生产部署：本机交叉编译 + rsync 到服务器 + 远端启动
#
#   ./scripts/setup-ssh.sh     # 首次免密
#   ./scripts/deploy.sh        # 全量（bootstrap + build + upload + start）
#   ./scripts/deploy.sh build
#   ./scripts/deploy.sh upload
#   ./scripts/deploy.sh start
#   ./scripts/deploy.sh status
#   ./scripts/deploy.sh pack-apk     # UniApp 云打包 APK（需本机 HBuilderX 已登录）
#   ./scripts/deploy.sh upload-download  # 只同步 /download 页与 APK
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
ENV_FILE="${DEPLOY_ENV_FILE:-$ROOT/infra/deploy.env}"
[ -f "$ENV_FILE" ] || { echo "缺少 $ENV_FILE"; exit 1; }
# shellcheck disable=SC1090
set -a; source "$ENV_FILE"; source "$ROOT/infra/apps.sh"; set +a

: "${DEPLOY_HOST:?}"
: "${DEPLOY_USER:=ubuntu}"
: "${DEPLOY_PORT:=22}"
: "${DEPLOY_PATH:=/opt/superapp}"
: "${PUBLIC_HOST:=$DEPLOY_HOST}"
: "${PUBLIC_SCHEME:=http}"
: "${DIST_DIR:=dist/superapp}"
: "${GOOS:=linux}"
: "${GOARCH:=amd64}"
SSH_KEY="${SSH_KEY/#\~/$HOME}"
SSH_OPTS="${SSH_OPTS:--o StrictHostKeyChecking=accept-new -o BatchMode=yes -o IdentitiesOnly=yes}"
DIST="$ROOT/$DIST_DIR"
PUBLIC="${PUBLIC_SCHEME}://${PUBLIC_HOST}"

log(){ printf '[deploy] %s\n' "$*"; }
die(){ printf '[deploy] ERROR %s\n' "$*" >&2; exit 1; }

ssh_cmd() {
  ssh -i "$SSH_KEY" -p "$DEPLOY_PORT" $SSH_OPTS "${DEPLOY_USER}@${DEPLOY_HOST}" "$@"
}
rsync_to() {
  local src="$1" dest="$2"
  rsync -az --delete -e "ssh -i $SSH_KEY -p $DEPLOY_PORT $SSH_OPTS" "$src" "${DEPLOY_USER}@${DEPLOY_HOST}:${dest}"
}

ds() {
  printf 'host=%s port=%s user=%s password=%s dbname=%s sslmode=disable' \
    "${PG_HOST:-127.0.0.1}" "${PG_PORT:-5432}" "${PG_USER}" "${PG_PASSWORD}" "$1"
}

write_yamls() {
  local etc="$DIST/etc"
  local admin_pass="${ADMIN_BOOTSTRAP_PASSWORD:-}"
  if [[ -z "$admin_pass" || "$admin_pass" == "123456" ]]; then
    die "请在 infra/deploy.env 设置 ADMIN_BOOTSTRAP_PASSWORD（不能为空或 123456）"
  fi
  mkdir -p "$etc"

  # 短信通道：阿里云四件套配齐才启用。没配齐时 notification-center 落 mock 且
  # photo-api 不写 Notify 配置——宁可让发短信接口明确 503，也不能走 mock
  # 静默"发送成功"但用户收不到验证码。
  local sms_channel=mock notify_block=""
  if [[ -n "${ALIYUN_SMS_AK:-}" && -n "${ALIYUN_SMS_SK:-}" && -n "${ALIYUN_SMS_SIGN:-}" && -n "${ALIYUN_SMS_TEMPLATE:-}" ]]; then
    sms_channel=aliyun
    notify_block="Notify:\n  BaseURL: http://127.0.0.1:9006"
  else
    log "WARN 未配置 ALIYUN_SMS_*，短信验证码通道不启用（photo-api 发短信将返回 503）"
  fi

  cat > "$etc/.infra.env" <<EOF
PG_HOST=${PG_HOST:-127.0.0.1}
PG_PORT=${PG_PORT:-5432}
PG_USER=${PG_USER}
PG_PASSWORD=${PG_PASSWORD}
PG_DB_ADMIN=${PG_DB_ADMIN:-jishijipu_admin}
PG_DB_PHOTO=${PG_DB_PHOTO:-photo}
REDIS_HOST=${REDIS_HOST:-127.0.0.1}
REDIS_PORT=${REDIS_PORT:-6379}
REDIS_PASS=${REDIS_PASS:-}
PUBLIC_HOST=${PUBLIC_HOST}
PUBLIC_SCHEME=${PUBLIC_SCHEME}
DEPLOY_PHOTO=${DEPLOY_PHOTO:-1}
GOPROXY=${GOPROXY:-https://goproxy.cn,direct}
EOF

  cat > "$etc/admin-api.yaml" <<EOF
Name: admin-api
Host: 127.0.0.1
Port: 9001
Timeout: 30000
CpuThreshold: 0
DB:
  DataSource: "$(ds "${PG_DB_ADMIN:-jishijipu_admin}")"
PhotoDB:
  DataSource: "$(ds "${PG_DB_PHOTO:-photo}")"
Redis:
  Host: ${REDIS_HOST:-127.0.0.1}:${REDIS_PORT:-6379}
  Type: node
  Pass: "${REDIS_PASS:-}"
Auth:
  AccessSecret: ${ADMIN_JWT_SECRET}
  AccessExpire: 86400
  AllowDefaultPassword: false
  BootstrapPassword: "${ADMIN_BOOTSTRAP_PASSWORD}"
Storage:
  Provider: local
  LocalPath: ./uploads
  MinioEndpoint: 127.0.0.1:9000
  MinioAccessKey: ""
  MinioSecretKey: ""
  MinioBucket: jishijipu-admin
  MinioUseSSL: false
  OSSAccessKey: ""
  OSSSecretKey: ""
  OSSEndpoint: ""
  OSSBucket: ""
Payment:
  DefaultChannel: baofu
  TaxRate: 0.06
  # 支付边界开关：非空时 admin-api 的创建支付/查询/回调验签经 HTTP 走
  # payment-center（9004），空 = 进程内 local 模式（回滚路径）。
  # 生产切换前务必先用沙箱凭证实测，见 infra/deploy.env.example 的 PAYMENT_CENTER_URL
  CenterURL: "${PAYMENT_CENTER_URL:-}"
  Baofu:
    Enabled: true
    Sandbox: true
    MemberId: ""
    TerminalId: ""
    Version: "4.0.0.0"
    GatewayURL: "https://vgw.baofoo.com/cutpayment/protocol/backTransRequest"
    NotifyURL: "${PUBLIC}/admin-api/v1/pay/baofu/notify"
    MerchantPrivateKeyPath: ""
    BaofuPublicKeyPath: ""
  Alipay:
    Enabled: true
    Sandbox: true
    AppId: ""
    NotifyURL: "${PUBLIC}/api/v1/pay/notify/alipay"
    ReturnURL: "${PUBLIC}/a/photo/pay/return"
    QuitURL: "${PUBLIC}/a/photo/"
    ProductCode: QUICK_WAP_WAY
Log:
  Level: info
  Mode: file
  Path: logs
EOF

  # payment-center：支付能力单源（shared-libs/go/pkg-payment），DB 指向 admin 库
  # 从 pay_channels 表动态加载渠道配置（与 admin-api 读同一张表）。
  # 注意：静态 Payment 段的密钥字段保持空，真实密钥全部来自 pay_channels 表。
  cat > "$etc/payment-center.yaml" <<EOF
Name: payment-center
Host: 127.0.0.1
Port: 9004
Timeout: 30000
DB:
  DataSource: "$(ds "${PG_DB_ADMIN:-jishijipu_admin}")"
Payment:
  DefaultChannel: baofu
  TaxRate: 0.06
  Baofu:
    Enabled: true
    Sandbox: true
    MemberId: ""
    TerminalId: ""
    Version: "4.0.0.0"
    GatewayURL: "https://vgw.baofoo.com/cutpayment/protocol/backTransRequest"
    NotifyURL: "${PUBLIC}/admin-api/v1/pay/baofu/notify"
    MerchantPrivateKeyPath: ""
    BaofuPublicKeyPath: ""
  Alipay:
    Enabled: true
    Sandbox: true
    AppId: ""
    NotifyURL: "${PUBLIC}/api/v1/pay/notify/alipay"
    ReturnURL: "${PUBLIC}/a/photo/pay/return"
    QuitURL: "${PUBLIC}/a/photo/"
    ProductCode: QUICK_WAP_WAY
Log:
  Level: info
  Mode: file
  Path: logs
EOF

  # auth-center：统一登录签发中心（health-recorder 已接入）。AccessSecret 与
  # 各 App api 的 Auth.AccessSecret 必须是同一个值（App 本地验签）。
  # Dev.SmsCode 生产必须为空：发码经 notification-center 送达。
  cat > "$etc/auth-center.yaml" <<EOF
Name: auth-center
Host: 127.0.0.1
Port: 9003
Timeout: 30000
DB:
  DataSource: "$(ds "${PG_DB_ADMIN:-jishijipu_admin}")"
Auth:
  AccessSecret: ${AUTH_JWT_SECRET}
  AccessExpire: 604800
  AppID: photo-idphoto
Dev:
  SmsCode: ""
$(printf '%b' "$notify_block")
Log:
  Level: info
  Mode: file
  Path: logs
EOF

  cat > "$etc/photo-api.yaml" <<EOF
Name: photo-api
Host: 127.0.0.1
Port: 9002
Timeout: 60000
MaxBytes: 12582912
DB:
  DataSource: "$(ds "${PG_DB_PHOTO:-photo}")"
Auth:
  AccessSecret: ${PHOTO_JWT_SECRET}
  AccessExpire: 604800
  SkipSmsMobiles: "17376202088"
  AllowSimLogin: true
AppID: photo-idphoto
Dev:
  SmsCode: "${PHOTO_DEV_SMS_CODE:-}"
  MockPay: ${PHOTO_MOCK_PAY:-false}
Pay:
  AdminURL: http://127.0.0.1:9001
  Channel: alipay
$(printf '%b' "$notify_block")
AI:
  ModelPath: ./models/u2net_human_seg.onnx
  ORTLibPath: ""
  CascadePath: ./assets/facefinder
  MaxSide: 1280
Storage:
  UploadDir: ./uploads
  PublicBase: /uploads
Version:
  Latest: "1.0.0"
  MinSupport: "1.0.0"
  Url: ""
Log:
  Level: info
  Mode: file
  Path: logs
EOF

  cat > "$etc/notification-center.yaml" <<EOF
Name: notification-center
Host: 127.0.0.1
Port: 9006
Timeout: 30000
Notification:
  DefaultChannel: ${sms_channel}
  CodeExpireSeconds: 600
  Aliyun:
    AccessKeyId: "${ALIYUN_SMS_AK:-}"
    AccessKeySecret: "${ALIYUN_SMS_SK:-}"
    SignName: "${ALIYUN_SMS_SIGN:-}"
    TemplateCode: "${ALIYUN_SMS_TEMPLATE:-}"
    Endpoint: "${ALIYUN_SMS_ENDPOINT:-dysmsapi.aliyuncs.com}"
  Dev:
    SmsCode: ""
Log:
  Level: info
  Mode: file
  Path: logs
EOF

  for spec in \
    "incense-wish:9010" \
    "health-recorder:9011" \
    "spin-decide:9012" \
    "gibberish-gen:9013" \
    "zodiac-fortune:9014"
  do
    local name="${spec%%:*}" port="${spec##*:}"
    cat > "$etc/${name}.yaml" <<EOF
Name: ${name}
Host: 127.0.0.1
Port: ${port}
Timeout: 30000
CpuThreshold: 0
AppID: ${name}
DB:
  DataSource: "$(ds "${PG_DB_ADMIN:-jishijipu_admin}")"
Log:
  Level: info
  Mode: file
  Path: logs
EOF
    # health-recorder 已接 auth-center 正式登录：AccessSecret 必须与 auth-center
    # 一致（本地验签 JWT），AuthCenter 指向 loopback 9003。游客模式不受影响。
    if [ "$name" = "health-recorder" ]; then
      cat >> "$etc/${name}.yaml" <<EOF
Auth:
  AccessSecret: ${AUTH_JWT_SECRET}
AuthCenter:
  BaseURL: http://127.0.0.1:9003
EOF
    fi
  done
}

write_portal() {
  mkdir -p "$DIST/www"
  local cards="" row slug title www port upstream domain_env pkg appid client is_photo db_id origin icon accent desc tags idx=0 no
  for row in "${APP_ROWS[@]}"; do
    idx=$((idx + 1)); printf -v no '%02d' "$idx"
    IFS='|' read -r slug title www port upstream domain_env pkg appid client is_photo db_id <<<"$row"
    origin="$(app_origin "$domain_env" "$slug")"
    case "$slug" in
      photo) icon="相"; accent="#3b82f6"; desc="证件照制作、智能换装与常用尺寸排版"; tags="证件照 · 换背景 · 美颜" ;;
      incense) icon="愿"; accent="#f59e0b"; desc="上香祈愿，把想说的话安静地记录下来"; tags="上香 · 祈愿 · 心愿记录" ;;
      health) icon="健"; accent="#14b8a6"; desc="记录血压、心率和日常健康趋势"; tags="健康数据 · 趋势 · 报告" ;;
      spin) icon="选"; accent="#f97316"; desc="用转盘和随机工具解决选择困难"; tags="转盘 · 骰子 · 随机决定" ;;
      gibberish) icon="语"; accent="#ec4899"; desc="生成聊天文案、趣味语录和表情文案"; tags="语录 · 文案 · 表情" ;;
      zodiac) icon="星"; accent="#8b5cf6"; desc="查看星座运势、配对与心理测试"; tags="运势 · 配对 · 测试" ;;
    esac
    cards="${cards}
      <article class=\"app-card\" style=\"--app:${accent}\">
        <div class=\"app-icon\">${icon}</div>
        <div class=\"app-copy\"><span class=\"app-no\">${no}</span><h3>${title}</h3><p>${desc}</p><small>${tags}</small></div>
        <div class=\"app-actions\"><a class=\"primary\" href=\"${origin}/\">打开应用 <span>↗</span></a><a href=\"/download/${slug}/\">下载 APK</a></div>
      </article>"
  done
  cat > "$DIST/www/index.html" <<EOF
<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <meta name="description" content="superApp 应用平台，提供证件照、健康记录、生活工具与内容应用。" />
  <title>superApp · 实用应用集合</title>
  <style>
    :root{--ink:#151b2e;--muted:#778096;--line:#e8eaf1;--indigo:#4f46e5;--deep:#1e1b4b;--paper:#f4f5fb}*{box-sizing:border-box}html{scroll-behavior:smooth}body{margin:0;background:var(--paper);color:var(--ink);font-family:-apple-system,BlinkMacSystemFont,"PingFang SC","Hiragino Sans GB",sans-serif;-webkit-font-smoothing:antialiased}a{color:inherit;text-decoration:none}.shell{width:min(1160px,calc(100% - 48px));margin:auto}.topbar{height:76px;display:flex;align-items:center;justify-content:space-between}.brand{display:flex;align-items:center;gap:11px;font-weight:800;font-size:18px}.logo{width:39px;height:39px;padding:7px;border-radius:11px;background:#eeedff}.logo svg{display:block;width:100%;height:100%}.nav{display:flex;align-items:center;gap:24px;color:#697188;font-size:14px}.nav .admin{padding:10px 16px;border:1px solid #dfe1eb;border-radius:9px;background:#fff;color:#343a50;font-weight:650}.hero{position:relative;min-height:470px;border-radius:24px;overflow:hidden;display:grid;grid-template-columns:1.08fr .92fr;color:#fff;background:linear-gradient(155deg,var(--deep),#3730a3 50%,#4f46e5)}.hero:before{content:"";position:absolute;inset:0;opacity:.11;background-image:linear-gradient(rgba(255,255,255,.55) 1px,transparent 1px),linear-gradient(90deg,rgba(255,255,255,.55) 1px,transparent 1px);background-size:48px 48px;mask-image:linear-gradient(to right,#000,transparent 78%)}.hero-copy{position:relative;z-index:1;padding:72px 64px}.eyebrow{font-size:11px;font-weight:800;letter-spacing:2px;color:#c4bfff}.hero h1{margin:20px 0 18px;font-size:clamp(42px,5vw,64px);line-height:1.12;letter-spacing:-2.4px}.hero h1 em{color:#bae6fd;font-style:normal}.hero p{max-width:510px;margin:0;color:rgba(255,255,255,.68);font-size:16px;line-height:1.8}.hero-buttons{display:flex;gap:12px;margin-top:34px}.hero-buttons a{padding:13px 20px;border-radius:10px;font-size:14px;font-weight:700}.hero-buttons .main{background:#fff;color:#3730a3}.hero-buttons .sub{border:1px solid rgba(255,255,255,.22);background:rgba(255,255,255,.08)}.hero-side{position:relative;z-index:1;padding:46px 46px 46px 8px;display:flex;align-items:center}.stack{width:100%;display:grid;grid-template-columns:1fr 1fr;gap:10px}.mini{min-height:108px;padding:17px;border:1px solid rgba(255,255,255,.14);border-radius:15px;background:rgba(255,255,255,.08);backdrop-filter:blur(10px)}.mini b{display:block;font-size:14px}.mini small{display:block;margin-top:7px;color:rgba(255,255,255,.57);font-size:11px;line-height:1.45}.mini i{display:grid;width:32px;height:32px;margin-bottom:11px;border-radius:9px;background:rgba(255,255,255,.12);place-items:center;font-style:normal}.section-head{display:flex;align-items:end;justify-content:space-between;padding:76px 0 24px}.section-head span{color:var(--indigo);font-size:12px;font-weight:800;letter-spacing:1.6px}.section-head h2{margin:8px 0 0;font-size:32px;letter-spacing:-1px}.section-head p{max-width:410px;margin:0;color:var(--muted);font-size:14px;line-height:1.65}.apps{display:grid;grid-template-columns:1fr 1fr;gap:12px}.app-card{display:grid;grid-template-columns:62px 1fr;gap:18px;padding:25px;border:1px solid var(--line);border-radius:16px;background:#fff;box-shadow:0 2px 4px rgba(30,27,75,.025)}.app-icon{width:62px;height:62px;border-radius:15px;display:grid;place-items:center;color:var(--app);background:color-mix(in srgb,var(--app) 12%,white);font-size:25px;font-weight:800}.app-copy{position:relative}.app-no{position:absolute;right:0;top:0;color:#c5c8d2;font-size:11px;font-weight:700}.app-card h3{margin:2px 0 7px;font-size:18px}.app-card p{margin:0;color:var(--muted);font-size:13px;line-height:1.6}.app-card small{display:block;margin-top:8px;color:var(--app);font-size:11px}.app-actions{grid-column:1/3;display:flex;gap:18px;padding-top:18px;border-top:1px solid #f0f1f5}.app-actions a{font-size:13px;font-weight:650;color:#747b8e}.app-actions .primary{color:var(--ink)}.app-actions span{color:var(--app)}.foot-panel{margin:70px 0 32px;padding:34px 38px;border:1px solid var(--line);border-radius:16px;background:#fff;display:flex;align-items:center;justify-content:space-between}.foot-panel h2{margin:0 0 8px;font-size:23px}.foot-panel p{margin:0;color:var(--muted);font-size:13px}.foot-panel a{padding:12px 18px;border-radius:9px;background:var(--indigo);color:#fff;font-size:13px;font-weight:700}.footer{padding:0 0 36px;display:flex;justify-content:space-between;color:#9aa0af;font-size:12px}
    @media(max-width:860px){.hero{grid-template-columns:1fr}.hero-copy{padding:56px 42px 30px}.hero-side{padding:10px 42px 46px}.section-head{align-items:start;gap:28px}.apps{grid-template-columns:1fr}}
    @media(max-width:560px){.shell{width:calc(100% - 28px)}.topbar{height:66px}.nav>a:first-child{display:none}.nav{gap:10px}.hero{min-height:auto;border-radius:18px}.hero-copy{padding:44px 24px 24px}.hero h1{font-size:40px;letter-spacing:-1.6px}.hero p{font-size:14px}.hero-buttons{flex-direction:column}.hero-buttons a{text-align:center}.hero-side{padding:8px 24px 26px}.stack{grid-template-columns:1fr 1fr}.mini{min-height:96px;padding:13px}.section-head{display:block;padding:54px 2px 20px}.section-head p{margin-top:12px}.app-card{grid-template-columns:52px 1fr;padding:20px 17px;gap:14px}.app-icon{width:52px;height:52px;border-radius:13px}.app-actions{grid-column:1/3}.foot-panel{margin-top:48px;padding:26px 22px;display:block}.foot-panel a{display:block;margin-top:20px;text-align:center}.footer{display:block;line-height:2}}
  </style>
</head>
<body>
<header class="shell topbar"><a class="brand" href="/"><span class="logo"><svg viewBox="0 0 512 512" fill="none"><path d="M116 184v-48c0-22 18-40 40-40h48M308 96h48c22 0 40 18 40 40v48M396 328v48c0 22-18 40-40 40h-48M204 416h-48c-22 0-40-18-40-40v-48" stroke="#5147EE" stroke-width="26" stroke-linecap="round"/><rect x="158" y="144" width="196" height="224" rx="48" stroke="#5147EE" stroke-width="26"/><circle cx="256" cy="224" r="46" fill="#5147EE"/><path d="M185 330c0-40 32-72 72-72s72 32 72 72v12H185v-12Z" fill="#5147EE"/></svg></span>superApp</a><nav class="nav"><a href="#apps">全部应用</a><a href="/download/">下载中心</a><a class="admin" href="/admin/">运营后台</a></nav></header>
<main class="shell"><section class="hero"><div class="hero-copy"><span class="eyebrow">SUPERAPP COLLECTION</span><h1>一个入口，<br><em>找到需要的应用</em></h1><p>从证件照、健康记录到日常决定与内容工具。所有应用均可直接在浏览器体验，也提供 Android 安装包。</p><div class="hero-buttons"><a class="main" href="#apps">浏览全部应用</a><a class="sub" href="/download/">下载 Android 版</a></div></div><div class="hero-side"><div class="stack"><div class="mini"><i>相</i><b>证件照工具</b><small>制作、换装与排版</small></div><div class="mini"><i>健</i><b>健康与记录</b><small>日常数据清晰掌握</small></div><div class="mini"><i>选</i><b>生活小工具</b><small>随机选择与轻决策</small></div><div class="mini"><i>星</i><b>内容与兴趣</b><small>语录、星座与测试</small></div></div></div></section>
<section id="apps"><div class="section-head"><div><span>PRODUCTS</span><h2>正在提供的应用</h2></div><p>每个应用独立运行，共享统一的平台能力。选择“打开应用”立即体验，或前往下载页安装 Android 版本。</p></div><div class="apps">${cards}</div></section>
<section class="foot-panel"><div><h2>需要在手机上使用？</h2><p>下载中心提供各应用 APK、安装包大小和手机扫码入口。</p></div><a href="/download/">进入下载中心</a></section>
</main><footer class="shell footer"><span>© 2026 superApp · 多应用服务平台</span><span>Web · Android · UniApp</span></footer>
</body>
</html>
EOF
}

build_go() {
  local name="$1" dir="$2"
  log "编译 $name ($GOOS/$GOARCH)"
  (
    cd "$dir"
    export GOPROXY="${GOPROXY:-https://goproxy.cn,direct}" GOSUMDB="${GOSUMDB:-off}"
    export CGO_ENABLED="${CGO_ENABLED:-0}" GOOS GOARCH
    go build -trimpath -ldflags '-s -w' -o "$DIST/bin/$name" .
  )
}

build_h5() {
  local name="$1" dir="$2" api_base="$3"
  log "构建 H5 $name  API=$api_base"
  printf 'VITE_API_BASE=%s\n' "$api_base" > "$dir/.env.production.local"
  if [ -f "$dir/utils/api-base.js" ]; then
    cp "$dir/utils/api-base.js" "$dir/utils/api-base.js.bak"
    printf "export const API_BASE = '%s'\n" "$api_base" > "$dir/utils/api-base.js"
  fi
  (
    cd "$dir"
    if [ ! -d node_modules ] || [ ! -e node_modules/@superapp/uniapp-core ]; then npm install; fi
    export VITE_API_BASE="$api_base"
    npm run build:h5
  )
  if [ -f "$dir/utils/api-base.js.bak" ]; then
    mv "$dir/utils/api-base.js.bak" "$dir/utils/api-base.js"
  fi
  local out="$dir/dist/build/h5"
  [ -d "$out" ] || die "$name 没有 dist/build/h5"
  mkdir -p "$DIST/www/$name"
  rsync -a --delete "$out/" "$DIST/www/$name/"
}

cmd_build() {
  mkdir -p "$DIST"/{bin,etc,www,scripts,nginx,src}
  write_yamls
  write_portal
  bash "$ROOT/scripts/gen-nginx.sh" "$DIST/nginx/superapp.conf"
  cp -f "$ROOT/infra/ci-cd/bootstrap.sh" "$DIST/scripts/bootstrap.sh"
  cp -f "$ROOT/infra/ci-cd/remote-start.sh" "$DIST/scripts/restart-all.sh"
  cp -f "$ROOT/infra/ci-cd/setup-ai-runtime.sh" "$DIST/scripts/setup-ai-runtime.sh"
  cp -f "$ROOT/scripts/migrate-photo-biz-to-photo-db.sh" "$DIST/scripts/migrate-photo-biz-to-photo-db.sh"
  chmod +x "$DIST/scripts/"*.sh

  build_go admin-api       "$ROOT/platform-core/admin-console/admin-api"
  build_go notification-center "$ROOT/platform-core/notification-center"
  build_go payment-center  "$ROOT/platform-core/payment-center"
  build_go auth-center     "$ROOT/platform-core/auth-center"
  build_go incense-wish    "$ROOT/apps/incense-wish/api"
  build_go health-recorder "$ROOT/apps/health-recorder/api"
  build_go spin-decide     "$ROOT/apps/spin-decide/api"
  build_go gibberish-gen   "$ROOT/apps/gibberish-gen/api"
  build_go zodiac-fortune  "$ROOT/apps/zodiac-fortune/api"

  if [ "${DEPLOY_PHOTO:-1}" = 1 ]; then
    log "打包 photo-api 源码（远端 CGO 编译）"
    mkdir -p "$DIST/src/photo-api"
    rsync -a --delete \
      --exclude node_modules --exclude dist --exclude .git --exclude uploads \
      "$ROOT/apps/photo-idphoto/api/" "$DIST/src/photo-api/"
    mkdir -p "$DIST/src/shared-go"
    rsync -a --delete "$ROOT/shared-libs/go/" "$DIST/src/shared-go/"
    # photo-api replace 指向 ../../../shared-libs/go，远端改成 ../shared-go
    if [ -f "$DIST/src/photo-api/go.mod" ]; then
      sed -i.bak 's|=> ../../../shared-libs/go|=> ../shared-go|' "$DIST/src/photo-api/go.mod" && rm -f "$DIST/src/photo-api/go.mod.bak"
    fi
  fi

  log "构建 admin-ui"
  (
    cd "$ROOT/platform-core/admin-console/admin-ui"
    if [ ! -d node_modules ]; then
      if command -v pnpm >/dev/null; then pnpm install; else npm install; fi
    fi
    VITE_BASE=/admin/ npm run build
  )
  mkdir -p "$DIST/www/admin"
  rsync -a --delete "$ROOT/platform-core/admin-console/admin-ui/dist/" "$DIST/www/admin/"

  build_h5 incense   "$ROOT/apps/incense-wish/client-uniapp"    "$(app_origin DOMAIN_INCENSE incense)"
  build_h5 health    "$ROOT/apps/health-recorder/client-uniapp" "$(app_origin DOMAIN_HEALTH health)"
  build_h5 spin      "$ROOT/apps/spin-decide/client-uniapp"     "$(app_origin DOMAIN_SPIN spin)"
  build_h5 gibberish "$ROOT/apps/gibberish-gen/client-uniapp"   "$(app_origin DOMAIN_GIBBERISH gibberish)"
  build_h5 zodiac    "$ROOT/apps/zodiac-fortune/client-uniapp"  "$(app_origin DOMAIN_ZODIAC zodiac)"

  if [ "${DEPLOY_PHOTO:-1}" = 1 ]; then
    log "构建证件照 H5"
    local envp="$ROOT/apps/photo-idphoto/client-uniapp/.env.production.local"
    cat > "$envp" <<EOF
SHOPRO_BASE_URL = $(app_origin DOMAIN_PHOTO photo)
SHOPRO_DEV_BASE_URL = $(app_origin DOMAIN_PHOTO photo)
SHOPRO_PHOTO_API_BASE = $(app_origin DOMAIN_PHOTO photo)
EOF
    (
      cd "$ROOT/apps/photo-idphoto/client-uniapp"
      if [ ! -d node_modules ] || [ ! -e node_modules/@superapp/uniapp-core ]; then npm install; fi
      npm run build:h5
    )
    mkdir -p "$DIST/www/photo"
    rsync -a --delete "$ROOT/apps/photo-idphoto/client-uniapp/dist/build/h5/" "$DIST/www/photo/" || \
      log "WARN 证件照 H5 产物缺失，跳过"
    if [ -f "$ROOT/apps/photo-idphoto/client-uniapp/static/pay-return.html" ]; then
      cp -f "$ROOT/apps/photo-idphoto/client-uniapp/static/pay-return.html" "$DIST/www/photo/pay-return.html"
    fi
    chmod -R a+rX "$DIST/www/photo" 2>/dev/null || true
  fi

  mkdir -p "$DIST/etc"
  : > "$DIST/etc/h5-urls.sql"
  local row slug title www port upstream domain_env pkg appid client is_photo db_id origin
  for row in "${APP_ROWS[@]}"; do
    IFS='|' read -r slug title www port upstream domain_env pkg appid client is_photo db_id <<<"$row"
    origin="$(app_origin "$domain_env" "$slug")"
    printf "UPDATE sys_apps SET h5_url = '%s/' WHERE id = '%s';\n" "$origin" "$db_id" >> "$DIST/etc/h5-urls.sql"
  done
  bash "$ROOT/scripts/pack-apk.sh" pages
  if [ "${PACK_APK:-0}" = 1 ]; then
    bash "$ROOT/scripts/pack-apk.sh"
  fi

  log "build 完成 → $DIST"
}

cmd_upload() {
  [ -d "$DIST/bin" ] || die "先执行 ./scripts/deploy.sh build"
  log "确保远端目录 $DEPLOY_PATH"
  ssh_cmd "sudo mkdir -p $DEPLOY_PATH && sudo chown -R \$(id -un):\$(id -gn) $DEPLOY_PATH"
  log "rsync → ${DEPLOY_USER}@${DEPLOY_HOST}:${DEPLOY_PATH}/"
  local rsh="ssh -i $SSH_KEY -p $DEPLOY_PORT $SSH_OPTS"
  # 分目录同步，避免 --delete 清掉 uploads / models / toolchain / logs
  for d in bin etc www scripts nginx src; do
    [ -d "$DIST/$d" ] || continue
    rsync -az --delete -e "$rsh" "$DIST/$d/" "${DEPLOY_USER}@${DEPLOY_HOST}:${DEPLOY_PATH}/$d/"
  done
  ssh_cmd "chmod -R a+rX $DEPLOY_PATH/www $DEPLOY_PATH/nginx || true"
  log "upload 完成"
}

cmd_upload_download() {
  [ -d "$DIST/www/download" ] || die "没有 $DIST/www/download ，先 ./scripts/pack-apk.sh pages"
  log "只同步下载页与 APK → ${DEPLOY_PATH}/www/download/"
  rsync -a --partial --delete -e "ssh -i $SSH_KEY -p $DEPLOY_PORT $SSH_OPTS" \
    "$DIST/www/download/" "${DEPLOY_USER}@${DEPLOY_HOST}:${DEPLOY_PATH}/www/download/"
  ssh_cmd "chmod -R a+rX $DEPLOY_PATH/www/download || true"
  log "download 已发布 ${PUBLIC}/download/"
}

cmd_bootstrap() {
  cmd_upload
  log "远端 bootstrap"
  ssh_cmd "bash $DEPLOY_PATH/scripts/bootstrap.sh"
}

cmd_start() {
  log "远端启动"
  ssh_cmd "bash $DEPLOY_PATH/scripts/restart-all.sh"
}

cmd_status() {
  ssh_cmd "bash -s" <<EOF
echo "== host =="; hostname; uptime
echo "== listen =="; ss -lntp | grep -E ':(80|3001|3010|3020|3030|3040|3050|9001|9002|9003|9004|9006|9010|9011|9012|9013|9014)\\s' || true
echo "== health ==";
for u in http://127.0.0.1:80/health http://127.0.0.1:9001/health http://127.0.0.1:9010/health http://127.0.0.1:9014/health; do
  curl -sS -m 3 -o /dev/null -w "\$u %{http_code}\\n" "\$u" || echo "\$u fail"
done
echo "== pids =="; ls -l $DEPLOY_PATH/run 2>/dev/null || true
EOF
}

cmd_ssh() {
  ssh -i "$SSH_KEY" -p "$DEPLOY_PORT" -o IdentitiesOnly=yes "${DEPLOY_USER}@${DEPLOY_HOST}"
}

usage() {
  sed -n '2,14p' "$0" | sed 's/^# \{0,1\}//'
}

raw="${1:-all}"
case "$raw" in
  -h|--help|help) usage ;;
  ssh) cmd_ssh ;;
  build) cmd_build ;;
  upload) cmd_upload ;;
  upload-download) cmd_upload_download ;;
  portal)
    write_portal
    log "已生成 $DIST/www/index.html"
    ;;
  bootstrap) cmd_bootstrap ;;
  start|restart) cmd_start ;;
  pack-apk) bash "$ROOT/scripts/pack-apk.sh" "${2:-}" ;;
  status) cmd_status ;;
  yamls)
    mkdir -p "$DIST/etc"
    write_yamls
    log "已生成 $DIST/etc"
    ;;
  all)
    cmd_build
    cmd_bootstrap
    cmd_start
    cmd_status
    log "入口 ${PUBLIC}/   后台 ${PUBLIC}/admin/"
    ;;
  *) die "未知命令: $raw" ;;
esac
