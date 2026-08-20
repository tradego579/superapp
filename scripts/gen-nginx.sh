#!/usr/bin/env bash
# 按 infra/apps.sh + DOMAIN_* 生成 nginx。由 deploy.sh 调用。
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
ENV_FILE="${DEPLOY_ENV_FILE:-$ROOT/infra/deploy.env}"
# shellcheck disable=SC1090
set -a; source "$ENV_FILE"; source "$ROOT/infra/apps.sh"; set +a
: "${DEPLOY_PATH:=/opt/superapp}"
: "${PUBLIC_HOST:=}"
: "${PUBLIC_SCHEME:=http}"
OUT="${1:-$ROOT/dist/superapp/nginx/superapp.conf}"
mkdir -p "$(dirname "$OUT")"

tls_host=""
case "${PUBLIC_HOST}" in
  ''|[0-9]*) ;;
  *.*) tls_host="$PUBLIC_HOST" ;;
esac

app_locations() {
  local slug="$1" upstream="$2" extra_uploads="${3:-0}"
  cat <<EOF
    gzip on;
    gzip_types text/plain text/css application/json application/javascript;
    client_max_body_size 12m;

    location /api/ {
        proxy_pass http://${upstream};
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_set_header Authorization \$http_authorization;
        proxy_set_header X-Guest-Id \$http_x_guest_id;
        proxy_read_timeout 60s;
    }
EOF
  if [ "$extra_uploads" = 1 ]; then
    cat <<EOF
    location /uploads/ {
        alias ${DEPLOY_PATH}/uploads/;
        try_files \$uri =404;
        expires 1d;
    }
EOF
  fi
  cat <<EOF
    location /download/ {
        alias ${DEPLOY_PATH}/www/download/${slug}/;
        index index.html;
        try_files \$uri \$uri/ /download/index.html;
    }
    location = /download/app.apk {
        alias ${DEPLOY_PATH}/www/download/${slug}/app.apk;
        default_type application/vnd.android.package-archive;
        add_header Content-Disposition "attachment; filename=\\"${slug}.apk\\"";
        add_header Accept-Ranges bytes always;
        sendfile on;
    }
    location /assets/ { try_files \$uri =404; expires 7d; }
    location /static/ { try_files \$uri =404; expires 7d; }
    location / {
        try_files \$uri \$uri/ /index.html;
        add_header Cache-Control "no-cache" always;
    }
EOF
}

portal_locations() {
  cat <<EOF
    root ${DEPLOY_PATH}/www;
    index index.html;
    client_max_body_size 12m;
    gzip on;
    gzip_types text/plain text/css application/json application/javascript text/xml image/svg+xml;

    location ^~ /.well-known/acme-challenge/ {
        root ${DEPLOY_PATH}/www;
        default_type text/plain;
    }
    location /m/ {
        proxy_pass http://sapp_admin_api/m/;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
    }
    location /admin-api/ {
        proxy_pass http://sapp_admin_api/api/;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_set_header Authorization \$http_authorization;
        proxy_set_header X-App-Id \$http_x_app_id;
        proxy_read_timeout 60s;
    }
    location /api/ {
        proxy_pass http://sapp_admin_api;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header Authorization \$http_authorization;
        proxy_set_header X-App-Id \$http_x_app_id;
    }
    location /internal/v1/pay/notify/ {
        proxy_pass http://sapp_admin_api/internal/v1/pay/notify/;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 60s;
    }
    location = /admin { return 302 /admin/; }
    location /admin/ {
        try_files \$uri \$uri/ /admin/index.html;
        add_header Cache-Control "no-cache" always;
    }
    location /uploads/ {
        alias ${DEPLOY_PATH}/uploads/;
        try_files \$uri =404;
        expires 1d;
    }
    location /download/ {
        alias ${DEPLOY_PATH}/www/download/;
        index index.html;
        try_files \$uri \$uri/ =404;
    }
    location ~ ^/download/(?<apkapp>[^/]+)/app\.apk\$ {
        alias ${DEPLOY_PATH}/www/download/\$apkapp/app.apk;
        default_type application/vnd.android.package-archive;
        add_header Content-Disposition "attachment; filename=\\"\$apkapp.apk\\"";
        add_header Accept-Ranges bytes always;
        sendfile on;
    }
    location = /health {
        return 200 'ok';
        add_header Content-Type text/plain;
    }
EOF
  for row in "${APP_ROWS[@]}"; do
    IFS='|' read -r slug title www port upstream domain_env pkg appid client is_photo db_id <<<"$row"
    cat <<EOF

    location = /a/${slug} { return 302 /a/${slug}/; }
    location /a/${slug}/api/ {
        proxy_pass http://${upstream}/api/;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header Authorization \$http_authorization;
        proxy_set_header X-Guest-Id \$http_x_guest_id;
    }
EOF
    if [ "$slug" = "photo" ]; then
      cat <<EOF
    location = /a/photo/pay/return {
        alias ${DEPLOY_PATH}/www/photo/pay-return.html;
        default_type text/html;
        add_header Cache-Control "no-cache" always;
    }
    location = /a/photo/pay/return/ {
        alias ${DEPLOY_PATH}/www/photo/pay-return.html;
        default_type text/html;
        add_header Cache-Control "no-cache" always;
    }
EOF
    fi
    cat <<EOF
    location /a/${slug}/ {
        alias ${DEPLOY_PATH}/www/${www}/;
        index index.html;
        add_header Cache-Control "no-cache" always;
    }
EOF
  done
  cat <<EOF

    location / {
        try_files \$uri \$uri/ /index.html;
    }
EOF
}

