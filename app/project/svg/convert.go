package svg

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/nfnt/resize"
	"github.com/pkg/errors"
)

type iconAssets struct {
	dir   string
	files map[string][]byte
	img   image.Image
}

func (i *iconAssets) convert(ctx context.Context, tool string, args ...string) ([]byte, error) {
	name := args[len(args)-1]
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Dir = i.dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, errors.Wrapf(err, "%s failed generating [%s] %s", tool, name, strings.TrimSpace(string(out)))
	}
	data, err := os.ReadFile(filepath.Join(i.dir, name))
	if err != nil {
		return nil, errors.Wrapf(err, "%s did not produce [%s]", tool, name)
	}
	return data, nil
}

func (i *iconAssets) render(ctx context.Context, svg string) error {
	if err := os.WriteFile(filepath.Join(i.dir, "logo.svg"), []byte(svg), 0o600); err != nil {
		return err
	}
	b, err := i.convert(ctx, "inkscape", "-w", "1024", "-h", "1024", "logo.svg", "-o", "logo.png")
	if err != nil {
		return err
	}
	i.img, err = png.Decode(bytes.NewReader(b))
	if err != nil {
		return errors.Wrap(err, "invalid Inkscape PNG")
	}
	if i.img.Bounds().Size() != image.Pt(1024, 1024) {
		return errors.Errorf("unexpected Inkscape output size %v", i.img.Bounds())
	}
	return nil
}

func (i *iconAssets) png(path string, size uint) error {
	var buf bytes.Buffer
	if err := png.Encode(&buf, resize.Resize(size, size, i.img, resize.MitchellNetravali)); err != nil {
		return errors.Wrapf(err, "unable to encode [%s]", path)
	}
	i.files[path] = buf.Bytes()
	return nil
}

func (i *iconAssets) ico(ctx context.Context, path, sizes string) error {
	b, err := i.convert(ctx, "magick", "logo.png", "-define", "icon:auto-resize="+sizes, filepath.Base(path))
	if err != nil {
		return err
	}
	n := strings.Count(sizes, ",") + 1
	if len(b) < 6+16*n || binary.LittleEndian.Uint32(b) != 65536 || int(binary.LittleEndian.Uint16(b[4:])) != n {
		return errors.Errorf("invalid ICO header [%s]", path)
	}
	for idx := range n {
		entry := b[6+16*idx:]
		size, offset := binary.LittleEndian.Uint32(entry[8:]), binary.LittleEndian.Uint32(entry[12:])
		if size == 0 || uint64(size)+uint64(offset) > uint64(len(b)) {
			return errors.Errorf("invalid ICO frame [%s]", path)
		}
	}
	i.files[path] = b
	return nil
}
