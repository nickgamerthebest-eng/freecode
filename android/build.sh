#!/bin/bash
# Build manual do APK (sem Gradle): aapt2 + javac + d8 + zipalign + apksigner
set -e
cd "$(dirname "$0")"
export JAVA_HOME="$PWD/toolchain/jdk"
export PATH="$JAVA_HOME/bin:$PATH"
BT="$PWD/toolchain/sdk/build-tools/35.0.0"
AJAR="$PWD/toolchain/sdk/platforms/android-35/android.jar"
OUT=build; rm -rf "$OUT"; mkdir -p "$OUT/classes" "$OUT/dex"
"$BT/aapt2" compile --dir app/src/main/res -o "$OUT/res.zip"
"$BT/aapt2" link -o "$OUT/unsigned.apk" -I "$AJAR" --manifest app/src/main/AndroidManifest.xml \
  --min-sdk-version 24 --target-sdk-version 35 --version-code 33 --version-name "0.9.14-beta" \
  -A app/src/main/assets "$OUT/res.zip"
"$JAVA_HOME/bin/javac" -encoding UTF-8 -source 17 -target 17 -cp "$AJAR" -d "$OUT/classes" \
  app/src/main/java/com/freecode/app/MainActivity.java
"$BT/d8" --lib "$AJAR" --min-api 24 --output "$OUT/dex" $(find "$OUT/classes" -name '*.class')
cd "$OUT/dex" && zip -q ../unsigned.apk classes.dex && cd ../..
"$BT/zipalign" -f 4 "$OUT/unsigned.apk" "$OUT/aligned.apk"
if [ ! -f debug.keystore ]; then
  "$JAVA_HOME/bin/keytool" -genkeypair -keystore debug.keystore -storepass android \
    -alias androiddebugkey -keypass android -keyalg RSA -keysize 2048 -validity 10000 \
    -dname "CN=FreeCode Debug,O=Instala Ai,C=BR" >/dev/null 2>&1
fi
"$BT/apksigner" sign --ks debug.keystore --ks-pass pass:android --key-pass pass:android \
  --out FreeCode-android-beta.apk "$OUT/aligned.apk"
"$BT/apksigner" verify --verbose FreeCode-android-beta.apk | head -3
"$BT/aapt2" dump badging FreeCode-android-beta.apk | head -5
ls -lh FreeCode-android-beta.apk
