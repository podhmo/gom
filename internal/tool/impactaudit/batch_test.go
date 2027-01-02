package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const batchInterface = `package lib

type CaseStyle =
  | Lower
  | Upper

type Slug = { value: String }

fn normalize (style: CaseStyle) (text: String) -> String
fn make_slug (style: CaseStyle) (text: String) -> Slug
fn slug_text (slug: Slug) -> String
fn unused (text: String) -> String
`

func writeBatchFixture(t *testing.T, consumer string) (root, targetDir string) {
	t.Helper()
	root = t.TempDir()
	files := map[string]string{
		"go.mod":       "module example.com/m\n\ngo 1.27\n",
		"lib/lib.gomi": batchInterface,
	}
	if consumer != "" {
		files["app/main.gom"] = consumer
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

func batchResultByID(rep batchReport, id string) batchCandidateReport {
	for _, result := range rep.Results {
		if result.ID == id {
			return result
		}
	}
	return batchCandidateReport{}
}

func TestBatchSimulationReportsCandidateStatusesAndNestedImpact(t *testing.T) {
	consumer := `package main

import tk "example.com/m/lib"

fn main () -> Unit = {
  ignore tk.Lower
  ignore (tk.normalize tk.Lower "x")
  let slug : tk.Slug = { value = "x" }
  ignore slug.value
  ignore (tk.slug_text (tk.make_slug tk.Lower "x"))
  ()
}
`
	root, targetDir := writeBatchFixture(t, consumer)
	rep, err := analyzeBatch(config{
		target:    "example.com/m/lib",
		targetDir: targetDir,
		batch:     true,
		scanRoot:  root,
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Schema != "gom.impact.batch.v1" {
		t.Fatalf("schema = %q", rep.Schema)
	}
	wantOrder := []string{
		"hide:example.com/m/lib.CaseStyle",
		"abstract:example.com/m/lib.CaseStyle",
		"hide:example.com/m/lib.Slug",
		"abstract:example.com/m/lib.Slug",
		"hide:example.com/m/lib.normalize",
		"hide:example.com/m/lib.make_slug",
		"hide:example.com/m/lib.slug_text",
		"hide:example.com/m/lib.unused",
	}
	if len(rep.Results) != len(wantOrder) {
		raw, _ := json.Marshal(rep)
		t.Fatalf("results len = %d, report = %s", len(rep.Results), raw)
	}
	for i, want := range wantOrder {
		if rep.Results[i].ID != want {
			t.Fatalf("result[%d].ID = %q, want %q; order %#v", i, rep.Results[i].ID, want, rep.Results)
		}
	}
	if rep.Summary.Candidates != 8 || rep.Summary.Simulated != 8 || rep.Summary.InvalidInterface != 2 || rep.Summary.Affected != 5 || rep.Summary.Unchanged != 1 || rep.Summary.Unobserved != 0 || rep.Summary.Errors != 0 {
		raw, _ := json.Marshal(rep)
		t.Fatalf("batch summary = %#v, report = %s", rep.Summary, raw)
	}

	hideCaseStyle := batchResultByID(rep, "hide:example.com/m/lib.CaseStyle")
	if hideCaseStyle.Status != "invalid-interface" || strings.Join(hideCaseStyle.InterfaceDependents, ",") != "make_slug,normalize" {
		t.Fatalf("hide CaseStyle result = %#v", hideCaseStyle)
	}

	hideSlug := batchResultByID(rep, "hide:example.com/m/lib.Slug")
	if hideSlug.Status != "invalid-interface" {
		t.Fatalf("hide Slug status = %q", hideSlug.Status)
	}
	if strings.Join(hideSlug.InterfaceDependents, ",") != "make_slug,slug_text" {
		t.Fatalf("hide Slug interface dependents = %#v", hideSlug.InterfaceDependents)
	}
	if hideSlug.Impact == nil || hideSlug.Impact.Schema != "gom.impact.v1" || hideSlug.Impact.Hypothetical.Status != "invalid" {
		t.Fatalf("hide Slug nested impact = %#v", hideSlug.Impact)
	}
	if hideSlug.Summary.Unchecked != 1 {
		t.Fatalf("hide Slug candidate summary = %#v", hideSlug.Summary)
	}

	abstractSlug := batchResultByID(rep, "abstract:example.com/m/lib.Slug")
	if abstractSlug.Status != "affected" || abstractSlug.Impact == nil {
		t.Fatalf("abstract Slug result = %#v", abstractSlug)
	}
	classes := findingClasses(*abstractSlug.Impact)
	for _, class := range classes {
		if class != "representation-use" {
			t.Fatalf("abstract Slug classes = %#v", classes)
		}
	}
	abstractCase := batchResultByID(rep, "abstract:example.com/m/lib.CaseStyle")
	if abstractCase.Status != "affected" || abstractCase.Impact == nil {
		t.Fatalf("abstract CaseStyle result = %#v", abstractCase)
	}
	classes = findingClasses(*abstractCase.Impact)
	if len(classes) == 0 {
		t.Fatal("abstract CaseStyle had no findings")
	}
	for _, class := range classes {
		if class != "constructor-use" {
			t.Fatalf("abstract CaseStyle classes = %#v", classes)
		}
	}

	hideNormalize := batchResultByID(rep, "hide:example.com/m/lib.normalize")
	if hideNormalize.Status != "affected" || hideNormalize.Mutation.Kind != "fn" {
		t.Fatalf("hide normalize result = %#v", hideNormalize)
	}
	hideUnused := batchResultByID(rep, "hide:example.com/m/lib.unused")
	if hideUnused.Status != "unchanged" || hideUnused.Summary.Unchanged != 1 {
		t.Fatalf("hide unused result = %#v", hideUnused)
	}
}

func TestMutationCandidatesSkipNonAbstractableTypeBodies(t *testing.T) {
	src := `package lib

type alias Alias = Int

type Already

type Slug = { value: String }

let default_scale : Int
`
	candidates, err := mutationCandidates([]byte(src), "lib.gomi", "example.com/m/lib")
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, candidate := range candidates {
		ids = append(ids, candidate.id())
	}
	want := []string{
		"hide:example.com/m/lib.Alias",
		"hide:example.com/m/lib.Already",
		"hide:example.com/m/lib.Slug",
		"abstract:example.com/m/lib.Slug",
		"hide:example.com/m/lib.default_scale",
	}
	if strings.Join(ids, ",") != strings.Join(want, ",") {
		t.Fatalf("candidate ids = %#v, want %#v", ids, want)
	}
}

func TestBatchSimulationWithoutConsumersIsUnobserved(t *testing.T) {
	root, targetDir := writeBatchFixture(t, "")
	rep, err := analyzeBatch(config{
		target:    "example.com/m/lib",
		targetDir: targetDir,
		batch:     true,
		scanRoot:  root,
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Scope.Packages == nil || len(rep.Scope.Packages) != 0 {
		t.Fatalf("packages = %#v", rep.Scope.Packages)
	}
	if rep.Summary.Unobserved != 6 || rep.Summary.InvalidInterface != 2 || rep.Summary.Affected != 0 || rep.Summary.Unchanged != 0 {
		raw, _ := json.Marshal(rep)
		t.Fatalf("batch summary = %#v, report = %s", rep.Summary, raw)
	}
	hideNormalize := batchResultByID(rep, "hide:example.com/m/lib.normalize")
	if hideNormalize.Status != "unobserved" || hideNormalize.Summary.Consumers != 0 {
		t.Fatalf("hide normalize no-consumer result = %#v", hideNormalize)
	}
}

func TestBatchSimulationBaselineFailureIsUnobserved(t *testing.T) {
	consumer := `package main

import tk "example.com/m/lib"

fn main () -> Unit = {
  ignore (tk.normalize tk.Lower "x")
`
	root, targetDir := writeBatchFixture(t, consumer)
	rep, err := analyzeBatch(config{
		target:    "example.com/m/lib",
		targetDir: targetDir,
		batch:     true,
		scanRoot:  root,
	})
	if err != nil {
		t.Fatal(err)
	}
	hideNormalize := batchResultByID(rep, "hide:example.com/m/lib.normalize")
	if hideNormalize.Status != "unobserved" {
		raw, _ := json.Marshal(rep)
		t.Fatalf("hide normalize baseline-failure status = %q, report = %s", hideNormalize.Status, raw)
	}
	if hideNormalize.Impact == nil || hideNormalize.Impact.Summary.BaselineFailed != 1 {
		t.Fatalf("hide normalize nested impact = %#v", hideNormalize.Impact)
	}
	if rep.Summary.Unobserved == 0 {
		t.Fatalf("batch summary = %#v", rep.Summary)
	}
}

func TestBatchRejectsHypotheticalCombination(t *testing.T) {
	root, targetDir := writeBatchFixture(t, "")
	_, err := analyzeBatch(config{
		target:       "example.com/m/lib",
		targetDir:    targetDir,
		hypothetical: writeHypothetical(t, batchInterface),
		batch:        true,
		scanRoot:     root,
	})
	if err == nil || !strings.Contains(err.Error(), "-batch") {
		t.Fatalf("error = %v, want -batch conflict", err)
	}
}
