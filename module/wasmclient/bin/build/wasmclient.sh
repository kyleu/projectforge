#!/bin/bash

## Builds the WebAssembly library located at ./app/wasm

set -eo pipefail
dir="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
cd "$dir/../.."

echo "building {{{ .Name }}} WASM client library..."
mkdir -p assets/wasm
GOEXPERIMENT=jsonv2 GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o ./assets/wasm/{{{ .Exec }}}.wasm ./app/wasm/wasm_cmd/...
# $PF_SECTION_START(postbuild)$
# $PF_SECTION_END(postbuild)$
