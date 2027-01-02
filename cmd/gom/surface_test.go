package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type surfaceTestDoc struct {
	Schema  string `json:"schema"`
	Package struct {
		Name  string   `json:"name"`
		Files []string `json:"files"`
	} `json:"package"`
	Rows []map[string]any `json:"rows"`
}

func surfaceRowsByKind(doc surfaceTestDoc, kind string) []map[string]any {
	var out []map[string]any
	for _, row := range doc.Rows {
		if row["kind"] == kind {
			out = append(out, row)
		}
	}
	return out
}

func surfaceRow(doc surfaceTestDoc, kind, gom string) map[string]any {
	for _, row := range surfaceRowsByKind(doc, kind) {
		if row["gom"] == gom {
			return row
		}
	}
	return nil
}

func nestedMap(t *testing.T, row map[string]any, keys ...string) map[string]any {
	t.Helper()
	cur := row
	for _, key := range keys {
		next, ok := cur[key].(map[string]any)
		if !ok {
			t.Fatalf("row missing object path %q through %v: %#v", key, keys, row)
		}
		cur = next
	}
	return cur
}

func TestSurfaceMatrixInventory(t *testing.T) {
	t.Parallel()

	path, err := filepath.Abs(filepath.Join("..", "..", "testdata", "surfacematrix", "matrix.gom"))
	if err != nil {
		t.Fatal(err)
	}
	code, out, errout := invoke("surface", path)
	if code != 0 {
		t.Fatalf("gom surface exit %d stderr %q stdout %q", code, errout, out)
	}
	if errout != "" {
		t.Fatalf("gom surface stderr = %q", errout)
	}
	var doc surfaceTestDoc
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("surface output is not JSON: %v\n%s", err, out)
	}
	if doc.Schema != "gom.surface.v1" {
		t.Fatalf("schema = %q, want gom.surface.v1", doc.Schema)
	}
	if doc.Package.Name != "surface" {
		t.Fatalf("package name = %q, want surface", doc.Package.Name)
	}
	if len(doc.Package.Files) != 1 || doc.Package.Files[0] != "matrix.gom" {
		t.Fatalf("package files = %#v", doc.Package.Files)
	}

	for _, tt := range []struct {
		gom, visibility, representation string
	}{
		{"Public", "public-transparent", "record"},
		{"Box", "public-transparent", "one-field-defined-type"},
		{"Hidden", "hidden", "record"},
		{"Shape", "public-transparent", "sum"},
		{"Abstract", "public-abstract", "sum"},
		{"HiddenSum", "hidden", "sum"},
		{"Alias", "public-alias", "alias"},
	} {
		row := surfaceRow(doc, "type", tt.gom)
		if row == nil {
			t.Fatalf("missing type row %s in %#v", tt.gom, surfaceRowsByKind(doc, "type"))
		}
		if row["visibility"] != tt.visibility || row["representation"] != tt.representation {
			t.Errorf("type %s row = %#v, want visibility %s representation %s", tt.gom, row, tt.visibility, tt.representation)
		}
	}

	field := surfaceRow(doc, "record_field", "name")
	if field == nil || field["access"] != "field" || nestedMap(t, field, "go")["name"] != "Name" {
		t.Errorf("public record field row wrong: %#v", field)
	}
	box := surfaceRow(doc, "record_field", "value")
	if box == nil || box["access"] != "defined-type-conversion" {
		t.Errorf("one-field record row wrong: %#v", box)
	}
	payload := surfaceRow(doc, "variant_payload", "radius")
	if payload == nil || nestedMap(t, payload, "go")["name"] != "Radius" {
		t.Errorf("variant payload row wrong: %#v", payload)
	}

	describe := surfaceRow(doc, "method_impl", "describe")
	if describe == nil {
		t.Fatal("missing describe method row")
	}
	if got := nestedMap(t, describe, "gomi"); got["function"] != "positive" || got["method_contract"] != "positive" {
		t.Errorf("describe gomi visibility = %#v", got)
	}
	if got := nestedMap(t, describe, "go", "method"); got["name"] != "Describe" || got["exported"] != true || got["receiver"] != "Public" {
		t.Errorf("describe method facet = %#v", got)
	}

	render := surfaceRow(doc, "method_impl", "render")
	if render == nil {
		t.Fatal("missing render method row")
	}
	if got := nestedMap(t, render, "gomi"); got["function"] != "hidden" || got["method_contract"] != "role-method" {
		t.Errorf("render gomi visibility = %#v", got)
	}

	helper := surfaceRow(doc, "method_impl", "helper")
	if helper == nil {
		t.Fatal("missing helper method row")
	}
	if got := nestedMap(t, helper, "gomi"); got["function"] != "hidden" || got["method_contract"] != "absent" {
		t.Errorf("helper gomi visibility = %#v", got)
	}
	if got := nestedMap(t, helper, "go", "method"); got["name"] != "Helper" || got["exported"] != true {
		t.Errorf("helper method facet = %#v", got)
	}

	serve := surfaceRow(doc, "method_impl", "serve")
	if serve == nil {
		t.Fatal("missing serve method row")
	}
	if got := nestedMap(t, serve, "go", "method"); got["name"] != "serve" || got["exported"] != false || got["receiver"] != "hidden" {
		t.Errorf("serve method facet = %#v", got)
	}

	pair := surfaceRow(doc, "type", "Pair")
	if pair == nil {
		t.Fatal("missing Pair type row")
	}
	if got := nestedMap(t, pair, "logical")["type_params"]; !reflect.DeepEqual(got, []any{"a"}) {
		t.Errorf("Pair logical type params = %#v", got)
	}

	defaultScale := surfaceRow(doc, "member", "default_scale")
	if defaultScale == nil || nestedMap(t, defaultScale, "logical")["type"] != "Int" {
		t.Errorf("variable logical surface row wrong: %#v", defaultScale)
	}

	labeled := surfaceRow(doc, "member", "labeled_scale")
	if labeled == nil || nestedMap(t, labeled, "logical")["type"] != "Int -> ~times: Int -> Int" {
		t.Errorf("labeled logical surface row wrong: %#v", labeled)
	}

	extern := surfaceRow(doc, "member", "backing")
	if extern == nil || extern["origin"] != "extern-backing" {
		t.Errorf("extern member row wrong: %#v", extern)
	}
	if got := nestedMap(t, extern, "go"); got["name"] != "Backing" || got["exported"] != true {
		t.Errorf("extern go facet = %#v", got)
	}

	var internalRoles []string
	for _, row := range surfaceRowsByKind(doc, "generated_internal") {
		if role, ok := row["role"].(string); ok {
			internalRoles = append(internalRoles, role)
		}
	}
	for _, want := range []string{"sum-sealing-method", "show-registration-helper"} {
		found := false
		for _, role := range internalRoles {
			if role == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("generated internal roles %v missing %s", internalRoles, want)
		}
	}

	again, outAgain, errAgain := invoke("surface", path)
	if again != 0 || outAgain != out || errAgain != "" {
		t.Errorf("surface output is not deterministic: exit %d stderr %q\nfirst:\n%s\nsecond:\n%s", again, errAgain, out, outAgain)
	}
}

