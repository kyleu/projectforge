package svg

import (
	"encoding/xml"
	"fmt"
	"html"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/pkg/errors"

	"projectforge.dev/projectforge/app/lib/filesystem"
	"projectforge.dev/projectforge/app/project"
	"projectforge.dev/projectforge/app/util"
)

const svgElement = "svg"

type artwork struct {
	path       string
	raw        string
	root       xml.StartElement
	start, end int64
	fillAt     int64
}

func readArtwork(prj *project.Project, fs filesystem.FileLoader) (*artwork, error) {
	path := prj.AppIconSource()
	if path == "" {
		path = svgPath(prj.Key, util.OrDefault(prj.Icon, project.DefaultIcon))
	}
	if !filepath.IsLocal(path) || !strings.EqualFold(filepath.Ext(path), util.ExtSVG) {
		return nil, errors.Errorf("expected a project-relative SVG path, got [%s]", path)
	}
	path = filepath.Clean(path)
	b, err := fs.ReadFile(path)
	if err != nil {
		return nil, errors.Wrapf(err, "unable to read app icon [%s]", path)
	}
	a := &artwork{path: path, raw: string(b)}
	d := xml.NewDecoder(strings.NewReader(a.raw))
	for {
		a.start = d.InputOffset()
		token, err := d.Token()
		if err != nil {
			return nil, errors.Wrapf(err, "invalid SVG [%s]", path)
		}
		root, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if root.Name.Local != svgElement {
			return nil, errors.Errorf("expected <svg> root in [%s]", path)
		}
		a.root = root
		a.fillAt = d.InputOffset() - 1
		if a.raw[a.fillAt-1] == '/' {
			a.fillAt--
		}
		if err := d.Skip(); err != nil {
			return nil, errors.Wrapf(err, "invalid SVG [%s]", path)
		}
		a.end = d.InputOffset()
		return a, nil
	}
}

// Set the inherited default once. Fills on groups and paths, styles and gradients take precedence.
func (a *artwork) render(prj *project.Project) string {
	return a.renderWithFill(prj, "")
}

func (a *artwork) renderWithFill(prj *project.Project, fill string) string {
	if prj.Info != nil && prj.Info.IconOriginalColors {
		return a.raw
	}
	raw := a.raw
	if fill == "" && prj.Theme != nil && prj.Theme.Dark != nil {
		fill = prj.Theme.Dark.NavBackground
	}
	if fill != "" && !slices.ContainsFunc(a.root.Attr, func(attr xml.Attr) bool { return attr.Name.Local == "fill" }) {
		idx := a.fillAt
		raw = raw[:idx] + ` fill="` + html.EscapeString(fill) + `"` + raw[idx:]
	}
	if prj.AppIconSource() == "" {
		return cleanMarkup(raw)
	}
	return raw
}

// Nest the standalone SVG so its root attributes, namespaces, IDs and styles survive.
// The outer symbol scales the artwork's native viewport to the caller's <use>.
func (a *artwork) symbol() string {
	vb := getAttr(a.root.Attr, "viewBox")
	dimension := func(name string) float64 {
		v, _ := strconv.ParseFloat(strings.TrimSuffix(getAttr(a.root.Attr, name), "px"), 64)
		return v
	}
	if w, h := dimension("width"), dimension("height"); w > 0 && h > 0 {
		vb = fmt.Sprintf("0 0 %g %g", w, h)
	}
	vb = html.EscapeString(util.OrDefault(vb, "0 0 32 32"))
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="%s">
  <symbol id="svg-app" viewBox="%s">%s</symbol>
  <use xlink:href="#svg-app" />
</svg>`, vb, vb, a.raw[a.start:a.end])
}
