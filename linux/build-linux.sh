#!/usr/bin/env bash
# Monta os pacotes Linux do FreeCode em dist/:
#   FreeCode-<versão>-linux-amd64.tar.gz  (portátil + install.sh sem sudo)
#   freecode_<versão>_amd64.deb           (Ubuntu/Debian, se houver dpkg-deb)
# Precisa do Go no PATH: https://go.dev/dl/
set -euo pipefail
cd "$(dirname "$0")/.."
VERSION="$(grep -o 'const Version = "[^"]*"' config.go | cut -d'"' -f2)"
PKG="FreeCode-${VERSION}-linux-amd64"
echo "Empacotando $PKG"

mkdir -p dist
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/freecode .
./dist/freecode version

STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT
mkdir -p "$STAGE/$PKG"
cp dist/freecode linux/freecode.png linux/freecode.desktop \
   linux/install.sh linux/uninstall.sh linux/freecode-daemon.service \
   linux/LEIAME-LINUX.md LICENSE "$STAGE/$PKG/"
chmod +x "$STAGE/$PKG/freecode" "$STAGE/$PKG/install.sh" "$STAGE/$PKG/uninstall.sh"
tar -C "$STAGE" -czf "dist/$PKG.tar.gz" "$PKG"
echo "✅ dist/$PKG.tar.gz"

if command -v dpkg-deb >/dev/null 2>&1; then
  DEB="$STAGE/deb"
  mkdir -p "$DEB/DEBIAN" "$DEB/usr/local/bin" \
           "$DEB/usr/share/applications" \
           "$DEB/usr/share/icons/hicolor/512x512/apps" \
           "$DEB/usr/share/doc/freecode"
  install -m 0755 dist/freecode "$DEB/usr/local/bin/freecode"
  install -m 0644 linux/freecode.desktop "$DEB/usr/share/applications/freecode.desktop"
  install -m 0644 linux/freecode.png "$DEB/usr/share/icons/hicolor/512x512/apps/freecode.png"
  install -m 0644 linux/LEIAME-LINUX.md LICENSE "$DEB/usr/share/doc/freecode/"
  cat > "$DEB/DEBIAN/control" <<EOF
Package: freecode
Version: ${VERSION#v}
Section: devel
Priority: optional
Architecture: amd64
Maintainer: Nick (Instala Aí)
Description: Agente de código com IA grátis
 25 modelos free sem chave, Modo Infinity, Cloudflare embutida, Empresa 3D,
 Modo Call, IDE, conectores e loja de skills. Dados em ~/.freecode.
EOF
  find "$DEB" -type d -exec chmod 0755 {} +
  find "$DEB" -type d -exec chmod g-s {} +  # stage sob pasta setgid herda 2755 e o dpkg-deb recusa
  dpkg-deb --build --root-owner-group "$DEB" "dist/freecode_${VERSION#v}_amd64.deb" >/dev/null
  echo "✅ dist/freecode_${VERSION#v}_amd64.deb"
else
  echo "⚠️ dpkg-deb não encontrado: .deb pulado (tar.gz funciona em qualquer distro)"
fi
ls -la dist/*.tar.gz dist/*.deb 2>/dev/null
