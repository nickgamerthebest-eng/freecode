#!/usr/bin/env bash
# Monta os pacotes macOS do FreeCode em dist/:
#   FreeCode-<versão>-mac-arm64.zip  (Apple Silicon M1/M2/M3/M4)
#   FreeCode-<versão>-mac-amd64.zip  (Intel)
# Cada zip traz FreeCode.app (ícone logo F, Info.plist) + LEIAME-MAC.md
# + LICENSE. Sem assinatura Apple paga: primeira abertura é botão
# direito > Abrir (explicado no LEIAME). Precisa do Go: https://go.dev/dl/
set -euo pipefail
cd "$(dirname "$0")/.."
VERSION="$(grep -o 'const Version = "[^"]*"' config.go | cut -d'"' -f2)"
echo "Empacotando FreeCode $VERSION pra macOS (arm64 + amd64)"

mkdir -p dist
STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT

for ARCH in arm64 amd64; do
  PKG="FreeCode-${VERSION}-mac-${ARCH}"
  APP="$STAGE/$PKG/FreeCode.app"
  mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"

  CGO_ENABLED=0 GOOS=darwin GOARCH="$ARCH" go build -trimpath \
    -ldflags="-s -w" -o "$APP/Contents/MacOS/freecode" .
  chmod +x "$APP/Contents/MacOS/freecode"
  cp mac/freecode.icns "$APP/Contents/Resources/freecode.icns"

  cat > "$APP/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleName</key>
	<string>FreeCode</string>
	<key>CFBundleDisplayName</key>
	<string>FreeCode</string>
	<key>CFBundleIdentifier</key>
	<string>com.freecode.app</string>
	<key>CFBundleVersion</key>
	<string>${VERSION#v}</string>
	<key>CFBundleShortVersionString</key>
	<string>${VERSION#v}</string>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>CFBundleExecutable</key>
	<string>freecode</string>
	<key>CFBundleIconFile</key>
	<string>freecode</string>
	<key>LSMinimumSystemVersion</key>
	<string>11.0</string>
	<key>NSHighResolutionCapable</key>
	<true/>
	<key>NSHumanReadableCopyright</key>
	<string>FreeCode — MIT, Nick (Instala Aí)</string>
</dict>
</plist>
EOF
  printf 'APPL????' > "$APP/Contents/PkgInfo"

  cp mac/LEIAME-MAC.md LICENSE "$STAGE/$PKG/"
  # permissões limpas no zip (stage pode herdar 770/660 do ambiente)
  find "$STAGE/$PKG" -type d -exec chmod 755 {} +
  find "$STAGE/$PKG" -type f -exec chmod 644 {} +
  chmod 755 "$APP/Contents/MacOS/freecode"
  # zip com permissões Unix preservadas (executável dentro do .app)
  (cd "$STAGE" && zip -qry "$OLDPWD/dist/$PKG.zip" "$PKG")
  echo "✅ dist/$PKG.zip"
done
ls -la dist/*-mac-*.zip
