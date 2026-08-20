#!/usr/bin/env bash
# 把误写入系统库 jishijipu_admin 的证件照用户/订单/会员迁到业务库 photo。
# 按两边共有列 COPY，避免 pg_dump INSERT 因列顺序不一致失败。
set -euo pipefail

SRC_DB="${SRC_DB:-jishijipu_admin}"
DST_DB="${DST_DB:-photo}"
PGUSER="${PGUSER:-jishijipu_admin}"
PGHOST="${PGHOST:-127.0.0.1}"
PGPORT="${PGPORT:-5432}"

if [[ -z "${PGPASSWORD:-}" ]]; then
  echo "请设置 PGPASSWORD 后重试" >&2
  exit 1
fi

export PGHOST PGPORT PGUSER PGPASSWORD

shared_cols() {
  local t="$1"
  comm -12 \
    <(psql -d "$SRC_DB" -tAc "SELECT column_name FROM information_schema.columns WHERE table_schema='public' AND table_name='$t' ORDER BY 1") \
    <(psql -d "$DST_DB" -tAc "SELECT column_name FROM information_schema.columns WHERE table_schema='public' AND table_name='$t' ORDER BY 1") \
    | awk 'NF' | paste -sd, -
}

copy_table() {
  local t="$1"
  echo "==> ${t}"
  local cols
  cols="$(shared_cols "$t")"
  if [[ -z "${cols}" ]]; then
    echo "  skip: 表不存在或无共有列"
    return 0
  fi
  echo "  cols=${cols}"
  psql -d "$SRC_DB" -c "COPY (SELECT ${cols} FROM ${t}) TO STDOUT" \
    | psql -d "$DST_DB" -v ON_ERROR_STOP=0 -c "COPY ${t} (${cols}) FROM STDIN" || true
}

for t in app_users app_orders member_subscriptions photo_records; do
  copy_table "$t"
done

psql -d "$DST_DB" -v ON_ERROR_STOP=0 <<'SQL'
SELECT setval(pg_get_serial_sequence('app_users','id'), COALESCE((SELECT MAX(id) FROM app_users), 1), true);
SELECT setval(pg_get_serial_sequence('app_orders','id'), COALESCE((SELECT MAX(id) FROM app_orders), 1), true);
SELECT setval(pg_get_serial_sequence('member_subscriptions','id'), COALESCE((SELECT MAX(id) FROM member_subscriptions), 1), true);
SELECT setval(pg_get_serial_sequence('photo_records','id'), COALESCE((SELECT MAX(id) FROM photo_records), 1), true);
SQL

echo "行数对照："
for t in app_users app_orders member_subscriptions photo_records; do
  src=$(psql -d "$SRC_DB" -tAc "SELECT count(*) FROM ${t}" 2>/dev/null || echo 0)
  dst=$(psql -d "$DST_DB" -tAc "SELECT count(*) FROM ${t}" 2>/dev/null || echo 0)
  printf "  %-24s %s=%s  %s=%s\n" "$t" "$SRC_DB" "$src" "$DST_DB" "$dst"
done
