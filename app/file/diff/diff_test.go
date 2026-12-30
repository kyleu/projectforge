package diff_test

import (
	"testing"

	"projectforge.dev/projectforge/app/file"
	"projectforge.dev/projectforge/app/file/diff"
	"projectforge.dev/projectforge/app/lib/filesystem"
)

func TestDiffs(t *testing.T) {
	t.Parallel()
	for _, x := range diff.AllExamples {
		diffs := x.Calc()
		t.Logf("%s: %d edits", x.File, len(diffs.Edits))
	}
}

func TestIgnoreMissingFile(t *testing.T) {
	t.Parallel()
	target, err := filesystem.NewFileSystem(t.TempDir(), false, "file")
	if err != nil {
		t.Fatal(err)
	}
	const ignored = ".github/CODEOWNERS"
	src := file.Files{file.NewFile(ignored, 0, nil), file.NewFile("README.md", 0, nil)}
	diffs, err := diff.FileLoader(nil, src, target, []string{ignored}, nil, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(diffs) != 1 || diffs[0].Path != "README.md" || diffs[0].Status != diff.StatusNew {
		t.Fatalf("expected only README.md to be created, got %+v", diffs)
	}
}
