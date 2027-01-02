package main

import (
	"encoding/json"
	"strings"
	"testing"
)

type externAuditTestDoc struct {
	Schema  string `json:"schema"`
	OK      bool   `json:"ok"`
	Targets []struct {
		Dir     string `json:"dir"`
		Name    string `json:"name"`
		Signals []struct {
			Kind   string `json:"kind"`
			Detail string `json:"detail"`
			Status string `json:"status"`
		} `json:"signals"`
	} `json:"targets"`
	Problems []string `json:"problems"`
}

func writeExternAuditFixture(t *testing.T, impl, registry string) string {
	t.Helper()
	return writeFiles(t, map[string]string{
		"sample/sample.gom": `package sample

@extern
fn sort_with (f: Int -> Int -> Bool) -> Unit
`,
		"sample/sample.gomi": `package sample

//gom:noescape sort_with 0
fn sort_with (f: Int -> Int -> Bool) -> Unit
`,
		"sample/impl.go":            impl,
		"extern-callback-audit.txt": registry,
	})
}

func parseExternAuditDoc(t *testing.T, out string) externAuditTestDoc {
	t.Helper()
	var doc externAuditTestDoc
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("extern audit output is not JSON: %v\n%s", err, out)
	}
	if doc.Schema != "gom.externaudit.v1" {
		t.Fatalf("schema = %q, want gom.externaudit.v1", doc.Schema)
	}
	return doc
}

func TestExternAuditUsesProjectRegistryAndCompilerHelperAllow(t *testing.T) {
	dir := writeExternAuditFixture(t, `package sample

import sl "slices"

func SortWith(lt func(int64, int64) bool, xs []int64) {
	sl.SortFunc(xs, func(x, y int64) int {
		if lt(x, y) { return -1 }
		return 0
	})
}
`, "target sample sort_with 0 SortWith reviewed\n")

	code, out, errout := invoke("extern", "audit", dir)
	if code != 0 {
		t.Fatalf("gom extern audit exit %d stderr %q stdout %q", code, errout, out)
	}
	doc := parseExternAuditDoc(t, out)
	if !doc.OK || len(doc.Targets) != 1 || len(doc.Targets[0].Signals) != 1 {
		t.Fatalf("unexpected audit document: %#v", doc)
	}
	sig := doc.Targets[0].Signals[0]
	if sig.Kind != "closure-pass" || sig.Detail != "slices.SortFunc" || sig.Status != "compiler-allowed" {
		t.Fatalf("compiler helper allowance wrong: %#v", sig)
	}
}

func TestExternAuditReportsUnregisteredRetentionInJSON(t *testing.T) {
	dir := writeExternAuditFixture(t, `package sample

func SortWith(lt func(int64, int64) bool, xs []int64) func(int64, int64) bool {
	return lt
}
`, "target sample sort_with 0 SortWith reviewed\n")

	code, out, errout := invoke("extern", "audit", dir)
	if code != 1 {
		t.Fatalf("gom extern audit exit %d stderr %q stdout %q", code, errout, out)
	}
	doc := parseExternAuditDoc(t, out)
	if doc.OK || len(doc.Targets) != 1 || len(doc.Targets[0].Signals) == 0 {
		t.Fatalf("unexpected audit document: %#v", doc)
	}
	if got := doc.Targets[0].Signals[0].Status; got != "unregistered" {
		t.Fatalf("signal status = %q, want unregistered", got)
	}
	if len(doc.Problems) == 0 || !strings.Contains(strings.Join(doc.Problems, "\n"), "unregistered") {
		t.Fatalf("problems do not explain the unregistered signal: %#v", doc.Problems)
	}
}

func TestExternAuditMalformedRegistryIsAJSONProblem(t *testing.T) {
	dir := writeExternAuditFixture(t, `package sample

func SortWith(lt func(int64, int64) bool, xs []int64) {
}
`, "malformed\n")

	code, out, errout := invoke("extern", "audit", dir)
	if code != 1 {
		t.Fatalf("gom extern audit exit %d stderr %q stdout %q", code, errout, out)
	}
	doc := parseExternAuditDoc(t, out)
	if len(doc.Problems) == 0 || !strings.Contains(doc.Problems[0], "load extern callback audit registry") {
		t.Fatalf("malformed registry problem missing: %#v", doc.Problems)
	}
}
