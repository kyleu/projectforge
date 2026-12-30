# Contributing

## Setup

Install Git, Bash, Make, Node.js with npm, and the Go version specified in `go.mod` in the [source repository]({{{ .Info.Sourcecode }}}).

<!-- $PF_SECTION_START(setup)$ -->
<!-- $PF_SECTION_END(setup)$ -->

Add the Go bin directory to your `PATH`. The bootstrap script installs development tools including qtc, Air, gofumpt, and gotestsum. If the checkout has no `client/package-lock.json`, use `npm --prefix client install` in place of `npm --prefix client ci`.

```sh
git clone {{{ .Info.Sourcecode }}} {{{ .CleanKey }}}
cd {{{ .CleanKey }}}
./bin/bootstrap.sh
npm --prefix client ci
```

## Build and run

```sh
npm --prefix client run build
make build
./build/debug/{{{ .Exec }}} server
```

Edit quicktemplate sources in `views/`{{{ if .HasModule "database" }}} and `queries/`{{{ end }}}. Run `./bin/templates.sh` to regenerate Go. For live reload, check the arguments in `.air.toml` before starting `./bin/dev.sh`. Air excludes `client/`. Run `./bin/build/client-watch.sh` with watchexec in a second terminal to rebuild client assets.

<!-- $PF_SECTION_START(development)$ -->
<!-- $PF_SECTION_END(development)$ -->

## Before submitting changes

Run the checks that cover your change. Install golangci-lint separately for `./bin/check.sh`. Use `./bin/format.sh` to format Go files and `./bin/test.sh` to run the app tests with the race detector.

```sh
npm --prefix client run build
npm --prefix client test
npm --prefix client run lint
GOEXPERIMENT=jsonv2 go test ./...
./bin/check.sh
make build
```

<!-- $PF_SECTION_START(checks)$ -->
<!-- $PF_SECTION_END(checks)$ -->
