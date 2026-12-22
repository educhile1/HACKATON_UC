param(
  [Parameter(Position = 0)]
  [ValidateSet("help", "registry-up", "registry-down", "deps-fetch", "build-offline", "audit-deps", "build-prod", "up", "down", "security-check")]
  [string]$Task = "help"
)

$ErrorActionPreference = "Stop"
$FrontendDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$RootDir = (Resolve-Path (Join-Path $FrontendDir "..")).Path
$DocsDir = Join-Path $RootDir "docs"
$ComposeFile = Join-Path $RootDir "docker-compose.yml"

$NodeImage = "node:26.15.1-alpine"
$NetName = "hackaton_uc_backend_net"
$RegistryUrl = if ($env:NPM_REGISTRY_URL) { $env:NPM_REGISTRY_URL } else { "http://verdaccio:4873/" }
$PnpmVersion = "12.30.1"
$DepsVol = "hackaton_uc_frontend_node_modules"
$PnpmStoreVol = "hackaton_uc_frontend_pnpm_store"

function Invoke-Checked([scriptblock]$Block) {
  & $Block
  if ($LASTEXITCODE -ne 0) {
    throw "Command failed with exit code $LASTEXITCODE"
  }
}

function Ensure-Network {
  cmd /c "docker network inspect $NetName >nul 2>&1"
  if ($LASTEXITCODE -ne 0) {
    Invoke-Checked { docker network create $NetName | Out-Null }
  }
}

