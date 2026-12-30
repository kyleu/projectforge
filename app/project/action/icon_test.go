package action //nolint:testpackage // Exercise the same schema loader and form mapping as the UI.

import (
	"testing"

	"projectforge.dev/projectforge/app/project"
	"projectforge.dev/projectforge/app/util"
)

func TestIconInfo(t *testing.T) {
	t.Parallel()
	const colors, path = "iconOriginalColors", "iconSource"
	const source = "assets/logo.svg"
	p := project.NewProject("brand", ".")
	p.Name = "Brand"
	p.Info.Org = p.Key
	p.Package = "example.com/test"
	p.Info = infoFromCfg(p, util.ValueMap{path: source, colors: "true"})
	p.Info = infoFromCfg(p, util.ValueMap{})
	if p.Info.IconSource != source || !p.Info.IconOriginalColors {
		t.Fatal("lost icon settings")
	}
	if err := loadSchemata(); err != nil {
		t.Fatal(err)
	}
	if problems, err := schemaProject(schemata["project"], util.ToJSONBytes(p, false)); err != nil || len(problems) > 0 {
		t.Fatalf("schema: %v %v", problems, err)
	}
	p.Info = infoFromCfg(p, util.ValueMap{path: "", colors: "false"})
	if p.Info.IconSource != "" || p.Info.IconOriginalColors {
		t.Fatal("cannot clear icon settings")
	}
}
