#!/usr/bin/env bash
# Requisitos: Go 1.23+, Node 18+, JDK 17, Android SDK. Ejecutar desde heart-android/
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
# 1) Interfaz web -> carpeta ./web (se embebe en el binario)
( cd "$ROOT/heart-web" && npm install && npm run build )
rm -rf "$ROOT/web" && cp -r "$ROOT/heart-web/out" "$ROOT/web"
# 2) Servidor Go para Android ARM64 (sin CGO: SQLite es puro Go)
mkdir -p "$ROOT/heart-android/app/src/main/jniLibs/arm64-v8a"
( cd "$ROOT" && go get golang.org/x/crypto/x509roots/fallback && \
  GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags "androidapp nosystray" -trimpath -ldflags="-s -w" \
  -o "$ROOT/heart-android/app/src/main/jniLibs/arm64-v8a/libheart.so" . )
# 3) APK
cd "$ROOT/heart-android"
[ -f gradlew ] && ./gradlew assembleDebug || gradle assembleDebug
echo "APK: app/build/outputs/apk/debug/app-debug.apk"
