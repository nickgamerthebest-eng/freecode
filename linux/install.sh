#!/usr/bin/env bash
# Instala o FreeCode pro usuário atual, SEM sudo:
#   binário  -> ~/.local/bin/freecode   (comando `freecode` no terminal)
#   atalho   -> ~/.local/share/applications/freecode.desktop
#   ícone    -> ~/.local/share/icons/hicolor/512x512/apps/freecode.png
# Uso: ./install.sh   (rode de dentro da pasta extraída do tar.gz)
set -euo pipefail
cd "$(dirname "$0")"

BIN_DIR="${XDG_BIN_HOME:-$HOME/.local/bin}"
APP_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
ICON_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/icons/hicolor/512x512/apps"

for f in freecode freecode.png freecode.desktop; do
  if [ ! -f "$f" ]; then
    echo "❌ Arquivo '$f' não encontrado aqui. Rode o install.sh de dentro da pasta extraída do tar.gz." >&2
    exit 1
  fi
done

mkdir -p "$BIN_DIR" "$APP_DIR" "$ICON_DIR"
install -m 0755 freecode "$BIN_DIR/freecode"
install -m 0644 freecode.png "$ICON_DIR/freecode.png"
# Exec absoluto: funciona mesmo se ~/.local/bin não estiver no PATH
sed "s|^Exec=freecode|Exec=$BIN_DIR/freecode|" freecode.desktop > "$APP_DIR/freecode.desktop"
chmod 0644 "$APP_DIR/freecode.desktop"

command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database "$APP_DIR" 2>/dev/null || true
command -v gtk-update-icon-cache >/dev/null 2>&1 && gtk-update-icon-cache -f -t "${XDG_DATA_HOME:-$HOME/.local/share}/icons/hicolor" 2>/dev/null || true

echo "✅ FreeCode instalado!"
if "$BIN_DIR/freecode" version >/dev/null 2>&1; then
  echo "   Conferido: $("$BIN_DIR/freecode" version)"
fi
echo "   Abrir pelo menu de aplicativos (procure \"FreeCode\") ou pelo terminal: freecode"
case ":$PATH:" in
  *":$BIN_DIR:"*)
    echo "   $BIN_DIR já está no seu PATH — o comando 'freecode' funciona em qualquer terminal novo."
    ;;
  *)
    echo "   ⚠️  $BIN_DIR ainda NÃO está no seu PATH, então 'freecode' sozinho não vai funcionar."
    echo "      Por enquanto use o caminho completo: $BIN_DIR/freecode"
    case "${SHELL:-}" in
      */fish)
        echo "      Pra corrigir no fish, rode uma vez:"
        echo "         fish_add_path $BIN_DIR"
        ;;
      */zsh)
        echo "      Pra corrigir no zsh, adicione ao ~/.zshrc:"
        echo "         export PATH=\"$BIN_DIR:\$PATH\""
        echo "      Depois abra um terminal novo (ou rode: source ~/.zshrc)."
        ;;
      *)
        echo "      Pra corrigir no bash, adicione ao ~/.bashrc:"
        echo "         export PATH=\"$BIN_DIR:\$PATH\""
        echo "      Depois abra um terminal novo (ou rode: source ~/.bashrc)."
        echo "      (usa zsh? é a mesma linha no ~/.zshrc; fish: fish_add_path $BIN_DIR)"
        ;;
    esac
    ;;
esac
echo "   Desinstalar: ./uninstall.sh"
