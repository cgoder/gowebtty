#!/usr/bin/env bash
# Builds GoTTY.app (tray launcher + gotty server) and a DMG for sharing.
# Ad-hoc signed: distribute inside a trusted group; Gatekeeper will ask the
# recipient to right-click -> Open on first launch.
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT="$PWD"
APP="$ROOT/build/GoTTY.app"
DMG="$ROOT/build/GoTTY.dmg"
VERSION="$(git describe --tags --always --dirty 2>/dev/null || echo dev)"
BUILD_NUM="$(git rev-list --count HEAD 2>/dev/null || echo 1)"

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
	<key>CFBundleName</key><string>GoTTY</string>
	<key>CFBundleDisplayName</key><string>GoTTY</string>
	<key>CFBundleIdentifier</key><string>com.github.sorenisanerd.gotty</string>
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
hdiutil create -volname GoTTY -srcfolder "$APP" -ov -format UDZO "$DMG" >/dev/null

echo "built $APP"
echo "built $DMG"
