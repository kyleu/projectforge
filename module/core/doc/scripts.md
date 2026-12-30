# Development scripts

Run from the repository root. [Contributing](contributing.md) covers initial setup and the build sequence.

## Build and reload

| Command | What it does |
| --- | --- |
| `./bin/bootstrap.sh` | Installs Air, qtc, gotestsum, gofumpt, go-cover-treemap, and Delve{{{ if .BuildMobile }}} plus gomobile and gobind{{{ end }}}. |
| `./bin/templates.sh` | Compiles changed quicktemplate directories under `views/`{{{ if .HasModule "database" }}} and `queries/`{{{ end }}}. Pass `force` to ignore cached hashes. |
| `npm --prefix client run build` | Typechecks and bundles client assets. |
| `./bin/build/client.sh` | Runs the bundler without typechecking. |
| `./bin/build/client-watch.sh` | Uses watchexec to rerun the bundler for CSS, TS and TSX changes. |
| `make build` | Regenerates templates and builds `build/debug/{{{ .Exec }}}`. |
| `make build-release` | Builds a stripped local binary in `build/release/`. `./bin/build/build.sh linux arm64` also sets the target and moves the result to `build/linux/arm64/`. |
| `./bin/dev.sh` | Loads development settings, runs template generation and `go mod tidy`, then starts [Air](../.air.toml). Air excludes `client/`. |
| `./bin/workspace.sh` | Runs the dev server and client watcher in split panes in iTerm2. |

## Check changes

- `./bin/test.sh` runs gotestsum with the race detector over `./app/...`. Pass `-c` to clear the test cache or `-w` to watch. Use `GOEXPERIMENT=jsonv2 go test ./...` for the whole module.
- `./bin/check.sh` runs golangci-lint. `./bin/format.sh` runs gofumpt, skipping compiled templates.
- `./bin/test-client.sh` runs client tests. `./bin/check-client.sh` typechecks and lints.

## Inspect a build

- `./bin/util/view-binary-size.sh` runs `go tool nm -size` on a release build and writes `tmp/nm.txt`.
- `./bin/util/view-cpu-profile.sh` and `./bin/util/view-mem-profile.sh` open recorded profiles from `tmp/cpu.pprof` and `tmp/mem.pprof` in pprof.
- `./bin/util/view-go-deps.sh` uses gomod and Graphviz to draw the dependency graph in `tmp/deps.svg`.

## Packaging

- `./bin/build/release-test.sh` builds a local [GoReleaser snapshot](releasing.md). `./bin/build/release.sh` publishes a release. Both clean `build/dist/`.
- `./bin/tag.sh --dry-run` previews a version after checking the worktree and fetching tags. Without `--dry-run` the script builds, stages changes, commits, tags, and pushes. The default increments the final version component.{{{ if .HasModule "android" }}}
- `./bin/build/android.sh` builds the Android library and application.{{{ end }}}{{{ if .BuildDesktop }}}
- `./bin/build/desktop.sh` builds the desktop application. The release hook runs `./bin/build/desktop.release.sh`.{{{ end }}}{{{ if .HasModule "ios" }}}
- `./bin/build/ios.sh` builds the iOS framework and application.{{{ end }}}

<!-- $PF_SECTION_START(project)$ -->
<!-- $PF_SECTION_END(project)$ -->
