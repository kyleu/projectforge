package svg

import (
	"strings"

	"github.com/pkg/errors"

	"projectforge.dev/projectforge/app/lib/filesystem"
	"projectforge.dev/projectforge/app/project"
	"projectforge.dev/projectforge/app/util"
)

const libraryPath = "app/util/svg.go"

func Build(fs filesystem.FileLoader, prj *project.Project, logger util.Logger) (int, error) {
	return Run(fs, libraryPath, prj, logger)
}

func Run(fs filesystem.FileLoader, tgt string, prj *project.Project, logger util.Logger) (int, error) {
	out, n, err := library(fs, prj, "", logger)
	if err != nil {
		return 0, err
	}
	return n, fs.WriteFile(tgt, []byte(out), filesystem.DefaultMode, true)
}

func library(fs filesystem.FileLoader, prj *project.Project, appIcon string, logger util.Logger) (string, int, error) {
	keys, markup, err := contents(prj, fs, appIcon, logger)
	if err != nil {
		return "", 0, err
	}
	if len(keys) == 0 {
		return "", 0, errors.New("no SVGs available")
	}
	svgs := make(SVGs, 0, len(keys))
	for _, key := range keys {
		mk := markup[key]
		if key != appKey || prj.AppIconSource() == "" {
			mk = cleanMarkup(strings.TrimSpace(mk))
			if !strings.Contains(mk, `id="svg-`) {
				return "", 0, errors.Errorf("no id for SVG [%s]", key)
			}
			mk = re.ReplaceAllLiteralString(mk, "")
		}
		svgs = append(svgs, &SVG{Key: key, Markup: mk})
	}
	return template(svgs, util.StringDetectLinebreak(svgs[0].Markup)), len(svgs), nil
}
