package svg //nolint:testpackage // Test source preparation and rollback directly.

import (
	"bytes"
	"encoding/xml"
	"go/parser"
	"go/token"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/pkg/errors"

	"projectforge.dev/projectforge/app/lib/filesystem"
	"projectforge.dev/projectforge/app/project"
)

const (
	customLogo = `<?xml version="1.0"?>
<!-- keep this artwork -->
` + customSVG
	customSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32" opacity=".8">
 <defs><linearGradient id="pick"><stop stop-color="#1865ff"/><stop offset="1" stop-color="#51bfff"/></linearGradient></defs>
 <path fill="url(#pick)" stroke="#51bfff" d="M1 1h30L16 30Z"/>
 <path style="fill:#f5f9ff" stroke="#071126" d="M12 5h8l-8 17Z"/>
</svg>`
	legacyLogo = `<!-- imported -->
<svg xmlns="http://www.w3.org/2000/svg"><symbol id="svg-test"><path class="svg-fill" d="M0 0h1v1Z"/></symbol><use href="#svg-test"/></svg>`
	oldFavicon  = "old favicon"
	oldLibrary  = "old library"
	staleSymbol = "stale"
	faviconPath = "assets/favicon.ico"
	logoPNG     = "assets/logo.png"
	sourcePath  = "assets/logo.svg"
)

func fixture(t *testing.T) (*project.Project, *filesystem.FileSystem) {
	t.Helper()
	fs, err := filesystem.NewFileSystem(t.TempDir(), false, "file")
	if err != nil {
		t.Fatal(err)
	}
	p := project.NewProject("test", fs.Root())
	p.Icon = "test"
	p.Info.IconSource = "./" + sourcePath
	p.Info.IconOriginalColors = true
	for path, body := range map[string]string{
		sourcePath:           customLogo,
		svgRoot + "test.svg": legacyLogo,
		svgRoot + "app.svg":  staleSymbol,
		libraryPath:          oldLibrary,
		faviconPath:          oldFavicon,
	} {
		if err := fs.WriteFile(path, []byte(body), filesystem.DefaultMode, true); err != nil {
			t.Fatal(err)
		}
	}
	return p, fs
}

func read(t *testing.T, fs filesystem.FileLoader, path string) string {
	t.Helper()
	b, err := fs.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestAppArtwork(t *testing.T) {
	t.Parallel()
	p, fs := fixture(t)
	a, err := readArtwork(p, fs)
	if err != nil {
		t.Fatal(err)
	}
	if a.render(p) != customLogo {
		t.Fatal("original artwork changed")
	}
	p.Info.IconOriginalColors = false
	themed := a.render(p)
	if !strings.Contains(themed, `fill="`+p.Theme.Dark.NavBackground+`"`) || strings.Count(themed, "fill=") != 2 ||
		!strings.Contains(themed, `style="fill:#f5f9ff"`) || !strings.Contains(themed, `fill="url(#pick)"`) {
		t.Fatal(themed)
	}
	p.Info = nil
	a, err = readArtwork(p, fs)
	if err != nil {
		t.Fatal(err)
	}
	themed = a.render(p)
	if !strings.Contains(themed, `fill="`+p.Theme.Dark.NavBackground+`"`) || !strings.Contains(themed, `<path class="svg-fill"`) {
		t.Fatal(themed)
	}
}

func TestStandaloneAppSymbol(t *testing.T) {
	t.Parallel()
	p, fs := fixture(t)
	n, err := Build(fs, p, nil)
	if err != nil || n != 2 {
		t.Fatalf("built %d icons, error %v", n, err)
	}
	out := read(t, fs, libraryPath)
	if _, err := parser.ParseFile(token.NewFileSet(), libraryPath, out, 0); err != nil {
		t.Fatal(err)
	}
	symbol, err := Content(p, fs, "app")
	if err != nil {
		t.Fatal(err)
	}
	if err = xml.Unmarshal([]byte(symbol), new(xmlNode)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, symbol) || !strings.Contains(symbol, `<symbol id="svg-app" viewBox="0 0 32 32">`) ||
		!strings.Contains(symbol, customSVG) || strings.Contains(symbol, "svg-fill") {
		t.Fatal(symbol)
	}
	if read(t, fs, svgRoot+"app.svg") != staleSymbol || read(t, fs, sourcePath) != customLogo {
		t.Fatal("rewrote source files")
	}
}

func scriptFile(t *testing.T, bin, name, body string) {
	t.Helper()
	path := filepath.Join(bin, name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o700); err != nil {
		t.Fatal(err)
	}
}

// Exercise the real process boundary without requiring Inkscape or a display.
func fakeRenderer(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fixture uses shell scripts")
	}
	bin := t.TempDir()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 1024, 1024))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "render.png"), buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	scriptFile(t, bin, "inkscape", `cp "$PF_RENDER" logo.png`)
	t.Setenv("PF_RENDER", filepath.Join(bin, "render.png"))
	return bin
}

func TestDesktopOnly(t *testing.T) {
	if _, err := exec.LookPath("magick"); err != nil {
		t.Skip("requires ImageMagick")
	}
	bin := fakeRenderer(t)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	p, fs := fixture(t)
	p.Build.Desktop = true
	p.Build.IOS = true
	p.Build.Android = true
	if err := RefreshAppIcons(t.Context(), p, fs, targetDesktop, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(read(t, fs, desktopPath+"darwin/icons.icns"), "icns") ||
		!fs.Exists(desktopPath+"darwin/background@2x.png") || !fs.Exists(desktopPath+"windows/icon.ico") || !fs.Exists(desktopPath+"linux/icon.png") {
		t.Fatal("missing desktop assets")
	}
	if fs.Exists("tools/android") || fs.Exists("tools/ios") || fs.Exists(logoPNG) || read(t, fs, sourcePath) != customLogo ||
		read(t, fs, faviconPath) != oldFavicon || read(t, fs, libraryPath) != oldLibrary || read(t, fs, svgRoot+"app.svg") != staleSymbol {
		t.Fatal("desktop refresh affected another target")
	}
}

func TestWebAndFullRefresh(t *testing.T) {
	if _, err := exec.LookPath("magick"); err != nil {
		t.Skip("requires ImageMagick")
	}
	bin := fakeRenderer(t)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	p, fs := fixture(t)
	p.Info.IconOriginalColors = false
	if err := RefreshAppIcons(t.Context(), p, fs, targetWeb, nil); err != nil {
		t.Fatal(err)
	}
	if read(t, fs, sourcePath) != customLogo || !fs.Exists(logoPNG) || read(t, fs, libraryPath) != oldLibrary || read(t, fs, svgRoot+"app.svg") != staleSymbol {
		t.Fatal("web refresh changed the source or library")
	}
	if err := RefreshAppIcon(t.Context(), p, fs, nil); err != nil {
		t.Fatal(err)
	}
	if read(t, fs, sourcePath) != customLogo || !strings.Contains(read(t, fs, libraryPath), customSVG) || read(t, fs, svgRoot+"app.svg") != staleSymbol {
		t.Fatal("full refresh lost custom artwork")
	}
	p.Info.IconSource = ""
	if err := RefreshAppIcon(t.Context(), p, fs, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read(t, fs, sourcePath), p.Theme.Dark.NavBackground) || !strings.Contains(read(t, fs, svgRoot+"app.svg"), `id="svg-app"`) ||
		read(t, fs, svgRoot+"test.svg") != legacyLogo {
		t.Fatal("full refresh did not restore legacy icon generation")
	}
}

func TestMobileOnly(t *testing.T) {
	bin := fakeRenderer(t)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	p, fs := fixture(t)
	p.Build.IOS = true
	p.Build.Android = true
	if err := RefreshAppIcons(t.Context(), p, fs, targetAndroid, nil); err != nil {
		t.Fatal(err)
	}
	if fs.Exists("tools/ios") || !fs.Exists("tools/android/app/src/main/res/mipmap-xxxhdpi/ic_launcher.png") {
		t.Fatal("wrong Android targets")
	}
	var buf bytes.Buffer
	opaque := image.NewRGBA(image.Rect(0, 0, 1024, 1024))
	draw.Draw(opaque, opaque.Bounds(), image.White, image.Point{}, draw.Src)
	if err := png.Encode(&buf, opaque); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "ios.png"), buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	scriptFile(t, bin, "inkscape", "exit 1")
	scriptFile(t, bin, "rsvg-convert", `cp "$(dirname "$PF_RENDER")/ios.png" ios.png`)
	if err := RefreshAppIcons(t.Context(), p, fs, targetIOS, nil); err != nil {
		t.Fatal(err)
	}
	if !fs.Exists(IOSIconPath) || fs.Exists("tools/ios/Assets.xcassets") || fs.Exists(logoPNG) || read(t, fs, libraryPath) != oldLibrary {
		t.Fatal("wrong iOS targets")
	}
	manifest := iosCatalog + "Contents.json"
	template, err := os.ReadFile(filepath.Join("..", "..", "..", "module", "ios", manifest))
	if err != nil || read(t, fs, manifest) != string(template) {
		t.Fatalf("iOS refresh and module catalogs must match: %v", err)
	}
	scriptFile(t, bin, "rsvg-convert", `cp "$PF_RENDER" ios.png`)
	if err := RefreshAppIcons(t.Context(), p, fs, targetIOS, nil); err == nil || read(t, fs, IOSIconPath) != buf.String() {
		t.Fatal("transparent PNG replaced the working icon")
	}
}

func TestFailedRefresh(t *testing.T) {
	bin := fakeRenderer(t)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	p, fs := fixture(t)
	for _, script := range []string{"echo failed >&2; exit 2", "exit 0", "echo truncated > favicon.ico"} {
		scriptFile(t, bin, "magick", script)
		err := RefreshAppIcon(t.Context(), p, fs, nil)
		if err == nil || !strings.Contains(err.Error(), "favicon.ico") {
			t.Fatalf("unexpected conversion result %v", err)
		}
		if read(t, fs, sourcePath) != customLogo || read(t, fs, faviconPath) != oldFavicon || read(t, fs, libraryPath) != oldLibrary ||
			fs.Exists(logoPNG) || fs.Exists("assets/favicon.png") {
			t.Fatal("published a partial refresh")
		}
	}
}

type failMove struct{ filesystem.FileLoader }

func (f failMove) Move(src, dst string) error {
	if dst == logoPNG && strings.HasSuffix(src, "logo.png") {
		return errors.New("simulated move failure")
	}
	return f.FileLoader.Move(src, dst)
}

func TestPublishRollbackAndSourceAlias(t *testing.T) {
	t.Parallel()
	_, fs := fixture(t)
	if err := fs.WriteFile(logoPNG, []byte("old"), filesystem.DefaultMode, true); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{sourcePath: []byte("bad"), faviconPath: []byte("new"), logoPNG: []byte("new")}
	if err := publish(failMove{fs}, files, sourcePath, nil); err == nil {
		t.Fatal("expected failed move")
	}
	if read(t, fs, faviconPath) != oldFavicon || read(t, fs, logoPNG) != "old" {
		t.Fatal("rollback failed")
	}
	if err := publish(fs, files, sourcePath, nil); err != nil {
		t.Fatal(err)
	}
	if read(t, fs, sourcePath) != customLogo || read(t, fs, logoPNG) != "new" {
		t.Fatal("failed to protect canonical source")
	}
}

func TestInvalidRefresh(t *testing.T) {
	t.Parallel()
	p, fs := fixture(t)
	for _, target := range []string{"other", targetDesktop, targetIOS, targetAndroid} {
		if err := RefreshAppIcons(t.Context(), p, fs, target, nil); err == nil || !strings.Contains(err.Error(), target) {
			t.Fatalf("target %q: %v", target, err)
		}
	}
	for _, path := range []string{"../outside.svg", "bad.png", "missing.svg"} {
		p.Info.IconSource = path
		if _, err := readArtwork(p, fs); err == nil {
			t.Fatalf("accepted %s", path)
		}
	}
}

func TestIOSArtwork(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("rsvg-convert"); err != nil {
		t.Skip("requires librsvg")
	}
	p, fs := fixture(t)
	p.Build.IOS = true
	p.Info.IOSIconPadding = 96
	p.Info.IOSIconBackground = "#071126"
	p.Info.IOSIconFill = "#224466"
	const mark = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><rect width="32" height="32"/><rect fill="#ffffff" width="16" height="16"/></svg>`
	if err := fs.WriteFile(sourcePath, []byte(mark), filesystem.DefaultMode, true); err != nil {
		t.Fatal(err)
	}
	for _, original := range []bool{true, false} {
		p.Info.IconOriginalColors = original
		if err := RefreshAppIcons(t.Context(), p, fs, targetIOS, nil); err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(strings.NewReader(read(t, fs, IOSIconPath)))
		if err != nil {
			t.Fatal(err)
		}
		bg := color.RGBA{R: 7, G: 17, B: 38, A: 255}
		fill := color.RGBA{R: 34, G: 68, B: 102, A: 255}
		if original {
			fill = color.RGBA{A: 255}
		}
		for pixel, want := range map[int]color.RGBA{95: bg, 96: {255, 255, 255, 255}, 927: fill, 928: bg} {
			if got := img.At(pixel, pixel); got != want {
				t.Fatalf("pixel (%d,%d) = %v, want %v", pixel, pixel, got, want)
			}
		}
	}
}
