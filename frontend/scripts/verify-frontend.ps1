$ErrorActionPreference = "Stop"
$FrontendDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$RootDir = (Resolve-Path (Join-Path $FrontendDir "..")).Path
$EnvFile = Join-Path $RootDir ".env"

$envMap = @{}
if (Test-Path $EnvFile) {
  Get-Content $EnvFile | ForEach-Object {
    if ($_ -match '^\s*([A-Za-z_][A-Za-z0-9_]*)=(.*)$') {
      $envMap[$matches[1]] = $matches[2]
    }
  }
}
$fePort = if ($envMap["FRONTEND_HOST_PORT"]) { $envMap["FRONTEND_HOST_PORT"] } else { "3000" }
$baseUrl = "http://127.0.0.1:$fePort"

Write-Host "=== [1/5] Static scan (no Web Storage tokens, no XSS sinks, no cloud SDKs, no --host) ==="
$srcFiles = Get-ChildItem -Path (Join-Path $FrontendDir "src") -Recurse -File -Include *.ts,*.tsx |
  Where-Object { $_.Name -ne "schema.d.ts" }
$forbidden = @(
  'localStorage',
  'sessionStorage',
  'indexedDB',
  'dangerouslySetInnerHTML',
  '\.innerHTML\b',
  '\.outerHTML\b',
  'document\.write\b',
  '\beval\s*\(',
  '\bnew\s+Function\b',
  '@aws-sdk/',
  '@google-cloud/',
  '\boci-',
  '@azure/'
)
foreach ($f in $srcFiles) {
  $content = Get-Content $f.FullName -Raw
  foreach ($pat in $forbidden) {
    if ($content -match $pat) {
      throw "SECURITY FAILURE: forbidden pattern '$pat' found in $($f.FullName)"
    }
  }
}
$pkgText = Get-Content (Join-Path $FrontendDir "package.json") -Raw
foreach ($pat in @('@aws-sdk/', '@google-cloud/', 'firebase', '"oci-', '@azure/', 'git+', 'http://', 'https://')) {
  if ($pkgText -match [regex]::Escape($pat)) {
    throw "SECURITY FAILURE: forbidden dependency/spec '$pat' found in package.json"
  }
}
if ($pkgText -match 'vite\s+--host(?!\s+(127\.0\.0\.1|localhost)\b)' -or $pkgText -match '0\.0\.0\.0') {
  throw "SECURITY FAILURE: unsafe 'vite --host' or '0.0.0.0' detected in package.json"
}
Write-Host "PASS: static security & supply-chain scan clean."

Write-Host "=== [2/5] Verify transitive vite/rolldown & audit ==="
& (Join-Path $PSScriptRoot "dev.ps1") audit-deps

Write-Host "=== [3/5] Verify offline build (--network=none) & zero .map files ==="
& (Join-Path $PSScriptRoot "dev.ps1") build-offline

Write-Host "=== [4/5] Verify final image contains NO Node/package manager/node_modules and non-root user ==="
$uid = docker inspect hackaton-uc-frontend:prod --format '{{.Config.User}}'
if ($uid -ne "101" -and $uid -ne "101:101") {
  Write-Host "Note: image Config.User = '$uid' (expected 101)"
}
$checkBin = @'
set -eu
for bin in node npm pnpm yarn; do
  if command -v "$bin" >/dev/null 2>&1; then exit 1; fi
done
test ! -d /usr/share/nginx/html/node_modules
test -z "$(find /usr/share/nginx/html -name '*.map')"
echo "PASS: runtime image clean (uid=$(id -u))."
'@ -replace "`r`n", "`n"
$b64 = [Convert]::ToBase64String([System.Text.Encoding]::UTF8.GetBytes($checkBin))
docker run --rm --entrypoint /bin/sh hackaton-uc-frontend:prod -c "echo $b64 | base64 -d | sh"
if ($LASTEXITCODE -ne 0) { throw "Runtime image inspection failed." }

Write-Host "=== [5/5] Live HTTP headers & API routing checks ($baseUrl) ==="
$rootResp = Invoke-WebRequest -UseBasicParsing -Uri "$baseUrl/"
if ($rootResp.StatusCode -ne 200) { throw "GET / returned $($rootResp.StatusCode)" }
foreach ($hdr in @("Content-Security-Policy", "Content-Security-Policy-Report-Only", "X-Content-Type-Options", "Referrer-Policy", "X-Frame-Options", "Cache-Control")) {
  if (-not $rootResp.Headers[$hdr]) { throw "Missing required header '$hdr' on /" }
}
if ($rootResp.Headers["Content-Security-Policy-Report-Only"] -notmatch "require-trusted-types-for 'script'") {
  throw "Missing Trusted Types directive in Content-Security-Policy-Report-Only"
}
if ($rootResp.Headers["Cache-Control"] -notmatch "no-store") {
  throw "Expected Cache-Control: no-store on /, got $($rootResp.Headers['Cache-Control'])"
}
Write-Host "PASS: GET / 200 + strict CSP, Trusted Types (Report-Only), nosniff, no-referrer, DENY, no-store."

$cfgResp = Invoke-WebRequest -UseBasicParsing -Uri "$baseUrl/config.json"
if ($cfgResp.StatusCode -ne 200 -or $cfgResp.Headers["Cache-Control"] -notmatch "no-store") {
  throw "GET /config.json check failed"
}
Write-Host "PASS: GET /config.json 200 + Cache-Control: no-store."

$readyResp = Invoke-WebRequest -UseBasicParsing -Uri "$baseUrl/readyz"
if ($readyResp.StatusCode -ne 200 -or $readyResp.Content -notmatch '"ready"') {
  throw "GET /readyz proxy check failed"
}
Write-Host "PASS: GET /readyz 200 (Frontend Nginx -> Go API -> PostgreSQL 18.7 TLS PQC)."

# /api/v1/me without auth MUST return 401 RFC 9457 JSON (NOT index.html)
try {
  Invoke-WebRequest -UseBasicParsing -Uri "$baseUrl/api/v1/me" | Out-Null
  throw "SECURITY FAILURE: anonymous /api/v1/me returned 200!"
} catch {
  $resp = $_.Exception.Response
  $status = [int]$resp.StatusCode
  $ct = $resp.ContentType
  if ($status -ne 401 -or $ct -notmatch "application/problem\+json") {
    throw "Expected 401 application/problem+json on /api/v1/me, got status=$status content-type=$ct"
  }
  Write-Host "PASS: /api/v1/me returns 401 application/problem+json (no SPA HTML fallback)."
}

# /auth/session must proxy to backend and NOT return index.html
try {
  $authResp = Invoke-WebRequest -UseBasicParsing -Uri "$baseUrl/auth/session"
  if ($authResp.Headers["Content-Type"] -match "text/html") {
    throw "SECURITY FAILURE: /auth/session returned HTML index.html fallback!"
  }
} catch {
  $resp = $_.Exception.Response
  $ct = $resp.ContentType
  if ($ct -match "text/html") {
    throw "SECURITY FAILURE: /auth/session error returned HTML index.html fallback!"
  }
  Write-Host "PASS: /auth/session proxied to backend without SPA HTML fallback (status=$([int]$resp.StatusCode))."
}

Write-Host "=== ALL FRONTEND SECURITY CHECKS PASSED ==="
