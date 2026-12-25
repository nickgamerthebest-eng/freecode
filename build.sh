#!/usr/bin/env bash
# Compila o FreeCode (Linux/macOS + Windows .exe). Precisa do Go: https://go.dev/dl/
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p dist
# Ícone do .exe (logo do FreeCode): regenera o recurso se der, senão usa o .syso versionado
go run github.com/akavel/rsrc@latest -ico assets/freecode.ico -o rsrc_windows_amd64.syso 2>/dev/null || echo "rsrc indisponível, usando rsrc_windows_amd64.syso existente"
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/freecode .
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o dist/FreeCode.exe .
echo "✅ Pronto: dist/freecode e dist/FreeCode.exe"
