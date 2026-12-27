# [[.Module]]: [[.Title]]

One page, made with [ui-studio](https://github.com/SORNISITH/ui-studio).

## Configuration

```go
err := [[.Package]].New([[.Package]].Config{Router: router}).Init()
```

### Config

| Field | Type | Default |
| --- | --- | --- |
| `Router` | `gin.IRouter` | required |
| `Prefix` | `string` | `"[[.Path]]"` |
| `Title` | `string` | title of the design |
| `Theme` | `string` | `"auto"`, `"light"`, `"dark"` |
| `Lang` | `string` | `"en"` |
| `CSS` | `string` | none |
| `Texts` | `map[string]string` | texts of the design |

## Custom

```go
[[.Package]].Config{CSS: ":root{--primary:#7a1f3d}", Texts: map[string]string{"Save": "រក្សាទុក"}} // all texts: web/page.html
```

## Theme

```go
themeui.New(themeui.Config{Router: router, Theme: themeui.Nord}).Init() // all UI modules
[[.Package]].Config{CSS: themeui.Dracula.CSS()} // only this one
```

## API

- `[[.Package]].New(config Config) *Module`, `(m *Module) Init() error`

## Endpoints

| Method | Path | Returns |
| --- | --- | --- |
| `GET` | `[[.Path]]` | the page |
| `GET` | `[[.Path]]/web/page.css` | its CSS |
