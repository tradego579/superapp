#!/usr/bin/env bash
# UniApp 原生 App 打包（本机 HBuilderX CLI 云打包，公共测试证书）
# 依赖：本机已装 HBuilderX，并已登录 DCloud 账号。
#
#   ./scripts/pack-apk.sh              # 打全部 App
#   ./scripts/pack-apk.sh incense      # 只打一个 slug
#   ./scripts/pack-apk.sh pages        # 只刷新下载页
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
ENV_FILE="${DEPLOY_ENV_FILE:-$ROOT/infra/deploy.env}"
[ -f "$ENV_FILE" ] || { echo "缺少 $ENV_FILE"; exit 1; }
# shellcheck disable=SC1090
set -a; source "$ENV_FILE"; source "$ROOT/infra/apps.sh"; set +a
: "${PUBLIC_HOST:=$DEPLOY_HOST}"
: "${PUBLIC_SCHEME:=http}"
: "${DIST_DIR:=dist/superapp}"
DIST="$ROOT/$DIST_DIR"
HX="${HBUILDERX_CLI:-/Applications/HBuilderX.app/Contents/MacOS/cli}"
PACK_TIMEOUT="${PACK_TIMEOUT:-720}"

log(){ printf '[apk] %s\n' "$*"; }
die(){ printf '[apk] ERROR %s\n' "$*" >&2; exit 1; }

extract_apk_url() {
  local text="$1" url=""
  url="$(printf '%s\n' "$text" | grep -Eo 'https://app\.liuyingyong\.cn/build/download/[0-9a-fA-F-]+' | tail -1 || true)"
  if [ -z "$url" ]; then
    url="$(printf '%s\n' "$text" | grep -Eo 'https?://[^[:space:]）(]+\.apk' | tail -1 || true)"
  fi
  printf '%s' "$url"
}

app_card_meta() {
  case "$1" in
    photo) printf '%s' "📷|#ff7a9c|多尺寸证件照，美颜换装" ;;
    incense) printf '%s' "🕯|#e0b56a|上香许愿，把心事托出去" ;;
    health) printf '%s' "💚|#3dcc8a|体重、经期、用药记在一处" ;;
    spin) printf '%s' "🎯|#ff8a3d|转盘帮你做今天的小决定" ;;
    gibberish) printf '%s' "💬|#8b7cff|一键生成胡言乱语" ;;
    zodiac) printf '%s' "✨|#5ec8d4|运势、配对、心理测试" ;;
    *) printf '%s' "📦|#6d8bff|UniApp 原生包" ;;
  esac
}

apk_size_label() {
  local f="$1"
  [ -f "$f" ] || { printf ''; return; }
  python3 -c "import os; n=os.path.getsize('$f'); print(f'{n/1048576:.1f} MB')"
}

