package gohelper

import (
	"fmt"
	"strings"

	"github.com/samber/lo"

	"projectforge.dev/projectforge/app/lib/metamodel/model"
	"projectforge.dev/projectforge/app/lib/types"
	"projectforge.dev/projectforge/app/project/export/files/helper"
	"projectforge.dev/projectforge/app/project/export/golang"
	"projectforge.dev/projectforge/app/util"
)

func IsComplicated(t string) bool {
	return t == types.KeyAny || t == types.KeyList || t == types.KeyMap || t == types.KeyOrderedMap || t == types.KeyNumericMap || t == types.KeyReference
}

func BlockToData(g *golang.File, m *model.Model, database string) *golang.Block {
	ret := golang.NewBlock(m.Proper(), "func")
	ret.WF("func (%s *%s) ToData() []any {", m.FirstLetter(), m.Proper())
	helper.ModelSection(ret, m, "toData", 1)
	calls := lo.Map(m.Columns.NotDerived(), func(c *model.Column, _ int) string {
		// Nullable string keys use the empty Go value for an absent relationship.
		if c.Nullable && c.Type.Key() == types.KeyString && m.Relations.ContainsSource(c.Name) {
			g.AddImport(helper.ImpLo)
			return fmt.Sprintf("lo.EmptyableToPtr(%s.%s),", m.FirstLetter(), c.Proper())
		}
		if IsComplicated(c.Type.Key()) && helper.SimpleJSON(database) {
			return fmt.Sprintf("util.ToJSON(%s.%s),", m.FirstLetter(), c.Proper())
		} else {
			return fmt.Sprintf("%s.%s,", m.FirstLetter(), c.Proper())
		}
	})
	lines := util.JoinLines(calls, " ", 120)
	if len(lines) == 1 && len(lines[0]) < 100 {
		ret.WF("\treturn []any{%s}", strings.TrimSuffix(lines[0], ","))
	} else {
		ret.W("\treturn []any{")
		lo.ForEach(lines, func(l string, _ int) {
			ret.WF("\t\t%s", l)
		})
		ret.W("\t}")
	}
	ret.W("}")
	return ret
}
