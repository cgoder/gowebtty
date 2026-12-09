#!/usr/bin/env bash
# Build a double-clickable macOS .app bundle around gotty-desktop.
#
# Expects builds/gotty and builds/gotty-desktop to exist (make desktop-bundle
# takes care of both). The bundle keeps both binaries in Contents/MacOS so
# gotty-desktop finds gotty as a sibling without touching $PATH.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT="$ROOT/builds"
APP="$OUT/GoTTY Desktop.app"
BIN="$OUT/gotty-desktop"
GOTTY="$OUT/gotty"
ICON="$ROOT/resources/icon_192.png"

for f in "$BIN" "$GOTTY"; do
	if [ ! -x "$f" ]; then
		echo "bundle: missing $f (run: make desktop-bundle)" >&2
		exit 1
	fi
done

echo "bundle: creating $APP"
rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"

cp "$BIN" "$APP/Contents/MacOS/gotty-desktop"
cp "$GOTTY" "$APP/Contents/MacOS/gotty"
chmod +x "$APP/Contents/MacOS/"*

cat >"$APP/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleExecutable</key><string>gotty-desktop</string>
	<key>CFBundleIdentifier</key><string>dev.gotty.desktop</string>
	<key>CFBundleName</key><string>GoTTY Desktop</string>
	<key>CFBundleDisplayName</key><string>GoTTY</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>CFBundleShortVersionString</key><string>1.0.0</string>
	<key>CFBundleVersion</key><string>1</string>
	<key>CFBundleIconFile</key><string>AppIcon</string>
	<key>LSMinimumSystemVersion</key><string>11.0</string>
	<key>NSHighResolutionCapable</key><true/>
	<key>NSRequiresAquaSystemAppearance</key><false/>
</dict>
</plist>
PLIST

if [ -f "$ICON" ]; then
	TMP="$(mktemp -d)"
	trap 'rm -rf "$TMP"' EXIT
	ICONSET="$TMP/AppIcon.iconset"
	mkdir -p "$ICONSET"
	for size in 16 32 128 256 512; do
		sips -z "$size" "$size" "$ICON" --out "$ICONSET/icon_${size}x${size}.png" >/dev/null
		sips -z $((size * 2)) $((size * 2)) "$ICON" --out "$ICONSET/icon_${size}x${size}@2x.png" >/dev/null
	done
	iconutil -c icns "$ICONSET" -o "$APP/Contents/Resources/AppIcon.icns"
else
	echo "bundle: no icon at $ICON, skipping icns" >&2
fi

# Ad-hoc signature. Enough for local use; replace with a Developer ID for
# distribution.
codesign --force --deep --sign - "$APP" >/dev/null 2>&1 || \
	echo "bundle: ad-hoc codesign failed (app still runs locally)" >&2

echo "bundle: done"
echo "        open \"$APP\""
echo "        open \"$APP\" --args --profile shell"
