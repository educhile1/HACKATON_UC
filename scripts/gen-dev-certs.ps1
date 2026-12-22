param(
  [switch]$Force
)

$ErrorActionPreference = "Stop"
$RootDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$CertsDir = Join-Path $RootDir "certs"

if (-not (Test-Path $CertsDir)) {
  New-Item -ItemType Directory -Path $CertsDir | Out-Null
}

$caCrt = Join-Path $CertsDir "ca.crt"
$srvCrt = Join-Path $CertsDir "server.crt"
$srvKey = Join-Path $CertsDir "server.key"

if (-not $Force -and (Test-Path $caCrt) -and (Test-Path $srvCrt) -and (Test-Path $srvKey)) {
  Write-Host "TLS dev certificates already exist in $CertsDir (use -Force to regenerate)."
  exit 0
}

Write-Host "Generating local ECDSA P-384 CA and PostgreSQL server certificates using alpine/openssl:3.5.10..."

$opensslScript = @'
set -eu
rm -f /certs/ca.key /certs/ca.crt /certs/ca.srl /certs/server.key /certs/server.csr /certs/server.crt /certs/server.ext

# 1. ECDSA P-384 (secp384r1) Local Root CA
openssl ecparam -name secp384r1 -genkey -noout -out /certs/ca.key
openssl req -x509 -new -sha384 -key /certs/ca.key -days 365 \
  -subj "/CN=Hackaton-UC-Local-Dev-CA" \
  -addext "basicConstraints=critical,CA:TRUE,pathlen:0" \
  -addext "keyUsage=critical,keyCertSign,cRLSign" \
  -out /certs/ca.crt

# 2. ECDSA P-384 PostgreSQL Server Certificate with SANs
openssl ecparam -name secp384r1 -genkey -noout -out /certs/server.key
openssl req -new -sha384 -key /certs/server.key \
  -subj "/CN=postgres" \
  -out /certs/server.csr

cat > /certs/server.ext <<'EOF'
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
echo "Certificates generated successfully."
openssl x509 -in /certs/server.crt -noout -subject -dates -ext subjectAltName
'@ -replace "`r`n", "`n"

$scriptBytes = [System.Text.Encoding]::UTF8.GetBytes($opensslScript)
$scriptB64 = [Convert]::ToBase64String($scriptBytes)

docker run --rm -v "${CertsDir}:/certs" --entrypoint /bin/sh alpine/openssl:3.5.10 -c "echo $scriptB64 | base64 -d | sh"
if ($LASTEXITCODE -ne 0) {
  throw "Failed to generate TLS certificates via alpine/openssl:3.5.10."
}
Write-Host "Done. CA and server certificates stored in $CertsDir (gitignored)."
