# Releasing {{{ .Name }}}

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

`./bin/build/release.sh` cleans the output directory and publishes a [GitHub release]({{{ .Info.Sourcecode }}}/releases) with draft mode off. The release includes checksums and a `{{{ .Key }}}_<version>_source.zip` source archive.{{{ if .Build.Changelog }}} GoReleaser uses GitHub for the changelog.{{{ end }}}
{{{ if not .Build.SkipDocker }}}
### Docker images

Pull `ghcr.io/{{{ .Info.Org }}}/{{{ .Key }}}:latest` or `ghcr.io/{{{ .Info.Org }}}/{{{ .Key }}}:latest-debug`. Versioned tags use the release version without the leading `v`, with `-debug` for the debug image.
{{{ end }}}{{{ if .Build.Homebrew }}}
### Homebrew

GoReleaser publishes a cask to `{{{ .Info.Org }}}/homebrew-{{{ .Info.Org }}}`.
{{{ end }}}{{{ if .Build.NFPMS }}}
### Linux packages

GoReleaser builds APK, DEB, and RPM packages with nFPM.
{{{ end }}}{{{ if .Build.BOM }}}
### Software bill of materials

GoReleaser generates a bill of materials for each archive.
{{{ end }}}{{{ if .BuildNotarize }}}
### Notarization

The macOS build runs `./tools/notarize/notarize.sh`.
{{{ end }}}{{{ if .Build.Signing }}}
### Signing

GoReleaser signs the checksum file.
{{{ end }}}{{{ if .Build.Snapcraft }}}
### Snapcraft

The build produces Snap packages. Publishing them is a separate step.
{{{ end }}}{{{ if .BuildDesktop }}}
### Desktop build

The release hook runs `./bin/build/desktop.release.sh` to package the server and web view.
{{{ end }}}{{{ if .BuildMobile }}}
### Mobile build
{{{ if .BuildAndroid }}}
- `./bin/build/android.sh` builds the Android application.{{{ end }}}{{{ if .BuildIOS }}}
- `./bin/build/ios.sh` builds the iOS application.{{{ end }}}
{{{ end }}}{{{ if .BuildWASM }}}
### Web build

The release hook runs `./bin/build/wasmrelease.sh` to build the WebAssembly package.
{{{ end }}}
<!-- $PF_SECTION_START(distribution)$ -->
<!-- $PF_SECTION_END(distribution)$ -->
