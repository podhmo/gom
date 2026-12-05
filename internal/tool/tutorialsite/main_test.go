package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func tutorialRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "tutorial"))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func generateRealSite(t *testing.T) (string, []stepInfo) {
	t.Helper()
	root := tutorialRoot(t)
	steps, _, err := readIndex(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := generate(root, out); err != nil {
		t.Fatal(err)
	}
	return out, steps
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestNavigationAcceptance pins the acceptance rules decided for the
// static tutorial: the index lists every step, first/last prev/next
// are disabled at the ends, every page carries its current position,
// keyboard ArrowLeft/ArrowRight navigation is emitted, mobile layout
// has a media query and large nav targets, and output regenerates
// deterministically from the tutorial sources.
func TestNavigationAcceptance(t *testing.T) {
	out, steps := generateRealSite(t)
	if len(steps) == 0 {
		t.Fatal("no steps")
	}
	landing := readFile(t, filepath.Join(out, "index.html"))
	if !strings.Contains(landing, `href="tutorial/"`) {
		t.Error("landing page does not link to tutorial/")
	}
	for _, want := range []string{"Why Gom", "decision-heavy", "latest-only", "unversioned documentation", "docs/spec.md"} {
		if !strings.Contains(landing, want) {
			t.Errorf("landing page missing %q", want)
		}
	}
	for _, want := range []string{
		`<h2>Why Gom</h2>`,
		`<th>In typical Go</th>`,
		`<li>choose one bounded decision-heavy component;</li>`,
		`href="https://github.com/podhmo/gom/blob/main/skills/idiomatic-gom/SKILL.md"`,
	} {
		if !strings.Contains(landing, want) {
			t.Errorf("landing page markdown rendering missing %q", want)
		}
	}
	if strings.Contains(landing, `<p># Why Gom</p>`) {
		t.Error("landing page leaks the why document's Markdown H1 as prose")
	}

	index := readFile(t, filepath.Join(out, "tutorial", "index.html"))
	if got := strings.Count(index, `<span class="stepnum">`); got != len(steps) {
		t.Fatalf("index has %d steps, want %d", got, len(steps))
	}
	for _, st := range steps {
		if !strings.Contains(index, `href="`+st.Dir+`/"`) {
			t.Errorf("index missing step %s", st.Dir)
		}
	}

	first := readFile(t, filepath.Join(out, "tutorial", steps[0].Dir, "index.html"))
	if !strings.Contains(first, `aria-disabled="true">← previous`) {
		t.Error("first step previous link is not disabled")
	}
	if !strings.Contains(first, `rel="next" href="../`+steps[1].Dir+`/"`) {
		t.Error("first step next link missing")
	}
	if !strings.Contains(first, `index · step 1 of `+strconvItoa(len(steps))) {
		t.Error("first step current position missing")
	}
	if !strings.Contains(first, `<pre class="code" tabindex="0">`) {
		t.Error("first step code blocks are not keyboard-scrollable")
	}
	if !strings.Contains(first, `event.key === "ArrowRight"`) {
		t.Error("first step keyboard next navigation missing")
	}
	if !strings.Contains(first, `active.matches("pre.code")`) {
		t.Error("keyboard navigation does not yield to focused code blocks")
	}
	if strings.Contains(first, `event.key === "ArrowLeft"`) {
		t.Error("first step must not emit a keyboard previous navigation")
	}

	last := readFile(t, filepath.Join(out, "tutorial", steps[len(steps)-1].Dir, "index.html"))
	if !strings.Contains(last, `aria-disabled="true">next →`) {
		t.Error("last step next link is not disabled")
	}
	if !strings.Contains(last, `rel="prev" href="../`+steps[len(steps)-2].Dir+`/"`) {
		t.Error("last step previous link missing")
	}
	if !strings.Contains(last, `event.key === "ArrowLeft"`) {
		t.Error("last step keyboard previous navigation missing")
	}
	if strings.Contains(last, `event.key === "ArrowRight"`) {
		t.Error("last step must not emit a keyboard next navigation")
	}

	css := readFile(t, filepath.Join(out, "tutorial", "style.css"))
	for _, want := range []string{"@media (max-width: 680px)", "min-height: 48px", "grid-template-columns: 1fr", "pre.code:focus-visible", "white-space: pre-wrap", "overflow-wrap: anywhere", "padding-left: 10px", `html[data-code-theme="paper"] pre.code .line { padding-left: 46px; }`} {
		if !strings.Contains(css, want) {
			t.Errorf("mobile CSS missing %q", want)
		}
	}
	media := css[strings.Index(css, "@media (max-width: 680px)"):]
	for _, line := range strings.Split(media, "\n") {
		if strings.HasPrefix(line, "  pre.code .line {") && strings.Contains(line, "padding-left: 46px") {
			t.Error("mobile mono code lines keep a line-number gutter")
		}
	}
}

func strconvItoa(n int) string { return strconv.Itoa(n) }

func TestGeneratedSiteIncludesFAQ(t *testing.T) {
	out, _ := generateRealSite(t)
	index := readFile(t, filepath.Join(out, "tutorial", "index.html"))
	if !strings.Contains(index, `href="faq/"`) {
		t.Error("tutorial index does not link to the rendered FAQ")
	}
	faq := readFile(t, filepath.Join(out, "tutorial", "faq", "index.html"))
	for _, want := range []string{
		`<h1>Gom tutorial FAQ</h1>`,
		`<h2>Is there a rule behind <code>make</code> and <code>new</code>?</h2>`,
		`href="../index.html"`,
		`class="codewrap lang-gom"`,
		`class="codewrap lang-sh"`,
		`href="https://github.com/podhmo/gom/blob/main/docs/spec.md"`,
		`href="https://github.com/podhmo/gom/blob/main/tutorial/23-defined-types/main.gom"`,
	} {
		if !strings.Contains(faq, want) {
			t.Errorf("rendered FAQ missing %q", want)
		}
	}
	if strings.Contains(faq, `<h2>Gom tutorial FAQ</h2>`) {
		t.Error("rendered FAQ duplicates the Markdown H1 inside the shell page")
	}
}

func TestGeneratedSiteIncludesCompanionSources(t *testing.T) {
	out, _ := generateRealSite(t)
	packages := readFile(t, filepath.Join(out, "tutorial", "26-packages-tooling", "index.html"))
	for _, want := range []string{"fraction/fraction.gom", "fraction/ops.gom", "fraction/fraction.gomi"} {
		if !strings.Contains(packages, want) {
			t.Errorf("step 26 missing companion source %s", want)
		}
	}
	extern := readFile(t, filepath.Join(out, "tutorial", "27-extern-shim", "index.html"))
	if !strings.Contains(extern, "shim.go") || !strings.Contains(extern, "hashString") {
		t.Error("step 27 does not include the handwritten shim source")
	}
	if strings.Contains(extern, "Code generated by gom") {
		t.Error("generated Go output leaked into the tutorial source page")
	}
}

func TestExtractBlocksRules(t *testing.T) {
	blocks := extractBlocks(`// Intro prose.
//
// More ` + "`code`" + ` prose.
package main

//gom:private fn hidden () -> Int

// Section prose.
fn main () -> Unit = () // trailing stays in code
`)
	if len(blocks) != 4 {
		t.Fatalf("got %d blocks, want 4: %#v", len(blocks), blocks)
	}
	if blocks[0].Kind != "prose" || !strings.Contains(blocks[0].Text, "Intro prose") {
		t.Errorf("leading comment was not prose: %#v", blocks[0])
	}
	if blocks[1].Kind != "code" || !strings.Contains(blocks[1].Text, "//gom:private") {
		t.Errorf("directive did not stay in code: %#v", blocks[1])
	}
	if blocks[2].Kind != "prose" || !strings.Contains(blocks[2].Text, "Section prose") {
		t.Errorf("inner comment was not extracted in order: %#v", blocks[2])
	}
	if blocks[3].Kind != "code" || !strings.Contains(blocks[3].Text, "// trailing stays in code") {
		t.Errorf("trailing comment did not stay in code: %#v", blocks[3])
	}
	if blocks[1].Start != 4 || blocks[3].Start != 9 {
		t.Errorf("code block starts = %d, %d; want 4, 9", blocks[1].Start, blocks[3].Start)
	}
}

func TestRenderCodeBlockPreservesSourceLineNumbers(t *testing.T) {
	got := renderCodeBlock("package main\n\nfn main () -> Unit = () // trailing", "gom", 12)
	for _, want := range []string{
		`<pre class="code" tabindex="0"><code style="counter-reset: code-line 11">`,
		`<span class="line">package main</span>`,
		`fn main () -&gt; Unit = () // trailing`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("code block rendering missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "tok-") {
		t.Error("code block renderer emits ad-hoc syntax highlighting tokens")
	}
}

func TestRenderRepoMarkdownSubset(t *testing.T) {
	got := renderRepoMarkdown(`# Why Gom

| In typical Go | In Gom |
| --- | --- |
| nil means several things | ` + "`Option`" + ` is absence |

1. choose one bounded component;
   keep resources in Go;
2. measure generated code.

- first

- second

[skill](../skills/idiomatic-gom/SKILL.md)
`)
	for _, want := range []string{
		`<h2>Why Gom</h2>`,
		`<th>In typical Go</th>`,
		`<td><code>Option</code> is absence</td>`,
		`<ol><li>choose one bounded component; keep resources in Go;</li><li>measure generated code.</li></ol>`,
		`<ul><li>first</li><li>second</li></ul>`,
		`href="https://github.com/podhmo/gom/blob/main/skills/idiomatic-gom/SKILL.md"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("rendered Markdown missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(renderMarkdown(`[skill](../skills/idiomatic-gom/SKILL.md)`), "github.com/podhmo/gom") {
		t.Error("ordinary tutorial Markdown rewrites repository-relative links")
	}
}

func TestGenerationDeterministic(t *testing.T) {
	root := tutorialRoot(t)
	a := t.TempDir()
	b := t.TempDir()
	if err := generate(root, a); err != nil {
		t.Fatal(err)
	}
	if err := generate(root, b); err != nil {
		t.Fatal(err)
	}
	err := filepath.Walk(a, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, err := filepath.Rel(a, path)
		if err != nil {
			return err
		}
		ab, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		bb, err := os.ReadFile(filepath.Join(b, rel))
		if err != nil {
			return err
		}
		if string(ab) != string(bb) {
			t.Errorf("regeneration differs for %s", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
