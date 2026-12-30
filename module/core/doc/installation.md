# Installation

## Pre-built binaries

Choose an archive for your operating system and processor from the [release page]({{{ .Info.Sourcecode }}}/releases).
{{{ if .Build.Homebrew }}}
### Homebrew

```shell
brew install {{{ .Info.Org }}}/{{{ .Info.Org }}}/{{{ .Key }}}
```
{{{ end }}}{{{ if .Build.NFPMS }}}
### deb, rpm and apk packages

Download the .deb, .rpm or .apk packages from the [release page]({{{ .Info.Sourcecode }}}/releases) and install them with the appropriate tools.
{{{ end }}}{{{ if not .Build.SkipDocker }}}
## Running with Docker

```shell
docker run{{{ .DockerPorts }}} ghcr.io/{{{ .Info.Org }}}/{{{ .Key }}}:latest
docker run{{{ .DockerPorts }}} ghcr.io/{{{ .Info.Org }}}/{{{ .Key }}}:latest-debug
```
{{{ end }}}
## Build from source

For a published Go module that includes all required assets, run `go install {{{ .Package }}}@latest`.

Check the [development prerequisites](contributing.md#setup) before building from source. If the repository has no `client/package-lock.json`, replace `npm --prefix client ci` with `npm --prefix client install`.

```sh
git clone {{{ .Info.Sourcecode }}} {{{ .Key }}}
cd {{{ .Key }}}
./bin/bootstrap.sh
npm --prefix client ci
npm --prefix client run build
make build
./build/debug/{{{ .Exec }}} --help
```

See [Contributing](contributing.md) for server startup and live reload.
