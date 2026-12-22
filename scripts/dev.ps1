param(
  [Parameter(Position = 0)]
  [ValidateSet("help", "certs", "sqlc", "tidy", "up", "down", "migrate", "migrate-status", "test", "build-prod", "verify-binary", "security-check")]
  [string]$Task = "help"
)

$ErrorActionPreference = "Stop"
$RootDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$GoImage = "golang:1.27.5-trixie"
$SqlcImage = "sqlc/sqlc:1.31.1"

function Invoke-Checked([scriptblock]$Block) {
  & $Block
  if ($LASTEXITCODE -ne 0) {
    throw "Command failed with exit code $LASTEXITCODE"
  }
}

Push-Location $RootDir
try {
  switch ($Task) {
    "help" {
      Write-Host "Usage: .\scripts\dev.ps1 <certs|sqlc|tidy|up|down|migrate|migrate-status|test|build-prod|verify-binary|security-check>"
    }
    "certs" {
      & (Join-Path $PSScriptRoot "gen-dev-certs.ps1")
    }
    "sqlc" {
      Invoke-Checked { docker run --rm -v "${RootDir}:/src" -w /src $SqlcImage generate }
    }
    "tidy" {
      Invoke-Checked { docker run --rm -v "${RootDir}:/src" -w /src $GoImage sh -c "go mod tidy && go mod verify" }
      Invoke-Checked { docker run --rm -v "${RootDir}:/src" -w /src/tools/migrator $GoImage sh -c "go mod tidy && go mod verify" }
    }
    "up" {
      & (Join-Path $PSScriptRoot "gen-dev-certs.ps1")
      Invoke-Checked { docker compose up -d --build postgres api }
    }
    "down" {
      Invoke-Checked { docker compose down }
    }
    "migrate" {
      Invoke-Checked { docker compose --profile migrate run --rm migrator up }
    }
    "migrate-status" {
      Invoke-Checked { docker compose --profile migrate run --rm migrator status }
    }
    "test" {
      Invoke-Checked { docker run --rm -v "${RootDir}:/src" -w /src $GoImage go test -race -v ./... }
    }
    "build-prod" {
      Invoke-Checked { docker build --target api -t hackaton-uc-api:prod . }
      Invoke-Checked { docker build --target migrator -t hackaton-uc-migrator:prod . }
    }
    "verify-binary" {
      Invoke-Checked {
        docker run --rm -v "${RootDir}:/src" -w /src $GoImage sh -c "CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags='-s -w' -o /tmp/api ./cmd/api && go version -m /tmp/api | head -n 20"
      }
    }
    "security-check" {
      & (Join-Path $PSScriptRoot "verify-security.ps1")
    }
  }
} finally {
  Pop-Location
}
