package gohelper

import (
	"strconv"
	"strings"

	"projectforge.dev/projectforge/app/lib/metamodel"
	"projectforge.dev/projectforge/app/lib/metamodel/model"
	"projectforge.dev/projectforge/app/lib/types"
	"projectforge.dev/projectforge/app/project/export/golang"
)

func BlockFieldDescs(cols model.Columns, str metamodel.StringProvider) (*golang.Block, error) {
	ret := golang.NewBlock(str.Proper(), "struct")
	var constants []string
	ret.WF("var %sFieldDescs = util.FieldDescs{", str.Proper())
	for _, c := range cols.NotDerived() {
		t := strings.TrimPrefix(c.Type.String(), "ref:")
		if idx := strings.LastIndex(t, "/"); idx > -1 {
			t = t[idx+1:]
		}
		if c.Type.Key() == types.KeyNumericMap {
			t = types.KeyMap
		}

		title, typ := strconv.Quote(c.Title()), fieldType(t)
		if title == typ {
			typ = str.Camel() + "Type" + c.Proper()
			constants = append(constants, "const "+typ+" = "+title)
			title = typ
		}
		msg := "\t{Key: %s, Title: %s"
		args := []any{fieldID(str, c), title}
		if c.Help != "" {
			msg += ", Description: %q"
			args = append(args, c.Help)
		}
		msg += ", Type: %s"
		args = append(args, typ)

		if c.Example != "" {
			msg += ", Default: %q"
			args = append(args, c.Example)
		}
		msg += "},"

		ret.WF(msg, args...)
	}
	ret.W("}")
	if len(constants) > 0 {
		ret.Lines = append(append(constants, ""), ret.Lines...)
	}
	return ret, nil
}

func fieldType(t string) string {
	switch t {
	case types.KeyBool:
		return "util.KeyBool"
	case types.KeyFloat:
		return "util.KeyFloat"
	case types.KeyInt:
		return "util.KeyInt"
	case types.KeyMap:
		return "util.KeyMap"
	case types.KeyString:
		return "util.KeyString"
	case "[]string":
		return "util.KeyStringList"
	case types.KeyTimestamp:
		return "util.KeyTimestamp"
	case types.KeyUUID:
		return "util.KeyUUID"
	default:
		return strconv.Quote(t)
	}
}
