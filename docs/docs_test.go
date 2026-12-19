package docs_test

import (
	"encoding/xml"
	"flag"
	"fmt"
	"go/doc"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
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

// Use the checked Go Example output as the published result.
func outputFor(t *testing.T, name string) string {
	t.Helper()
	path := "../examples/" + name + "/main_test.go"
	src, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	for _, ex := range doc.Examples(src) {
		if ex.Name == "" && ex.Output != "" {
			return "text\n" + strings.TrimSuffix(ex.Output, "\n")
		}
	}
	t.Fatalf("no checked Example output in %s", path)
	return ""
}

type block struct{ id, value string }

const (
	release      = "github.com/tedla-brandsema/tagex@v0.5.0"
	rawExample   = "https://raw.githubusercontent.com/tedla-brandsema/tagex/29cd98d808f1a81192c01172a857e267a06bda48/examples/"
	queueOffline = `func (j *Job) Success() error {
	return fmt.Errorf("queue offline")
}`
	rejectedJobs = `requested=12 workers=4 queued=false error=true
requested=12 workers=12 queued=false error=true
requested=0 workers=0 queued=false error=true`
	acceptedCars  = "Citroën 2CV passed\nVW Golf passed"
	ticket        = "[ops, eu; urgent] Restart worker"
	rejectedItems = "Items[0].Quantity: quantity must be positive, got 0\nItems[2].Quantity: quantity must be positive, got -2"
)

func program(t *testing.T, name string) string {
	t.Helper()
	return strings.TrimSpace(read(t, "../examples/"+name+"/main.go"))
}

// Read the output documented in the three original standalone programs.
func mainOutput(t *testing.T, name string) string {
	t.Helper()
	_, tail, ok := strings.Cut(program(t, name), "// Output:\n")
	if !ok {
		t.Fatalf("%s has no Output comment", name)
	}
	var lines []string
	for _, line := range strings.Split(tail, "\n") {
		line, ok := strings.CutPrefix(strings.TrimSpace(line), "// ")
		if !ok {
			break
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		t.Fatal("empty output for " + name)
	}
	return strings.Join(lines, "\n")
}

// Keep numbers outside headings so that links survive a change of order.
func numberRecipes(t *testing.T, src string) string {
	t.Helper()
	intro, rest, ok := strings.Cut(src, "<!-- recipes -->")
	_, rest, end := strings.Cut(rest, "<!-- end -->")
	if !ok || !end {
		t.Fatal("missing cookbook contents marker")
	}
	number := regexp.MustCompile("(?m)^---\n\n[*][*]Example [0-9]+ of [0-9]+[*][*]\n\n")
	rest = number.ReplaceAllString(rest, "")
	recipes := strings.Split(rest, "\n## ")
	if len(recipes) < 2 || strings.TrimSpace(recipes[0]) != "" {
		t.Fatal("expected recipe headings")
	}
	recipes = recipes[1:]
	var out strings.Builder
	out.WriteString(intro + "<!-- recipes -->\n## Find an example\n\n")
	for i, recipe := range recipes {
		title, _, _ := strings.Cut(recipe, "\n")
		fmt.Fprintf(&out, "%d. [%s](#%s)\n", i+1, title, headingID(title))
	}
	out.WriteString("<!-- end -->")
	for i, recipe := range recipes {
		fmt.Fprintf(&out, "\n\n---\n\n**Example %d of %d**\n\n## %s", i+1, len(recipes), strings.TrimSpace(recipe))
	}
	return out.String() + "\n"
}

func headingID(title string) string {
	return strings.ReplaceAll(regexp.MustCompile("[^a-z0-9 -]").ReplaceAllString(strings.ToLower(title), ""), " ", "-")
}

func TestPublishedExamples(t *testing.T) {
	for _, guide := range []struct {
		page      string
		downloads []string
		blocks    []block
	}{
		{"quick-start.md", []string{"validate"}, []block{
			{"install", "sh\ngo mod init example.com/tagex-demo\ngo get " + release},
			{"validate", "go\n" + program(t, "validate")},
			{"run", "sh\ngo run main.go"},
			{"result", outputFor(t, "validate")},
			{"accepted", "text\n" + acceptedCars},
		}},
		{"cookbook.md", []string{"chained", "mutate", "policy", "custom-converter"}, []block{
			{"chain", "text\n" + mainOutput(t, "chained")},
			{"quote", "go\n" + program(t, "quote")},
			{"quote-output", "text\n" + ticket},
			{"policy", "go\n" + program(t, "policy")},
			{"policy-output", outputFor(t, "policy")},
			{"sum", "text\n" + mainOutput(t, "custom-converter")},
			{"offline", "go\n" + queueOffline},
			{"offline-output", "text\n" + rejectedJobs},
			{"clamp", "text\n" + mainOutput(t, "mutate")},
			{"report", "go\n" + program(t, "report")},
			{"report-output", "text\n" + rejectedItems},
		}},
	} {
		src := read(t, guide.page)
		want := src
		for _, name := range guide.downloads {
			if !strings.Contains(src, "[main.go]("+rawExample+name+"/main.go)") {
				t.Errorf("%s: missing pinned download for %s", guide.page, name)
			}
		}
		if guide.page == "cookbook.md" {
			want = numberRecipes(t, want)
		}
		var out strings.Builder
		for _, b := range guide.blocks {
			start := "<!-- " + b.id + " -->\n"
			before, tail, ok := strings.Cut(want, start)
			_, after, closed := strings.Cut(tail, "<!-- end -->")
			if !ok || !closed || strings.Contains(after, start) {
				t.Fatalf("%s: missing, misplaced or repeated %s", guide.page, b.id)
			}
			out.WriteString(before + start + "```" + b.value + "\n```\n<!-- end -->")
			want = after
		}
		out.WriteString(want)
		want = out.String()
		if strings.Count(want, "\n```") != 2*len(guide.blocks) {
			t.Fatalf("%s: unexpected code blocks", guide.page)
		}
		if src != want {
			if !*update {
				t.Errorf("%s is stale, run go test ./docs -run TestPublishedExamples -update", guide.page)
				continue
			}
			if err := os.WriteFile(guide.page, []byte(want), 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// Exercise reviewed Go files and edits against the checkout without executing
// Markdown, requiring a network connection or modifying the source examples.
func TestReaderEdits(t *testing.T) {
	run := func(name, old, replacement, expected string) {
		t.Helper()
		source := program(t, name)
		if old != "" {
			if strings.Count(source, old) != 1 {
				t.Fatalf("%s: expected one edit location for %q", name, old)
			}
			source = strings.Replace(source, old, replacement, 1)
		}
		file := filepath.Join(t.TempDir(), "main.go")
		if err := os.WriteFile(file, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("go", "run", file)
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off", "GOFLAGS=-buildvcs=false")
		out, err := cmd.CombinedOutput()
		if err != nil || string(out) != expected+"\n" {
			t.Errorf("%s (%s): %v\ngot %s\nwant %s", name, replacement, err, out, expected)
		}
	}
	for _, name := range []string{"chained", "custom-converter", "mutate"} {
		run(name, "", "", mainOutput(t, name))
	}
	run("validate", "max=4", "max=5", acceptedCars)
	// A mismatched key skips the tag entirely, even at the original maximum.
	run("validate", `check:"range`, `checks:"range`, acceptedCars)
	run("policy", "policy(4)", "policy(8)", strings.Replace(strings.TrimPrefix(outputFor(t, "policy"), "text\n"), "workers=4", "workers=8", 1))
	run("custom-converter", "addends=1|2|3", "addends=1|two|3",
		`error: tag "check" error: parameter processing field "Count" directive "sum" param "addends": unable to convert value "1|two|3" to []int`)
	short := strings.Replace(mainOutput(t, "chained"), "12 characters", "3 characters", 1)
	run("chained", "n=12", "n=3", short)
	run("chained", "trim;lower;maxlen, n=12", "maxlen, n=3;trim;lower",
		`rejected: tag "clean" error: directive processing field "Username" directive "maxlen": "  Ada  " is longer than 3 characters
rejected: tag "clean" error: directive processing field "Username" directive "maxlen": "  TheLongestUsername  " is longer than 3 characters`)
	run("quote", "", "", ticket)
	run("quote", "] '", "]'", "[ops, eu; urgent]Restart worker")
	run("mutate", "Volume: 250", "Volume: -5", "clamped volume: 0")
	run("report", "", "", rejectedItems)
	run("report", "{Quantity: 0}, {Quantity: 3}, {Quantity: -2}", "{Quantity: 1}, {Quantity: 3}, {Quantity: 1}", "Order accepted")
	run("policy", "func (j *Job) Success() error {\n\tj.queued = true // Stand in for a queue operation.\n\treturn nil\n}", queueOffline, rejectedJobs)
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
				if headingID(h[1]) == anchor {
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
