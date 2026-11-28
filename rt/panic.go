package rt

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"
)

// PanicReport is the observer-only report emitted for an uncaught
// panic at a gom-owned goroutine root. Payload is the recovered Go
// value; the string fields are safe for structured encoders.
type PanicReport struct {
	Payload     any
	Message     string
	PayloadType string
	Stack       string
	Goroutine   string
	Spawn       string
}

type panicPolicyHolder struct{ fn func(PanicReport) }

var panicPolicy atomic.Pointer[panicPolicyHolder]

// InstallPanicPolicy installs the process-wide observer. It must be
// called during program initialization, before spawning goroutines.
// The observer completes before the original panic proceeds, but it
// runs in a separate child goroutine rather than on the panic-ing
// goroutine's OS thread (so thread-local state or LockOSThread state
// from the panic origin is not available to it).
func InstallPanicPolicy(fn func(PanicReport)) {
	if fn == nil {
		panicPolicy.Store(nil)
		return
	}
	panicPolicy.Store(&panicPolicyHolder{fn: fn})
}

// PanicPolicyInstalled reports whether a process-wide observer is
// installed. Generated goroutine roots use it to omit the reporting
// defer entirely in the default no-policy case.
func PanicPolicyInstalled() bool { return panicPolicy.Load() != nil }

type propagatedPanic struct{ payload any }

// Error keeps the process-level panic text close to the original
// payload when a Task rethrows an already-reported panic.
func (p propagatedPanic) Error() string { return panicText(p.payload) }

// ObservePanic is deferred by generated gom goroutine roots. It
// reports an uncaught panic once and always re-panics it.
func ObservePanic(spawn string) {
	p := recover()
	if p == nil {
		return
	}
	if _, ok := p.(propagatedPanic); !ok {
		reportPanic(p, spawn)
	}
	panic(p)
}

// InstallPanicPolicyGom is the Gom-facing policy installer. The
// callback receives the report as one tuple in schema order:
// payload, message, payload_type, stack, goroutine, spawn.
func InstallPanicPolicyGom(fn func(Tuple6[any, string, string, string, string, string]) struct{}) {
	if fn == nil {
		InstallPanicPolicy(nil)
		return
	}
	InstallPanicPolicy(func(r PanicReport) {
		fn(Tuple6[any, string, string, string, string, string]{
			V0: r.Payload,
			V1: r.Message,
			V2: r.PayloadType,
			V3: r.Stack,
			V4: r.Goroutine,
			V5: r.Spawn,
		})
	})
}

// PanicReportJSONL returns an example policy encoder: one JSON object
// per panic report. Raw payloads are deliberately not serialized;
// PayloadType and bounded Message are the machine-safe representation.
func PanicReportJSONL(w io.Writer) func(PanicReport) {
	var mu sync.Mutex
	return func(r PanicReport) {
		v := struct {
			Message     string `json:"message"`
			PayloadType string `json:"payload_type"`
			Stack       string `json:"stack"`
			Goroutine   string `json:"goroutine,omitempty"`
			Spawn       string `json:"spawn,omitempty"`
		}{r.Message, r.PayloadType, r.Stack, r.Goroutine, r.Spawn}
		b, err := json.Marshal(v)
		if err != nil {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		_, _ = w.Write(append(b, '\n'))
	}
}

func callerSpawn() string {
	var pcs [16]uintptr
	n := runtime.Callers(2, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])
	for {
		frame, more := frames.Next()
		if !strings.Contains(frame.Function, "github.com/podhmo/gom/rt.") {
			return fmt.Sprintf("%s:%d", frame.File, frame.Line)
		}
		if !more {
			return ""
		}
	}
}

func reportPanic(p any, spawn string) {
	h := panicPolicy.Load()
	if h == nil {
		return
	}
	report := PanicReport{
		Payload:     p,
		Message:     panicMessage(p),
		PayloadType: fmt.Sprintf("%T", p),
		Stack:       string(debug.Stack()),
		Spawn:       spawn,
	}
	report.Goroutine = spawn
	// Run the callback in a child goroutine but wait for it: report
	// ordering stays synchronous, while runtime.Goexit in the callback
	// cannot abandon the panic-ing goroutine before it rethrows or
	// stores the original panic. Panics still do not cross goroutines,
	// so the child recovers them into the stderr fallback itself.
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() {
			if r := recover(); r != nil {
				fmt.Fprintf(os.Stderr, "gom: panic reporting policy failed: %s\n", panicMessage(r))
			}
		}()
		h.fn(report)
	}()
	<-done
}

func panicMessage(p any) (out string) {
	defer func() {
		if recover() != nil {
			out = "<panic message formatting failed>"
		}
	}()
	return escapePanicText(panicText(p))
}

// escapePanicText escapes one rune at a time and stops once the
// bounded output is full. It deliberately avoids quoting the whole
// input or converting it to a rune slice first: panic values can be
// very large, and reporting must not multiply that allocation while
// the process is already failing.
func escapePanicText(text string) string {
	var b strings.Builder
	outLen := 0
	truncated := false
	for len(text) > 0 {
		r, size := utf8.DecodeRuneInString(text)
		var part string
		if r == utf8.RuneError && size == 1 && text[0] >= utf8.RuneSelf {
			// Invalid UTF-8 is part of the payload evidence. Escape the
			// byte itself instead of letting range collapse every bad
			// byte to U+FFFD, which would make distinct panics
			// indistinguishable in structured logs.
			part = fmt.Sprintf(`\x%02x`, text[0])
		} else {
			q := strconv.Quote(string(r))
			part = q[1 : len(q)-1]
		}
		partLen := utf8.RuneCountInString(part)
		if outLen+partLen > 509 {
			truncated = true
			break
		}
		b.WriteString(part)
		outLen += partLen
		text = text[size:]
	}
	if truncated {
		b.WriteString("...")
	}
	return b.String()
}
