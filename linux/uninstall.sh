#!/usr/bin/env bash
# Remove o FreeCode instalado pelo install.sh (só o usuário atual).
# NÃO apaga seus dados em ~/.freecode (config, chaves, conversas).
# Pra apagar tudo também: rm -rf ~/.freecode
set -euo pipefail

BIN_DIR="${XDG_BIN_HOME:-$HOME/.local/bin}"
APP_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
ICON_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/icons/hicolor/512x512/apps"

rm -f "$BIN_DIR/freecode" "$APP_DIR/freecode.desktop" "$ICON_DIR/freecode.png"
command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database "$APP_DIR" 2>/dev/null || true
echo "✅ FreeCode removido. Seus dados continuam em ~/.freecode (apague com: rm -rf ~/.freecode)."
