#!/usr/bin/env bash
# Regenerate screenshots/cisco-tui.png: runs the real TUI in a simulated
# terminal against a fake IOS switch (scripts/screenshot/bin/ssh), removes an
# ACL, renders the screen to HTML and captures it with headless Chrome/Chromium.
# Needs Go and Chrome or Chromium (set CHROME to override the path).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

if [[ -z "${CHROME:-}" ]]; then
    for c in chromium chromium-browser google-chrome \
        "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"; do
        if command -v "$c" >/dev/null 2>&1 || [[ -x "$c" ]]; then CHROME="$c"; break; fi
    done
fi
[[ -n "${CHROME:-}" ]] || { echo "Chrome/Chromium not found; set CHROME" >&2; exit 1; }

printf '[[devices]]\nhost = "192.0.2.1"\nname = "SW1"\n' > "$WORK/config.toml"

SIMPLECISCOTUI_CONFIG="$WORK/config.toml" \
PATH="$ROOT/scripts/screenshot/bin:$PATH" \
OUT="$WORK/screen.html" \
    go test -tags screenshot ./internal/tui -run TestScreenshot -count=1

mkdir -p screenshots
"$CHROME" --headless --no-sandbox --disable-gpu --hide-scrollbars \
    --force-device-scale-factor=2 --window-size=900,272 \
    --screenshot="$ROOT/screenshots/cisco-tui.png" "file://$WORK/screen.html" 2>/dev/null
echo "wrote screenshots/cisco-tui.png"
