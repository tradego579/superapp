#!/usr/bin/env bash
# 把本机 SSH 公钥装到部署机，之后 ssh / rsync 免密。
#
# 用法:
#   ./scripts/setup-ssh.sh
#   DEPLOY_SSH_PASSWORD='...' ./scripts/setup-ssh.sh
#
# 读取 infra/deploy.env。密码只用于这一次 ssh-copy-id，不会写入仓库。
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
ENV_FILE="${DEPLOY_ENV_FILE:-$ROOT/infra/deploy.env}"
[ -f "$ENV_FILE" ] || { echo "缺少 $ENV_FILE ，先 cp infra/deploy.env.example infra/deploy.env"; exit 1; }
# shellcheck disable=SC1090
set -a; source "$ENV_FILE"; set +a

: "${DEPLOY_HOST:?}"
: "${DEPLOY_USER:=ubuntu}"
: "${DEPLOY_PORT:=22}"
SSH_KEY="${SSH_KEY/#\~/$HOME}"
KEY="${SSH_KEY:-$HOME/.ssh/id_ed25519_superapp}"

if [ ! -f "$KEY" ]; then
  echo "[ssh] 生成密钥 $KEY"
  ssh-keygen -t ed25519 -f "$KEY" -N '' -C "superapp-prod@${DEPLOY_HOST}"
fi

if ssh -i "$KEY" -p "$DEPLOY_PORT" -o BatchMode=yes -o IdentitiesOnly=yes \
    -o StrictHostKeyChecking=accept-new \
    "${DEPLOY_USER}@${DEPLOY_HOST}" 'echo KEY_OK' 2>/dev/null; then
  echo "[ssh] 已可免密登录 ${DEPLOY_USER}@${DEPLOY_HOST}"
else
  if [ -z "${DEPLOY_SSH_PASSWORD:-}" ]; then
    echo "[ssh] 免密尚未生效。请提供一次密码："
    echo "  DEPLOY_SSH_PASSWORD='你的密码' $0"
    exit 1
  fi
  command -v sshpass >/dev/null || { echo "需要 sshpass（macOS: brew install sshpass）"; exit 1; }
  echo "[ssh] 安装公钥 → ${DEPLOY_USER}@${DEPLOY_HOST}"
  export SSHPASS="$DEPLOY_SSH_PASSWORD"
  sshpass -e ssh-copy-id -i "${KEY}.pub" \
    -o StrictHostKeyChecking=accept-new \
    -o PreferredAuthentications=password \
    -o PubkeyAuthentication=no \
    -p "$DEPLOY_PORT" "${DEPLOY_USER}@${DEPLOY_HOST}"
  unset SSHPASS DEPLOY_SSH_PASSWORD
fi

CFG="$HOME/.ssh/config"
touch "$CFG"; chmod 600 "$CFG"
if ! grep -qE '^Host[[:space:]]+superapp-prod([[:space:]]|$)' "$CFG"; then
  cat >> "$CFG" <<EOF

Host superapp-prod
  HostName ${DEPLOY_HOST}
  User ${DEPLOY_USER}
  Port ${DEPLOY_PORT}
  IdentityFile ${KEY}
  IdentitiesOnly yes
  StrictHostKeyChecking accept-new
EOF
  echo "[ssh] 已写入 ~/.ssh/config  Host superapp-prod"
fi

ssh -i "$KEY" -p "$DEPLOY_PORT" -o BatchMode=yes -o IdentitiesOnly=yes \
  "${DEPLOY_USER}@${DEPLOY_HOST}" 'echo KEY_OK; uname -srm; lsb_release -ds 2>/dev/null || true'
echo "[ssh] 之后可直接: ssh superapp-prod"
