// Demo of ui-studio: go run ./example, then open http://127.0.0.1:8170
package main

import (
	_ "embed"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"

	themeui "github.com/SORNISITH/theme-ui"
	uistudio "github.com/SORNISITH/ui-studio"
	"github.com/gin-gonic/gin"
)

//go:embed index.html
var pageText string

var page = template.Must(template.New("page").Parse(pageText))

const design = `{
  "title": "Pricing",
  "nodes": [
    {"type": "navigation", "flow": "row", "keep": true, "padY": 14, "padX": 24, "nodes": [{"type": "link", "text": "Home", "href": "/"}]},
    {"type": "frame", "name": "plans", "flow": "grid", "columns": 3, "gap": 20, "padY": 64, "padX": 24, "nodes": [
      {"type": "frame", "back": "panel", "border": true, "padY": 24, "padX": 24, "nodes": [{"type": "heading", "text": "Free"}, {"type": "text", "text": "Try it for one project."}]},
      {"type": "frame", "back": "panel", "border": true, "padY": 24, "padX": 24, "nodes": [{"type": "heading", "text": "Pro"}, {"type": "text", "text": "More projects and support."}]}
    ]}
  ]
}
`

// check [Private]: stops the demo on a setup error.
func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	dir, err := os.MkdirTemp("", "ui-studio-example-")
	check(err)
	check(os.WriteFile(filepath.Join(dir, "pricing.json"), []byte(design), 0o600))
	r := gin.New()
	check(themeui.New(themeui.Config{Router: r, Pick: func(c *gin.Context) themeui.Theme {
		name, _ := c.Cookie("theme")
		theme, _ := themeui.Find(name)
		return theme
	}}).Init())
	check(uistudio.New(uistudio.Config{Router: r, Dev: true, Prefix: "/studio", Dir: dir, Allow: func(*gin.Context) bool { return true }}).Init())
	r.GET("/", func(c *gin.Context) {
		if name, set := c.GetQuery("theme"); set {
			if theme, ok := themeui.Find(name); ok {
				c.SetCookie("theme", theme.Name, 0, "/", "", false, true)
			} else {
				c.SetCookie("theme", "", -1, "/", "", false, true)
			}
			c.Redirect(http.StatusSeeOther, "/")
			return
		}
		name, _ := c.Cookie("theme")
		theme, _ := themeui.Find(name)
		c.Header("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(c.Writer, gin.H{"Themes": themeui.Themes, "Theme": theme}); err != nil {
			log.Print(err)
		}
	})
	check(r.Run("127.0.0.1:8170"))
}
