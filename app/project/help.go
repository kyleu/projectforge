package project

import (
	"strings"

	"projectforge.dev/projectforge/app/util"
)

var Helpers = func() map[string][]string {
	ret := map[string][]string{}
	add := func(k string, v string) {
		ret[k] = []string{v}
	}

	// project
	add("key", "The key of your project, lowercase letters only")
	add("name", "The project name is displayed in many places")
	add("icon", "SVG library key used for application artwork unless an app icon source is set")
	add("iconSource", "Optional project-relative SVG path, such as assets/logo.svg. Overrides the icon key for application artwork.")
	add("iosIconBackground", "Opaque #RRGGBB behind the iOS artwork. Defaults to white.")
	add("iosIconPadding", "Inset on each side of the 1024 px iOS icon, from 0 to 511 px.")
	add("iosIconFill", "Optional #RRGGBB for uncolored shapes on iOS. Keep original colors overrides this setting.")
	add("exec", "Your application's executable name, defaults to key")
	add("version", "Semantic version of the project")
	add("package", "Full Golang package, like github.com/org/key")
	add("args", "Arguments for your project when launched")
	add("port", "The TCP port used by your project's HTTP server")
	add("modules", "Project Forge modules used by this project")
	add("ignore", "Files ignored by your project")
	add("tags", "Tags for your project, not really used anywhere yet")

	// info
	add("org", "The GitHub organization responsible for this project")
	add("authorID", "The GitHub handle of the author of this project")
	add("authorName", "The full name of the author of this project")
	add("authorEmail", "The email address of the author of this project")
	add("team", "The team that owns this project")
	add("license", "The software license used by this project")
	add("homepage", "The main web page for this project")
	add("sourcecode", "The URL of this project's source repository")
	add("summary", "A one-line summary of this project")
	add("description", "A full multi-line description of this project")
	add("ci", "When to run CI")
	add("homebrew", "Override the URL to download Homebrew assets from")
	add("bundle", "App bundle used in iOS and macOS applications")
	add("signingIdentity", "Keychain identity to use for signing binaries")
	add("databaseEngine", "Primary database engine, used for DDL and seed data")
	add("slack", "Slack webhook for notifying after successful releases")
	add("channels", "Various communication channels used by this project")
	add("javaPackage", "The Java package used by the Android application")
	add("goVersion", "The version used for Go, defaults to \""+DefaultGoVersion+"\"")
	add("goBinary", "The binary used for Go, defaults to \"go\"")
	add("configVars", "Configuration variables for code generation")
	add("additionalPorts", "Additional ports used by this project")
	add("extraFiles", "Additional files to include in the builds")
	add("ignoredFiles", "Files that are ignored by code generation")
	add("deployments", "Files that track deployment of this app")
	add("envvars", "Additional environment variables used by this project")
	add("dockerPackages", "Additional packages to install for the Docker image")
	add("docs", "Documentation resources for this project")
	add("acronyms", "Custom acronyms, intended to be displayed capitalized")

	add("additionalPorts_example", util.ToJSON(AdditionalPortsExample))
	add("configVars_example", util.ToJSON(ConfigVarsExample))
	add("dockerPackages_example", util.ToJSON(DockerPackagesExample))
	add("docs_example", util.ToJSON(DocsExample))
	add("envvars_example", util.ToJSON(EnvVarsExample))
	add("extraFiles_example", util.ToJSON(ExtraFilesExample))

	return ret
}()

func CleanKey(key string) string {
	return strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(key, "-", "_"), "/", "_"), ".", "_")
}
