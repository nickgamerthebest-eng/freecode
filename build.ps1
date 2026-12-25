# Compila o FreeCode.exe no Windows. Precisa do Go: https://go.dev/dl/
$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot
New-Item -ItemType Directory -Force dist | Out-Null
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags="-s -w -H=windowsgui" -o dist/FreeCode.exe .
Write-Host "Pronto: dist/FreeCode.exe"
# Ícone já embutido via rsrc_windows_amd64.syso (logo em assets/freecode.ico)
