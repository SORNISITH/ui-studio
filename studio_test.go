package uistudio

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func app(t *testing.T, config Config) (*Module, *gin.Engine) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	config.Router = r
	if config.Dir == "" {
		config.Dir = filepath.Join(t.TempDir(), "designs")
	}
	m := New(config)
	if err := m.Init(); err != nil {
		t.Fatal(err)
	}
	return m, r
}

func do(r *gin.Engine, method, path, body string, header ...string) *httptest.ResponseRecorder {
	q := httptest.NewRequest(method, "http://127.0.0.1:7274"+path, strings.NewReader(body))
	q.RemoteAddr = "127.0.0.1:5000"
	for i := 0; i < len(header); i += 2 {
		switch header[i] {
		case "Host":
			q.Host = header[i+1]
		case "From":
			q.RemoteAddr = header[i+1]
		default:
			q.Header.Set(header[i], header[i+1])
		}
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, q)
	return w
}

// everything is one design with all components of the library.
func everything(t *testing.T) *Design {
	t.Helper()
	var groups []struct {
		Items []struct{ Node *Node }
	}
	if err := json.Unmarshal(library, &groups); err != nil {
		t.Fatal(err)
	}
	design := &Design{Title: `All "parts" {{.}} </title>`}
	for _, group := range groups {
		for _, item := range group.Items {
			design.Nodes = append(design.Nodes, item.Node)
		}
	}
	return design
}

func TestWhoCanEdit(t *testing.T) {
	_, off := app(t, Config{})
	if do(off, "GET", "/studio", "").Code != 404 {
		t.Error("the studio is on without Dev")
	}
	_, r := app(t, Config{Dev: true})
	if w := do(r, "GET", "/studio", ""); w.Code != 200 || !strings.Contains(w.Body.String(), "UI studio") {
		t.Error(w.Code)
	}
	for name, header := range map[string][]string{"other computer": {"From", "10.0.0.5:1"}, "proxy": {"X-Forwarded-For", "10.0.0.5"}, "other name": {"Host", "evil.example"}} {
		if do(r, "GET", "/studio", "", header...).Code != 403 {
			t.Error(name)
		}
	}
	if do(r, "POST", "/studio/preview", `{"title":"A"}`, "Sec-Fetch-Site", "cross-site").Code != 403 {
		t.Error("another site can post")
	}
}

func TestSave(t *testing.T) {
	m, r := app(t, Config{Dev: true})
	w := do(r, "POST", "/studio/designs/shop", `{"title":"Shop","nodes":[{"type":"frame","name":"hero"}]}`)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	if do(r, "POST", "/studio/designs/shop", `{"title":"Other"}`).Code != 409 {
		t.Error("an old page writes over the new file")
	}
	design, err := m.Design("shop")
	if err != nil || design.Title != "Shop" || !strings.Contains(w.Body.String(), design.Version) {
		t.Error(design, err)
	}
	if do(r, "POST", "/studio/designs/shop", `{"title":"Other","version":"`+design.Version+`"}`).Code != 200 {
		t.Error("the newest page cannot save")
	}
	for _, name := range []string{"..%2Fshop", "Shop", "a.b"} {
		if do(r, "POST", "/studio/designs/"+name, `{"title":"A"}`).Code == 200 {
			t.Error("saved as", name)
		}
	}
	if err := os.WriteFile(filepath.Join(m.config.Dir, "broken.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if all, err := m.Designs(); err != nil || len(all) != 1 {
		t.Error(all, err)
	}
}

func TestWrongDesigns(t *testing.T) {
	for _, nodes := range []string{
		`[null]`, `[{"type":"script"}]`, `[{"type":"text","nodes":[{"type":"text"}]}]`, `[{"type":"frame","nodes":[{"type":"navigation"}]}]`, `[{"type":"form","nodes":[{"type":"frame","nodes":[{"type":"form"}]}]}]`,
		`[{"type":"link","href":"javascript:alert(1)"}]`, `[{"type":"link","href":"//evil.example"}]`, `[{"type":"link","href":"/{{.}}"}]`, `[{"type":"image","src":"data:text/html,x"}]`,
		`[{"type":"frame","color":"red;}"}]`, `[{"type":"frame","width":"1;}"}]`, `[{"type":"frame","name":"a\" onclick="}]`, `[{"type":"frame","gap":-1}]`, `[{"type":"frame","flow":"x"}]`,
	} {
		design := Design{Title: "A"}
		if err := json.Unmarshal([]byte(nodes), &design.Nodes); err != nil {
			t.Fatal(err)
		}
		if design.Check() == nil {
			t.Error("accepted:", nodes)
		}
	}
	if (&Design{Title: "a\nb"}).Check() == nil {
		t.Error("a title with two lines breaks the comment of the module")
	}
}

func TestPreview(t *testing.T) {
	body, css, err := (&Design{Title: "A", Nodes: []*Node{
		{Type: "footer", Nodes: []*Node{{Type: "text", Name: "legal", Text: "<b>{{.}}\"}}"}}},
		{Type: "frame", Name: "hero", Flow: "row", Nodes: []*Node{{Type: "frame", Width: "fill"}, {Type: "button", Href: "/a", Text: "Go"}}},
		{Type: "frame", Name: "hero"},
		{Type: "navigation"},
	}}).Preview()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`part="navigation"`, `part="hero"`, `part="hero-2"`, `part="footer-legal"`, `data-id="1.0"`, `&lt;b&gt;{{.}}&#34;}}`} {
		if !strings.Contains(body, want) {
			t.Errorf("no %s in %s", want, body)
		}
	}
	if nav, foot := strings.Index(body, "<header"), strings.Index(body, "<footer"); nav > strings.Index(body, "<main>") || foot < strings.Index(body, "</main>") {
		t.Error("navigation and footer are not around the content")
	}
	if !strings.Contains(css, "flex:1 1 0") || !strings.Contains(css, phone) {
		t.Error("CSS of a row is missing")
	}
}

// TestExport builds the exported module with the Go tools and runs its own tests.
func TestExport(t *testing.T) {
	design := everything(t)
	body, _ := json.Marshal(design)
	_, r := app(t, Config{Dev: true, Owner: "example.com/me"})
	w := do(r, "POST", "/studio/export/all-parts", string(body))
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	files, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.CopyFS(dir, files); err != nil {
		t.Fatal(err)
	}
	dir = filepath.Join(dir, "all-parts-ui")
	page, err := os.ReadFile(filepath.Join(dir, "web/page.html"))
	if err != nil || strings.Contains(string(page), "data-id") || !strings.Contains(string(page), `part="hero"`) {
		t.Error("page.html: ", err)
	}
	sums, err := os.ReadFile("go.sum")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.sum"), sums, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"vet", "./..."}, {"test", "./..."}} {
		run := exec.Command("go", append([]string{args[0], "-mod=mod"}, args[1:]...)...)
		run.Dir, run.Env = dir, append(os.Environ(), "GOWORK=off", "GOPROXY=off", "GOFLAGS=")
		if out, err := run.CombinedOutput(); err != nil {
			t.Fatalf("go %v: %v\n%s", args, err, out)
		}
	}
	if out, err := exec.Command("gofmt", "-l", dir).CombinedOutput(); err != nil || len(out) > 0 {
		t.Errorf("gofmt: %s %v", out, err)
	}
}
