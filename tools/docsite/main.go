// Command docsite builds the Trellis manual: the chapters in docs/manual,
// in the order docs/manual/chapters.json gives, as a static site.
//
//	cd tools/docsite && go run . -root ../.. [-check]
//
// The site goes to dist/docs. -check builds nothing and only reports
// faults: a chapter whose title differs from chapters.json, a second
// title in a chapter, a link to a missing file or section, a common
// task whose chapter is missing.
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
)

//go:embed site
var siteFiles embed.FS

type manifest struct {
	Title  string  `json:"title"`
	Repo   string  `json:"repo"`
	Branch string  `json:"branch"`
	Tasks  []*task `json:"tasks"`
	Groups []group `json:"groups"`
}

// A task is a row of the contents page's "Common tasks": what the reader
// wants to do, and the chapter that describes it.
type task struct {
	Task    string `json:"task"`
	ID      string `json:"chapter"`
	Chapter *chapter
}

// A section is a "## " heading of a chapter, for its list of sections.
type section struct {
	ID    string
	Title string // Markdown: `code` only
}

type group struct {
	Title    string     `json:"title"`
	Chapters []*chapter `json:"chapters"`
}

type chapter struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`

	Number   int
	Written  bool
	Intro    template.HTML // the text before the first section
	Body     template.HTML // the sections
	Sections []section
	ids      *ids
	doc      ast.Node // the chapter without its title
	source   []byte
}

func main() {
	root := flag.String("root", ".", "the repository's root")
	check := flag.Bool("check", false, "check the chapters and links only")
	flag.Parse()
	if err := run(*root, *check); err != nil {
		fmt.Fprintln(os.Stderr, "docsite:", err)
		os.Exit(1)
	}
}

func run(root string, check bool) error {
	src := filepath.Join(root, "docs", "manual")
	var m manifest
	data, err := os.ReadFile(filepath.Join(src, "chapters.json"))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return fmt.Errorf("chapters.json: %w", err)
	}

	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithRendererOptions(html.WithUnsafe()),
	)

	var faults []string
	fault := func(f string, a ...any) { faults = append(faults, fmt.Sprintf(f, a...)) }
	byID := map[string]*chapter{}
	var written []*chapter
	n := 0
	for _, g := range m.Groups {
		for _, c := range g.Chapters {
			n++
			c.Number = n
			if byID[c.ID] != nil {
				fault("chapters.json: %s listed twice", c.ID)
			}
			byID[c.ID] = c
			c.source, err = os.ReadFile(filepath.Join(src, c.ID+".md"))
			if errors.Is(err, fs.ErrNotExist) {
				continue // planned, not written
			} else if err != nil {
				return err
			}
			c.Written = true
			written = append(written, c)
			if err := parseChapter(md, c); err != nil {
				fault("%s.md: %v", c.ID, err)
			}
		}
	}

	// Links: to a chapter (id.md#section), to a section of this one
	// (#section), to another file of the repository (../file.md#section,
	// shown on GitHub), to an image beside the chapters, or outside.
	headings := map[string]map[string]bool{} // repository file -> GitHub anchors
	for _, c := range written {
		{
			_ = ast.Walk(c.doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
				var dest *[]byte
				switch l := n.(type) {
				case *ast.Link:
					dest = &l.Destination
				case *ast.Image:
					dest = &l.Destination
				default:
					return ast.WalkContinue, nil
				}
				if !entering {
					return ast.WalkContinue, nil
				}
				out, err := resolve(root, src, &m, byID, headings, c, string(*dest))
				if err != nil {
					fault("%s.md: link %s: %v", c.ID, *dest, err)
				} else {
					*dest = []byte(out)
				}
				return ast.WalkContinue, nil
			})
		}
	}
	for _, t := range m.Tasks {
		t.Chapter = byID[t.ID]
		if t.Chapter == nil || !t.Chapter.Written {
			fault("chapters.json: task %q: no written chapter %q", t.Task, t.ID)
		}
	}
	if len(faults) > 0 {
		return errors.New(strings.Join(faults, "\n  "))
	}
	if check {
		fmt.Printf("docsite: %d chapters listed, %d written, no faults\n", n, len(written))
		return nil
	}

	for _, c := range written {
		var b bytes.Buffer
		if err := md.Renderer().Render(&b, c.source, c.doc); err != nil {
			return err
		}
		intro, rest, ok := strings.Cut(b.String(), "<h2")
		if ok {
			rest = "<h2" + rest
		}
		c.Intro, c.Body = template.HTML(intro), template.HTML(rest)
	}
	return write(root, src, &m, written)
}

// parseChapter reads a chapter: its title ("# " and the title that
// chapters.json gives), then its sections. Section anchors are GitHub's,
// so a link works the same on GitHub and in the site.
func parseChapter(md goldmark.Markdown, c *chapter) error {
	doc := md.Parser().Parse(text.NewReader(c.source))
	first := doc.FirstChild()
	if first == nil || !isHeading(first, 1) || headingText(first, c.source) != c.Title {
		return fmt.Errorf("the first line must be %q", "# "+c.Title)
	}
	doc.RemoveChild(doc, first)
	c.ids = newIDs()
	var err error
	_ = ast.Walk(doc, func(h ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering && h.Kind() == ast.KindHeading {
			if isHeading(h, 1) {
				err = errors.New("one \"# \" title only")
			}
			id := c.ids.add(slug(headingText(h, c.source)))
			h.SetAttributeString("id", []byte(id))
			if isHeading(h, 2) {
				var t strings.Builder
				for i := 0; i < h.Lines().Len(); i++ {
					seg := h.Lines().At(i)
					t.Write(seg.Value(c.source))
				}
				c.Sections = append(c.Sections, section{ID: id, Title: strings.TrimSpace(t.String())})
			}
		}
		return ast.WalkContinue, nil
	})
	c.doc = doc
	return err
}

func isHeading(n ast.Node, lvl int) bool {
	h, ok := n.(*ast.Heading)
	return ok && h.Level == lvl
}

// headingText is a heading's text without its Markdown.
func headingText(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(t ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch v := t.(type) {
		case *ast.Text:
			b.Write(v.Segment.Value(src))
		case *ast.String:
			b.Write(v.Value)
		}
		return ast.WalkContinue, nil
	})
	return strings.TrimSpace(b.String())
}

// resolve checks a link and gives its address in the site.
func resolve(root, src string, m *manifest, byID map[string]*chapter, headings map[string]map[string]bool, c *chapter, dest string) (string, error) {
	u, err := url.Parse(dest)
	if err != nil {
		return "", err
	}
	if u.Scheme != "" || strings.HasPrefix(dest, "//") {
		return dest, nil
	}
	if u.Path == "" { // a section of this chapter
		if !c.ids.seen[u.Fragment] {
			return "", errors.New("no such section")
		}
		return dest, nil
	}
	if id, ok := strings.CutSuffix(u.Path, ".md"); ok && !strings.Contains(id, "/") {
		t := byID[id]
		switch {
		case t == nil:
			return "", errors.New("not a chapter in chapters.json")
		case !t.Written:
			return "", errors.New("chapter not written yet")
		case u.Fragment != "" && !t.ids.seen[u.Fragment]:
			return "", errors.New("no such section")
		}
		return id + ".html" + fragment(u), nil
	}
	file := filepath.Clean(filepath.Join(src, filepath.FromSlash(u.Path)))
	if _, err := os.Stat(file); err != nil {
		return "", errors.New("no such file")
	}
	rel, err := filepath.Rel(root, file)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", errors.New("outside the repository")
	}
	if strings.HasPrefix(file, src+string(filepath.Separator)) && !strings.HasSuffix(file, ".md") {
		return u.Path, nil // an image or file of the manual's own: copied
	}
	if u.Fragment != "" && strings.HasSuffix(file, ".md") {
		h, ok := headings[file]
		if !ok {
			if h, err = githubAnchors(file); err != nil {
				return "", err
			}
			headings[file] = h
		}
		if !h[u.Fragment] {
			return "", errors.New("no such section")
		}
	}
	return m.Repo + "/blob/" + m.Branch + "/" + filepath.ToSlash(rel) + fragment(u), nil
}

func fragment(u *url.URL) string {
	if u.Fragment == "" {
		return ""
	}
	return "#" + u.Fragment
}

// ids are a chapter's section anchors.
type ids struct{ seen map[string]bool }

func newIDs() *ids { return &ids{seen: map[string]bool{}} }

// add records an anchor, numbered as GitHub numbers a repeated one.
func (s *ids) add(base string) string {
	id := base
	for i := 1; s.seen[id]; i++ {
		id = fmt.Sprintf("%s-%d", base, i)
	}
	s.seen[id] = true
	return id
}

var notSlug = regexp.MustCompile(`[^\p{L}\p{N}\- _]`)

// slug is GitHub's anchor for a heading's text.
func slug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = notSlug.ReplaceAllString(s, "")
	return strings.ReplaceAll(s, " ", "-")
}

var mdLink = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)

// githubAnchors reads the anchors GitHub gives a Markdown file's headings.
func githubAnchors(file string) (map[string]bool, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	fence := false
	for _, l := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(l, "```") {
			fence = !fence
		}
		t := strings.TrimLeft(l, "#")
		if fence || t == l || !strings.HasPrefix(t, " ") {
			continue
		}
		t = mdLink.ReplaceAllString(t, "$1")
		t = strings.NewReplacer("`", "", "*", "").Replace(t)
		base := slug(t)
		id := base
		for i := 1; out[id]; i++ {
			id = fmt.Sprintf("%s-%d", base, i)
		}
		out[id] = true
	}
	return out, nil
}