func TestSurfaceCheckGeneratedOracle(t *testing.T) {
	t.Parallel()

	path, err := filepath.Abs(filepath.Join("..", "..", "testdata", "surfacematrix", "matrix.gom"))
	if err != nil {
		t.Fatal(err)
	}
	code, out, errout := invoke("surface", "-check-generated", path)
	if code != 0 {
		t.Fatalf("gom surface -check-generated exit %d stderr %q stdout %q", code, errout, out)
	}
	if errout != "" {
		t.Fatalf("gom surface stderr = %q", errout)
	}
	var doc struct {
		Oracle struct {
			Status     string           `json:"status"`
			Missing    []map[string]any `json:"missing"`
			Unexpected []map[string]any `json:"unexpected"`
		} `json:"oracle"`
		Rows []map[string]any `json:"rows"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("surface output is not JSON: %v\n%s", err, out)
	}
	code2, out2, errout2 := invoke("surface", "-check-generated", path)
	if code2 != 0 || errout2 != "" || out2 != out {
		t.Fatalf("repeated oracle invocation differs: code %d/%d stderr %q/%q equal=%v", code, code2, errout, errout2, out == out2)
	}
	if doc.Oracle.Status != "match" {
		t.Fatalf("oracle status = %q missing=%v unexpected=%v", doc.Oracle.Status, doc.Oracle.Missing, doc.Oracle.Unexpected)
	}
	if len(doc.Oracle.Missing) != 0 || len(doc.Oracle.Unexpected) != 0 {
		t.Fatalf("oracle findings missing=%v unexpected=%v", doc.Oracle.Missing, doc.Oracle.Unexpected)
	}

	handwritten := map[string]string{}
	handwrittenRows := map[string]map[string]any{}
	for _, row := range doc.Rows {
		if row["origin"] == "handwritten" {
			goObj, ok := row["go"].(map[string]any)
			if !ok {
				t.Fatalf("handwritten row missing go object: %#v", row)
			}
			name, _ := goObj["name"].(string)
			if methodObj, ok := goObj["method"].(map[string]any); ok {
				name, _ = methodObj["name"].(string)
				if ownerObj, ok := row["owner"].(map[string]any); ok {
					owner, _ := ownerObj["go"].(string)
					name = owner + "." + name
				}
			}
			kind, _ := row["member_kind"].(string)
			handwritten[name] = kind
			handwrittenRows[name] = row
		}
	}
	want := map[string]string{
		"Shim":           "function",
		"ShimType":       "type",
		"ShimConst":      "constant",
		"ShimVar":        "variable",
		"ShimType.Extra": "method",
	}
	for name, kind := range want {
		if handwritten[name] != kind {
			t.Fatalf("handwritten[%q] = %q, want %q (all %#v)", name, handwritten[name], kind, handwritten)
		}
	}
	if got := nestedMap(t, handwrittenRows["Shim"], "logical")["type"]; got != "func() string" {
		t.Fatalf("Shim logical type = %#v", got)
	}
	if got := nestedMap(t, handwrittenRows["ShimType"], "logical")["type"]; got != "struct{}" {
		t.Fatalf("ShimType logical type = %#v", got)
	}
	if got := nestedMap(t, handwrittenRows["ShimType.Extra"], "logical")["type"]; got != "func() string" {
		t.Fatalf("Extra logical type = %#v", got)
	}
	if got := nestedMap(t, handwrittenRows["ShimType.Extra"], "go", "method"); got["receiver"] != "ShimType" {
		t.Fatalf("Extra method facet = %#v", got)
	}
	if _, ok := handwritten["Backing"]; ok {
		t.Fatalf("extern backing must not be reported as handwritten additive: %#v", handwritten)
	}
}

func TestSurfaceDiffCommand(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path, err := filepath.Abs(filepath.Join("..", "..", "testdata", "surfacematrix", "matrix.gom"))
	if err != nil {
		t.Fatal(err)
	}
	code, currentJSON, errout := invoke("surface", path)
	if code != 0 || errout != "" {
		t.Fatalf("gom surface exit %d stderr %q", code, errout)
	}
	currentPath := filepath.Join(dir, "current.json")
	if err := os.WriteFile(currentPath, []byte(currentJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	// The same snapshot is a clean gate: exit 0 and status same.
	code, out, errout := invoke("surface", "diff", currentPath, currentPath)
	if code != 0 || errout != "" {
		t.Fatalf("same surface diff exit %d stderr %q stdout %q", code, errout, out)
	}
	var same struct {
		Schema  string `json:"schema"`
		Status  string `json:"status"`
		Summary struct {
			Unchanged int `json:"unchanged"`
		} `json:"summary"`
	}
	if err := json.Unmarshal([]byte(out), &same); err != nil {
		t.Fatalf("surface diff output is not JSON: %v\n%s", err, out)
	}
	if same.Schema != "gom.surface.diff.v1" || same.Status != "same" || same.Summary.Unchanged == 0 {
		t.Fatalf("same diff = %#v", same)
	}
	if !strings.Contains(out, `"changes": []`) {
		t.Fatalf("same diff does not keep an empty changes array: %s", out)
	}

	// Make only the old logical spelling of labeled_scale in the baseline.
	// The generated Go name/signature does not change, so this exercises the
	// Gom logical surface rather than a physical-row artifact.
	var doc map[string]any
	if err := json.Unmarshal([]byte(currentJSON), &doc); err != nil {
		t.Fatal(err)
	}
	rows := doc["rows"].([]any)
	found := false
	for _, row := range rows {
		r := row.(map[string]any)
		if r["gom"] == "labeled_scale" {
			r["logical"].(map[string]any)["type"] = "Int -> Int -> Int"
			found = true
		}
	}
	if !found {
		t.Fatal("labeled_scale row not found")
	}
	baselineJSON, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	baselinePath := filepath.Join(dir, "baseline.json")
	if err := os.WriteFile(baselinePath, baselineJSON, 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errout = invoke("surface", "diff", baselinePath, currentPath)
	if code != 1 || errout != "" {
		t.Fatalf("changed surface diff exit %d stderr %q stdout %q", code, errout, out)
	}
	var changed struct {
		Status  string `json:"status"`
		Changes []struct {
			Kind   string `json:"kind"`
			Key    string `json:"key"`
			Fields []struct {
				Field   string `json:"field"`
				Base    any    `json:"base"`
				Current any    `json:"current"`
			} `json:"fields"`
		} `json:"changes"`
	}
	if err := json.Unmarshal([]byte(out), &changed); err != nil {
		t.Fatalf("changed surface diff output is not JSON: %v\n%s", err, out)
	}
	if changed.Status != "changed" || len(changed.Changes) != 1 {
		t.Fatalf("changed diff = %#v", changed)
	}
	ch := changed.Changes[0]
	if ch.Kind != "changed" || ch.Key != "member:function:labeled_scale" {
		t.Fatalf("changed row = %#v", ch)
	}
	logicalFound := false
	for _, f := range ch.Fields {
		if f.Field == "logical.type" && f.Base == "Int -> Int -> Int" && f.Current == "Int -> ~times: Int -> Int" {
			logicalFound = true
		}
	}
	if !logicalFound {
		t.Fatalf("logical label change missing: %#v", ch.Fields)
	}
}

func TestSurfaceDiffRejectsSchemaMismatch(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"old.json": `{"schema":"gom.surface.v2","package":{"name":"p","files":[]},"rows":[]}`,
		"new.json": `{"schema":"gom.surface.v1","package":{"name":"p","files":[]},"rows":[]}`,
	})
	code, out, errout := invoke("surface", "diff", filepath.Join(dir, "old.json"), filepath.Join(dir, "new.json"))
	if code != 2 || out != "" || !strings.Contains(errout, "gom.surface.v1") {
		t.Fatalf("schema mismatch = exit %d stdout %q stderr %q", code, out, errout)
	}
}

func TestSurfaceCompileErrorKeepsStdoutEmpty(t *testing.T) {
	t.Parallel()

	path := filepath.Join("..", "..", "testdata", "spec", "err_lambda_ann_unbound.gom")
	code, out, errout := invoke("surface", path)
	if code == 0 {
		t.Fatalf("gom surface unexpectedly succeeded: stdout %q stderr %q", out, errout)
	}
	if out != "" {
		t.Fatalf("stdout = %q, want empty artifact stream", out)
	}
	if !strings.Contains(errout, "E0412") {
		t.Fatalf("stderr does not contain E0412: %q", errout)
	}
}

func TestSurfaceRejectsMultiplePackageDirs(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"a/a.gom":   "package a\nfn a () -> Int = 1\n",
		"a/a.gomi":  "package a\nfn a () -> Int\n",
		"b/b.gom":   "package b\nfn b () -> Int = 1\n",
		"b/b.gomi":  "package b\nfn b () -> Int\n",
		"go.mod":    "module example.com/multi\n\ngo 1.27\n",
		"dummy.txt": "",
	})
	code, _, errout := invoke("surface", filepath.Join(dir, "a", "a.gom"), filepath.Join(dir, "b", "b.gom"))
	if code != 2 || !strings.Contains(errout, "exactly one FILE or DIR") {
		t.Errorf("multiple inputs = exit %d stderr %q", code, errout)
	}
}
