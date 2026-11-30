#!/usr/bin/env bash
# Package a native, already-built desktop binary with all notices. Run on the
# target OS: CGo raylib binaries are not portable across operating systems.
set -euo pipefail
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
VERSION=${1:?usage: scripts/package-release.sh VERSION OS ARCH BINARY [OUTPUT_DIR]}
OS=${2:?target OS: linux macos windows}
ARCH=${3:?target architecture: amd64 arm64}
BINARY=${4:?path to native binary}
OUTPUT=${5:-"$ROOT/dist"}
# MSYS2's native Windows zip executable does not understand POSIX /d/...
# paths. Convert archive destinations at the shell boundary, while retaining
# ordinary POSIX paths on Linux and macOS.
if command -v cygpath >/dev/null 2>&1; then
  OUTPUT=$(cygpath -am "$OUTPUT")
fi
case "$OS" in linux|macos|windows) ;; *) echo "unsupported OS: $OS" >&2; exit 2;; esac
case "$ARCH" in amd64|arm64) ;; *) echo "unsupported architecture: $ARCH" >&2; exit 2;; esac
case "$VERSION" in *[!A-Za-z0-9._-]*|'') echo "unsafe version: $VERSION" >&2; exit 2;; esac
[ -f "$BINARY" ] || { echo "native binary not found: $BINARY" >&2; exit 1; }
STAGE=$(mktemp -d "${TMPDIR:-/tmp}/csmash-package.XXXXXX")
trap 'rm -rf "$STAGE"' EXIT
NAME="cannonsmash-modern-${VERSION}-${OS}-${ARCH}"
PACKAGE="$STAGE/$NAME"
umask 022
mkdir -p "$PACKAGE/licenses" "$OUTPUT"
for file in LICENSE NOTICE README.md; do cp "$ROOT/$file" "$PACKAGE/$file"; done
cp "$ROOT/packaging/README.txt" "$PACKAGE/START-HERE.txt"
cp "$ROOT"/licenses/* "$PACKAGE/licenses/"
cp "$ROOT/assets/fonts/LICENSE-DejaVu.txt" "$PACKAGE/licenses/DejaVu-source-provenance.txt"
mkdir -p "$PACKAGE/docs"
cp "$ROOT"/docs/{ARCHITECTURE,AUDIO,MOUSE-INVESTIGATION,PROVENANCE}.md "$PACKAGE/docs/"
find "$PACKAGE" -type f -exec chmod 0644 {} +
if [ "$OS" = macos ]; then
  APP="$PACKAGE/CannonSmash Modern.app"
  mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
  cp "$BINARY" "$APP/Contents/MacOS/csmash"
  chmod 755 "$APP/Contents/MacOS/csmash"
  cp "$ROOT/packaging/Info.plist" "$APP/Contents/Info.plist"
else
  cp "$BINARY" "$PACKAGE/csmash"
  [ "$OS" != windows ] || mv "$PACKAGE/csmash" "$PACKAGE/csmash.exe"
  if [ "$OS" = windows ]; then chmod 755 "$PACKAGE/csmash.exe"; else chmod 755 "$PACKAGE/csmash"; fi
fi
if [ "$OS" = linux ]; then
  ARCHIVE="$OUTPUT/$NAME.tar.gz"
  tar -C "$STAGE" -czf "$ARCHIVE" "$NAME"
  cmp "$BINARY" "$PACKAGE/csmash"
else
  command -v zip >/dev/null
  ARCHIVE="$OUTPUT/$NAME.zip"
  (CDPATH= cd -- "$STAGE" && zip -q -r "$ARCHIVE" "$NAME")
  if [ "$OS" = macos ]; then
    cmp "$BINARY" "$PACKAGE/CannonSmash Modern.app/Contents/MacOS/csmash"
  else
    cmp "$BINARY" "$PACKAGE/csmash.exe"
  fi
fi
if command -v sha256sum >/dev/null 2>&1; then
  ( CDPATH= cd -- "$OUTPUT" && sha256sum "$NAME".* > "SHA256SUMS-${OS}-${ARCH}" )
elif command -v shasum >/dev/null 2>&1; then
  ( CDPATH= cd -- "$OUTPUT" && shasum -a 256 "$NAME".* > "SHA256SUMS-${OS}-${ARCH}" )
else
  echo "SHA-256 checksum tool not found" >&2
  exit 1
fi
printf '%s\n' "$OUTPUT/$NAME.$([ "$OS" = windows ] && echo zip || echo tar.gz)"
