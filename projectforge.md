# Project Forge

[Project Forge](https://projectforge.dev) manages shared files for Project Forge. The Go module is `projectforge.dev/projectforge`. Edit [project configuration](.projectforge/project.json) and [export definitions](.projectforge/export/) at their source.

Keep project-specific edits between matching `PF_SECTION_START` and `PF_SECTION_END` markers. Preserve the markers when editing. For a file maintained entirely in this repository, add its path to `info.ignoredFiles` in the project configuration.

<!-- $PF_SECTION_START(project)$ -->
<!-- $PF_SECTION_END(project)$ -->

## Modules

- [android](./doc/module/android.md)
- [core](./doc/module/core.md)
- [demo](./doc/module/demo.md)
- [desktop](./doc/module/desktop.md)
- [docbrowse](./doc/module/docbrowse.md)
- [export](./doc/module/export.md)
- [filesystem](./doc/module/filesystem.md)
- [git](./doc/module/git.md)
- [help](./doc/module/help.md)
- [ios](./doc/module/ios.md)
- [jsonschema](./doc/module/jsonschema.md)
- [jsx](./doc/module/jsx.md)
- [marketing](./doc/module/marketing.md)
- [mcp](./doc/module/mcp.md)
- [metamodel](./doc/module/metamodel.md)
- [metaschema](./doc/module/metaschema.md)
- [notarize](./doc/module/notarize.md)
- [playwright](./doc/module/playwright.md)
- [plot](./doc/module/plot.md)
- [process](./doc/module/process.md)
- [richedit](./doc/module/richedit.md)
- [search](./doc/module/search.md)
- [task](./doc/module/task.md)
- [themecatalog](./doc/module/themecatalog.md)
- [tui](./doc/module/tui.md)
- [types](./doc/module/types.md)
- [uidocs](./doc/module/uidocs.md)
- [upgrade](./doc/module/upgrade.md)
- [wasmserver](./doc/module/wasmserver.md)
- [websocket](./doc/module/websocket.md)
