# ui-studio: Draw a page, export it as a UI module

**[Example](https://sornisith.github.io/example/ui-studio)**

A design editor for your browser, like Figma but with real HTML. You drag components onto the page, change them on the right, and export a complete Go UI module. The page fits phones and takes the theme of your app.

![ui-studio](screenshot.png)

## Configuration

```go
err := uistudio.New(uistudio.Config{Router: router, Dev: true}).Init() // open /studio
```

### Config

| Field | Type | Default |
| --- | --- | --- |
| `Router` | `gin.IRouter` | required |
| `Dev` | `bool` | `false`: no route at all; the same with `GIN_MODE=release` |
| `Prefix` | `string` | `"/studio"` |
| `Dir` | `string` | `"designs"`, one JSON file for each design |
| `Owner` | `string` | `"github.com/SORNISITH"`, start of the module path |
| `Allow` | `func(c *gin.Context) bool` | only a browser on this computer |

## Use the export

```bash
unzip pricing-ui.zip && cd pricing-ui && go mod tidy && go test ./...
```

```go
err := pricingui.New(pricingui.Config{Router: router}).Init() // GET /pricing
```

| File | Content |
| --- | --- |
| `pricingui.go`, `pricingui_test.go` | `New(Config)`, `Init() error` |
| `web/page.html` | every block with `part="name"`, for [layout-ui](https://github.com/SORNISITH/layout-ui) |
| `web/page.css` | colors and corners as `var(--nz-*)`, for [theme-ui](https://github.com/SORNISITH/theme-ui) |
| `README.md`, `endpoints.json`, `config.example`, `go.mod` | |

- Add `LICENSE` and `SECURITY.md` yourself.

## Editor

| Do | How |
| --- | --- |
| Add | drag from the left, or click |
| Move | drag; a line shows where it goes |
| Put a frame inside its neighbour | hold `Ctrl` while you drag |
| Write | double-click a text; `Enter` = done, `Esc` = cancel |
| Pick the frame around it | `Esc`, or "Outer" |
| Width | drag the blue handle |
| Earlier, later | arrow keys |
| Copy, paste, double, delete | `Ctrl+C`, `Ctrl+V`, `Ctrl+D`, `Delete` |
| Undo, redo, save | `Ctrl+Z`, `Ctrl+Shift+Z`, `Ctrl+S` |
| Zoom | `Ctrl` + mouse wheel |
| Your own component | "Save as component", then it is in "My components" |

## Custom

```go
uistudio.Config{Prefix: "/design", Dir: "my-designs", Owner: "github.com/you"}
```

`designs/pricing.json`, also by hand:

```json
{
  "title": "Pricing",
  "nodes": [
    {"type": "navigation", "flow": "row", "keep": true, "padY": 14, "padX": 24, "nodes": [{"type": "link", "text": "Home", "href": "/"}]},
    {"type": "frame", "name": "plans", "flow": "grid", "columns": 3, "gap": 20, "padY": 64, "padX": 24, "nodes": [
      {"type": "frame", "back": "panel", "border": true, "padY": 24, "padX": 24, "nodes": [{"type": "heading", "text": "Free"}]}
    ]}
  ]
}
```

Layers in the list on the right:

| Layer | Tag | Is |
| --- | --- | --- |
| L1 | Page | the page, the ground |
| L2 | Section | a block on the page; `layout-ui` can move it |
| L3 and more | Element | the elements inside a section |

Corners are square. Round ones: "Round corners" of an element, or a theme with `theme-ui`.

## API

- `uistudio.New(config Config) *Module`, `(m *Module) Init() error`
- `(m *Module) Designs() (map[string]*Design, error)`, `(m *Module) Design(name string) (*Design, error)`, `(m *Module) Save(name string, design *Design) (version string, err error)`
- `(d *Design) Check() error`, `(d *Design) Preview() (body, css string, err error)`
- `(d *Design) Files(name, owner string) (map[string]string, error)`, `(d *Design) Zip(w io.Writer, name, owner string) error`
- `ModuleName(name string) (module, pkg string)`, `Colors`

## Endpoints

| Method | Path | Returns |
| --- | --- | --- |
| `GET` | `/studio` | the editor |
| `POST` | `/studio/preview` | `{"html": "...", "css": "..."}`; `400` with the mistake |
| `POST` | `/studio/designs/:name` | `{"version": "..."}`; `409` if the file was changed by somebody else |
| `POST` | `/studio/export/:name` | the zip |

## Limits

- The page is static: live data, JavaScript and the target of a form are your code.
- "My components" are copies: a change does not reach the pages that use them.
- Images by address only, no upload.
- To delete a design, delete its file in `Dir`.
- `Allow` for other people: they can write files in `Dir`, only for people you trust.
