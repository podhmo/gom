package rt_test

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/podhmo/gom/rt"
)

func TestObservePanicReportsAndRethrows(t *testing.T) {
	var reports []rt.PanicReport
	rt.InstallPanicPolicy(func(r rt.PanicReport) { reports = append(reports, r) })
	defer rt.InstallPanicPolicy(nil)
	func() {
		defer func() { _ = recover() }()
		defer rt.ObservePanic("main.gom:3:5")
		panic("boom\nnext")
	}()
	if len(reports) != 1 {
		t.Fatalf("reports = %d, want 1", len(reports))
	}
	r := reports[0]
	if r.PayloadType != "string" || r.Spawn != "main.gom:3:5" || !strings.Contains(r.Stack, "panic_test.go") {
		t.Errorf("unexpected report: %#v", r)
	}
	if strings.ContainsAny(r.Message, "\n\r") || !strings.Contains(r.Message, `\n`) {
		t.Errorf("message is not bounded one-line text: %q", r.Message)
	}
}

func TestPanicMessageCyclicAndBounded(t *testing.T) {
	x := []any{nil}
	x[0] = x
	rt.InstallPanicPolicy(nil)
	// Exercise the formatter through a report rather than depending on
	// unexported helpers: cyclic input must terminate and stay bounded.
	reports := make(chan rt.PanicReport, 1)
	rt.InstallPanicPolicy(func(r rt.PanicReport) { reports <- r })
	defer rt.InstallPanicPolicy(nil)
	func() {
		defer func() { _ = recover() }()
		defer rt.ObservePanic("")
		panic(x)
	}()
	r := <-reports
	if len(r.Message) > 512 || !runeValid(r.Message) {
		t.Errorf("message is not bounded valid text: len=%d %q", len(r.Message), r.Message)
	}
}

func runeValid(s string) bool {
	for _, r := range s {
		if r == '\uFFFD' {
			return false
		}
	}
	return true
}

func TestPanicMessageLongStringTruncates(t *testing.T) {
	reports := make(chan rt.PanicReport, 1)
	rt.InstallPanicPolicy(func(r rt.PanicReport) { reports <- r })
	defer rt.InstallPanicPolicy(nil)
	func() {
		defer func() { _ = recover() }()
		defer rt.ObservePanic("")
		panic(strings.Repeat("x", 2000))
	}()
	r := <-reports
	if len([]rune(r.Message)) > 512 || !strings.HasSuffix(r.Message, "...") {
		t.Errorf("long message len=%d suffix=%q", len([]rune(r.Message)), r.Message[len(r.Message)-8:])
	}
}

func TestPanicMessagePreservesInvalidUTF8Bytes(t *testing.T) {
	message := func(v string) string {
		reports := make(chan rt.PanicReport, 1)
		rt.InstallPanicPolicy(func(r rt.PanicReport) { reports <- r })
		defer rt.InstallPanicPolicy(nil)
		func() {
			defer func() { _ = recover() }()
			defer rt.ObservePanic("main.gom:1:1")
			panic(v)
		}()
		return (<-reports).Message
	}
	first := message(string([]byte{'a', 0xff, 'b'}))
	second := message(string([]byte{'a', 0x80, 'b'}))
	if !strings.Contains(first, `a\xffb`) || !strings.Contains(second, `a\x80b`) {
		t.Errorf("invalid bytes were not preserved: first=%q second=%q", first, second)
	}
	if first == second {
		t.Errorf("distinct invalid bytes collapsed to %q", first)
	}
}

func TestPanicMessageNestedStringPreservesInvalidUTF8Bytes(t *testing.T) {
	reports := make(chan rt.PanicReport, 2)
	rt.InstallPanicPolicy(func(r rt.PanicReport) { reports <- r })
	defer rt.InstallPanicPolicy(nil)
	for _, b := range []byte{0xff, 0x80} {
		func() {
			defer func() { _ = recover() }()
			defer rt.ObservePanic("main.gom:1:1")
			panic([]string{string([]byte{'a', b, 'c'}) + strings.Repeat("x", 200)})
		}()
	}
	first := (<-reports).Message
	second := (<-reports).Message
	if !strings.Contains(first, `\\xff`) || !strings.Contains(second, `\\x80`) {
		t.Errorf("nested invalid bytes were not preserved: first=%q second=%q", first, second)
	}
	if first == second {
		t.Errorf("distinct nested invalid bytes collapsed to %q", first)
	}
}

