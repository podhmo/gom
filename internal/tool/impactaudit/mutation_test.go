package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHideFunctionMutationGeneratesHypothetical(t *testing.T) {
	consumer := `package main

import tk "example.com/m/lib"

fn main () -> Unit = {
  ignore (tk.normalize "x")
  ()
}
`
	root, targetDir := writeFixture(t, consumer)
	rep, err := analyze(config{
		target:    "example.com/m/lib",
		targetDir: targetDir,
		hides:     []string{"example.com/m/lib.normalize"},
		consumers: []string{root + "/app"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Hypothetical.Status != "valid" {
		t.Fatalf("hypothetical status = %q, diagnostics = %#v", rep.Hypothetical.Status, rep.InterfaceDiagnostics)
	}
	if len(rep.Hypothetical.Mutations) != 1 {
		t.Fatalf("mutations = %#v", rep.Hypothetical.Mutations)
	}
	m := rep.Hypothetical.Mutations[0]
	if m.Op != "hide" || m.Package != "example.com/m/lib" || m.Name != "normalize" || m.Kind != "fn" {
		t.Fatalf("mutation = %#v", m)
	}
	classes := findingClasses(rep)
	if len(classes) != 1 || classes[0] != "direct-member-use" {
		raw, _ := json.Marshal(rep)
		t.Fatalf("finding classes = %#v, report = %s", classes, raw)
	}
}

func TestHideTypeReportsInterfaceDependents(t *testing.T) {
	consumer := `package main

import tk "example.com/m/lib"

fn main () -> Unit = {
  ignore (tk.slug_text (tk.make_slug "x"))
  ()
}
`
	root, targetDir := writeFixture(t, consumer)
	rep, err := analyze(config{
		target:    "example.com/m/lib",
		targetDir: targetDir,
		hides:     []string{"example.com/m/lib.Slug"},
		consumers: []string{root + "/app"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Hypothetical.Status != "invalid" {
		raw, _ := json.Marshal(rep)
		t.Fatalf("hypothetical status = %q, report = %s", rep.Hypothetical.Status, raw)
	}
	got := strings.Join(rep.InterfaceDependents["Slug"], ",")
	if got != "make_slug,slug_text" {
		raw, _ := json.Marshal(rep)
		t.Fatalf("interface dependents = %#v, report = %s", rep.InterfaceDependents, raw)
	}
	if len(rep.InterfaceDiagnostics) == 0 || rep.Summary.Unchecked != 1 {
		raw, _ := json.Marshal(rep)
		t.Fatalf("invalid interface report = %s", raw)
	}
}

func TestCombinedHideTypeAndDependentsCanBeValid(t *testing.T) {
	consumer := `package main

import tk "example.com/m/lib"

fn main () -> Unit = {
  ignore (tk.normalize "x")
  ()
}
`
	root, targetDir := writeFixture(t, consumer)
	rep, err := analyze(config{
		target:    "example.com/m/lib",
		targetDir: targetDir,
		hides: []string{
			"example.com/m/lib.Slug",
			"example.com/m/lib.make_slug",
			"example.com/m/lib.slug_text",
		},
		consumers: []string{root + "/app"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Hypothetical.Status != "valid" {
		raw, _ := json.Marshal(rep)
		t.Fatalf("hypothetical status = %q, report = %s", rep.Hypothetical.Status, raw)
	}
	if len(rep.InterfaceDependents) != 0 {
		t.Fatalf("interface dependents = %#v", rep.InterfaceDependents)
	}
	if rep.Summary.Unchanged != 1 {
		raw, _ := json.Marshal(rep)
		t.Fatalf("summary = %#v, report = %s", rep.Summary, raw)
	}
}

func TestAbstractRecordMutationReportsRepresentationUse(t *testing.T) {
	consumer := `package main

import tk "example.com/m/lib"

fn main () -> Unit = {
  let slug : tk.Slug = { value = "x" }
  ignore slug.value
  ()
}
`
	root, targetDir := writeFixture(t, consumer)
	rep, err := analyze(config{
		target:    "example.com/m/lib",
		targetDir: targetDir,
		abstracts: []string{"example.com/m/lib.Slug"},
		consumers: []string{root + "/app"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Hypothetical.Status != "valid" {
		t.Fatalf("hypothetical status = %q, diagnostics = %#v", rep.Hypothetical.Status, rep.InterfaceDiagnostics)
	}
	classes := findingClasses(rep)
	if len(classes) == 0 {
		raw, _ := json.Marshal(rep)
		t.Fatalf("no findings: %s", raw)
	}
	for _, class := range classes {
		if class != "representation-use" {
			raw, _ := json.Marshal(rep)
			t.Fatalf("finding classes = %#v, report = %s", classes, raw)
		}
	}
}

func TestAbstractSumMutationReportsConstructorUse(t *testing.T) {
	consumer := `package main

import tk "example.com/m/lib"

fn main () -> Unit = {
  ignore tk.Lower
  ()
}
`
	root, targetDir := writeFixture(t, consumer)
	rep, err := analyze(config{
		target:    "example.com/m/lib",
		targetDir: targetDir,
		abstracts: []string{"example.com/m/lib.CaseStyle"},
		consumers: []string{root + "/app"},
	})
	if err != nil {
		t.Fatal(err)
	}
	classes := findingClasses(rep)
	if len(classes) != 1 || classes[0] != "constructor-use" {
		raw, _ := json.Marshal(rep)
		t.Fatalf("finding classes = %#v, report = %s", classes, raw)
	}
}

func TestMutationRewriteRemovesMethodTriviaAndKeepsGenericParams(t *testing.T) {
	src := `package lib

type Public = { name: String }

/// Render documentation.
//gom:role-method render
@method
fn (p: Public) render () -> String

type Queue a = { items: List a }

let default_scale : Int

fn keep () -> Unit
`
	want := `package lib

type Public = { name: String }

type Queue a

fn keep () -> Unit
`
	got, _, err := generateMutatedInterface([]byte(src), "lib.gomi", "example.com/m/lib", []mutationSpec{
		{Op: "hide", Package: "example.com/m/lib", Name: "render"},
		{Op: "abstract", Package: "example.com/m/lib", Name: "Queue"},
		{Op: "hide", Package: "example.com/m/lib", Name: "default_scale"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("rewritten interface:\n%s\nwant:\n%s", got, want)
	}
}

func TestMutationRejectsOutOfScopeShapes(t *testing.T) {
	src := `package lib

type CaseStyle =
  | Lower

type Slug = { value: String }
type alias Alias = Int
type Already

let (a, b) : (Int, Int)
`
	for _, tc := range []struct {
		name string
		spec mutationSpec
		want string
	}{
		{name: "constructor hide", spec: mutationSpec{Op: "hide", Package: "example.com/m/lib", Name: "Lower"}, want: "constructor"},
		{name: "record field hide", spec: mutationSpec{Op: "hide", Package: "example.com/m/lib", Name: "value"}, want: "record field"},
		{name: "alias abstract", spec: mutationSpec{Op: "abstract", Package: "example.com/m/lib", Name: "Alias"}, want: "alias"},
		{name: "already abstract", spec: mutationSpec{Op: "abstract", Package: "example.com/m/lib", Name: "Already"}, want: "already abstract"},
		{name: "multi-binding let", spec: mutationSpec{Op: "hide", Package: "example.com/m/lib", Name: "a"}, want: "multi-binding"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := generateMutatedInterface([]byte(src), "lib.gomi", "example.com/m/lib", []mutationSpec{tc.spec})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestInterfaceDependencyScanUsesLocalTypeNamesOnly(t *testing.T) {
	src := `package lib

import go "time"

type alias Token = String

type Pair a = { first: a, second: a }

type Node = { next: Option Node, token: Token }

type Uses = { token: Token, pair: Pair Token, external: time.Time }

fn use (x: Option Token) -> List Token

let default_token : Token
`
	_, plan, err := generateMutatedInterface([]byte(src), "lib.gomi", "example.com/m/lib", []mutationSpec{
		{Op: "hide", Package: "example.com/m/lib", Name: "Token"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(plan.InterfaceDependents["Token"], ",")
	want := "Node,Uses,default_token,use"
	if got != want {
		t.Fatalf("Token dependents = %q, want %q (all dependents %#v)", got, want, plan.InterfaceDependents)
	}
	if len(plan.InterfaceDependents) != 1 {
		t.Fatalf("interface dependents = %#v, want only Token", plan.InterfaceDependents)
	}
	_, plan, err = generateMutatedInterface([]byte(src), "lib.gomi", "example.com/m/lib", []mutationSpec{
		{Op: "hide", Package: "example.com/m/lib", Name: "Node"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.InterfaceDependents) != 0 {
		t.Fatalf("self dependency was reported: %#v", plan.InterfaceDependents)
	}
}

func TestMutationSpecUsesExactTargetPrefix(t *testing.T) {
	if _, err := parseMutationSpec("hide", "example.com/m/library.normalize", "example.com/m/lib"); err == nil {
		t.Fatal("longer package prefix accepted as the exact target")
	}
	spec, err := parseMutationSpec("hide", "example.com/m.lib.normalize", "example.com/m.lib")
	if err != nil {
		t.Fatal(err)
	}
	if spec.Name != "normalize" {
		t.Fatalf("spec = %#v", spec)
	}
	if _, err := parseMutationSpec("hide", "normalize", "example.com/m.lib"); err == nil {
		t.Fatal("unqualified mutation accepted")
	}
}

func TestMutationFlagsRejectHypotheticalCombination(t *testing.T) {
	consumer := `package main

fn main () -> Unit = ()
`
	root, targetDir := writeFixture(t, consumer)
	_, err := analyze(config{
		target:       "example.com/m/lib",
		targetDir:    targetDir,
		hypothetical: writeHypothetical(t, baselineInterface),
		hides:        []string{"example.com/m/lib.normalize"},
		consumers:    []string{root + "/app"},
	})
	if err == nil || !strings.Contains(err.Error(), "-hypothetical") {
		t.Fatalf("error = %v, want -hypothetical conflict", err)
	}
}
