package rt

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// AssertionCallerLines returns the source positions between an
// assertion and its originating test. The first non-runtime frame is
// the assertion site itself; testing already uses that frame as the
// primary failure position, so the result starts at the next frame —
// the helper caller, then any outer helper and finally the generated
// test function. //line directives make those frames carry .gom
// positions. The scan is best-effort: runtime/inlining boundaries and
// unrecognized frames simply end the chain.
func AssertionCallerLines() []string {
	pcs := make([]uintptr, 32)
	n := runtime.Callers(2, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	firstUser := false
	out := []string{}
	for {
		frame, more := frames.Next()
		if !more {
			break
		}
		fn := frame.Function
		if strings.HasPrefix(fn, "github.com/podhmo/gom/rt.") ||
			strings.HasPrefix(fn, "github.com/podhmo/gom/rt/testutil.") {
			continue
		}
		if strings.HasPrefix(fn, "testing.") || strings.HasPrefix(fn, "runtime.") {
			continue
		}
		if !firstUser {
			firstUser = true
			continue
		}
		file := frame.File
		if wd, err := os.Getwd(); err == nil {
			if rel, relErr := filepath.Rel(wd, file); relErr == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				file = filepath.ToSlash(rel)
			}
		}
		out = append(out, fmt.Sprintf("%s:%d", file, frame.Line))
	}
	return out
}

// AppendAssertionCallers decorates an assertion failure message with
// the caller chain when the assertion ran inside a helper. Direct
// assertions inside the generated test have no extra chain: testing's
// primary position already names that line.
func AppendAssertionCallers(msg string) string {
	callers := AssertionCallerLines()
	if len(callers) == 0 {
		return msg
	}
	msg += "\n  called from:"
	for _, caller := range callers {
		msg += "\n    " + caller
	}
	return msg
}
