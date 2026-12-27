package uistudio

import (
	"errors"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Design [Public]: one page or component, saved as designs/NAME.json.
type Design struct {
	Title   string  `json:"title"`             // "Pricing"
	Nodes   []*Node `json:"nodes"`             // blocks from top to bottom
	Version string  `json:"version,omitempty"` // which file was read, not saved
}

// Node [Public]: one element; frame, form, navigation and footer have others inside.
type Node struct {
	Type  string  `json:"type"`            // "frame" | "form" | "navigation" | "footer" | "heading" | "text" | "button" | "link" | "image" | "input" | "textarea" | "select" | "checkbox" | "badge" | "divider" | "table"
	Name  string  `json:"name,omitempty"`  // "hero", the part="" of a block, the name="" of a field
	Nodes []*Node `json:"nodes,omitempty"` // elements inside

	Text        string   `json:"text,omitempty"`        // text, label, or what an image shows
	Href        string   `json:"href,omitempty"`        // "/shop", of a link or button; where a form is sent
	Src         string   `json:"src,omitempty"`         // "/art/tea.jpg", of an image
	Items       []string `json:"items,omitempty"`       // options of a select; rows of a table: "Name | Price"
	Placeholder string   `json:"placeholder,omitempty"` // of a field
	Input       string   `json:"input,omitempty"`       // "text" (default) | "email" | "tel" | "number" | "date" | "password" | "search"
	Required    bool     `json:"required,omitempty"`    // of a field
	Level       int      `json:"level,omitempty"`       // 1 to 4, of a heading; 2 (default)
	Look        string   `json:"look,omitempty"`        // "primary", of a button

	Flow    string `json:"flow,omitempty"`    // "column" (default) | "row" | "grid"
	Columns int    `json:"columns,omitempty"` // of a grid, 1 to 12
	Gap     int    `json:"gap,omitempty"`     // px between the elements inside
	PadY    int    `json:"padY,omitempty"`    // px above and below
	PadX    int    `json:"padX,omitempty"`    // px left and right
	Align   string `json:"align,omitempty"`   // "start" | "center" | "end" | "stretch", across the flow
	Justify string `json:"justify,omitempty"` // "start" | "center" | "end" | "between", along the flow
	Keep    bool   `json:"keep,omitempty"`    // true: a row or grid stays one on phones

	Width     string `json:"width,omitempty"`     // "" = normal | "fill" | "hug" | "320"
	Height    int    `json:"height,omitempty"`    // px, at least
	Span      int    `json:"span,omitempty"`      // columns of the grid it takes
	Size      int    `json:"size,omitempty"`      // px, of the letters
	Bold      bool   `json:"bold,omitempty"`      //
	TextAlign string `json:"textAlign,omitempty"` // "center" | "right"
	Color     string `json:"color,omitempty"`     // "muted", a color of the theme
	Back      string `json:"back,omitempty"`      // "panel", a color of the theme
	Border    bool   `json:"border,omitempty"`    //
	Round     int    `json:"round,omitempty"`     // px, corners; the theme is stronger
	Shadow    bool   `json:"shadow,omitempty"`    //
	Hide      bool   `json:"hide,omitempty"`      // true: not on phones
}

// Colors [Public]: the colors of theme-ui a node can use.
var Colors = []string{"bg", "panel", "head", "line", "text", "muted", "primary", "on", "good", "bad", "warn", "nav", "onnav"}

const (
	phone    = "@media(max-width:48rem)"
	maxWidth = "1200px"
	maxNodes = 2000
	maxDepth = 24
)

var (
	boxes    = []string{"frame", "form", "navigation", "footer"}
	leaves   = []string{"heading", "text", "button", "link", "image", "input", "textarea", "select", "checkbox", "badge", "divider", "table"}
	nodeName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,59}$`)
	width    = regexp.MustCompile(`^(fill|hug|[1-9][0-9]{0,3})?$`)
	// address: no other scheme, no {{ of a template
	address = regexp.MustCompile(`^(|[#?][^{}\s]*|/|/[^/\\{}\s][^{}\s]*|https?://[^{}\s]+|mailto:[^{}\s]+|tel:[^{}\s]+)$`)
)

// Check [Public]: finds the first mistake of a design.
func (d *Design) Check() error {
	if d.Title == "" || len(d.Title) > 200 || strings.ContainsFunc(d.Title, unicode.IsControl) {
		return errors.New("the title needs 1 to 200 letters in one line")
	}
	count := 0
	return checkNodes(d.Nodes, 0, false, &count)
}

// checkNodes [Private]: checks these elements and all inside them.
func checkNodes(nodes []*Node, depth int, form bool, count *int) error {
	if depth > maxDepth {
		return fmt.Errorf("more than %d frames in each other", maxDepth)
	}
	for _, n := range nodes {
		if *count++; n == nil || *count > maxNodes {
			return fmt.Errorf("an empty element, or more than %d", maxNodes)
		}
		box := slices.Contains(boxes, n.Type)
		fail := func(text string) error { return fmt.Errorf("%s %s: %s", n.Type, n.Name, text) }
		one := func(value string, allowed ...string) bool { return value == "" || slices.Contains(allowed, value) }
		switch {
		case !box && !slices.Contains(leaves, n.Type):
			return fmt.Errorf("unknown type %q", n.Type)
		case !box && len(n.Nodes) > 0:
			return fail("only frames, forms, navigation and footer have elements inside")
		case depth > 0 && (n.Type == "navigation" || n.Type == "footer"):
			return fail("is only a block of the page")
		case form && n.Type == "form":
			return fail("a form cannot be in a form")
		case n.Name != "" && !nodeName.MatchString(n.Name):
			return fail("the name is like my-block")
		case !address.MatchString(n.Href) || !address.MatchString(n.Src):
			return fail("an address is like /shop, #price or https://example.com")
		case !one(n.Flow, "column", "row", "grid"), !one(n.Align, "start", "center", "end", "stretch"), !one(n.Justify, "start", "center", "end", "between"),
			!one(n.TextAlign, "center", "right"), !one(n.Look, "primary"), !one(n.Input, "text", "email", "tel", "number", "date", "password", "search"):
			return fail("unknown flow, align, justify, textAlign, look or input")
		case !one(n.Color, Colors...) || !one(n.Back, Colors...):
			return fail("a color is one of " + strings.Join(Colors, ", "))
		case !width.MatchString(n.Width):
			return fail("the width is fill, hug or a number")
		case n.Level < 0 || n.Level > 4 || n.Columns < 0 || n.Columns > 12 || n.Span < 0 || n.Span > 12:
			return fail("level is 1 to 4, columns and span 1 to 12")
		}
		for _, size := range []int{n.Gap, n.PadY, n.PadX, n.Height, n.Size, n.Round} {
			if size < 0 || size > 2000 {
				return fail("sizes are 0 to 2000")
			}
		}
		if err := checkNodes(n.Nodes, depth+1, form || n.Type == "form", count); err != nil {
			return err
		}
	}
	return nil
}

// painter [Private]: writes the template and the CSS of a design.
type painter struct {
	edit  bool // for the editor: data-id, no line breaks, nothing to press
	html  strings.Builder
	names map[string]bool
	class int
	base  rules
	small rules
}

// rules [Private]: CSS with one rule for all classes that look the same.
type rules struct {
	order   []string
	classes map[string][]string
}

// add [Private]: gives a class these declarations.
func (r *rules) add(selector string, css []string) {
	if len(css) == 0 {
		return
	}
	text := strings.Join(css, ";")
	if r.classes == nil {
		r.classes = map[string][]string{}
	}
	if r.classes[text] == nil {
		r.order = append(r.order, text)
	}
	r.classes[text] = append(r.classes[text], selector)
}

// String [Public]: returns the CSS.
func (r *rules) String() string {
	var out strings.Builder
	for _, text := range r.order {
		fmt.Fprintf(&out, "%s{%s}\n", strings.Join(r.classes[text], ","), text)
	}
	return out.String()
}

// source [Private]: returns the body as html/template source with {{t "text"}}, and the CSS of its classes.
func (d *Design) source(edit bool) (body, css string) {
	p := &painter{edit: edit, names: map[string]bool{"content": true}}
	section := func(kind string) {
		for i, n := range d.Nodes {
			if at := n.Type; at == kind || kind == "" && at != "navigation" && at != "footer" {
				p.node(n, nil, strconv.Itoa(i), map[bool]int{true: 1}[kind == ""])
			}
		}
	}
	section("navigation")
	p.line(0, "<main>")
	section("")
	p.line(0, "</main>")
	section("footer")
	css = p.base.String()
	if small := p.small.String(); small != "" {
		css += phone + "{\n" + small + "}\n"
	}
	return p.html.String(), css
}

// line [Private]: writes HTML, on its own line in the export.
func (p *painter) line(depth int, text string) {
	if p.edit {
		p.html.WriteString(text)
		return
	}
	p.html.WriteString(strings.Repeat("  ", depth) + text + "\n")
}

// unique [Private]: returns a name that is not used yet.
func (p *painter) unique(name string) string {
	free := name
	for i := 2; p.names[free]; i++ {
		free = fmt.Sprint(name, "-", i)
	}
	p.names[free] = true
	return free
}

// word [Private]: writes a text as {{t "Buy"}}, so Config.Texts can change it.
func word(text string) string {
	if text == "" {
		return ""
	}
	return "{{t " + strconv.Quote(text) + "}}"
}

// node [Private]: writes one element and all inside it.
func (p *painter) node(n, parent *Node, id string, depth int) {
	p.class++
	class := fmt.Sprint("b", p.class)
	base, small := n.css(parent)
	p.base.add("."+class, base)
	p.small.add("."+class, small)
	if n.stacks() && n.Flow == "row" {
		p.small.add("."+class+">*", []string{"flex:none", "max-width:100%"})
	}
	attrs := func(classes string) string {
		out := ` class="` + strings.TrimSpace(classes+" "+class) + `"`
		if parent == nil {
			out += fmt.Sprintf(` id="%[1]s" part="%[1]s"`, p.unique(cmpName(n)))
		} else if parent.Type == "navigation" || parent.Type == "footer" {
			out += fmt.Sprintf(` part="%s"`, p.unique(map[string]string{"navigation": "nav-", "footer": "footer-"}[parent.Type]+cmpName(n)))
		}
		if p.edit {
			out += ` data-id="` + id + `"`
		}
		return out
	}
	text := "" // marks the text that a double-click changes
	if p.edit {
		text = " data-text"
	}
	href := ""
	if n.Href != "" && !p.edit {
		href = ` href="` + html.EscapeString(n.Href) + `"`
	}
	field := func() string {
		out := ` name="` + p.unique(cmpName(n)) + `"`
		if n.Placeholder != "" {
			out += ` placeholder="` + word(n.Placeholder) + `"`
		}
		if n.Required {
			out += " required"
		}
		return out
	}
	label := "<span" + text + ">" + word(n.Text) + "</span>"
	switch n.Type {
	case "frame", "form", "navigation", "footer":
		tag, more := map[string]string{"frame": "div", "form": "form", "navigation": "header", "footer": "footer"}[n.Type], ""
		if n.Type == "frame" && parent == nil {
			tag = "section"
		}
		if n.Type == "form" && !p.edit {
			more = ` method="post" action="` + html.EscapeString(n.Href) + `"`
		}
		if p.edit {
			more = " data-box"
		}
		p.line(depth, "<"+tag+attrs("")+more+">")
		for i, inside := range n.Nodes {
			p.node(inside, n, id+"."+strconv.Itoa(i), depth+1)
		}
		p.line(depth, "</"+tag+">")
	case "heading":
		tag := fmt.Sprint("h", max(n.Level, 1))
		if n.Level == 0 {
			tag = "h2"
		}
		p.line(depth, "<"+tag+attrs("")+text+">"+word(n.Text)+"</"+tag+">")
	case "text":
		p.line(depth, "<p"+attrs("")+text+">"+word(n.Text)+"</p>")
	case "badge":
		p.line(depth, "<span"+attrs("badge")+text+">"+word(n.Text)+"</span>")
	case "link":
		p.line(depth, "<a"+attrs("")+href+text+">"+word(n.Text)+"</a>")
	case "button":
		classes := strings.TrimSpace("btn " + n.Look)
		if n.Href != "" || p.edit { // a real button does not let you write a space
			p.line(depth, "<a"+attrs(classes)+href+text+">"+word(n.Text)+"</a>")
		} else {
			p.line(depth, "<button"+attrs(classes)+">"+word(n.Text)+"</button>")
		}
	case "divider":
		p.line(depth, "<hr"+attrs("")+">")
	case "image":
		if n.Src == "" {
			p.line(depth, "<div"+attrs("noimage")+` role="img" aria-label="`+word(n.Text)+`"></div>`)
		} else {
			p.line(depth, "<img"+attrs("")+` src="`+html.EscapeString(n.Src)+`" alt="`+word(n.Text)+`">`)
		}
	case "input":
		kind := n.Input
		if kind == "" {
			kind = "text"
		}
		p.line(depth, "<label"+attrs("")+">"+label+`<input type="`+kind+`"`+field()+"></label>")
	case "textarea":
		p.line(depth, "<label"+attrs("")+">"+label+`<textarea rows="4"`+field()+"></textarea></label>")
	case "checkbox":
		p.line(depth, "<label"+attrs("check")+`><input type="checkbox"`+field()+">"+label+"</label>")
	case "select":
		options := ""
		for _, item := range n.Items {
			options += "<option>" + word(item) + "</option>"
		}
		p.line(depth, "<label"+attrs("")+">"+label+"<select"+field()+">"+options+"</select></label>")
	case "table":
		rows := ""
		for i, item := range n.Items {
			tag := map[bool]string{true: "th", false: "td"}[i == 0]
			rows += "<tr>"
			for cell := range strings.SplitSeq(item, "|") {
				rows += "<" + tag + ">" + word(strings.TrimSpace(cell)) + "</" + tag + ">"
			}
			rows += "</tr>"
		}
		p.line(depth, "<div"+attrs("scroll")+"><table>"+rows+"</table></div>")
	}
}

// cmpName [Private]: the name of a node, or its type.
func cmpName(n *Node) string {
	if n.Type == "navigation" || n.Type == "footer" || n.Name == "" { // layout-ui knows these names
		return n.Type
	}
	return n.Name
}

// stacks [Private]: reports if a row or grid becomes a column on phones.
func (n *Node) stacks() bool {
	return !n.Keep && (n.Flow == "row" || n.Flow == "grid") && slices.Contains(boxes, n.Type)
}

// css [Private]: returns the declarations of a node, and the ones for phones.
func (n *Node) css(parent *Node) (base, small []string) {
	add := func(format string, values ...any) { base = append(base, fmt.Sprintf(format, values...)) }
	flex := map[string]string{"start": "flex-start", "end": "flex-end", "between": "space-between", "center": "center", "stretch": "stretch"}
	if slices.Contains(boxes, n.Type) {
		switch n.Flow {
		case "grid":
			add("display:grid;grid-template-columns:repeat(%d,minmax(0,1fr))", max(n.Columns, 1))
		case "row":
			add("display:flex;flex-wrap:wrap")
		default:
			add("display:flex;flex-direction:column")
		}
		if n.stacks() && n.Flow == "row" {
			small = append(small, "flex-direction:column;align-items:stretch")
		} else if n.stacks() {
			small = append(small, "grid-template-columns:minmax(0,1fr)")
		}
		if n.Gap > 0 {
			add("gap:%dpx", n.Gap)
		}
		if n.Align != "" {
			add("align-items:%s", flex[n.Align])
		}
		if n.Justify != "" {
			add("justify-content:%s", flex[n.Justify])
		}
	}
	if parent == nil && slices.Contains(boxes, n.Type) {
		// the color goes over the full width, the elements stay in the middle
		add("padding:%dpx max(%dpx,(100%% - %s)/2)", n.PadY, n.PadX, maxWidth)
		if n.PadX > 16 {
			small = append(small, "padding-inline:16px")
		}
	} else if n.PadY+n.PadX > 0 {
		add("padding:%dpx %dpx", n.PadY, n.PadX)
	}
	row := parent != nil && parent.Flow == "row"
	switch n.Width {
	case "":
	case "fill":
		if row {
			add("flex:1 1 0;min-width:0")
		} else {
			add("width:100%%")
		}
	case "hug":
		add("width:fit-content")
	default:
		add("width:%spx;max-width:100%%", n.Width)
	}
	if n.Span > 1 && parent != nil && parent.Flow == "grid" {
		add("grid-column:span %d", min(n.Span, max(parent.Columns, 1)))
		if parent.stacks() {
			small = append(small, "grid-column:auto")
		}
	}
	if n.Height > 0 {
		add("min-height:%dpx", n.Height)
		if n.Type == "image" {
			add("height:%dpx", n.Height)
		}
	}
	if n.Size > 32 {
		add("font-size:min(%dpx,8vw + 8px)", n.Size)
	} else if n.Size > 0 {
		add("font-size:%dpx", n.Size)
	}
	if n.Bold {
		add("font-weight:700")
	}
	if n.TextAlign != "" {
		add("text-align:%s", n.TextAlign)
	}
	if n.Back != "" {
		add("background:var(--%s)", n.Back)
	}
	if color := n.Color; color != "" || n.Back == "primary" || n.Back == "nav" {
		if color == "" {
			color = map[string]string{"primary": "on", "nav": "onnav"}[n.Back]
		}
		add("color:var(--%s)", color)
	}
	if n.Border {
		add("border:var(--nz-border,1px solid var(--line))")
	}
	if n.Round > 0 {
		add("border-radius:var(--nz-round,%dpx)", n.Round)
		if slices.Contains(boxes, n.Type) {
			add("overflow:clip")
		}
	}
	if n.Shadow {
		add("box-shadow:var(--nz-shadow,0 8px 28px rgb(0 0 0/.12))")
	}
	if n.Hide {
		small = append(small, "display:none")
	}
	return base, small
}
