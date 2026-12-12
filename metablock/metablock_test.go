package metablock

import (
	"bytes"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

func renderMeta(t *testing.T, src string) string {
	t.Helper()

	md := goldmark.New(goldmark.WithExtensions(&Extension{}))
	var buf bytes.Buffer
	if err := md.Convert([]byte(src), &buf); err != nil {
		t.Fatalf("convert: %v", err)
	}
	return buf.String()
}

func TestIsSeparator(t *testing.T) {
	tests := []struct {
		line string
		want bool
	}{
		{"---", true},
		{"-----", true},
		{"  ---  ", true},
		{"", true},
		{"- - -", false},
		{"--a--", false},
		{"abc", false},
	}

	for _, tt := range tests {
		if got := isSeparator([]byte(tt.line)); got != tt.want {
			t.Errorf("isSeparator(%q) = %v, want %v", tt.line, got, tt.want)
		}
	}
}

func TestRender_FrontMatter(t *testing.T) {
	html := renderMeta(t, "---\ntitle: Hello\nauthor: Me\n---\n# Body\n")

	for _, want := range []string{
		"<th>title</th>", "<td>Hello</td>",
		"<th>author</th>", "<td>Me</td>",
		`data-source-line="2"`, `data-source-line="3"`,
		"<h1", "Body",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in:\n%s", want, html)
		}
	}
}

func TestRender_NestedMapAndArray(t *testing.T) {
	html := renderMeta(t, "---\nmeta:\n  a: 1\n  b: 2\ntags:\n  - go\n  - nvim\n---\n")

	for _, want := range []string{
		"<th>a</th>", "<th>b</th>", "<td>1</td>", "<td>2</td>",
		"<td>go, nvim</td>",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in:\n%s", want, html)
		}
	}
}

func TestRender_Scalars(t *testing.T) {
	html := renderMeta(t, "---\ncount: 3\nratio: 1.5\nenabled: true\nempty: null\n---\n")

	for _, want := range []string{"<td>3</td>", "<td>1.5</td>", "<td>true</td>"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in:\n%s", want, html)
		}
	}
	if !strings.Contains(html, "<td></td>") {
		t.Errorf("expected empty cell for null in:\n%s", html)
	}
}

func TestRender_InvalidYAML(t *testing.T) {
	html := renderMeta(t, "---\n: : :\n---\n")

	if !strings.Contains(html, `<pre class="yaml-error" data-source-line="1">`) {
		t.Errorf("expected yaml-error block, got:\n%s", html)
	}
	if !strings.Contains(html, "unexpected key name") {
		t.Errorf("expected yaml error message, got:\n%s", html)
	}
}

func TestRender_DashNotAtStartIsNotMetadata(t *testing.T) {
	html := renderMeta(t, "hello\n\n---\nnot meta\n")

	if !strings.Contains(html, "<hr") {
		t.Errorf("expected thematic break, got:\n%s", html)
	}
	if strings.Contains(html, "yaml-error") || strings.Contains(html, "<th>") {
		t.Errorf("dash mid-document must not become metadata, got:\n%s", html)
	}
}

func TestKeyLine(t *testing.T) {
	src := []byte("---\ntitle: x\nauthor: y\n---\n")

	md := goldmark.New(goldmark.WithExtensions(&Extension{}))
	doc := md.Parser().Parse(text.NewReader(src), parser.WithContext(parser.NewContext()))

	var meta *MetaBlock
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if b, ok := n.(*MetaBlock); ok && entering {
			meta = b
		}
		return ast.WalkContinue, nil
	})
	if meta == nil {
		t.Fatal("expected a MetaBlock node")
	}

	if got := meta.KeyLine["title"]; got != 2 {
		t.Errorf("title line = %d, want 2", got)
	}
	if got := meta.KeyLine["author"]; got != 3 {
		t.Errorf("author line = %d, want 3", got)
	}
}
