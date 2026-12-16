#!/bin/sh
# install.sh: build cisco-tui from the main branch into ~/.local/bin/simpleciscotui.
# curl -fsSL https://raw.githubusercontent.com/baldwinsung/cisco-tui/main/install.sh | sh
set -eu

URL=https://github.com/baldwinsung/cisco-tui/archive/refs/heads/main.tar.gz

main() {  # the whole script is read before anything runs (curl | sh)
  command -v go >/dev/null || die "Go 1.24+ is required: https://go.dev/dl/"
  command -v ssh >/dev/null || die "the ssh client is required"
  dest=$HOME/.local/bin
  mkdir -p "$dest"
  tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
  curl -fsSL -o "$tmp/src.tar.gz" "$URL" || die "download failed"
  tar -xzf "$tmp/src.tar.gz" -C "$tmp"
  echo "building..."
  (cd "$tmp/cisco-tui-main" && go build -o "$dest/simpleciscotui" .) || die "build failed"
  echo "installed $dest/simpleciscotui"
  case ":$PATH:" in *":$dest:"*) ;; *) echo "Add ~/.local/bin to your PATH, or run it as ~/.local/bin/simpleciscotui" ;; esac
}

die() { echo "install.sh: $1" >&2; exit 1; }

main
