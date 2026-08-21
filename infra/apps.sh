# 业务 App 清单（deploy.sh / pack-apk.sh 共用）
# slug|中文名|www目录|兼容端口|nginx upstream|域名环境变量|Android 包名|DCloud appid|client 相对路径|是否证件照|sys_apps.id
APP_ROWS=(
  "photo|最美电子证件照|photo|3001|sapp_photo_api|DOMAIN_PHOTO|cn.superapp.haomei|__UNI__2FA0409|apps/photo-idphoto/client-uniapp|1|photo-idphoto"
  "incense|上柱香许愿助手|incense|3010|sapp_incense|DOMAIN_INCENSE|cn.superapp.incense|__UNI__7120F93|apps/incense-wish/client-uniapp|0|incense-wish"
  "health|健康记录仪|health|3020|sapp_health|DOMAIN_HEALTH|cn.superapp.health|__UNI__1B1EFCF|apps/health-recorder/client-uniapp|0|health-recorder"
  "spin|大转盘小决定|spin|3030|sapp_spin|DOMAIN_SPIN|cn.superapp.spin|__UNI__8096C11|apps/spin-decide/client-uniapp|0|spin-decide"
  "gibberish|胡言乱语生成器|gibberish|3040|sapp_gibberish|DOMAIN_GIBBERISH|cn.superapp.gibberish|__UNI__1BA92DB|apps/gibberish-gen/client-uniapp|0|gibberish-gen"
  "zodiac|星座运势大全|zodiac|3050|sapp_zodiac|DOMAIN_ZODIAC|cn.superapp.zodiac|__UNI__54EF909|apps/zodiac-fortune/client-uniapp|0|zodiac-fortune"
)

# 优先用 DOMAIN_*；未填则走 http(s)://<IP>/a/<slug>，只依赖 80 端口
app_origin() {
  local var="$1" slug="$2"
  local d=""
  eval "d=\${${var}-}"
  if [ -n "${d:-}" ]; then
    printf '%s://%s' "${PUBLIC_SCHEME:-http}" "$d"
  else
    printf '%s://%s/a/%s' "${PUBLIC_SCHEME:-http}" "${PUBLIC_HOST}" "$slug"
  fi
}

app_domain() {
  local var="$1"
  local d=""
  eval "d=\${${var}-}"
  printf '%s' "${d:-}"
}
