package iface

import "testing"

func TestScanRoleMethod(t *testing.T) {
	src := []byte(`package lib

type Handler = { tag: String }

//gom:role-method serve_http like fmt.Stringer
@method
fn (h: Handler) serve_http (w: Int) -> Unit

//gom:role-method detached

fn detached () -> Unit

//gom:role-method ordinary
fn ordinary () -> Unit

//gom:role-method serve_http
@method
fn (h: Handler) renamed () -> Unit

//gom:role-method
@method
fn (h: Handler) missing_name () -> Unit
`)
	got := ScanRoleMethod(src)
	if len(got) != 1 || got["serve_http"] != "like fmt.Stringer" {
		t.Fatalf("ScanRoleMethod = %#v, want serve_http note", got)
	}
}
