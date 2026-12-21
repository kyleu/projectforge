package helper

import (
	"slices"
	"strings"

	"projectforge.dev/projectforge/app/lib/metamodel/model"
	"projectforge.dev/projectforge/app/project/export/golang"
)

// ModelSection emits a preservation point only for models that request it.
// The normal file.ReplaceSections pass restores the project's implementation.
func ModelSection(b *golang.Block, m *model.Model, key string, indent int) {
	if !slices.Contains(m.Config.GetStringArrayOpt("sections"), key) {
		return
	}
	pad := strings.Repeat("\t", indent)
	b.WF("%s// $PF_SECTION_START(%s)$", pad, key)
	b.WF("%s// $PF_SECTION_END(%s)$", pad, key)
}
