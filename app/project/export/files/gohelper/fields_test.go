package gohelper_test

import (
	"strings"
	"testing"

	"projectforge.dev/projectforge/app/lib/metamodel"
	"projectforge.dev/projectforge/app/lib/metamodel/model"
	"projectforge.dev/projectforge/app/lib/types"
	"projectforge.dev/projectforge/app/project/export/files/gohelper"
	"projectforge.dev/projectforge/app/project/export/files/gomodel"
	"projectforge.dev/projectforge/app/project/export/golang"
)

const (
	entryName   = "entry"
	ownerColumn = "owner_key"
)

func TestFieldIdentifiers(t *testing.T) {
	t.Parallel()
	m := &model.Model{Name: entryName, Package: entryName, Columns: model.Columns{
		{Name: ownerColumn, Type: types.NewString(), PK: true, SQLOverride: "owner_fk", ProperOverride: "OwnerRef"},
		{Name: "position", Type: types.NewInt(0), PK: true},
		{Name: "started_at", Type: types.NewTimestamp(), Indexed: true},
	}}
	args := &metamodel.Args{Database: "sqlite"}
	g := golang.NewFile(m.Package, nil, m.Name)
	gohelper.AddFieldConstants(g, m, m.Columns)
	fd, err := gohelper.BlockFieldDescs(m.Columns, m)
	if err != nil {
		t.Fatal(err)
	}
	g.AddBlocks(fd)
	keys, err := g.Render("\n")
	if err != nil {
		t.Fatal(err)
	}
	maps, err := gomodel.ModelMap(m, args, "\n")
	if err != nil {
		t.Fatal(err)
	}
	diff, err := gomodel.ModelDiff(m, args, "\n")
	if err != nil {
		t.Fatal(err)
	}
	array, err := gomodel.Models(m, args, "1.26", "\n")
	if err != nil {
		t.Fatal(err)
	}
	content := strings.Join(strings.Fields(keys.Content+maps.Content+diff.Content+array.Content), " ")
	for _, want := range []string{
		`entryFieldOwnerRef = "ownerKey"`, `entryColumnOwnerRef = "owner_fk"`, `entryFieldPosition = "position"`,
		"Key: entryFieldOwnerRef,", "Type: util.KeyString", "case entryFieldOwnerRef:", "entryFieldOwnerRef: e.OwnerRef",
		"K: entryFieldOwnerRef, V: e.OwnerRef", "util.NewDiff(entryFieldOwnerRef,", "xx.StartedAt.Equal(startedAt)", "xx.StartedAt.Equal(v)",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("missing %q", want)
		}
	}
	if got := gohelper.SQLColumns(m, m.PKs()); got != "entryColumnOwnerRef, entryFieldPosition" {
		t.Errorf("composite key used %q", got)
	}
}

func TestEventFields(t *testing.T) {
	t.Parallel()
	event := &model.Event{Name: "opened", Columns: model.Columns{{Name: ownerColumn, Type: types.NewString()}}}
	g := golang.NewFile(entryName, nil, event.Name)
	gohelper.AddFieldConstants(g, event, event.Columns)
	g.AddBlocks(gohelper.ToMap(event, event.Columns))
	f, err := g.Render("\n")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(f.Content, "openedFieldOwnerKey") != 2 || strings.Contains(f.Content, "openedColumn") {
		t.Errorf("unexpected event fields: %s", f.Content)
	}
}