func TestPanicMessageUnicodeEscapingStaysValid(t *testing.T) {
	reports := make(chan rt.PanicReport, 1)
	rt.InstallPanicPolicy(func(r rt.PanicReport) { reports <- r })
	defer rt.InstallPanicPolicy(nil)
	func() {
		defer func() { _ = recover() }()
		defer rt.ObservePanic("")
		panic(strings.Repeat("界", 600))
	}()
	r := <-reports
	if len([]rune(r.Message)) > 512 || !runeValid(r.Message) || !strings.HasSuffix(r.Message, "...") {
		t.Errorf("unicode message len=%d suffix=%q valid=%v", len([]rune(r.Message)), r.Message, runeValid(r.Message))
	}
}

func TestTaskPanicReportedOnceAcrossAwait(t *testing.T) {
	count := 0
	rt.InstallPanicPolicy(func(rt.PanicReport) { count++ })
	defer rt.InstallPanicPolicy(nil)
	func() {
		defer func() { _ = recover() }()
		defer rt.ObservePanic("")
		task := rt.SpawnTask(func(struct{}) int { panic("task boom") })
		_ = task.Await()
	}()
	if count != 1 {
		t.Errorf("reports = %d, want 1", count)
	}
}

func TestTaskReportIncludesCallerSpawn(t *testing.T) {
	reports := make(chan rt.PanicReport, 1)
	rt.InstallPanicPolicy(func(r rt.PanicReport) { reports <- r })
	defer rt.InstallPanicPolicy(nil)
	func() {
		defer func() { _ = recover() }()
		task := rt.SpawnTask(func(struct{}) int { panic("task boom") })
		_ = task.Await()
	}()
	r := <-reports
	if !strings.Contains(r.Spawn, "panic_test.go") {
		t.Errorf("spawn = %q, want test caller", r.Spawn)
	}
}

func TestNestedTaskPanicReportedOnce(t *testing.T) {
	count := 0
	rt.InstallPanicPolicy(func(rt.PanicReport) { count++ })
	defer rt.InstallPanicPolicy(nil)
	func() {
		defer func() { _ = recover() }()
		inner := rt.SpawnTask(func(struct{}) int { panic("task boom") })
		outer := rt.SpawnTask(func(struct{}) int { return inner.Await() })
		_ = outer.Await()
	}()
	if count != 1 {
		t.Errorf("reports = %d, want 1", count)
	}
}

func TestPolicyPanicFallsBackWithoutLosingOriginalPanic(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	defer func() { os.Stderr = old }()

	rt.InstallPanicPolicy(func(rt.PanicReport) { panic("policy boom") })
	defer rt.InstallPanicPolicy(nil)
	recovered := func() (v any) {
		defer func() { v = recover() }()
		defer rt.ObservePanic("")
		panic("original boom")
	}()
	_ = w.Close()
	os.Stderr = old
	out, _ := io.ReadAll(r)
	if recovered != "original boom" {
		t.Errorf("recovered = %#v, want original panic", recovered)
	}
	if !strings.Contains(string(out), "gom: panic reporting policy failed: policy boom") {
		t.Errorf("stderr fallback missing: %q", out)
	}
}

func TestPolicyGoexitDoesNotLoseTaskPanic(t *testing.T) {
	rt.InstallPanicPolicy(func(rt.PanicReport) { runtime.Goexit() })
	defer rt.InstallPanicPolicy(nil)
	completed := false
	recovered := func() (v any) {
		defer func() { v = recover() }()
		task := rt.SpawnTask(func(struct{}) int { panic("original boom") })
		_ = task.Await()
		completed = true
		return nil
	}()
	if completed || recovered == nil {
		t.Errorf("completed=%v recovered=%#v, want original panic preserved", completed, recovered)
	}
	if got := fmt.Sprint(recovered); got != "original boom" {
		t.Errorf("recovered panic text = %q, want original boom", got)
	}
}

