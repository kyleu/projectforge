package action

import (
	"context"

	"github.com/pkg/errors"

	"projectforge.dev/projectforge/app/project/svg"
	"projectforge.dev/projectforge/app/util"
)

const refreshMode = "refresh"

func onSVG(ctx context.Context, pm *PrjAndMods) *Result {
	ret := newResult(TypeSVG, pm.Prj, pm.Cfg, pm.Logger)

	target := pm.Cfg.GetStringOpt("target")
	if pm.Cfg.GetStringOpt("mode") == refreshMode {
		ret.AddLog("refreshing [%s] icons for project [%s]", util.OrDefault(target, "all"), pm.Prj.Key)
		err := svg.RefreshAppIcons(ctx, pm.Prj, pm.FS, target, pm.Logger)
		if err != nil {
			return errorResult(err, TypeSVG, pm.Cfg, pm.Logger)
		}
		return ret
	}

	if target != "" {
		return ret.WithError(errors.New("SVG target requires mode=refresh"))
	}
	count, err := svg.Build(pm.FS, pm.Prj, pm.Logger)
	if err != nil {
		return errorResult(err, TypeSVG, pm.Cfg, pm.Logger)
	}

	ret.AddLog("creating [%d] SVGs for project [%s]", count, pm.Prj.Key)

	return ret
}