type page struct {
	Site        *manifest
	Chapter     *chapter
	Prev, Next  *chapter
	Source      string
	Contents    bool
	PageTitle   string
	Description string
}

func write(root, src string, m *manifest, written []*chapter) error {
	out := filepath.Join(root, "dist", "docs")
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	tmpl, err := template.New("page.html").Funcs(template.FuncMap{"inline": inline, "plain": plain}).ParseFS(siteFiles, "site/page.html")
	if err != nil {
		return err
	}
	render := func(name string, p page) error {
		f, err := os.Create(filepath.Join(out, name))
		if err != nil {
			return err
		}
		defer f.Close()
		return tmpl.Execute(f, p)
	}
	if err := render("index.html", page{Site: m, Contents: true, PageTitle: m.Title,
		Description: "The chapters of the manual, in reading order."}); err != nil {
		return err
	}
	for i, c := range written {
		p := page{Site: m, Chapter: c,
			PageTitle: c.Title, Description: c.Description,
			Source: m.Repo + "/blob/" + m.Branch + "/docs/manual/" + c.ID + ".md"}
		if i > 0 {
			p.Prev = written[i-1]
		}
		if i+1 < len(written) {
			p.Next = written[i+1]
		}
		if err := render(c.ID+".html", p); err != nil {
			return err
		}
	}

	// The site's own files, the web UI's fonts and mark, and the manual's
	// images.
	copies := map[string]string{
		"favicon.svg": filepath.Join(root, "internal/webd/ui/favicon.svg"),
	}
	fonts := filepath.Join(root, "internal/webd/ui/fonts")
	entries, err := os.ReadDir(fonts)
	if err != nil {
		return err
	}
	for _, e := range entries {
		copies["fonts/"+e.Name()] = filepath.Join(fonts, e.Name())
	}
	for _, name := range []string{"site.css", "site.js"} {
		data, err := siteFiles.ReadFile("site/" + name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(out, name), data, 0o644); err != nil {
			return err
		}
	}
	if img := filepath.Join(src, "images"); exists(img) {
		imgs, err := os.ReadDir(img)
		if err != nil {
			return err
		}
		for _, e := range imgs {
			copies["images/"+e.Name()] = filepath.Join(img, e.Name())
		}
	}
	for to, from := range copies {
		if err := copyFile(from, filepath.Join(out, filepath.FromSlash(to))); err != nil {
			return err
		}
	}
	fmt.Printf("docsite: %d chapters written to %s\n", len(written), out)
	return nil
}

var backticks = regexp.MustCompile("`([^`]+)`")

// inline sets a description's `code` in code format; the rest is text.
func inline(s string) template.HTML {
	return template.HTML(backticks.ReplaceAllString(template.HTMLEscapeString(s), "<code>$1</code>"))
}

// plain is a description without its backticks, for the page's metadata.
func plain(s string) string { return strings.ReplaceAll(s, "`", "") }

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func copyFile(from, to string) error {
	if err := os.MkdirAll(path.Dir(filepath.ToSlash(to)), 0o755); err != nil {
		return err
	}
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	f, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, in); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
