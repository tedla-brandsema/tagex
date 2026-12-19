package docs_test

import (
	"encoding/xml"
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "refresh embedded Tagex examples")

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Extract the original body (including Output comments) without reformatting literals.
func body(t *testing.T, path, name string) string {
	t.Helper()
	src := read(t, path)
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, path, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != name {
			continue
		}
		code := src[fs.Position(fn.Body.Lbrace).Offset+1 : fs.Position(fn.Body.Rbrace).Offset]
		if !strings.Contains(code, "// Output:") {
			t.Fatalf("%s lacks checked output", name)
		}
		return strings.ReplaceAll(strings.TrimSpace(code), "\n\t", "\n")
	}
	t.Fatalf("missing %s", name)
	return ""
}

func outputFor(t *testing.T, name string) string {
	t.Helper()
	result := body(t, "../examples/"+name+"/main_test.go", "Example")
	_, output, ok := strings.Cut(result, "// Output:\n")
	if !ok {
		t.Fatalf("expected multiline output for %s", name)
	}
	return "text\n" + strings.TrimPrefix(strings.ReplaceAll(output, "\n// ", "\n"), "// ")
}

func TestPublishedExamples(t *testing.T) {
	blocks := map[string]string{
		"validate":      "go\n" + strings.TrimSpace(read(t, "../examples/validate/main.go")),
		"result":        outputFor(t, "validate"),
		"policy":        "go\n" + strings.TrimSpace(read(t, "../examples/policy/main.go")),
		"policy-output": outputFor(t, "policy"),
		"chain":         "go\n" + body(t, "../example_test.go", "Example_chainedDirectives"),
		"quote":         "go\n" + body(t, "../example_test.go", "Example_quotedValue"),
	}
	for page, count := range map[string]int{"quick-start.md": 2, "cookbook.md": 4} {
		src := read(t, page)
		want := src
		for id, code := range blocks {
			start := "<!-- " + id + " -->\n"
			before, tail, ok := strings.Cut(want, start)
			if !ok {
				continue
			}
			_, after, ok := strings.Cut(tail, "<!-- end -->")
			if !ok {
				t.Fatalf("%s: unclosed %s", page, id)
			}
			want = before + start + "```" + code + "\n```\n<!-- end -->" + after
			delete(blocks, id)
		}
		if strings.Count(want, "<!-- end -->") != count || strings.Count(want, "\n```") != 2*count {
			t.Fatalf("%s: unexpected example blocks", page)
		}
		if want != src {
			if !*update {
				t.Errorf("%s is stale, run go test ./docs -run TestPublishedExamples -update", page)
				continue
			}
			if err := os.WriteFile(page, []byte(want), 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
	for id := range blocks {
		t.Errorf("missing example marker %s", id)
	}
}

// The project uses relative inline Markdown links and simple heading anchors.
func TestLocalLinks(t *testing.T) {
	root, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	pages, err := filepath.Glob(filepath.Join(root, "*.md"))
	if err != nil || len(pages) == 0 {
		t.Fatal("no documentation pages")
	}
	link := regexp.MustCompile(`\]\(([^ )]+)\)`)
	heading := regexp.MustCompile(`(?m)^#+ (.+)$`)
	punctuation := regexp.MustCompile("[^a-z0-9 -]")
	seen := map[string]bool{}
	count := 0
	for _, page := range append(pages, filepath.Join(root, "..", "README.md")) {
		for _, m := range link.FindAllStringSubmatch(read(t, page), -1) {
			if strings.Contains(m[1], "://") {
				continue
			}
			path, anchor, _ := strings.Cut(m[1], "#")
			if path == "" {
				path = page
			} else {
				path = filepath.Join(filepath.Dir(page), path)
			}
			count++
			seen[path] = true
			if _, err := os.Stat(path); err != nil {
				t.Errorf("%s: %v", page, err)
				continue
			}
			if anchor == "" {
				continue
			}
			found := false
			for _, h := range heading.FindAllStringSubmatch(read(t, path), -1) {
				id := punctuation.ReplaceAllString(strings.ToLower(h[1]), "")
				if strings.ReplaceAll(id, " ", "-") == anchor {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("%s: unknown anchor %s", page, m[1])
			}
		}
	}
	for _, page := range pages {
		if !seen[page] {
			t.Errorf("unlinked page %s", page)
		}
	}
	t.Logf("%d relative links across %d pages including README", count, len(pages)+1)
	for _, file := range []string{"assets/dispatch.svg", "assets/lifecycle.svg", "assets/range-directive.svg"} {
		if !seen[filepath.Join(root, file)] {
			t.Errorf("unlinked diagram %s", file)
		}
		var svg struct {
			XMLName xml.Name `xml:"svg"`
			Title   string   `xml:"title"`
			ViewBox string   `xml:"viewBox,attr"`
		}
		if err := xml.Unmarshal([]byte(read(t, file)), &svg); err != nil || svg.Title == "" || svg.ViewBox == "" {
			t.Errorf("invalid diagram %s: %v", file, err)
		}
	}
}
