package typescript

import (
	"projectforge.dev/projectforge/app/file"
	"projectforge.dev/projectforge/app/lib/metamodel/enum"
	"projectforge.dev/projectforge/app/lib/metamodel/model"
	"projectforge.dev/projectforge/app/project/export/golang"
)

func tsEvent(evt *model.Event, enums enum.Enums) (*golang.Block, error) {
	ret := golang.NewBlock("ts-event-"+evt.Name, "ts")
	ret.WF("export class %s {", evt.Proper())
	cols := evt.Columns.NotDerived()
	tsFieldsAndConstructor(cols, enums, ret)
	err := tsFromObject(cols, evt, enums, ret)
	if err != nil {
		return nil, err
	}
	ret.W("}")
	ret.WB()
	ret.WF("export type %s = %s[];", evt.ProperPlural(), evt.Proper())
	return ret, nil
}

func tsEventContent(imps []string, evt *model.Event, enums enum.Enums) (golang.Blocks, error) {
	var ret golang.Blocks
	if len(imps) > 0 {
		b := golang.NewBlock("imports", "ts")
		for _, l := range imps {
			b.W(l)
		}
		ret = append(ret, b)
	}
	n, err := tsEvent(evt, enums)
	if err != nil {
		return nil, err
	}
	ret = append(ret, n)
	return ret, nil
}

func EventContent(evt *model.Event, allEnums enum.Enums, imps []string, linebreak string) (*file.File, error) {
	dir := []string{"client", "src", evt.PackageWithGroup("")}
	filename := evt.Kebab()
	g := golang.NewGoTemplate(dir, filename+".ts")
	b, err := tsEventContent(imps, evt, allEnums)
	if err != nil {
		return nil, err
	}
	g.AddBlocks(b...)
	return g.Render(linebreak)
}
