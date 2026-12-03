package main

import (
	"strings"
	"testing"
)

func TestPanicTraceWriterStreamsOrdinaryStderr(t *testing.T) {
	var out strings.Builder
	w := newPanicTraceWriter(&out, func(s string) string { return "RENDER:" + s })
	for _, chunk := range []string{"hel", "lo\nwor", "ld"} {
		if _, err := w.Write([]byte(chunk)); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	w.finish()
	if out.String() != "hello\nworld" {
		t.Fatalf("ordinary stderr = %q, want byte-identical output", out.String())
	}
}

func TestPanicTraceWriterRewritesOnlyCrashOutput(t *testing.T) {
	var out strings.Builder
	w := newPanicTraceWriter(&out, func(s string) string { return "RENDER:" + s })
	input := "before\npanic: boom\n\ngoroutine 1 [running]:\n"
	for _, chunk := range []string{"befo", "re\npan", "ic: boom\n\ngo", "routine 1 [running]:\n"} {
		if _, err := w.Write([]byte(chunk)); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	// The ordinary prefix streams immediately; crash output waits for
	// finish so the renderer sees the whole trace.
	if out.String() != "before\n" {
		t.Fatalf("before finish = %q, want only the ordinary prefix", out.String())
	}
	w.finish()
	want := "before\nRENDER:panic: boom\n\ngoroutine 1 [running]:\n"
	if out.String() != want {
		t.Fatalf("after finish = %q, want %q (input %q)", out.String(), want, input)
	}
}
