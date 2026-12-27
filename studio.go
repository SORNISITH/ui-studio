// Package uistudio:
//
//	err := uistudio.New(uistudio.Config{Router: r, Dev: true}).Init() // open /studio
//
// Routes: GET /studio  POST /studio/preview  POST /studio/designs/:name  POST /studio/export/:name
// Custom: Config{Prefix: "/design", Dir: "my-designs", Owner: "github.com/you"}
package uistudio

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	themeui "github.com/SORNISITH/theme-ui"
	"github.com/gin-gonic/gin"
)

//go:embed web/studio.html
var pageHTML string

//go:embed web/studio.css
var pageCSS string

//go:embed web/studio.js
var pageJS string

//go:embed web/library.json
var library []byte

var (
	pageTemplate = template.Must(template.New("studio").Parse(pageHTML))
	ownerPath    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]*$`)
	errChanged   = errors.New("the design was saved somewhere else, reload this page first")
)

// Config [Public]: settings.
type Config struct {
	Router gin.IRouter               // required
	Dev    bool                      // true; false (default) or GIN_MODE=release = no route at all
	Prefix string                    // "/studio" (default)
	Dir    string                    // "designs" (default), one JSON file for each design
	Owner  string                    // "github.com/SORNISITH" (default), start of the module path in the export
	Allow  func(c *gin.Context) bool // who can edit; this computer only (default)
}

// Module [Public]: the design editor.
type Module struct {
	config Config
	mu     sync.Mutex
}

// New [Public]: creates the module.
func New(config Config) *Module {
	config.Prefix = cmp.Or(config.Prefix, "/studio")
	config.Dir = cmp.Or(config.Dir, "designs")
	config.Owner = cmp.Or(config.Owner, "github.com/SORNISITH")
	if config.Allow == nil {
		config.Allow = local
	}
	return &Module{config: config}
}

// Init [Public]: mounts the editor if Dev is true and gin is not in release mode.
func (m *Module) Init() error {
	c := m.config
	if !c.Dev || gin.Mode() == gin.ReleaseMode {
		return nil
	}
	if c.Router == nil {
		return errors.New("ui-studio: Router is required")
	}
	if !ownerPath.MatchString(c.Owner) {
		return fmt.Errorf("ui-studio: Owner is like github.com/you, not %q", c.Owner)
	}
	guard := func(g *gin.Context) {
		if !c.Allow(g) || http.NewCrossOriginProtection().Check(g.Request) != nil {
			g.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "the studio is only for the developer"})
		}
	}
	c.Router.GET(c.Prefix, guard, m.handlePage)
	c.Router.POST(c.Prefix+"/preview", guard, m.handlePreview)
	c.Router.POST(c.Prefix+"/designs/:name", guard, m.handleSave)
	c.Router.POST(c.Prefix+"/export/:name", guard, m.handleExport)
	return nil
}

// local [Private]: allows a browser on this computer, not behind a proxy and not with the name of another site.
func local(c *gin.Context) bool {
	for _, name := range []string{"X-Forwarded-For", "X-Real-IP", "Forwarded", "CF-Connecting-IP"} {
		if c.GetHeader(name) != "" {
			return false
		}
	}
	loopback := func(address string) bool {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			host = strings.Trim(address, "[]")
		}
		ip := net.ParseIP(host)
		return host == "localhost" || ip != nil && ip.IsLoopback()
	}
	return loopback(c.Request.RemoteAddr) && loopback(c.Request.Host)
}

// Design [Public]: reads one saved design.
func (m *Module) Design(name string) (*Design, error) {
	if !nodeName.MatchString(name) {
		return nil, fmt.Errorf("ui-studio: the name is like my-page, not %q", name)
	}
	content, err := os.ReadFile(m.file(name))
	if err != nil {
		return nil, fmt.Errorf("ui-studio: %w", err)
	}
	design, err := decode(bytes.NewReader(content))
	if err == nil {
		err = design.Check()
	}
	if err != nil {
		return nil, fmt.Errorf("ui-studio: %s: %w", m.file(name), err)
	}
	design.Version = version(content)
	return design, nil
}

// Designs [Public]: reads all saved designs; a file with a mistake is left out and logged.
func (m *Module) Designs() (map[string]*Design, error) {
	files, err := filepath.Glob(filepath.Join(m.config.Dir, "*.json"))
	if err != nil {
		return nil, fmt.Errorf("ui-studio: %w", err)
	}
	found := map[string]*Design{}
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".json")
		design, err := m.Design(name)
		if err != nil {
			slog.Warn("ui-studio: design left out", "error", err)
			continue
		}
		found[name] = design
	}
	return found, nil
}

// Save [Public]: checks the design and writes its file; the new version is returned.
func (m *Module) Save(name string, design *Design) (string, error) {
	if !nodeName.MatchString(name) {
		return "", fmt.Errorf("the name is like my-page, not %q", name)
	}
	if err := design.Check(); err != nil {
		return "", err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	old, err := os.ReadFile(m.file(name))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if version(old) != design.Version {
		return "", errChanged
	}
	saved := *design
	saved.Version = ""
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(saved); err != nil {
		return "", err
	}
	if err := os.MkdirAll(m.config.Dir, 0o755); err != nil {
		return "", err
	}
	// a full disk must not leave half a design
	next := m.file(name) + ".new"
	if err := os.WriteFile(next, out.Bytes(), 0o644); err != nil {
		return "", err
	}
	return version(out.Bytes()), os.Rename(next, m.file(name))
}

// file [Private]: the file of a design.
func (m *Module) file(name string) string { return filepath.Join(m.config.Dir, name+".json") }

// version [Private]: changes with the content, "" without a file.
func version(content []byte) string {
	if len(content) == 0 {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(content))[:16]
}

// decode [Private]: reads a design, a wrong field is an error.
func decode(r interface{ Read([]byte) (int, error) }) (*Design, error) {
	var design Design
	decoder := json.NewDecoder(r)
	decoder.DisallowUnknownFields()
	return &design, decoder.Decode(&design)
}

// posted [Private]: reads the design of a request; false = the answer is sent.
func posted(c *gin.Context) (*Design, bool) {
	design, err := decode(http.MaxBytesReader(c.Writer, c.Request.Body, 4<<20))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	return design, err == nil
}

// handlePage [Route]: GET /studio
func (m *Module) handlePage(c *gin.Context) {
	designs, err := m.Designs()
	if err != nil {
		c.String(http.StatusInternalServerError, "%v", err)
		return
	}
	type look struct {
		Name string `json:"name"`
		CSS  string `json:"css"`
	}
	looks := make([]look, len(themeui.Themes))
	for i, theme := range themeui.Themes {
		looks[i] = look{theme.Name, theme.RootCSS()}
	}
	var out bytes.Buffer
	if err := pageTemplate.Execute(&out, gin.H{"CSS": template.CSS(pageCSS), "JS": template.JS(pageJS), "Data": gin.H{
		"designs": designs, "library": json.RawMessage(library), "colors": Colors, "themes": looks,
	}}); err != nil {
		c.String(http.StatusInternalServerError, "%v", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Header("Content-Security-Policy", "frame-ancestors 'self'")
	c.Data(http.StatusOK, "text/html; charset=utf-8", out.Bytes())
}

// handlePreview [Route]: POST /studio/preview
func (m *Module) handlePreview(c *gin.Context) {
	design, ok := posted(c)
	if !ok {
		return
	}
	body, css, err := design.Preview()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"html": body, "css": css})
}

// handleSave [Route]: POST /studio/designs/:name
func (m *Module) handleSave(c *gin.Context) {
	design, ok := posted(c)
	if !ok {
		return
	}
	version, err := m.Save(c.Param("name"), design)
	switch {
	case errors.Is(err, errChanged):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case err != nil:
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusOK, gin.H{"version": version})
	}
}

// handleExport [Route]: POST /studio/export/:name
func (m *Module) handleExport(c *gin.Context) {
	design, ok := posted(c)
	if !ok {
		return
	}
	var out bytes.Buffer
	if err := design.Zip(&out, c.Param("name"), m.config.Owner); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	module, _ := ModuleName(c.Param("name"))
	c.Header("Content-Disposition", `attachment; filename="`+module+`.zip"`)
	c.Data(http.StatusOK, "application/zip", out.Bytes())
}
