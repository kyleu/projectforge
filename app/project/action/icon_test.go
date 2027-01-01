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
	const fillColor = "#445566"
	const bg, pad, fill = "iosIconBackground", "iosIconPadding", "iosIconFill"
	apply := func(values util.ValueMap) {
		t.Helper()
		info, err := infoFromCfg(p, values)
		if err != nil {
			t.Fatal(err)
		}
		p.Info = info
	}
	apply(util.ValueMap{path: source, colors: "true", bg: " #071126 ", pad: "96", fill: fillColor})
	apply(util.ValueMap{})
	if p.Info.IOSBackground() != "#071126" || p.Info.IOSIconPadding != 96 || p.Info.IOSIconFill != fillColor {
		t.Fatal("lost iOS icon settings")
	}
	if p.Info.IconSource != source || !p.Info.IconOriginalColors {
		t.Fatal("lost icon settings")
	}
	if err := loadSchemata(); err != nil {
		t.Fatal(err)
	}
	if problems, err := schemaProject(schemata["project"], util.ToJSONBytes(p, false)); err != nil || len(problems) > 0 {
		t.Fatalf("schema: %v %v", problems, err)
	}
	for _, invalid := range []util.ValueMap{{bg: "#ffffff00"}, {fill: "red"}, {pad: "-1"}, {pad: "512"}, {pad: "abc"}} {
		if err := ProjectFromMap(p, invalid, false); err == nil || p.Info.IOSIconPadding != 96 {
			t.Fatalf("accepted invalid change %v", invalid)
		}
	}
	apply(util.ValueMap{path: "", colors: "false", bg: "", pad: "", fill: ""})
	if p.Info.IOSBackground() != "#ffffff" || p.Info.IOSIconPadding != 0 || p.Info.IOSIconFill != "" {
		t.Fatal("cannot clear iOS settings")
	}
	if p.Info.IconSource != "" || p.Info.IconOriginalColors {
		t.Fatal("cannot clear icon settings")
	}
}
