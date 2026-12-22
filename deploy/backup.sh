#!/usr/bin/env bash
set -euo pipefail

cd /opt/takarin
set -a
source /opt/takarin/.env
set +a

mkdir -p /opt/takarin/backups
STAMP="$(date -u +%Y%m%d_%H%M%S)"
OUT="/opt/takarin/backups/${POSTGRES_DB:-takarindb}_${STAMP}.sql.gz"

docker compose -f /opt/takarin/docker-compose.prod.yml exec -T postgres \
  pg_dump -U "${POSTGRES_USER:-ctrlz}" -d "${POSTGRES_DB:-takarindb}" --no-owner --no-acl \
  | gzip -c > "$OUT"

# Simpan backup 7 hari terakhir agar disk 20GB tetap lega
find /opt/takarin/backups -type f -name "*.sql.gz" -mtime +7 -delete
ls -lh "$OUT"
