#!/usr/bin/env bash
# Builds GoTTY.app: the MyGo tray shell plus the gotty server binary it spawns.
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT="$PWD"
APP="$ROOT/build/GoTTY.app"

mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"

echo "==> gotty"
CGO_ENABLED=0 go build -o "$APP/Contents/Resources/gotty" .

echo "==> tray shell"
(cd desktop && CGO_ENABLED=0 go build -o "$APP/Contents/MacOS/gotty-tray" .)

cat > "$APP/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleName</key><string>GoTTY</string>
	<key>CFBundleDisplayName</key><string>GoTTY</string>
	<key>CFBundleIdentifier</key><string>com.github.sorenisanerd.gotty</string>
	<key>CFBundleExecutable</key><string>gotty-tray</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>CFBundleShortVersionString</key><string>1.0.0</string>
	<key>CFBundleVersion</key><string>1</string>
	<key>LSMinimumSystemVersion</key><string>12.0</string>
	<key>LSUIElement</key><true/>
	<key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
PLIST

codesign --force --deep --sign - "$APP" 2>/dev/null || echo "codesign skipped"

echo "built $APP"
echo "open \"$APP\""
