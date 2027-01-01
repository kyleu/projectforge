package svg

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"

	"github.com/pkg/errors"

	"projectforge.dev/projectforge/app/project"
)

const (
	iosCatalog  = "tools/ios/app/Assets.xcassets/AppIcon.appiconset/"
	IOSIconPath = iosCatalog + "1024.png"
	iosContents = `{
  "images": [
    {
      "filename": "1024.png",
      "idiom": "universal",
      "platform": "ios",
      "size": "1024x1024"
    }
  ],
  "info": {
    "author": "xcode",
    "version": 1
  }
}
`
)

// Render directly at the inset size so padding never resamples a rasterized icon.
func (i *iconAssets) ios(ctx context.Context, prj *project.Project, a *artwork) error {
	info := prj.Info
	if info == nil {
		info = &project.Info{}
	}
	if err := info.ValidateIOSIcon(); err != nil {
		return err
	}
	raw := a.renderWithFill(prj, info.IOSIconFill)
	if err := os.WriteFile(filepath.Join(i.dir, "ios.svg"), []byte(raw), 0o600); err != nil {
		return errors.Wrap(err, "unable to stage iOS artwork")
	}
	size := strconv.Itoa(project.IOSIconSize)
	inset := strconv.Itoa(info.IOSIconPadding)
	side := strconv.Itoa(project.IOSIconSize - 2*info.IOSIconPadding)
	b, err := i.convert(ctx, "rsvg-convert", "--width", side, "--height", side, "--page-width", size, "--page-height", size,
		"--left", inset, "--top", inset, "--background-color", info.IOSBackground(), "ios.svg", "-o", "ios.png")
	if err != nil {
		return errors.Wrap(err, "unable to render iOS artwork with librsvg")
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return errors.Wrap(err, "invalid iOS icon PNG")
	}
	if _, ok := img.(*image.RGBA); !ok || img.Bounds().Size() != image.Pt(project.IOSIconSize, project.IOSIconSize) {
		return errors.New("expected an opaque 1024x1024 RGB icon without an alpha channel")
	}
	i.files[IOSIconPath] = b
	i.files[iosCatalog+"Contents.json"] = []byte(iosContents)
	return nil
}
