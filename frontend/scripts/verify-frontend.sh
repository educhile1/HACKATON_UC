#!/usr/bin/env sh
set -eu

FRONTEND_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
ROOT_DIR="$(CDPATH= cd -- "${FRONTEND_DIR}/.." && pwd)"
FE_PORT="${FRONTEND_HOST_PORT:-3000}"
BASE_URL="http://127.0.0.1:${FE_PORT}"

echo "=== [1/5] Static scan ==="
if grep -rnE 'localStorage|sessionStorage|indexedDB|dangerouslySetInnerHTML|\.innerHTML\b|\.outerHTML\b|document\.write\b|\beval\s*\(|\bnew[[:space:]]+Function\b|@aws-sdk/|@google-cloud/|\boci-|@azure/' \
  --exclude='schema.d.ts' "${FRONTEND_DIR}/src"; then
  echo "SECURITY FAILURE: forbidden pattern found in src/" >&2
  exit 1
fi
if grep -qE '@aws-sdk/|@google-cloud/|firebase|"oci-|@azure/|git\+|http://|https://' "${FRONTEND_DIR}/package.json"; then
  echo "SECURITY FAILURE: forbidden dependency found in package.json" >&2
  exit 1
fi

echo "=== [2/5] Verify transitive vite/rolldown & audit ==="
make -C "${FRONTEND_DIR}" audit-deps

echo "=== [3/5] Verify offline build (--network=none) & zero .map files ==="
make -C "${FRONTEND_DIR}" build-offline

echo "=== [4/5] Verify runtime image hygiene ==="
docker run --rm --entrypoint /bin/sh hackaton-uc-frontend:prod -c '
  set -eu
  for b in node npm pnpm yarn; do ! command -v "$b" >/dev/null 2>&1; done
  test ! -d /usr/share/nginx/html/node_modules
  test -z "$(find /usr/share/nginx/html -name "*.map")"
'

echo "=== [5/5] Live HTTP checks (${BASE_URL}) ==="
HEADERS="$(curl -sSI "${BASE_URL}/")"
echo "${HEADERS}" | grep -qi '^content-security-policy:'
echo "${HEADERS}" | grep -qi '^content-security-policy-report-only:.*require-trusted-types-for'
echo "${HEADERS}" | grep -qi '^x-content-type-options: nosniff'
echo "${HEADERS}" | grep -qi '^referrer-policy: no-referrer'
echo "${HEADERS}" | grep -qi '^x-frame-options: DENY'
echo "${HEADERS}" | grep -qi '^cache-control:.*no-store'

curl -fsS "${BASE_URL}/readyz" | grep -q '"ready"'
API_CODE="$(curl -s -o /dev/null -w '%{http_code}' "${BASE_URL}/api/v1/me")"
API_CT="$(curl -sI "${BASE_URL}/api/v1/me" | grep -i '^content-type:' || true)"
test "${API_CODE}" -eq 401
echo "${API_CT}" | grep -qi 'application/problem+json'
AUTH_CT="$(curl -sI "${BASE_URL}/auth/session" | grep -i '^content-type:' || true)"
! echo "${AUTH_CT}" | grep -qi 'text/html'

echo "=== ALL FRONTEND SECURITY CHECKS PASSED ==="
