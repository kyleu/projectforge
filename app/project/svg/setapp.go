package svg

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/pkg/errors"

	"projectforge.dev/projectforge/app/lib/filesystem"
	"projectforge.dev/projectforge/app/project"
	"projectforge.dev/projectforge/app/util"
)

const (
	targetDesktop = "desktop"
	targetIOS     = "ios"
	targetAndroid = "android"
	targetWeb     = "web"
	appKey        = "app"
)

func RefreshAppIcon(ctx context.Context, prj *project.Project, fs filesystem.FileLoader, logger util.Logger) error {
	return RefreshAppIcons(ctx, prj, fs, "all", logger)
}

func RefreshAppIcons(ctx context.Context, prj *project.Project, fs filesystem.FileLoader, target string, logger util.Logger) error {
	all := target == "" || target == "all"
	enabled := map[string]bool{
		targetWeb:     true,
		targetDesktop: prj.Build != nil && prj.Build.Desktop,
		targetIOS:     prj.Build != nil && prj.Build.IOS,
		targetAndroid: prj.Build != nil && prj.Build.Android,
	}
	if on, ok := enabled[target]; !all && !ok {
		return errors.Errorf("unknown icon target [%s]", target)
	} else if !all && !on {
		return errors.Errorf("icon target [%s] is disabled in project build settings", target)
	}
	a, err := readArtwork(prj, fs)
	if err != nil {
		return err
	}
	files := map[string][]byte{}
	if all {
		var appIcon string
		if prj.AppIconSource() != "" {
			appIcon = a.symbol()
		} else {
			key := util.OrDefault(prj.Icon, project.DefaultIcon)
			appIcon = strings.ReplaceAll(cleanMarkup(a.raw), "svg-"+key, "svg-app")
			files[svgRoot+"app.svg"] = []byte(appIcon)
		}
		out, _, err := library(fs, prj, appIcon, logger)
		if err != nil {
			return errors.Wrap(err, "unable to build SVG library")
		}
		files[libraryPath] = []byte(out)
	}
	dir, err := os.MkdirTemp("", "projectforge-icons-*")
	if err != nil {
		return errors.Wrap(err, "unable to stage icons")
	}
	defer func() { _ = os.RemoveAll(dir) }()
	icons := &iconAssets{dir: dir, files: files}
	raw := a.render(prj)
	if target != targetIOS {
		if err = icons.render(ctx, raw); err != nil {
			return errors.Wrapf(err, "unable to render [%s]", a.path)
		}
	}
	for _, key := range []string{targetWeb, targetDesktop, targetIOS, targetAndroid} {
		if !enabled[key] || (!all && key != target) {
			continue
		}
		switch key {
		case targetWeb:
			err = icons.web(ctx, raw)
		case targetDesktop:
			err = icons.desktop(ctx, fs, prj)
		case targetIOS:
			err = icons.ios(ctx, prj, a)
		case targetAndroid:
			err = icons.android()
		}
		if err != nil {
			return errors.Wrapf(err, "%s icons", key)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return publish(fs, files, a.path, logger)
}

// Only publish after every conversion succeeds. Check aliases as well as literal
// paths, since the source can be assets/logo.svg or a link to a generated file.
func publish(fs filesystem.FileLoader, files map[string][]byte, source string, logger util.Logger) error {
	src, _ := os.Stat(filepath.Join(fs.Root(), source))
	paths := slices.Sorted(maps.Keys(files))
	stage := ".pf-icons-" + util.RandomID()
	defer func() {
		if stage != "" && fs.Exists(stage) {
			_ = fs.RemoveRecursive(stage, logger)
		}
	}()
	var pending []string
	for _, p := range paths {
		dst, _ := os.Stat(filepath.Join(fs.Root(), p))
		if filepath.Clean(p) == source || (src != nil && dst != nil && os.SameFile(src, dst)) {
			continue
		}
		if fs.IsDir(p) {
			return errors.Errorf("icon destination [%s] is a directory", p)
		}
		if err := fs.CreateDirectory(filepath.Dir(p)); err != nil {
			return err
		}
		if err := fs.WriteFile(filepath.Join(stage, p), files[p], filesystem.DefaultMode, false); err != nil {
			return errors.Wrapf(err, "unable to stage [%s]", p)
		}
		pending = append(pending, p)
	}
	// Keep backups until the last move succeeds so a write failure can be undone.
	backup := func(idx int) string { return filepath.Join(stage, "old-"+strconv.Itoa(idx)) }
	var err error
	moved := 0
	for idx, p := range pending {
		if fs.Exists(p) {
			if err = fs.Move(p, backup(idx)); err != nil {
				break
			}
		}
		moved++
		if err = fs.Move(filepath.Join(stage, p), p); err != nil {
			break
		}
	}
	if err == nil {
		return nil
	}
	if e := rollback(fs, stage, pending[:moved], backup, logger); e != nil {
		msg := errors.Wrapf(err, "rollback failed, backups in [%s]: %v", stage, e)
		stage = ""
		return msg
	}
	return errors.Wrap(err, "unable to publish app icons")
}

func rollback(fs filesystem.FileLoader, stage string, moved []string, backup func(int) string, logger util.Logger) error {
	for idx := len(moved) - 1; idx >= 0; idx-- {
		p := moved[idx]
		if !fs.Exists(filepath.Join(stage, p)) {
			if err := fs.Remove(p, logger); err != nil {
				return err
			}
		}
		if fs.Exists(backup(idx)) {
			if err := fs.Move(backup(idx), p); err != nil {
				return err
			}
		}
	}
	return nil
}
