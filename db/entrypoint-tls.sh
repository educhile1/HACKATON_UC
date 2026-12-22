#!/usr/bin/env bash
set -euo pipefail

# Copy TLS certificates from read-only bind mount (fixes Windows 0777 permissions)
# into a postgres-owned private runtime directory with strict permissions.
CERT_DST="/run/postgresql/certs"
CERT_SRC="/certs-src"

mkdir -p "${CERT_DST}"

for f in ca.crt server.crt server.key; do
  if [[ ! -f "${CERT_SRC}/${f}" ]]; then
    echo "ERROR: missing required TLS file: ${CERT_SRC}/${f}" >&2
    echo "Run scripts/gen-dev-certs.ps1 (or .sh) before starting PostgreSQL." >&2
    exit 1
  fi
done

cp "${CERT_SRC}/ca.crt" "${CERT_DST}/ca.crt"
cp "${CERT_SRC}/server.crt" "${CERT_DST}/server.crt"
cp "${CERT_SRC}/server.key" "${CERT_DST}/server.key"

chown -R postgres:postgres "${CERT_DST}"
chmod 0700 "${CERT_DST}"
chmod 0644 "${CERT_DST}/ca.crt" "${CERT_DST}/server.crt"
chmod 0600 "${CERT_DST}/server.key"

exec /usr/local/bin/docker-entrypoint.sh "$@"