switch ($Task) {
  "help" {
    Write-Host "Usage: .\frontend\scripts\dev.ps1 <registry-up|registry-down|deps-fetch|build-offline|audit-deps|build-prod|up|down|security-check>"
  }
  "registry-up" {
    Invoke-Checked { docker compose -f $ComposeFile --profile registry up -d verdaccio }
    $ready = $false
    for ($i = 0; $i -lt 20; $i++) {
      try {
        $vPort = if ($env:VERDACCIO_HOST_PORT) { $env:VERDACCIO_HOST_PORT } else { "4873" }
        $r = Invoke-WebRequest -UseBasicParsing -Uri "http://127.0.0.1:$vPort/-/ping" -TimeoutSec 2
        if ($r.StatusCode -eq 200) { $ready = $true; break }
      } catch { }
      Start-Sleep -Seconds 2
    }
    if (-not $ready) { throw "Verdaccio did not become ready on /-/ping." }
    Write-Host "Verdaccio ready."
  }
  "registry-down" {
    Invoke-Checked { docker compose -f $ComposeFile --profile registry stop verdaccio }
  }
  "deps-fetch" {
    Ensure-Network
    Invoke-Checked { docker volume create $DepsVol | Out-Null }
    Invoke-Checked { docker volume create $PnpmStoreVol | Out-Null }
    $fetchScript = @'
set -eu
mkdir -p /tmp/.pnpm-cli /tmp/.npm /tmp/pnpm-store
npm install --prefix /tmp/.pnpm-cli pnpm@12.30.1 --registry="$NPM_REGISTRY_URL" --ignore-scripts
export PATH="/tmp/.pnpm-cli/node_modules/.bin:$PATH"
if [ -f pnpm-lock.yaml ]; then
  pnpm install --frozen-lockfile --ignore-scripts --registry="$NPM_REGISTRY_URL" --store-dir /tmp/pnpm-store
else
  pnpm install --ignore-scripts --registry="$NPM_REGISTRY_URL" --store-dir /tmp/pnpm-store
fi
'@ -replace "`r`n", "`n"
    $b64 = [Convert]::ToBase64String([System.Text.Encoding]::UTF8.GetBytes($fetchScript))
    Invoke-Checked {
      docker run --rm `
        --network $NetName `
        --cap-drop=ALL `
        --security-opt=no-new-privileges `
        -e "NPM_REGISTRY_URL=$RegistryUrl" `
        -e "HOME=/tmp" `
        -e "npm_config_cache=/tmp/.npm" `
        -e "PNPM_HOME=/tmp/.pnpm" `
        -v "${FrontendDir}:/app" `
        -v "${DepsVol}:/app/node_modules" `
        -v "${PnpmStoreVol}:/tmp/pnpm-store" `
        -w /app `
        $NodeImage sh -c "echo $b64 | base64 -d | sh"
    }
  }
  "build-offline" {
    $buildScript = @'
set -eu
./node_modules/.bin/openapi-typescript /docs/openapi.yaml -o src/api/schema.d.ts
./node_modules/.bin/tsc --noEmit
./node_modules/.bin/eslint .
./node_modules/.bin/vitest run
./node_modules/.bin/vite build
MAPS="$(find dist -name '*.map')"
if [ -n "$MAPS" ]; then
  echo "ERROR: sourcemap files found in dist/: $MAPS" >&2
  exit 1
fi
echo "PASS: offline build succeeded with zero .map files."
'@ -replace "`r`n", "`n"
    $b64 = [Convert]::ToBase64String([System.Text.Encoding]::UTF8.GetBytes($buildScript))
    Invoke-Checked {
      docker run --rm `
        --network=none `
        --cap-drop=ALL `
        --security-opt=no-new-privileges `
        -e "HOME=/tmp" `
        -v "${FrontendDir}:/app" `
        -v "${DepsVol}:/app/node_modules" `
        -v "${DocsDir}:/docs:ro" `
        -w /app `
        $NodeImage sh -c "echo $b64 | base64 -d | sh"
    }
  }
  "audit-deps" {
    Ensure-Network
    $auditScript = @'
set -eu
mkdir -p /tmp/.pnpm-cli /tmp/.npm
npm install --prefix /tmp/.pnpm-cli pnpm@12.30.1 --registry="$NPM_REGISTRY_URL" --ignore-scripts >/dev/null
export PATH="/tmp/.pnpm-cli/node_modules/.bin:$PATH"
pnpm list --depth=Infinity --json > /tmp/tree.json
node -e '
const fs = require("fs");
const d = JSON.parse(fs.readFileSync("/tmp/tree.json", "utf8"));
const found = { vite: new Set(), rolldown: new Set() };
const walk = (n) => {
  if (!n || typeof n !== "object") return;
  for (const k of ["dependencies", "devDependencies", "optionalDependencies"]) {
    const m = n[k];
    if (m && typeof m === "object") {
      for (const [name, v] of Object.entries(m)) {
        if (name === "vite" || name === "rolldown") found[name].add(v.version);
        walk(v);
      }
    }
  }
};
(Array.isArray(d) ? d : [d]).forEach(walk);
const cmp = (a, b) => {
  const pa = a.split(".").map(Number), pb = b.split(".").map(Number);
  for (let i = 0; i < 3; i++) {
    if ((pa[i] || 0) !== (pb[i] || 0)) return (pa[i] || 0) - (pb[i] || 0);
  }
  return 0;
};
const viteArr = [...found.vite];
const rlArr = [...found.rolldown];
console.log("Resolved vite versions:", viteArr);
console.log("Resolved rolldown versions:", rlArr);
if (viteArr.length === 0 || rlArr.length === 0) process.exit(1);
for (const v of viteArr) {
  if (cmp(v, "8.3.7") < 0) { console.error("VULNERABLE vite:", v); process.exit(1); }
}
for (const v of rlArr) {
  if (cmp(v, "1.2.17") < 0) { console.error("VULNERABLE rolldown:", v); process.exit(1); }
}
console.log("PASS: vite >= 8.3.7 and rolldown >= 1.2.17 across full transitive tree.");
'
pnpm audit --registry="$NPM_REGISTRY_URL" --audit-level=high
'@ -replace "`r`n", "`n"
    $b64 = [Convert]::ToBase64String([System.Text.Encoding]::UTF8.GetBytes($auditScript))
    Invoke-Checked {
      docker run --rm `
        --network $NetName `
        --cap-drop=ALL `
        --security-opt=no-new-privileges `
        -e "NPM_REGISTRY_URL=$RegistryUrl" `
        -e "HOME=/tmp" `
        -e "npm_config_cache=/tmp/.npm" `
        -v "${FrontendDir}:/app:ro" `
        -v "${DepsVol}:/app/node_modules:ro" `
        -w /app `
        $NodeImage sh -c "echo $b64 | base64 -d | sh"
    }
  }
  "build-prod" {
    Invoke-Checked { docker compose -f $ComposeFile build frontend-prod }
    Invoke-Checked { docker tag hackaton_uc-frontend-prod:latest hackaton-uc-frontend:prod }
    $inspectScript = @'
set -eu
for bin in node npm pnpm yarn; do
  if command -v "$bin" >/dev/null 2>&1; then
    echo "SECURITY FAILURE: $bin found in runtime image!" >&2
    exit 1
  fi
done
if [ -d /usr/share/nginx/html/node_modules ] || [ -d /app/node_modules ]; then
  echo "SECURITY FAILURE: node_modules found in runtime image!" >&2
  exit 1
fi
MAPS="$(find /usr/share/nginx/html -name '*.map')"
if [ -n "$MAPS" ]; then
  echo "SECURITY FAILURE: .map files found in runtime image: $MAPS" >&2
  exit 1
fi
echo "PASS: runtime image has no node/npm/pnpm/yarn, no node_modules, and no .map files."
'@ -replace "`r`n", "`n"
    $b64 = [Convert]::ToBase64String([System.Text.Encoding]::UTF8.GetBytes($inspectScript))
    Invoke-Checked {
      docker run --rm --entrypoint /bin/sh hackaton-uc-frontend:prod -c "echo $b64 | base64 -d | sh"
    }
  }
  "up" {
    Invoke-Checked { docker compose -f $ComposeFile up -d postgres api frontend-prod }
  }
  "down" {
    Invoke-Checked { docker compose -f $ComposeFile down }
  }
  "security-check" {
    & (Join-Path $PSScriptRoot "verify-frontend.ps1")
  }
}
