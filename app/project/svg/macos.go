package svg

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"

	"github.com/pkg/errors"

	"projectforge.dev/projectforge/app/lib/filesystem"
	"projectforge.dev/projectforge/app/project"
)

const desktopPath = "tools/desktop/template/"

func (i *iconAssets) desktop(ctx context.Context, fs filesystem.FileLoader, prj *project.Project) error {
	b, err := iconset(i.img)
	if err != nil {
		return errors.Wrap(err, "unable to create [icons.icns]")
	}
	i.files[desktopPath+"darwin/icons.icns"] = b
	if err := i.png(desktopPath+"linux/icon.png", 512); err != nil {
		return err
	}
	if err := i.ico(ctx, desktopPath+"windows/icon.ico", "256,128,64,48,32,16"); err != nil {
		return err
	}
	for scale, name := range []string{"background.png", "background@2x.png"} {
		path := desktopPath + "darwin/" + name
		if fs.Exists(path) {
			continue
		}
		bg, err := i.background(ctx, prj, name, scale+1)
		if err != nil {
			return err
		}
		i.files[path] = bg
	}
	return nil
}

func (i *iconAssets) background(ctx context.Context, prj *project.Project, name string, scale int) ([]byte, error) {
	color := "white"
	if prj.Theme != nil && prj.Theme.Light != nil && prj.Theme.Light.NavBackground != "" {
		color = prj.Theme.Light.NavBackground
	}
	size := fmt.Sprintf("%dx%d", 640*scale, 400*scale)
	args := []string{"-size", size, "-gravity"}
	if prj.Info != nil && (prj.Info.IconSource != "" || prj.Info.IconOriginalColors) {
		// Leave space below the artwork for the app and Applications folder.
		args = append(args, "north", "xc:"+color, "(", "logo.png", "-resize", fmt.Sprintf("%dx%d", 112*scale, 112*scale), ")",
			"-geometry", fmt.Sprintf("+0+%d", 32*scale), "-composite", name)
	} else {
		args = append(args, "center", "-background", color, "-fill", "black", "-font", "Helvetica-Neue", "-pointsize", fmt.Sprint(48*scale),
			"label:"+prj.Title(), name)
	}
	b, err := i.convert(ctx, "magick", args...)
	if err != nil {
		return nil, err
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, errors.Wrapf(err, "invalid [%s]", name)
	}
	if img.Bounds().Size() != image.Pt(640*scale, 400*scale) {
		return nil, errors.Errorf("incorrect dimensions for [%s]", name)
	}
	return b, nil
}
