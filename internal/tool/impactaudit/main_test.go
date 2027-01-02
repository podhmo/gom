package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/podhmo/gom/internal/diag"
)

const baselineInterface = `package lib

type CaseStyle =
  | Lower
  | Upper

type Slug = { value: String }

fn normalize (text: String) -> String
fn make_slug (text: String) -> Slug
fn slug_text (slug: Slug) -> String
`

func writeFixture(t *testing.T, consumer string) (root, targetDir string) {
	t.Helper()
	root = t.TempDir()
	files := map[string]string{
		"go.mod":       "module example.com/m\n\ngo 1.27\n",
		"lib/lib.gomi": baselineInterface,
		"app/main.gom": consumer,
	}
	for rel, src := range files {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root, filepath.Join(root, "lib")
}

func writeHypothetical(t *testing.T, src string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "hypothetical.gomi")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func analyzeFixture(t *testing.T, consumer, hypothetical string) report {
	t.Helper()
	root, targetDir := writeFixture(t, consumer)
	rep, err := analyze(config{
		target:       "example.com/m/lib",
		targetDir:    targetDir,
		hypothetical: writeHypothetical(t, hypothetical),
		consumers:    []string{filepath.Join(root, "app")},
	})
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

func findingClasses(rep report) []string {
	var out []string
	for _, f := range rep.Findings {
		out = append(out, f.Classification)
	}
	return out
}

func TestDirectMemberUseResolvesConsumerImportAlias(t *testing.T) {
	consumer := `package main

import tk "example.com/m/lib"

fn main () -> Unit = {
  ignore (tk.normalize "x")
  ()
}
`
	hypo := strings.Replace(baselineInterface, "fn normalize (text: String) -> String\n", "", 1)
	rep := analyzeFixture(t, consumer, hypo)
	if rep.Hypothetical.Status != "valid" {
		t.Fatalf("hypothetical status = %q, interface diagnostics = %#v", rep.Hypothetical.Status, rep.InterfaceDiagnostics)
	}
	classes := findingClasses(rep)
	if len(classes) != 1 || classes[0] != "direct-member-use" {
		raw, _ := json.Marshal(rep)
		t.Fatalf("finding classes = %#v, report = %s", classes, raw)
	}
	if rep.Findings[0].Confidence != "high" {
		t.Fatalf("confidence = %q", rep.Findings[0].Confidence)
	}
}

func TestConstructorUseIsClassifiedSeparately(t *testing.T) {
	consumer := `package main

import tk "example.com/m/lib"

fn main () -> Unit = {
  ignore tk.Lower
  ()
}
`
	hypo := strings.Replace(baselineInterface, `type CaseStyle =
  | Lower
  | Upper`, "type CaseStyle", 1)
	rep := analyzeFixture(t, consumer, hypo)
	classes := findingClasses(rep)
	if len(classes) != 1 || classes[0] != "constructor-use" {
		raw, _ := json.Marshal(rep)
		t.Fatalf("finding classes = %#v, report = %s", classes, raw)
	}
}

func TestRepresentationUseIsClassifiedFromStructuredType(t *testing.T) {
	consumer := `package main

import tk "example.com/m/lib"

fn main () -> Unit = {
  let slug : tk.Slug = { value = "x" }
  ignore slug.value
  ()
}
`
	hypo := strings.Replace(baselineInterface, "type Slug = { value: String }", "type Slug", 1)
	rep := analyzeFixture(t, consumer, hypo)
	classes := findingClasses(rep)
	if len(classes) == 0 {
		t.Fatalf("no findings: %#v", rep)
	}
	for _, class := range classes {
		if class != "representation-use" {
			raw, _ := json.Marshal(rep)
			t.Fatalf("finding classes = %#v, report = %s", classes, raw)
		}
	}
}

func TestInvalidHypotheticalInterfaceIsSeparatedFromConsumers(t *testing.T) {
	consumer := `package main

import tk "example.com/m/lib"

fn main () -> Unit = {
  ignore (tk.slug_text (tk.make_slug "x"))
  ()
}
`
	var lines []string
	for _, line := range strings.Split(baselineInterface, "\n") {
		if line != "type Slug = { value: String }" {
			lines = append(lines, line)
		}
	}
	rep := analyzeFixture(t, consumer, strings.Join(lines, "\n"))
	if rep.Hypothetical.Status != "invalid" {
		t.Fatalf("hypothetical status = %q", rep.Hypothetical.Status)
	}
	if len(rep.InterfaceDiagnostics) == 0 {
		t.Fatal("invalid interface produced no interface diagnostics")
	}
	if len(rep.Findings) != 0 {
		t.Fatalf("consumer findings on invalid interface = %#v", rep.Findings)
	}
	if rep.Summary.Unchecked == 0 {
		t.Fatalf("summary unchecked = %#v", rep.Summary)
	}
}

func TestDiffDiagnosticsTreatsSeverityUpgradeAndDuplicatesAsNew(t *testing.T) {
	sp := diag.SpanIn("main.gom", 4, 8)
	baseWarn := diag.Warning("W0001", "same").At(sp)
	upgraded := diag.Error("W0001", "same").At(sp)
	if got := diffDiagnostics([]diag.Diagnostic{baseWarn}, []diag.Diagnostic{upgraded}); len(got) != 1 || got[0].Severity != diag.SeverityError {
		t.Fatalf("severity upgrade diff = %#v", got)
	}

	first := diag.Error("E0001", "same").At(sp)
	second := first
	if got := diffDiagnostics([]diag.Diagnostic{first}, []diag.Diagnostic{first, second}); len(got) != 1 {
		t.Fatalf("duplicate count diff = %#v", got)
	}
}

func TestClassifyE0201WithoutImportBindingIsUnclassified(t *testing.T) {
	d := diag.Error("E0201", "`tk` has no member `normalize`").
		At(diag.SpanIn("main.gom", 0, 1)).
		Set("in", "tk").
		Set("name", "normalize")
	pkg := consumerPackage{imports: map[string]map[string]string{"main.gom": {}}}
	class, confidence := classify(d, targetMeta{members: map[string]bool{"normalize": true}}, pkg, "example.com/m/lib")
	if class != "unclassified" || confidence != "unknown" {
		t.Fatalf("classify = (%q, %q)", class, confidence)
	}
}

func TestFileInputLimitsFindingsToSelectedFile(t *testing.T) {
	root, targetDir := writeFixture(t, `package main

import tk "example.com/m/lib"

fn main () -> Unit = {
  ignore (tk.slug_text (tk.make_slug "x"))
  ()
}
`)
	sibling := `package main

import tk "example.com/m/lib"

fn use () -> String = tk.normalize "x"
`
	if err := os.WriteFile(filepath.Join(root, "app", "sibling.gom"), []byte(sibling), 0o644); err != nil {
		t.Fatal(err)
	}
	hypo := writeHypothetical(t, strings.Replace(baselineInterface, "fn normalize (text: String) -> String\n", "", 1))
	rep, err := analyze(config{
		target:       "example.com/m/lib",
		targetDir:    targetDir,
		hypothetical: hypo,
		consumers:    []string{filepath.Join(root, "app", "main.gom")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Summary.Unchanged != 1 || len(rep.Findings) != 0 {
		raw, _ := json.Marshal(rep)
		t.Fatalf("file-scoped report = %s", raw)
	}
	rep, err = analyze(config{
		target:       "example.com/m/lib",
		targetDir:    targetDir,
		hypothetical: hypo,
		consumers:    []string{filepath.Join(root, "app")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Summary.Affected != 1 || len(rep.Findings) == 0 {
		raw, _ := json.Marshal(rep)
		t.Fatalf("dir-scoped report = %s", raw)
	}
}
