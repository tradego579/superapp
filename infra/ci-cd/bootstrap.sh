#!/usr/bin/env bash
# 远端首次环境：nginx / postgresql / redis，建库，放行端口。
# 由 scripts/deploy.sh bootstrap 上传后执行，工作目录为 $DEPLOY_PATH。
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
if [ -f "$ROOT/etc/.infra.env" ]; then
  # shellcheck disable=SC1091
  set -a; source "$ROOT/etc/.infra.env"; set +a
fi

: "${PG_USER:=jishijipu_admin}"
: "${PG_PASSWORD:=jishijipu_admin}"
: "${PG_DB_ADMIN:=jishijipu_admin}"
: "${PG_DB_PHOTO:=photo}"
: "${PG_PORT:=5432}"
: "${REDIS_PORT:=6379}"

log(){ printf '[bootstrap] %s\n' "$*"; }

export DEBIAN_FRONTEND=noninteractive
log "apt 安装 nginx postgresql redis-server rsync curl git"
sudo apt-get update -y
sudo apt-get install -y nginx postgresql postgresql-contrib redis-server rsync curl git

# 2C4G 机器远端编译 photo-api 容易 OOM，补 2G swap
mem_kb="$(awk '/MemTotal/{print $2}' /proc/meminfo)"
if [ "${mem_kb:-0}" -lt 5000000 ] && [ ! -f /swapfile ]; then
  log "内存 ${mem_kb}kB，创建 2G swap"
  sudo fallocate -l 2G /swapfile || sudo dd if=/dev/zero of=/swapfile bs=1M count=2048
  sudo chmod 600 /swapfile
  sudo mkswap /swapfile
  sudo swapon /swapfile
  grep -q '^/swapfile ' /etc/fstab || echo '/swapfile none swap sw 0 0' | sudo tee -a /etc/fstab >/dev/null
fi

# PostgreSQL：允许本机密码登录
PG_HBA="$(sudo -u postgres psql -tAc "SHOW hba_file")"
if ! sudo grep -Eq '127\.0\.0\.1/32.*scram-sha-256' "$PG_HBA" 2>/dev/null; then
  echo "host all all 127.0.0.1/32 scram-sha-256" | sudo tee -a "$PG_HBA" >/dev/null
fi
sudo -u postgres psql -v ON_ERROR_STOP=1 <<SQL
DO \$\$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = '${PG_USER}') THEN
    CREATE ROLE ${PG_USER} LOGIN PASSWORD '${PG_PASSWORD}' SUPERUSER;
  ELSE
    ALTER ROLE ${PG_USER} WITH LOGIN PASSWORD '${PG_PASSWORD}' SUPERUSER;
  END IF;
END
\$\$;
SQL
for db in "$PG_DB_ADMIN" "$PG_DB_PHOTO"; do
  exists="$(sudo -u postgres psql -tAc "SELECT 1 FROM pg_database WHERE datname='${db}'")"
  if [ "$exists" != "1" ]; then
    log "create database ${db}"
    sudo -u postgres createdb -O "$PG_USER" "$db"
  else
    log "database ${db} ok"
  fi
done
sudo systemctl enable --now postgresql
sudo systemctl reload postgresql || sudo systemctl restart postgresql

# Redis 只绑本机
if [ -f /etc/redis/redis.conf ]; then
  sudo sed -i 's/^bind .*/bind 127.0.0.1 ::1/' /etc/redis/redis.conf || true
  sudo sed -i 's/^protected-mode .*/protected-mode yes/' /etc/redis/redis.conf || true
fi
sudo systemctl enable --now redis-server

sudo mkdir -p "$ROOT"/{bin,etc,logs,run,uploads,www,scripts,nginx,src}
sudo chown -R "$(id -un):$(id -gn)" "$ROOT"

if command -v ufw >/dev/null; then
  sudo ufw allow OpenSSH || true
  sudo ufw allow 80/tcp || true
  sudo ufw allow 443/tcp || true
  sudo ufw allow 3001/tcp || true
  sudo ufw allow 3010/tcp || true
  sudo ufw allow 3020/tcp || true
  sudo ufw allow 3030/tcp || true
  sudo ufw allow 3040/tcp || true
  sudo ufw allow 3050/tcp || true
  echo y | sudo ufw enable || true
fi

sudo systemctl enable --now nginx
log "done"
