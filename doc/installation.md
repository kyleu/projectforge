# Installation

## Pre-built binaries

Choose an archive for your operating system and processor from the [release page](https://github.com/kyleu/projectforge/releases).

### Homebrew

```shell
brew install kyleu/kyleu/projectforge
```

### deb, rpm and apk packages

Download the .deb, .rpm or .apk packages from the [release page](https://github.com/kyleu/projectforge/releases) and install them with the appropriate tools.

## Running with Docker

```shell
docker run -p 40000:40000 ghcr.io/kyleu/projectforge:latest
docker run -p 40000:40000 ghcr.io/kyleu/projectforge:latest-debug
```

## Build from source

For a published Go module that includes all required assets, run `go install projectforge.dev/projectforge@latest`.

Check the [development prerequisites](contributing.md#setup) before building from source. If the repository has no `client/package-lock.json`, replace `npm --prefix client ci` with `npm --prefix client install`.

```sh
git clone https://github.com/kyleu/projectforge projectforge
cd projectforge
./bin/bootstrap.sh
npm --prefix client ci
npm --prefix client run build
make build
./build/debug/projectforge --help
```

See [Contributing](contributing.md) for server startup and live reload.
