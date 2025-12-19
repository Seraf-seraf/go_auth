#!/usr/bin/env bash
set -euo pipefail

# required apache2-utils

# example:
# ./init-client.sh \
#  --db-host=SSO_DB_HOST \
#  --db-port=SSO_DB_PORT \
#  --db-name=SSO_DB_NAME \
#  --db-user=SSO_DB_USER \
#  --db-password=SSO_DB_PASSWORD \
#  --client-id=AUTH_PROVIDER_CLIENT_ID \
#  --client-secret=AUTH_PROVIDER_CLIENT_SECRET

SSO_DB_HOST="${SSO_DB_HOST:-}"
SSO_DB_PORT="${SSO_DB_PORT:-}"
SSO_DB_NAME="${SSO_DB_NAME:-}"
SSO_DB_USER="${SSO_DB_USER:-}"
SSO_DB_PASSWORD="${SSO_DB_PASSWORD:-}"

AUTH_PROVIDER_CLIENT_ID="${AUTH_PROVIDER_CLIENT_ID:-}"
AUTH_PROVIDER_CLIENT_SECRET="${AUTH_PROVIDER_CLIENT_SECRET:-}"

for arg in "$@"; do
  case "$arg" in
    --db-host=*)        SSO_DB_HOST="${arg#*=}" ;;
    --db-port=*)        SSO_DB_PORT="${arg#*=}" ;;
    --db-name=*)        SSO_DB_NAME="${arg#*=}" ;;
    --db-user=*)        SSO_DB_USER="${arg#*=}" ;;
    --db-password=*)    SSO_DB_PASSWORD="${arg#*=}" ;;
    --client-id=*)      AUTH_PROVIDER_CLIENT_ID="${arg#*=}" ;;
    --client-secret=*)  AUTH_PROVIDER_CLIENT_SECRET="${arg#*=}" ;;
    *) ;;
  esac
done

: "${SSO_DB_HOST:?}"
: "${SSO_DB_PORT:?}"
: "${SSO_DB_NAME:?}"
: "${SSO_DB_USER:?}"
: "${SSO_DB_PASSWORD:?}"
: "${AUTH_PROVIDER_CLIENT_ID:?}"
: "${AUTH_PROVIDER_CLIENT_SECRET:?}"

command -v psql >/dev/null || { echo "psql not found"; exit 127; }
command -v openssl >/dev/null || { echo "openssl not found"; exit 127; }

echo "[1/3] bcrypt hash..."
CLIENT_SECRET_HASH="$(htpasswd -bnBC 12 "" "$AUTH_PROVIDER_CLIENT_SECRET" | tr -d ':\n')"

export PGPASSWORD="$SSO_DB_PASSWORD"

echo "[2/3] upsert into sso.system_clients (db=${SSO_DB_HOST}:${SSO_DB_PORT}/${SSO_DB_NAME}, user=${SSO_DB_USER})"
psql -X \
  -v ON_ERROR_STOP=1 \
  -h "$SSO_DB_HOST" \
  -p "$SSO_DB_PORT" \
  -U "$SSO_DB_USER" \
  -d "$SSO_DB_NAME" \
  -v client_id="$AUTH_PROVIDER_CLIENT_ID" \
  -v client_name="$AUTH_PROVIDER_CLIENT_ID" \
  -v client_secret_hash="$CLIENT_SECRET_HASH" \
  <<'SQL'
INSERT INTO system_clients (name, client_id, client_secret_hash, is_active)
VALUES (:'client_name', :'client_id', :'client_secret_hash', true)
ON CONFLICT (client_id) DO UPDATE
SET
  name = EXCLUDED.name,
  is_active = EXCLUDED.is_active
RETURNING id, name, client_id, is_active;
SQL

echo "[3/3] verify row exists"
psql -X \
  -v ON_ERROR_STOP=1 \
  -h "$SSO_DB_HOST" \
  -p "$SSO_DB_PORT" \
  -U "$SSO_DB_USER" \
  -d "$SSO_DB_NAME" \
  -c "SELECT id, name, client_id, is_active FROM system_clients WHERE client_id = '${AUTH_PROVIDER_CLIENT_ID}';"
