package files_test

import (
	"strings"
	"testing"

	"projectforge.dev/projectforge/app/file"
	"projectforge.dev/projectforge/app/lib/filesystem"
	"projectforge.dev/projectforge/app/lib/metamodel"
	"projectforge.dev/projectforge/app/lib/metamodel/model"
	"projectforge.dev/projectforge/app/lib/types"
	"projectforge.dev/projectforge/app/project"
	"projectforge.dev/projectforge/app/project/export/files"
	"projectforge.dev/projectforge/app/util"
)

func TestModelSectionsAndManagedFields(t *testing.T) {
	t.Parallel()
	m := &model.Model{
		Name: "item", Package: "item", Tags: []string{"search"},
		Columns: model.Columns{
			{Name: "id", PK: true, Type: types.NewString()},
			{Name: "title", Type: types.NewString(), Search: true},
			{Name: "parent", Type: types.NewString(), Nullable: true, Tags: []string{"no-edit"}},
		},
		Relations: model.Relations{{Name: "parent", Table: "item", Src: []string{"parent"}, Tgt: []string{"id"}}},
	}
	p := project.NewProject("example", "")
	p.ExportArgs = &metamodel.Args{Models: model.Models{m}, Database: util.DatabaseSQLite}
	generate := func() file.Files {
		t.Helper()
		fs, err := files.ModelAll(m, p, "\n")
		if err != nil {
			t.Fatal(err)
		}
		return fs
	}
	plain := generate()
	sections := map[string][]string{
		"app/controller/item.go":  {"detail", "edit"},
		"app/item/item.go":        {"toData"},
		"app/item/service.go":     {"serviceFields", "serviceInit"},
		"app/item/servicelist.go": {"listWhere", "countWhere", "searchWhere"},
	}
	var names []string
	for _, keys := range sections {
		names = append(names, keys...)
	}
	m.Config = util.ValueMap{"sections": names}
	generated := generate()
	target, err := filesystem.NewFileSystem(t.TempDir(), false, "file")
	if err != nil {
		t.Fatal(err)
	}
	for path, keys := range sections {
		f := generated.Get(path)
		if f == nil || plain.Get(path) == nil {
			t.Fatalf("missing %s", path)
		}
		custom := f.Content
		for _, key := range keys {
			marker := "$PF_SECTION_START(" + key + ")$"
			if strings.Contains(plain.Get(path).Content, marker) || strings.Count(custom, marker) != 1 {
				t.Fatalf("expected one opt-in %s in %s", marker, path)
			}
			custom = strings.Replace(custom, marker, marker+"\n\t// custom "+key, 1)
		}
		if err := target.WriteFile(path, []byte(custom), 0, false); err != nil {
			t.Fatal(err)
		}
		if err := file.ReplaceSections(f, target); err != nil || f.Content != custom {
			t.Fatalf("failed to preserve sections in %s: %v", path, err)
		}
	}
	ctrl := generated.Get("app/controller/item.go").Content
	if !strings.Contains(ctrl, `delete(frm, "parent")`) || !strings.Contains(ctrl, "frm.Parent = ret.Parent") {
		t.Fatalf("managed field is writable in controller:\n%s", ctrl)
	}
	edit := generated.Get("views/vitem/Edit.html")
	if edit == nil || strings.Contains(edit.Content, "parent") || !strings.Contains(edit.Content, `"title"`) {
		t.Fatal("expected editable title and no parent field or autocomplete")
	}
}