{
cat <<EOF
# 由 scripts/gen-nginx.sh 生成，不要手改
map \$http_upgrade \$connection_upgrade {
    default upgrade;
    ''      close;
}

upstream sapp_admin_api { server 127.0.0.1:9001; keepalive 16; }
upstream sapp_photo_api { server 127.0.0.1:9002; keepalive 16; }
upstream sapp_incense   { server 127.0.0.1:9010; keepalive 8; }
upstream sapp_health    { server 127.0.0.1:9011; keepalive 8; }
upstream sapp_spin      { server 127.0.0.1:9012; keepalive 8; }
upstream sapp_gibberish { server 127.0.0.1:9013; keepalive 8; }
upstream sapp_zodiac    { server 127.0.0.1:9014; keepalive 8; }

# ---------- 门户 HTTP（IP / ACME） ----------
server {
    listen 80 default_server;
    server_name _;
$(portal_locations)
}
EOF

if [ -n "$tls_host" ]; then
  cat <<EOF

# ${tls_host} HTTP → HTTPS（保留 ACME）
server {
    listen 80;
    server_name ${tls_host};
    location ^~ /.well-known/acme-challenge/ {
        root ${DEPLOY_PATH}/www;
        default_type text/plain;
    }
    location / {
        return 301 https://\$host\$request_uri;
    }
}
EOF
  if [ "${PUBLIC_SCHEME}" = "https" ]; then
    cat <<EOF

# ${tls_host} HTTPS
server {
    listen 443 ssl http2;
    server_name ${tls_host};
    ssl_certificate     /etc/letsencrypt/live/${tls_host}/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/${tls_host}/privkey.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_session_timeout 1d;
    ssl_session_cache shared:SSL:10m;
    add_header Strict-Transport-Security "max-age=31536000" always;
$(portal_locations)
}
EOF
  fi
fi

for row in "${APP_ROWS[@]}"; do
  IFS='|' read -r slug title www port upstream domain_env pkg appid client is_photo db_id <<<"$row"
  domain="$(app_domain "$domain_env")"
  names="_"
  listen80=""
  [ -n "$domain" ] && { names="$domain"; listen80="    listen 80;"; }
  cat <<EOF

# ${title} 兼容端口 :${port}${domain:+ + 域名 $domain}
server {
    listen ${port};
${listen80}
    server_name ${names};
    root ${DEPLOY_PATH}/www/${www};
    index index.html;
$(app_locations "$slug" "$upstream" "$is_photo")
}
EOF
done
} > "$OUT"

echo "[nginx] wrote $OUT"
