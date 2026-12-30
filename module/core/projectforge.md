# Project Forge

[Project Forge](https://projectforge.dev) manages shared files for {{{ .Name }}}. The Go module is `{{{ .Package }}}`. Edit [project configuration](.projectforge/project.json){{{ if .HasModule "export" }}} and [export definitions](.projectforge/export/){{{ end }}} at their source.

Keep project-specific edits between matching `PF_SECTION_START` and `PF_SECTION_END` markers. Preserve the markers when editing. For a file maintained entirely in this repository, add its path to `info.ignoredFiles` in the project configuration.

<!-- $PF_SECTION_START(project)$ -->
<!-- $PF_SECTION_END(project)$ -->
{{{ if .Public }}}
## Modules

{{{ .ModuleMarkdown }}}{{{ end }}}
