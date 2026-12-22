$ErrorActionPreference = "Stop"
$RootDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$CertsDir = Join-Path $RootDir "certs"
$EnvFile = Join-Path $RootDir ".env"

if (-not (Test-Path $EnvFile)) {
  throw ".env file not found. Copy .env.example to .env first."
}

$envMap = @{}
Get-Content $EnvFile | ForEach-Object {
  if ($_ -match '^\s*([A-Za-z_][A-Za-z0-9_]*)=(.*)$') {
    $envMap[$matches[1]] = $matches[2]
  }
}

$networkName = docker inspect hackaton_uc_postgres --format '{{range $k, $v := .NetworkSettings.Networks}}{{$k}}{{end}}'
if ($LASTEXITCODE -ne 0 -or -not $networkName) {
  throw "Could not find running container hackaton_uc_postgres."
}

Write-Host "=== [1/4] Go negative security test suite (-race) ==="
docker run --rm -v "${RootDir}:/src" -w /src golang:1.27.5-trixie go test -race -v ./...
if ($LASTEXITCODE -ne 0) { throw "Go security test suite failed." }

Write-Host "=== [2/4] PostgreSQL TLS 1.3 PQC (X25519MLKEM768) handshake ==="
$prevEAP = $ErrorActionPreference
$ErrorActionPreference = "Continue"
$tlsOut = "Q`n" | docker run --rm -i --network $networkName -v "${CertsDir}:/certs:ro" --entrypoint /bin/sh alpine/openssl:3.5.10 -c `
  "openssl s_client -starttls postgres -connect postgres:5432 -groups X25519MLKEM768 -CAfile /certs/ca.crt -verify_return_error -brief 2>&1"
$ErrorActionPreference = $prevEAP
Write-Host ($tlsOut -join "`n")
if (($tlsOut -join "`n") -notmatch "TLSv1\.3" -or ($tlsOut -join "`n") -notmatch "X25519MLKEM768") {
  throw "TLS 1.3 X25519MLKEM768 negotiation check failed."
}

Write-Host "=== [3/4] Least privilege check for app_runtime (must DENY DDL) ==="
$dbName = $envMap["POSTGRES_DB"]
$rtUser = $envMap["DB_RUNTIME_USER"]
$rtPass = $envMap["DB_RUNTIME_PASSWORD"]
if (-not $rtUser) { $rtUser = "app_runtime" }

$ErrorActionPreference = "Continue"
$ddlCheck = docker exec -e "PGPASSWORD=$rtPass" -e "PGSSLMODE=verify-full" -e "PGSSLROOTCERT=/run/postgresql/certs/ca.crt" `
  hackaton_uc_postgres psql -h postgres -U $rtUser -d $dbName -v ON_ERROR_STOP=1 -c "CREATE TABLE app.should_fail (id int);" 2>&1
$ddlExit = $LASTEXITCODE
$ErrorActionPreference = $prevEAP
if ($ddlExit -eq 0) {
  throw "SECURITY FAILURE: app_runtime was allowed to CREATE TABLE in schema app!"
}
Write-Host "PASS: app_runtime denied CREATE TABLE in schema app."

$ErrorActionPreference = "Continue"
$ddlPubCheck = docker exec -e "PGPASSWORD=$rtPass" -e "PGSSLMODE=verify-full" -e "PGSSLROOTCERT=/run/postgresql/certs/ca.crt" `
  hackaton_uc_postgres psql -h postgres -U $rtUser -d $dbName -v ON_ERROR_STOP=1 -c "CREATE TABLE public.should_fail (id int);" 2>&1
$ddlPubExit = $LASTEXITCODE
$ErrorActionPreference = $prevEAP
if ($ddlPubExit -eq 0) {
  throw "SECURITY FAILURE: app_runtime was allowed to CREATE TABLE in schema public!"
}
Write-Host "PASS: app_runtime denied CREATE TABLE in schema public."

Write-Host "=== [4/4] Live API negative checks (healthz, readyz, headers, BOPLA, 413, CORS) ==="
$apiPort = $envMap["API_HOST_PORT"]
if (-not $apiPort) { $apiPort = "8080" }
$apiBase = "http://127.0.0.1:$apiPort"

$health = Invoke-WebRequest -UseBasicParsing -Uri "$apiBase/healthz"
if ($health.StatusCode -ne 200) { throw "/healthz returned $($health.StatusCode)" }
foreach ($hdr in @("X-Content-Type-Options", "X-Frame-Options", "Referrer-Policy", "Content-Security-Policy", "Strict-Transport-Security", "Cache-Control")) {
  if (-not $health.Headers[$hdr]) { throw "Missing security header: $hdr" }
}
Write-Host "PASS: /healthz 200 + all security headers present ($apiBase)."

$ready = Invoke-WebRequest -UseBasicParsing -Uri "$apiBase/readyz"
if ($ready.StatusCode -ne 200) { throw "/readyz returned $($ready.StatusCode)" }
Write-Host "PASS: /readyz 200 (TLS 1.3 PQC DB ping via pgxpool + sqlc)."

# Anti-BOPLA live check (400)
try {
  Invoke-WebRequest -UseBasicParsing -Method Post -Uri "$apiBase/api/v1/security/validate" `
    -Headers @{ "Content-Type" = "application/json"; "X-Dev-Tenant-ID" = "t1"; "X-Dev-User-ID" = "u1" } `
    -Body '{"label":"ok","role":"admin"}' | Out-Null
  throw "SECURITY FAILURE: Anti-BOPLA payload unexpectedly succeeded!"
} catch {
  $status = [int]$_.Exception.Response.StatusCode
  if ($status -ne 400) { throw "Expected 400 for Anti-BOPLA, got $status" }
  Write-Host "PASS: Anti-BOPLA rejected with HTTP 400."
}

# Oversized >1 MiB payload live check (413)
$bigBody = '{"label":"' + ('A' * ((1MB) + 1024)) + '"}'
try {
  Invoke-WebRequest -UseBasicParsing -Method Post -Uri "$apiBase/api/v1/security/validate" `
    -Headers @{ "Content-Type" = "application/json"; "X-Dev-Tenant-ID" = "t1"; "X-Dev-User-ID" = "u1" } `
    -Body $bigBody | Out-Null
  throw "SECURITY FAILURE: >1 MiB payload unexpectedly succeeded!"
} catch {
  $status = [int]$_.Exception.Response.StatusCode
  if ($status -ne 413) { throw "Expected 413 for >1 MiB payload, got $status" }
  Write-Host "PASS: >1 MiB payload rejected with HTTP 413."
}

# Disallowed CORS origin live check
$corsResp = Invoke-WebRequest -UseBasicParsing -Uri "$apiBase/healthz" -Headers @{ "Origin" = "https://evil.example" }
if ($corsResp.Headers["Access-Control-Allow-Origin"]) {
  throw "SECURITY FAILURE: Disallowed origin received ACAO header!"
}
Write-Host "PASS: Disallowed CORS origin omitted Access-Control-Allow-Origin."
Write-Host "=== ALL SECURITY CHECKS PASSED ==="
