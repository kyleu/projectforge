package gohelper_test

import (
	"strings"
	"testing"

	"projectforge.dev/projectforge/app/lib/metamodel/model"
	"projectforge.dev/projectforge/app/lib/types"
	"projectforge.dev/projectforge/app/project/export/files/gohelper"
	"projectforge.dev/projectforge/app/project/export/golang"
)

func TestNullableStringRelation(t *testing.T) {
	t.Parallel()
	m := &model.Model{
		Name: "item",
		Columns: model.Columns{
			{Name: "owner", Type: types.NewString(), Nullable: true},
			{Name: "parent", Type: types.NewString()},
			{Name: "note", Type: types.NewString(), Nullable: true},
		},
		Relations: model.Relations{{Src: []string{"owner"}}, {Src: []string{"parent"}}},
	}
	g := golang.NewFile("item", nil, "item")
	b := gohelper.BlockToData(g, m, "sqlite")
	if !b.ContainsText("lo.EmptyableToPtr(i.Owner), i.Parent, i.Note") || !strings.Contains(g.Imports.Render("\n"), "github.com/samber/lo") {
		t.Fatalf("unexpected bindings %v or imports %v", b.Lines, g.Imports)
	}
	m.Relations = nil
	g = golang.NewFile("item", nil, "item")
	if gohelper.BlockToData(g, m, "sqlite").ContainsText("lo.") || len(g.Imports) != 0 {
		t.Fatal("nullable text alone should not add an import or convert empty values")
	}
}
