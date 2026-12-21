package typescript

import (
	"projectforge.dev/projectforge/app/file"
	"projectforge.dev/projectforge/app/lib/metamodel/enum"
	"projectforge.dev/projectforge/app/lib/metamodel/model"
	"projectforge.dev/projectforge/app/project/export/golang"
	"projectforge.dev/projectforge/app/util"
)

func tsFieldsAndConstructor(cols model.Columns, enums enum.Enums, ret *golang.Block) {
	lastRequired := -1
	for i, col := range cols {
		optional := col.Nullable || col.HasTag("optional-json")
		if !optional {
			lastRequired = i
		}
		ret.WF("  %s%s: %s;%s", col.Camel(), util.Choose(optional, "?", ""), tsType(col.Type, enums), col.CommentString())
	}
	ret.WB()
	// Only trailing arguments may be omitted. Earlier optional fields need
	// an explicit undefined to preserve the positions of required arguments.
	s := &util.StringSlice{}
	for i, col := range cols {
		t := tsType(col.Type, enums)
		switch {
		case i > lastRequired:
			s.Pushf("%s?: %s", col.Camel(), t)
		case col.Nullable || col.HasTag("optional-json"):
			s.Pushf("%s: %s | undefined", col.Camel(), t)
		default:
			s.Pushf("%s: %s", col.Camel(), t)
		}
	}
	args := s.JoinCommas()
	if len(args) < 106 {
		ret.WF("  constructor(%s) {", args)
	} else {
		ret.WF("  constructor(")
		for idx, col := range s.Slice {
			comma := util.Choose(idx+1 < len(s.Slice), ",", "")
			ret.WF("    %s%s", col, comma)
		}
		ret.W("  ) {")
	}
	for _, col := range cols {
		ret.WF("    this.%s = %s;", col.Camel(), col.Camel())
	}
	ret.W("  }")
}

func tsModel(m *model.Model, enums enum.Enums) (*golang.Block, error) {
	ret := golang.NewBlock("ts-model-"+m.Name, "ts")
	ret.WF("export class %s {", m.Proper())
	tsFieldsAndConstructor(m.Columns, enums, ret)
	err := tsFromObject(m.Columns, m, enums, ret)
	if err != nil {
		return nil, err
	}
	ret.W("}")
	ret.WB()
	ret.WF("export type %s = %s[];", m.ProperPlural(), m.Proper())
	return ret, nil
}

func tsModelContent(imps []string, m *model.Model, enums enum.Enums) (golang.Blocks, error) {
	var ret golang.Blocks
	if len(imps) > 0 {
		b := golang.NewBlock("imports", "ts")
		for _, l := range imps {
			b.W(l)
		}
		ret = append(ret, b)
	}
	n, err := tsModel(m, enums)
	if err != nil {
		return nil, err
	}
	ret = append(ret, n)
	return ret, nil
}

func ModelContent(m *model.Model, allEnums enum.Enums, imps []string, linebreak string) (*file.File, error) {
	dir := []string{"client", "src", m.PackageWithGroup("")}
	filename := m.Kebab()
	g := golang.NewGoTemplate(dir, filename+".ts")
	b, err := tsModelContent(imps, m, allEnums)
	if err != nil {
		return nil, err
	}
	g.AddBlocks(b...)
	return g.Render(linebreak)
}