write_download_css() {
  mkdir -p "$DIST/www/download"
  cat > "$DIST/www/download/style.css" <<'EOF'
:root {
  --bg: #f3f4f6;
  --card: #ffffff;
  --line: #e5e7eb;
  --text: #16181d;
  --muted: #6b7280;
  --accent: #246bfd;
}
* { box-sizing: border-box; }
html, body { margin: 0; min-height: 100%; }
body {
  font-family: -apple-system, BlinkMacSystemFont, "PingFang SC", "Hiragino Sans GB", sans-serif;
  color: var(--text);
  background: var(--bg);
  -webkit-font-smoothing: antialiased;
}
a { color: inherit; text-decoration: none; }
.wrap { width: min(1040px, calc(100% - 40px)); margin: 0 auto; padding: 24px 0 72px; }
.nav {
  display: flex; align-items: center; justify-content: space-between;
  min-height: 48px; margin-bottom: 42px; color: var(--muted); font-size: 14px;
}
.brand { font-weight: 750; color: var(--text); letter-spacing: -.02em; font-size: 17px; }
.nav>a:last-child { padding: 8px 0; border-bottom: 1px solid #cdd1d8; }
.hero { max-width: 640px; margin-bottom: 30px; }
.hero h1 { font-size: clamp(30px, 5vw, 44px); line-height: 1.14; margin: 0 0 12px; letter-spacing: -.045em; }
.hero p { margin: 0; color: var(--muted); font-size: 15px; line-height: 1.7; }
.grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
.card {
  display: grid; grid-template-columns: 58px 1fr auto; grid-template-rows: auto auto auto;
  column-gap: 16px; align-items: center;
  padding: 22px; border-radius: 12px; background: var(--card); border: 1px solid var(--line);
  box-shadow: 0 1px 2px rgba(16,24,40,.03);
  transition: border-color .16s ease, box-shadow .16s ease;
}
.card:hover { border-color: #c7cbd2; box-shadow: 0 5px 18px rgba(16,24,40,.07); }
.icon {
  grid-row: 1 / 4; width: 58px; height: 58px; border-radius: 13px;
  display: grid; place-items: center; font-size: 27px;
  background: #f5f6f8;
}
.card h2 { grid-column: 2; margin: 0; font-size: 17px; line-height: 1.4; }
.blurb { grid-column: 2; margin: 3px 0 7px; color: var(--muted); font-size: 13px; line-height: 1.5; }
.meta { grid-column: 2; display: flex; gap: 10px; color: #969ba5; }
.chip {
  font-size: 12px; color: inherit; padding: 0; border: 0; background: none;
}
.chip + .chip:before { content: "·"; margin-right: 10px; }
.cta {
  grid-column: 3; grid-row: 1 / 4;
  display: inline-flex; align-items: center; justify-content: center;
  height: 38px; padding: 0 16px; border-radius: 7px; font-weight: 650; font-size: 13px;
  background: var(--text); color: #fff;
}
.card .cta.ghost { display: none; }
.cta.ghost { background: #fff; color: var(--text); border: 1px solid var(--line); }
.cta.off { background: #e5e7eb; color: #9298a3; pointer-events: none; }
.detail { max-width: 460px; margin: 0 auto; padding: 28px; text-align: center; border: 1px solid var(--line); border-radius: 14px; background: #fff; }
.detail .nav { margin-bottom: 34px; }
.detail .icon { display: grid; margin: 0 auto 18px; width: 72px; height: 72px; font-size: 34px; border-radius: 16px; }
.detail .hero { margin: 0 auto 20px; }
.actions { display: grid; gap: 10px; margin: 22px 0 8px; }
.actions .cta { grid-column: auto; grid-row: auto; }
.qr-box {
  margin: 24px auto 0; padding: 12px 12px 10px; width: fit-content;
  border-radius: 10px; border: 1px solid var(--line); background: #fff; color: #111;
}
.qr-box img { display: block; width: 168px; height: 168px; }
.qr-box span { display: block; margin-top: 8px; font-size: 12px; color: #667; }
.tips { margin-top: 22px; color: var(--muted); font-size: 12px; line-height: 1.7; }
@media (max-width: 720px) {
  .wrap { width: min(100% - 28px, 520px); padding-top: 14px; }
  .nav { margin-bottom: 30px; }
  .grid { grid-template-columns: 1fr; }
  .card { grid-template-columns: 52px 1fr auto; padding: 18px 16px; column-gap: 13px; }
  .icon { width: 52px; height: 52px; border-radius: 11px; }
  .detail { margin-top: 12px; padding: 22px 18px; }
}
@media (max-width: 390px) {
  .card { grid-template-columns: 48px 1fr; }
  .icon { width: 48px; height: 48px; }
  .card .cta { grid-column: 1 / 3; grid-row: auto; margin-top: 15px; }
}
EOF
}

write_download_page() {
  local slug="$1" title="$2" origin="$3" out="$4"
  local apk="$(dirname "$out")/app.apk"
  local has_apk=0 size="" icon accent blurb
  [ -f "$apk" ] && has_apk=1
  size="$(apk_size_label "$apk")"
  IFS='|' read -r icon accent blurb <<<"$(app_card_meta "$slug")"
  local page_url="${PUBLIC_SCHEME}://${PUBLIC_HOST}/download/${slug}/"
  local qr="https://api.qrserver.com/v1/create-qr-code/?size=180x180&data=$(python3 -c "import urllib.parse,sys; print(urllib.parse.quote(sys.argv[1], safe=''))" "$page_url")"
  mkdir -p "$(dirname "$out")"
  write_download_css
  cat > "$out" <<EOF
<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>${title} · 下载</title>
  <link rel="stylesheet" href="../style.css" />
  <style>:root { --accent: ${accent}; }</style>
</head>
<body>
<div class="wrap detail">
  <div class="nav"><a class="brand" href="../">superApp</a><a href="../">全部应用</a></div>
  <div class="icon" style="background:${accent}2e">${icon}</div>
  <div class="hero">
    <h1>${title}</h1>
    <p>${blurb}</p>
  </div>
  <div class="meta" style="justify-content:center">
    <span class="chip">Android APK</span>
    <span class="chip">UniApp 原生包</span>
    $([ -n "$size" ] && echo "<span class=\"chip\">${size}</span>")
  </div>
  <div class="actions">
    $([ "$has_apk" = 1 ] && echo "<a class=\"cta\" href=\"./app.apk\">下载安装包</a>" || echo "<a class=\"cta off\">APK 尚未打包</a>")
    <a class="cta ghost" href="${origin}/">打开网页版</a>
  </div>
  <div class="qr-box">
    <img alt="下载页二维码" src="${qr}" />
    <span>手机扫码打开本页</span>
  </div>
  <p class="tips">安卓请允许「未知来源」安装。iOS 请用网页版。安装包使用 DCloud 云端测试证书，仅供内测。</p>
</div>
</body>
</html>
EOF
}

write_download_hub() {
  mkdir -p "$DIST/www/download"
  write_download_css
  local cards="" row slug title www port upstream domain_env pkg appid client is_photo db_id
  local origin icon accent blurb has size
  for row in "${APP_ROWS[@]}"; do
    IFS='|' read -r slug title www port upstream domain_env pkg appid client is_photo db_id <<<"$row"
    origin="$(app_origin "$domain_env" "$slug")"
    IFS='|' read -r icon accent blurb <<<"$(app_card_meta "$slug")"
    has=0; size=""
    [ -f "$DIST/www/download/$slug/app.apk" ] && has=1
    size="$(apk_size_label "$DIST/www/download/$slug/app.apk")"
    cards="${cards}
    <article class=\"card\" style=\"--accent:${accent}\">
      <div class=\"icon\" style=\"background:${accent}2e\">${icon}</div>
      <h2>${title}</h2>
      <p class=\"blurb\">${blurb}</p>
      <div class=\"meta\">
        <span class=\"chip\">${slug}</span>
        $([ -n "$size" ] && echo "<span class=\"chip\">${size}</span>" || echo "<span class=\"chip\">待打包</span>")
      </div>
      <a class=\"cta\" href=\"./${slug}/\">$([ "$has" = 1 ] && echo "下载 APK" || echo "查看下载页")</a>
      <a class=\"cta ghost\" href=\"${origin}/\">网页版</a>
    </article>"
  done
  cat > "$DIST/www/download/index.html" <<EOF
<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>App 下载 · superApp</title>
  <link rel="stylesheet" href="./style.css" />
</head>
<body>
<div class="wrap">
  <div class="nav"><a class="brand" href="/">superApp</a><a href="/">返回门户</a></div>
  <div class="hero">
    <h1>下载原生 App</h1>
    <p>选择应用下载安装包。Android 可直接安装 APK，iPhone 与电脑用户可使用网页版。</p>
  </div>
  <div class="grid">
${cards}
  </div>
</div>
</body>
</html>
EOF
}

wait_pack() {
  local dir="$1"
  local elapsed=0
  local out url
  while [ "$elapsed" -lt "$PACK_TIMEOUT" ]; do
    out="$("$HX" pack status --project "$dir" 2>&1 || true)"
    printf '%s\n' "$out" >&2
    url="$(extract_apk_url "$out")"
    if [ -n "$url" ]; then
      printf '%s' "$url"
      return 0
    fi
    if printf '%s' "$out" | grep -qiE '\[Error\]|打包失败|失败：|failed'; then
      return 1
    fi
    sleep 15
    elapsed=$((elapsed+15))
    log "等待云打包… ${elapsed}s / ${PACK_TIMEOUT}s"
  done
  return 1
}

only=""
pages_only=0
if [ "${1:-}" = pages ]; then
  pages_only=1
  shift
fi
only="${1:-}"

if [ "$pages_only" != 1 ]; then
  if [ ! -x "$HX" ]; then
    log "未找到 HBuilderX CLI：$HX"
    log "将只生成下载页；请在本机安装 HBuilderX 后重跑，或用 IDE：发行 → 原生 App-云打包"
    HX=""
  fi
  if [ -n "$HX" ]; then
    log "启动 HBuilderX"
    "$HX" open >/dev/null 2>&1 || true
    sleep 2
    user="$("$HX" user info 2>/dev/null | head -1 || true)"
    log "DCloud 账号：$user"
  fi
else
  HX=""
fi

packed=0
for row in "${APP_ROWS[@]}"; do
  IFS='|' read -r slug title www port upstream domain_env pkg appid client is_photo db_id <<<"$row"
  [ -n "$only" ] && [ "$only" != "$slug" ] && continue
  origin="$(app_origin "$domain_env" "$slug")"
  dir="$ROOT/$client"
  [ -d "$dir" ] || die "没有 $dir"
  dest="$DIST/www/download/$slug"
  mkdir -p "$dest"

  if [ "$pages_only" = 1 ]; then
    write_download_page "$slug" "$title" "$origin" "$dest/index.html"
    continue
  fi

  log "生产环境 API = $origin  ($title)  appid=$appid"
  if [ "$is_photo" = 1 ]; then
    cat > "$dir/.env.production.local" <<EOF
SHOPRO_BASE_URL = ${origin}
SHOPRO_DEV_BASE_URL = ${origin}
SHOPRO_PHOTO_API_BASE = ${origin}
EOF
    cp "$dir/.env.production.local" "$dir/.env.production"
  else
    printf 'VITE_API_BASE=%s\n' "$origin" > "$dir/.env.production.local"
    printf 'VITE_API_BASE=%s\n' "$origin" > "$dir/.env.production"
  fi
  api_base_file="$dir/utils/api-base.js"
  if [ -f "$api_base_file" ]; then
    cp "$api_base_file" "$api_base_file.bak"
    printf "export const API_BASE = '%s'\n" "$origin" > "$api_base_file"
  fi

  if [ -z "$HX" ]; then
    if [ -f "$dir/utils/api-base.js.bak" ]; then
      mv "$dir/utils/api-base.js.bak" "$dir/utils/api-base.js"
    fi
    write_download_page "$slug" "$title" "$origin" "$dest/index.html"
    continue
  fi

  log "导入项目 $dir"
  "$HX" project open --path "$dir" >/dev/null 2>&1 || true

  log "HBuilderX 云打包 $slug ($pkg)  云端证书"
  pack_code=0
  set +e
  pack_out="$("$HX" pack \
    --project "$dir" \
    --platform android \
    --android.packagename "$pkg" \
    --android.androidpacktype 3 \
    --safemode false \
    --ignoreWarnings true \
    2>&1)"
  pack_code=$?
  set -e
  printf '%s\n' "$pack_out"

  url="$(extract_apk_url "$pack_out")"
  if [ -z "$url" ]; then
    if printf '%s' "$pack_out" | grep -qiE '\[Error\]|打包失败'; then
      log "WARN $slug 提交云打包失败"
    else
      log "查询打包状态 $slug"
      set +e
      url="$(wait_pack "$dir")"
      wait_code=$?
      set -e
      [ "$wait_code" -eq 0 ] || url=""
    fi
  fi

  if [ -n "$url" ]; then
    log "下载 $url"
    curl -fL --retry 3 -o "$dest/app.apk" "$url"
    packed=$((packed+1))
  else
    log "WARN $slug 云打包未拿到 APK（exit=${pack_code}）。下载页仍会生成。"
  fi
  if [ -f "$dir/utils/api-base.js.bak" ]; then
    mv "$dir/utils/api-base.js.bak" "$dir/utils/api-base.js"
  fi
  write_download_page "$slug" "$title" "$origin" "$dest/index.html"
done

write_download_hub

log "完成。下载页在 $DIST/www/download/ ；已打出 APK：$packed"
