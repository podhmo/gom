package diag

import "testing"

func TestScanUnknownGomDirectives(t *testing.T) {
	src := []byte(`package ex

//gom:privte fn hidden (x: Int) -> Int
fn hidden (x: Int) -> Int = x
`)
	ds := ScanUnknownGomDirectives(src, "m.gom")
	if len(ds) != 1 {
		t.Fatalf("diagnostics = %d, want 1: %v", len(ds), ds)
	}
	d := ds[0]
	if d.Code != "W0004" || d.Data["directive"] != "privte" {
		t.Fatalf("diagnostic = %v", d)
	}
	cands, ok := d.Data["candidates"].([]string)
	if !ok || len(cands) != 1 || cands[0] != "private" {
		t.Fatalf("candidates = %#v", d.Data["candidates"])
	}
}

func TestScanUnknownGomDirectivesSkipsKnownAndNonDirectives(t *testing.T) {
	src := []byte("package ex\n\n" +
		"//gom:private fn hidden (x: Int) -> Int\n" +
		"/* //gom:unknown-in-block */\n" +
		"let s = \"//gom:unknown-in-string\"\n" +
		"let x = 1 //gom:unknown-trailing\n")
	if ds := ScanUnknownGomDirectives(src, "m.gom"); len(ds) != 0 {
		t.Fatalf("diagnostics = %v, want none", ds)
	}
}

func TestScanUnknownGomDirectivesMultilineLexicalBoundaries(t *testing.T) {
	src := []byte("package ex\n" +
		"/*\n" +
		"*/ //gom:after-block\n" +
		"let tag = `abc\n" +
		"` //gom:after-raw\n" +
		"let s = \"value ${\n" +
		"//gom:in-interpolation\n" +
		"x\n" +
		"}\"\n")
	if ds := ScanUnknownGomDirectives(src, "m.gom"); len(ds) != 0 {
		t.Fatalf("diagnostics = %v, want none inside multiline constructs", ds)
	}
}

func TestScanUnknownGomDirectivesAllowsHyphenatedFutureHead(t *testing.T) {
	src := []byte("package ex\n\n//gom:allow-unused fn hidden (x: Int) -> Int\n")
	ds := ScanUnknownGomDirectives(src, "m.gom")
	if len(ds) != 1 || ds[0].Data["directive"] != "allow-unused" {
		t.Fatalf("diagnostics = %v, want one allow-unused W0004", ds)
	}
}

func TestScanAllowGluedFirstCodeStillWarns(t *testing.T) {
	allow, ds := ScanAllow([]byte("package ex\n\n//gom:allowE0301 E0302\n"), "m.gom")
	if len(allow) != 0 || len(ds) != 1 || ds[0].Code != "W0003" {
		t.Fatalf("allow=%v diagnostics=%v, want one W0003", allow, ds)
	}
}
