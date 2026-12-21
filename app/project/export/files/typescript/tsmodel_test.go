package typescript_test

import (
	"strings"
	"testing"

	"projectforge.dev/projectforge/app/lib/metamodel/model"
	"projectforge.dev/projectforge/app/lib/types"
	"projectforge.dev/projectforge/app/project/export/files/typescript"
)

func TestOptionalFieldsAndPositionalArguments(t *testing.T) {
	t.Parallel()
	m := &model.Model{Name: "item", Package: "item", Columns: model.Columns{
		{Name: "first", Type: types.NewString(), Nullable: true},
		{Name: "second", Type: types.NewString()},
		{Name: "third", Type: types.NewString(), Tags: []string{"optional-json"}},
		{Name: "last", Type: types.NewString(), Nullable: true},
	}}
	f, err := typescript.ModelContent(m, nil, nil, "\n")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"first?: string;", "second: string;", "third?: string;", "last?: string;",
		"constructor(first: string | undefined, second: string, third?: string, last?: string)",
	} {
		if !strings.Contains(f.Content, want) {
			t.Fatalf("missing %q in %s", want, f.Content)
		}
	}
}
