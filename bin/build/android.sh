#!/bin/bash

## Builds Android AAR and debug APK zips.
##
## Usage:
##   ./bin/build/android.sh [version]
##
## Arguments:
##   version  Version tag for output filenames (default: 0.0.0).
##
## Requires:
##   - Go toolchain and gomobile
##   - Android SDK/NDK, Gradle 7, and JDK 11
##   - zip
##
## Outputs:
##   - build/dist/projectforge_<version>_android_aar.zip
##   - build/dist/projectforge_<version>_android_apk.zip

set -eo pipefail
dir="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
cd "$dir/../.."

require_cmd() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "error: required command '$1' not found${2:+ ($2)}" >&2
    exit 1
  fi
}

require_cmd go "install Go from https://go.dev/dl/"
require_cmd gomobile "install via 'go install golang.org/x/mobile/cmd/gomobile@latest'"
require_cmd gradle "install Gradle 7"
require_cmd zip "install zip from your package manager"

# gomobile runs javac from PATH, while Gradle uses JAVA_HOME for its JVM.
is_jdk_11() {
  [[ -n "$1" && -x "$1/bin/javac" && -r "$1/release" ]] && grep -Eq '^JAVA_VERSION="11[."]' "$1/release"
}

if ! is_jdk_11 "${JAVA_HOME:-}"; then
  if [[ -x /usr/libexec/java_home ]]; then
    JAVA_HOME=$(/usr/libexec/java_home -F -v 11 2>/dev/null || true)
  elif command -v javac >/dev/null 2>&1; then
    javac_path=$(readlink -f "$(command -v javac)")
    JAVA_HOME=${javac_path%/bin/javac}
  fi
fi
if ! is_jdk_11 "${JAVA_HOME:-}"; then
  echo "error: Android builds require JDK 11. Set JAVA_HOME to its installation directory." >&2
  exit 1
fi
export JAVA_HOME
export PATH="$JAVA_HOME/bin:$PATH"
echo "Building Android with JDK 11 at $JAVA_HOME"

TGT=$1
[ "$TGT" ] || TGT="0.0.0"

echo "building gomobile for Android..."
mkdir -p build/dist/mobile_android_arm64
GOARCH=arm64 time gomobile bind -o build/dist/mobile_android_arm64/projectforge.aar -target=android -androidapi 21 projectforge.dev/projectforge/app/cmd
echo "gomobile for Android completed successfully, building distribution..."
cd "build/dist/mobile_android_arm64"
zip -r "../projectforge_${TGT}_android_aar.zip" .

echo "creating Android project..."
cd "$dir/../.."
mkdir -p build/dist/mobile_android_app_arm64
cp -R tools/android/* build/dist/mobile_android_app_arm64

echo "building Android project..."
cd build/dist/mobile_android_app_arm64
rm -rf ./app/libs
mkdir -p ./app/libs
cp ../mobile_android_arm64/projectforge.aar ./app/libs/
cp ../mobile_android_arm64/projectforge-sources.jar ./app/libs/

gradle -Dorg.gradle.java.home="$JAVA_HOME" assembleDebug
cd app/build/outputs/apk/debug
zip -r "$dir/../../build/dist/projectforge_${TGT}_android_apk.zip" .

echo "Output written to [./build/dist/projectforge_${TGT}_android_aar.zip] and [./build/dist/projectforge_${TGT}_android_apk.zip]"
