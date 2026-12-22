#!/usr/bin/env sh
set -eu

ROOT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
if [ ! -f "${ROOT_DIR}/.env" ]; then
  echo "ERROR: .env not found." >&2
  exit 1
fi
set -a
. "${ROOT_DIR}/.env"
set +a

NETWORK_NAME="$(docker inspect hackaton_uc_postgres --format '{{range $k, $v := .NetworkSettings.Networks}}{{$k}}{{end}}')"

echo "=== [1/4] Go negative security test suite (-race) ==="
docker run --rm -v "${ROOT_DIR}:/src" -w /src golang:1.27.5-trixie go test -race -v ./...

echo "=== [2/4] PostgreSQL TLS 1.3 PQC (X25519MLKEM768) handshake ==="
TLS_OUT="$(printf 'Q\n' | docker run --rm -i --network "${NETWORK_NAME}" -v "${ROOT_DIR}/certs:/certs:ro" --entrypoint /bin/sh alpine/openssl:3.5.10 -c \
  'openssl s_client -starttls postgres -connect postgres:5432 -groups X25519MLKEM768 -CAfile /certs/ca.crt -verify_return_error -brief 2>&1')"
echo "${TLS_OUT}"
echo "${TLS_OUT}" | grep -q "TLSv1.3"
echo "${TLS_OUT}" | grep -q "X25519MLKEM768"

echo "=== [3/4] Least privilege check for app_runtime (must DENY DDL) ==="
if docker exec -e "PGPASSWORD=${DB_RUNTIME_PASSWORD}" -e "PGSSLMODE=verify-full" -e "PGSSLROOTCERT=/run/postgresql/certs/ca.crt" \
  hackaton_uc_postgres psql -h postgres -U "${DB_RUNTIME_USER:-app_runtime}" -d "${POSTGRES_DB}" -v ON_ERROR_STOP=1 -c "CREATE TABLE app.should_fail (id int);" >/dev/null 2>&1; then
  echo "SECURITY FAILURE: app_runtime could CREATE TABLE in schema app" >&2
  exit 1
fi
if docker exec -e "PGPASSWORD=${DB_RUNTIME_PASSWORD}" -e "PGSSLMODE=verify-full" -e "PGSSLROOTCERT=/run/postgresql/certs/ca.crt" \
  hackaton_uc_postgres psql -h postgres -U "${DB_RUNTIME_USER:-app_runtime}" -d "${POSTGRES_DB}" -v ON_ERROR_STOP=1 -c "CREATE TABLE public.should_fail (id int);" >/dev/null 2>&1; then
  echo "SECURITY FAILURE: app_runtime could CREATE TABLE in schema public" >&2
  exit 1
fi
echo "PASS: app_runtime denied CREATE TABLE in app and public."

echo "=== [4/4] Live API negative checks ==="
API_BASE="http://127.0.0.1:${API_HOST_PORT:-8080}"
curl -fsS "${API_BASE}/healthz" >/dev/null
curl -fsS "${API_BASE}/readyz" >/dev/null
BOPLA_CODE="$(curl -s -o /dev/null -w '%{http_code}' -X POST "${API_BASE}/api/v1/security/validate" \
  -H 'Content-Type: application/json' -H 'X-Dev-Tenant-ID: t1' -H 'X-Dev-User-ID: u1' \
  -d '{"label":"ok","role":"admin"}')"
test "${BOPLA_CODE}" -eq 400
ACAO="$(curl -sI -H 'Origin: https://evil.example' "${API_BASE}/healthz" | grep -i '^access-control-allow-origin:' || true)"
test -z "${ACAO}"
echo "=== ALL SECURITY CHECKS PASSED ==="
