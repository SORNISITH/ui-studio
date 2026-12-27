package uistudio

import (
	"archive/zip"
	"bytes"
	"embed"
	"fmt"
	htmltemplate "html/template"
	"io"
	"strings"
	"text/template"
)

//go:embed web/export web/base.css
var exportFiles embed.FS

var exportTemplate = template.Must(template.New("export").Delims("[[", "]]").Funcs(template.FuncMap{"quote": func(s string) string { return fmt.Sprintf("%q", s) }}).ParseFS(exportFiles, "web/export/*"))

// Preview [Public]: returns the body and the CSS of a design, with data-id="0.1" on every element.
func (d *Design) Preview() (body, css string, err error) {
	if err := d.Check(); err != nil {
		return "", "", err
	}
	source, own := d.source(true)
	page, err := htmltemplate.New("page").Funcs(htmltemplate.FuncMap{"t": func(s string) string { return s }}).Parse(source)
	if err != nil {
		return "", "", err
	}
	var out bytes.Buffer
	if err := page.Execute(&out, nil); err != nil {
		return "", "", err
	}
	return out.String(), baseCSS() + own, nil
}

// baseCSS [Private]: the CSS every design has.
func baseCSS() string {
	css, _ := exportFiles.ReadFile("web/base.css")
	return string(css)
}

// ModuleName [Public]: "pricing" -> "pricing-ui", "pricingui"
func ModuleName(name string) (module, pkg string) {
	if !strings.HasSuffix(name, "-ui") {
		name += "-ui"
	}
	return name, strings.ReplaceAll(name, "-", "")
}

// Files [Public]: returns the files of the UI module, name -> content; owner is like "github.com/SORNISITH".
func (d *Design) Files(name, owner string) (map[string]string, error) {
	if !nodeName.MatchString(name) {
		return nil, fmt.Errorf("the name is like my-page, not %q", name)
	}
	if err := d.Check(); err != nil {
		return nil, err
	}
	module, pkg := ModuleName(name)
	body, own := d.source(false)
	data := map[string]any{"Module": module, "Package": pkg, "Owner": owner, "Title": d.Title, "Path": "/" + strings.TrimSuffix(module, "-ui"), "Body": body}
	files := map[string]string{"web/page.css": baseCSS() + own}
	for from, to := range map[string]string{
		"module.go.txt": pkg + ".go", "module_test.go.txt": pkg + "_test.go", "page.html": "web/page.html", "go.mod.txt": "go.mod",
		"README.md": "README.md", "endpoints.json": "endpoints.json", "config.example": "config.example",
	} {
		var out strings.Builder
		if err := exportTemplate.ExecuteTemplate(&out, from, data); err != nil {
			return nil, err
		}
		files[to] = out.String()
	}
	return files, nil
}

// Zip [Public]: writes the UI module as pricing-ui.zip.
func (d *Design) Zip(w io.Writer, name, owner string) error {
	files, err := d.Files(name, owner)
	if err != nil {
		return err
	}
	module, _ := ModuleName(name)
	out := zip.NewWriter(w)
	for file, content := range files {
		part, err := out.Create(module + "/" + file)
		if err != nil {
			return err
		}
		if _, err := io.WriteString(part, content); err != nil {
			return err
		}
	}
	return out.Close()
}