func TestInstallPanicPolicyGomPassesReportTupleInSchemaOrder(t *testing.T) {
	var got rt.Tuple6[any, string, string, string, string, string]
	rt.InstallPanicPolicyGom(func(r rt.Tuple6[any, string, string, string, string, string]) struct{} {
		got = r
		return struct{}{}
	})
	defer rt.InstallPanicPolicy(nil)
	func() {
		defer func() { _ = recover() }()
		defer rt.ObservePanic("main.gom:2:3")
		panic("boom")
	}()
	if got.V0 != "boom" || got.V1 != "boom" || got.V2 != "string" || !strings.Contains(got.V3, "panic_test.go") || got.V4 != "main.gom:2:3" || got.V5 != "main.gom:2:3" {
		t.Errorf("unexpected report tuple: %#v", got)
	}
}

type panicWriter struct{ count int }

func (w *panicWriter) Write(p []byte) (int, error) {
	w.count++
	panic("writer boom")
}

func TestJSONLWriterPanicDoesNotPoisonLaterReports(t *testing.T) {
	w := &panicWriter{}
	rt.InstallPanicPolicy(rt.PanicReportJSONL(w))
	defer rt.InstallPanicPolicy(nil)
	for i := 0; i < 2; i++ {
		func() {
			defer func() { _ = recover() }()
			defer rt.ObservePanic("")
			panic("boom")
		}()
	}
	if w.count != 2 {
		t.Errorf("writer calls = %d, want 2 (lock must not survive writer panic)", w.count)
	}
}

func TestPolicyPanicFallbackFormatsCyclicPanic(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	defer func() { os.Stderr = old }()
	cyclic := []any{nil}
	cyclic[0] = cyclic
	rt.InstallPanicPolicy(func(rt.PanicReport) { panic(cyclic) })
	defer rt.InstallPanicPolicy(nil)
	recovered := func() (v any) {
		defer func() { v = recover() }()
		defer rt.ObservePanic("")
		panic("original boom")
	}()
	_ = w.Close()
	os.Stderr = old
	out, _ := io.ReadAll(r)
	if recovered != "original boom" || !strings.Contains(string(out), "gom: panic reporting policy failed:") {
		t.Errorf("recovered=%#v fallback=%q", recovered, out)
	}
}

func TestSharedMapPayloadDoesNotIterateMap(t *testing.T) {
	m := map[string]any{}
	m["self"] = m
	reports := make(chan rt.PanicReport, 1)
	rt.InstallPanicPolicy(func(r rt.PanicReport) { reports <- r })
	defer rt.InstallPanicPolicy(nil)
	func() {
		defer func() { _ = recover() }()
		defer rt.ObservePanic("")
		panic(m)
	}()
	report := <-reports
	if strings.Contains(report.Message, "self") {
		t.Errorf("map payload was iterated: %q", report.Message)
	}
}

func TestPanicReportJSONL(t *testing.T) {
	var buf bytes.Buffer
	rt.PanicReportJSONL(&buf)(rt.PanicReport{Message: "boom", PayloadType: "string", Stack: "stack", Spawn: "main.gom:1:1"})
	got := buf.String()
	if !strings.HasSuffix(got, "\n") || strings.Contains(got, "Payload") || !strings.Contains(got, `"payload_type":"string"`) {
		t.Errorf("unexpected JSONL: %q", got)
	}
}

func TestTodoPanicCarriesGomPosition(t *testing.T) {
	defer func() {
		r := recover()
		if r != "gom: todo at main.gom:3:5" {
			t.Fatalf("panic = %#v, want positioned todo", r)
		}
	}()
	rt.Todo[int]("main.gom:3:5")
}
