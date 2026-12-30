# Releasing Project Forge

The [GoReleaser configuration](../tools/release/.goreleaser.yml) defines ZIP archives for macOS, Linux, and Windows, including amd64 and arm64 builds and a universal macOS executable.

## Check a snapshot

Follow the [development setup](contributing.md#setup) and install GoReleaser. Run these commands from the repository root. The snapshot command cleans `build/dist/` before writing new artifacts.

```sh
npm --prefix client run build
make build
npm --prefix client test
GOEXPERIMENT=jsonv2 go test ./...
./bin/build/release-test.sh
```

Check the archives in `build/dist/` against `checksums.txt`. Extract and run the packaged executable on each target.

<!-- $PF_SECTION_START(verification)$ -->
<!-- $PF_SECTION_END(verification)$ -->

## Publish

Verify the version, clean worktree, generated files, and release credentials. The [tag helper](scripts.md#packaging) pushes commits and tags. Check the release workflow before pushing a tag or publishing manually.

<!-- $PF_SECTION_START(workflow)$ -->
<!-- $PF_SECTION_END(workflow)$ -->

`./bin/build/release.sh` cleans the output directory and publishes a [GitHub release](https://github.com/kyleu/projectforge/releases) with draft mode off. The release includes checksums and a `projectforge_<version>_source.zip` source archive. GoReleaser uses GitHub for the changelog.

### Docker images

Pull `ghcr.io/kyleu/projectforge:latest` or `ghcr.io/kyleu/projectforge:latest-debug`. Versioned tags use the release version without the leading `v`, with `-debug` for the debug image.

### Homebrew

GoReleaser publishes a cask to `kyleu/homebrew-kyleu`.

### Linux packages

GoReleaser builds APK, DEB, and RPM packages with nFPM.

### Notarization

The macOS build runs `./tools/notarize/notarize.sh`.

### Signing

GoReleaser signs the checksum file.

### Snapcraft

The build produces Snap packages. Publishing them is a separate step.

### Desktop build

The release hook runs `./bin/build/desktop.release.sh` to package the server and web view.

### Mobile build

- `./bin/build/android.sh` builds the Android application.
- `./bin/build/ios.sh` builds the iOS application.

### Web build

The release hook runs `./bin/build/wasmrelease.sh` to build the WebAssembly package.

<!-- $PF_SECTION_START(distribution)$ -->
<!-- $PF_SECTION_END(distribution)$ -->
