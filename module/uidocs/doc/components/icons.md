# Icons

A comprehensive SVG icon system that provides efficient, scalable, and customizable icons throughout your Project Forge application. The icon system uses an optimized pipeline that inlines SVG icons only once while allowing individual styling for each reference. Instead of loading separate icon files or using icon fonts, SVG icons are processed through a pipeline that allows them to be referenced multiple times while only including the actual SVG markup once in the final HTML output.

## Key Features

- **No JavaScript Required**: Full functionality using pure CSS and HTML
- **Efficient Loading**: Each icon SVG is included only once in the markup
- **Individual Styling**: Each icon reference can have unique styling and classes
- **Scalable**: Vector-based icons that scale perfectly at any size
- **Customizable**: Easy to add, modify, and manage custom icons using Project Forge
- **Performance Optimized**: Minimal overhead with smart inlining
- **Template Integration**: Seamless integration with Go templates and TypeScript

## How It Works

The icon system uses a reference-based approach:

1. **Icon Definition**: SVG icons are stored in the system and processed through a pipeline
2. **Reference Creation**: Templates and code create references to icons using helper functions
3. **Automatic Inclusion**: Referenced icons are automatically included at the end of the template
4. **Individual Styling**: Each reference can have unique size, classes, and styling
5. **Deduplication**: The same icon used multiple times only includes the SVG definition once

## Prerequisites

You'll need to import `views/components` at the top of your template to use icon helpers:

```go
{%- import "views/components" -%}
```

## Basic Usage

### Go Template Usage

Use the `SVGRef` helper to reference icons in your Go templates:

```html
<button>{%= components.SVGButton("star", ps) %}</button>
{%= components.SVGRef("star", 20, 20, "some_css_class", ps) %}
{%= components.SVGSimple("star", 20, ps) %}
{%= components.SVGIcon("star", ps) %}
{%= components.SVGBreadcrumb("star", ps) %}
{%= components.SVGInline("star", 18, ps) %}
{%= components.SVGLink("star", ps) %}
```

### TypeScript Usage

In TypeScript/JavaScript code, use the `svgRef` utility function:

```typescript
import {svgRef} from "./util"

// svgRef(key: string, size: number): string
someElement.innerHTML = svgRef("star", 20);
```

**Parameters:**
- `key`: string - The icon identifier/name
- `size`: number - Icon size (applied to both width and height)

## Icon Management

### Adding Custom Icons

To add custom icons to your Project Forge application:

1. **Access the SVG Management UI**: Navigate to the "SVG" page in your Project Forge admin interface
2. **Line Awesome**: Use a keyword to use an icon from [Line Awesome](https://icons8.com/line-awesome)
3. **Simple Icons**: Use a keyword starting with "brand-" to use an icon from [Simple Icons](https://simpleicons.org)
4. **Set Icon Keys**: Assign unique identifiers to your icons
5. **Optimize**: The system automatically optimizes SVGs for web use
6. **Reference**: Use the new icons with the `SVGRef` helpers

## Application artwork

By default, a refresh reads `client/src/svg/<icon>.svg`, where `icon` is the project's
top-level library key. Exported artwork inherits the dark theme's navigation background
as its default fill. Explicit fills, strokes, gradients and styles remain in effect.

For a custom mark, edit **Metadata** in the project editor or merge these fields into
the existing `info` object in `.projectforge/project.json`.

```json
{
  "info": {
    "iconSource": "assets/logo.svg",
    "iconOriginalColors": true
  }
}
```

- `iconSource` accepts a project-relative path to a trusted, self-contained SVG. Keep
  images and styles inline. Project Forge renders a temporary copy, so relative external
  files won't be available. A square viewBox works best.
- `iconOriginalColors` skips theme coloring for either source. It defaults to false.
  A browser can still recolor its own copy at runtime.
- The source takes precedence over `icon`. The SVG page and library builds derive
  `svg-app` directly from the standalone SVG. An existing `client/src/svg/app.svg` stays
  untouched and is ignored while the override is set. Clear the source to select
  a library icon again.
- When `assets/logo.svg` itself is the source, even a web or full refresh leaves it
  unchanged. With a different source, a web refresh generates `assets/logo.svg`.

### Refresh targets

From the project root, run one command below or use the matching button on the project's
**SVG** page. Install Inkscape (`inkscape`) for rasterization and ImageMagick 7 (`magick`)
for web and desktop conversions. iOS uses librsvg (`rsvg-convert`) and can refresh
independently of both tools. Configure the iOS background, padding and default fill
in **Edit → Metadata**. The SVG page previews the last generated iOS PNG.

| Command | Files updated |
| --- | --- |
| `projectforge svg` | Only the Go library in `app/util/svg.go` |
| `projectforge svg mode=refresh target=web` | Web logo SVG and PNG, favicon PNG and ICO in `assets` |
| `projectforge svg mode=refresh target=desktop` | macOS, Windows and Linux assets in `tools/desktop/template` |
| `projectforge svg mode=refresh target=ios` | One opaque 1024 × 1024 PNG and its catalog in `tools/ios/app/Assets.xcassets/AppIcon.appiconset/` |
| `projectforge svg mode=refresh target=android` | Launcher PNGs in Android mipmap directories |
| `projectforge svg mode=refresh` | Web, all enabled platforms and the library, including `app.svg` for library sources |

An explicit platform requires its build flag (`build.desktop`, `build.iOS`, or
`build.android`). The full refresh also accepts `target=all`. A single target
leaves the library and every other target alone. Use **Desktop only** to keep a
custom browser favicon intact. Conversion errors stop the refresh before any
outputs are published and give the CLI a nonzero exit status.
