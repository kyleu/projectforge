#!/bin/bash

## Uses `tools/desktop` to build a desktop application, intended to be run from Docker

set -euo pipefail
dir="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
cd "$dir/.."

echo "starting Windows amd64 desktop build..."
if [[ -f template/windows/icon.ico ]]; then
  # Go links Windows resource objects found alongside the main package.
  rc=$(mktemp pficonXXXXXX)
  resource="${rc}_windows_amd64.syso"
  trap 'rm -f "$rc" "$resource"' EXIT
  printf '1 ICON "template/windows/icon.ico"\n' > "$rc"
  x86_64-w64-mingw32-windres -J rc -i "$rc" -O coff -o "$resource"
fi
GOOS=windows GOARCH=amd64 CC=x86_64-w64-mingw32-gcc CXX=x86_64-w64-mingw32-g++ go build -o ../../dist/windows_amd64/{{{ .Exec }}}
