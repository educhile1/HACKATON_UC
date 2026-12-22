#!/usr/bin/env sh
set -eu

FORCE=0
if [ "${1:-}" = "--force" ]; then
  FORCE=1
fi

ROOT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
CERTS_DIR="${ROOT_DIR}/certs"
mkdir -p "${CERTS_DIR}"

if [ "${FORCE}" -eq 0 ] && [ -f "${CERTS_DIR}/ca.crt" ] && [ -f "${CERTS_DIR}/server.crt" ] && [ -f "${CERTS_DIR}/server.key" ]; then
  echo "TLS dev certificates already exist in ${CERTS_DIR} (use --force to regenerate)."
  exit 0
fi

echo "Generating local ECDSA P-384 CA and PostgreSQL server certificates using alpine/openssl:3.5.10..."
docker run --rm -v "${CERTS_DIR}:/certs" --entrypoint /bin/sh alpine/openssl:3.5.10 -c '
set -eu
rm -f /certs/ca.key /certs/ca.crt /certs/ca.srl /certs/server.key /certs/server.csr /certs/server.crt /certs/server.ext

openssl ecparam -name secp384r1 -genkey -noout -out /certs/ca.key
openssl req -x509 -new -sha384 -key /certs/ca.key -days 365 \
  -subj "/CN=Hackaton-UC-Local-Dev-CA" \
  -addext "basicConstraints=critical,CA:TRUE,pathlen:0" \
  -addext "keyUsage=critical,keyCertSign,cRLSign" \
  -out /certs/ca.crt

openssl ecparam -name secp384r1 -genkey -noout -out /certs/server.key
openssl req -new -sha384 -key /certs/server.key \
  -subj "/CN=postgres" \
  -out /certs/server.csr

cat > /certs/server.ext <<EOF
basicConstraints=CA:FALSE
keyUsage=critical,digitalSignature,keyEncipherment
extendedKeyUsage=serverAuth
subjectAltName=DNS:postgres,DNS:localhost,IP:127.0.0.1
EOF

openssl x509 -req -sha384 -days 365 \
  -in /certs/server.csr \
  -CA /certs/ca.crt -CAkey /certs/ca.key -CAcreateserial \
  -extfile /certs/server.ext \
  -out /certs/server.crt

rm -f /certs/server.csr /certs/server.ext /certs/ca.srl
chmod 0644 /certs/ca.crt /certs/server.crt
chmod 0600 /certs/ca.key /certs/server.key
openssl x509 -in /certs/server.crt -noout -subject -dates -ext subjectAltName
'
echo "Done. CA and server certificates stored in ${CERTS_DIR} (gitignored)."
