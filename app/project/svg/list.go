package svg

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/pkg/errors"
	"github.com/samber/lo"

	"projectforge.dev/projectforge/app/lib/filesystem"
	"projectforge.dev/projectforge/app/project"
	"projectforge.dev/projectforge/app/util"
)

func List(fs filesystem.FileLoader, logger util.Logger) ([]string, error) {
	files := fs.ListExtension("client/src/svg", "svg", nil, true, logger)
	return lo.Map(files, func(key string, _ int) string {
		return strings.TrimSuffix(key, util.ExtSVG)
	}), nil
}

func Content(prj *project.Project, fs filesystem.FileLoader, key string) (string, error) {
	if prj.AppIconSource() != "" && key == appKey {
		a, err := readArtwork(prj, fs)
		if err != nil {
			return "", err
		}
		return a.symbol(), nil
	}
	c, err := fs.ReadFile(svgPath(prj.Key, key))
	if err != nil {
		return "", errors.Wrapf(err, "unable to read svg file [%s]", key)
	}
	return string(c), nil
}

func Remove(prj string, fs filesystem.FileLoader, key string, logger util.Logger) error {
	return fs.Remove(svgPath(prj, key), logger)
}

func Contents(prj *project.Project, fs filesystem.FileLoader, logger util.Logger) ([]string, map[string]string, error) {
	return contents(prj, fs, "", logger)
}

func contents(prj *project.Project, fs filesystem.FileLoader, appIcon string, logger util.Logger) ([]string, map[string]string, error) {
	files, err := List(fs, logger)
	if err != nil {
		return nil, nil, err
	}
	if prj.AppIconSource() != "" {
		files = slices.DeleteFunc(files, func(k string) bool {
			return filepath.Clean(svgPath(prj.Key, k)) == filepath.Clean(prj.AppIconSource())
		})
	}
	if (appIcon != "" || prj.AppIconSource() != "") && !slices.Contains(files, appKey) {
		files = append(files, appKey)
	}
	// Sort by symbol key, since "file.svg" sorts after "file-code.svg".
	slices.Sort(files)
	ret := make(map[string]string, len(files))
	for _, f := range files {
		if f == appKey && appIcon != "" {
			ret[f] = appIcon
			continue
		}
		c, err := Content(prj, fs, f)
		if err != nil {
			return nil, nil, err
		}
		ret[f] = c
	}
	return files, ret, nil
}
