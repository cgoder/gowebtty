#!/usr/bin/env bash
# Builds GoWebTTY.app (tray launcher + gotty server) and a DMG for sharing.
# Ad-hoc signed: distribute inside a trusted group; Gatekeeper will ask the
# recipient to right-click -> Open on first launch.
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT="$PWD"
APP="$ROOT/build/GoWebTTY.app"
DMG="$ROOT/build/GoWebTTY.dmg"
VERSION="$(git describe --tags --always --dirty 2>/dev/null || echo dev)"
BUILD_NUM="$(git rev-list --count HEAD 2>/dev/null || echo 1)"

mkdir -p "$ROOT/build"
# Drop bundles from earlier names so the build dir only carries the current app.
find "$ROOT/build" -mindepth 1 -maxdepth 1 \( -name '*.app' -o -name '*.dmg' \) \
    ! -name "$(basename "$APP")" ! -name "$(basename "$DMG")" -exec rm -rf {} +

echo "==> gotty ($VERSION)"
CGO_ENABLED=0 go build -ldflags "-s -w -X main.Version=$VERSION" -o "$APP/Contents/Resources/gotty" .

echo "==> tray shell"
(cd desktop && CGO_ENABLED=0 go build -ldflags "-s -w" -o "$APP/Contents/MacOS/gotty-tray" .)

mkdir -p "$APP/Contents/Resources"
cp resources/GoTTY.icns "$APP/Contents/Resources/GoTTY.icns"

cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleName</key><string>GoWebTTY</string>
	<key>CFBundleDisplayName</key><string>GoWebTTY</string>
	<key>CFBundleIdentifier</key><string>com.github.cgoder.gowebtty</string>
	<key>CFBundleExecutable</key><string>gotty-tray</string>
	<key>CFBundleIconFile</key><string>GoTTY</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>CFBundleShortVersionString</key><string>$VERSION</string>
	<key>CFBundleVersion</key><string>$BUILD_NUM</string>
	<key>LSMinimumSystemVersion</key><string>12.0</string>
	<key>LSUIElement</key><true/>
	<key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
PLIST

echo "==> sign (ad-hoc)"
codesign --force --deep --sign - "$APP"

echo "==> DMG"
rm -f "$DMG" 2>/dev/null || true
hdiutil create -volname GoWebTTY -srcfolder "$APP" -ov -format UDZO "$DMG" >/dev/null

echo "built $APP"
echo "built $DMG"
