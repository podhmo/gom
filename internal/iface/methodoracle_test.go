package iface

import "testing"

func TestScanOracleOnly(t *testing.T) {
	src := []byte(`package lib

type Handler = { tag: String }

//gom:oracle-only serve_http
@method
fn (h: Handler) serve_http (w: Int) -> Unit

//gom:oracle-only detached

fn detached () -> Unit

//gom:oracle-only ordinary
fn ordinary () -> Unit

//gom:oracle-only too many fields
@method
fn (h: Handler) extra () -> Unit
`)
	got := ScanOracleOnly(src)
	if len(got) != 1 || got[0] != "serve_http" {
		t.Fatalf("ScanOracleOnly = %v, want [serve_http]", got)
	}
}
