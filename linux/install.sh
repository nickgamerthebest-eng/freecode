#!/usr/bin/env bash
# Instala o FreeCode pro usuário atual, SEM sudo:
#   binário  -> ~/.local/bin/freecode
#   atalho   -> ~/.local/share/applications/freecode.desktop
#   ícone    -> ~/.local/share/icons/hicolor/512x512/apps/freecode.png
# Uso: ./install.sh   (rode de dentro da pasta extraída do tar.gz)
set -euo pipefail
cd "$(dirname "$0")"

BIN_DIR="${XDG_BIN_HOME:-$HOME/.local/bin}"
APP_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
ICON_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/icons/hicolor/512x512/apps"

mkdir -p "$BIN_DIR" "$APP_DIR" "$ICON_DIR"
install -m 0755 freecode "$BIN_DIR/freecode"
install -m 0644 freecode.png "$ICON_DIR/freecode.png"
# Exec absoluto: funciona mesmo se ~/.local/bin não estiver no PATH
sed "s|^Exec=freecode|Exec=$BIN_DIR/freecode|" freecode.desktop > "$APP_DIR/freecode.desktop"
chmod 0644 "$APP_DIR/freecode.desktop"

command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database "$APP_DIR" 2>/dev/null || true
command -v gtk-update-icon-cache >/dev/null 2>&1 && gtk-update-icon-cache -f -t "${XDG_DATA_HOME:-$HOME/.local/share}/icons/hicolor" 2>/dev/null || true

echo "✅ FreeCode instalado!"
echo "   Abrir pelo menu de aplicativos (procure \"FreeCode\") ou pelo terminal: $BIN_DIR/freecode"
case ":$PATH:" in
  *":$BIN_DIR:"*) ;;
  *) echo "   Dica: $BIN_DIR não está no seu PATH. Adicione ao ~/.bashrc ou ~/.zshrc:"
     echo "         export PATH=\"\$HOME/.local/bin:\$PATH\"" ;;
esac
echo "   Desinstalar: ./uninstall.sh"
