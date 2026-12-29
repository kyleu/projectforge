package gohelper

import (
	"strings"

	"projectforge.dev/projectforge/app/lib/metamodel"
	"projectforge.dev/projectforge/app/lib/metamodel/model"
	"projectforge.dev/projectforge/app/project/export/golang"
	"projectforge.dev/projectforge/app/util"
)

// Events and models can share a package. Keep their field identifiers independent.
func fieldID(m metamodel.StringProvider, c *model.Column) string {
	return m.Camel() + "Field" + c.Proper()
}

func columnID(m *model.Model, c *model.Column) string {
	if c.SQL() == c.CamelNoReplace() {
		return fieldID(m, c)
	}
	return m.Camel() + "Column" + c.Proper()
}

func SQLColumns(m *model.Model, cols model.Columns) string {
	names := make([]string, len(cols))
	for i, c := range cols {
		names[i] = columnID(m, c)
	}
	return strings.Join(names, ", ")
}

func AddFieldConstants(g *golang.File, m metamodel.StringProvider, cols model.Columns) {
	if len(cols) == 0 {
		return
	}
	type constant struct{ name, value string }
	fields := make([]constant, 0, len(cols))
	for _, c := range cols {
		fields = append(fields, constant{fieldID(m, c), c.CamelNoReplace()})
	}
	if db, ok := m.(*model.Model); ok && !db.SkipDatabase() {
		for _, c := range cols.NotDerived() {
			if c.SQL() != c.CamelNoReplace() {
				fields = append(fields, constant{columnID(db, c), c.SQL()})
			}
		}
	}
	ret := golang.NewBlock(m.Proper()+"Fields", "const")
	if len(fields) == 1 {
		ret.WF("const %s = %q", fields[0].name, fields[0].value)
	} else {
		ret.W("const (")
		width := 0
		for _, f := range fields {
			width = max(width, len(f.name))
		}
		for _, f := range fields {
			ret.WF("\t%s = %q", util.StringPad(f.name, width), f.value)
		}
		ret.W(")")
	}
	g.AddBlocks(ret)
}
