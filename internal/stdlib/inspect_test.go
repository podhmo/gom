package stdlib

import (
	"fmt"
	"strings"
	"testing"

	"github.com/podhmo/gom/internal/types"
)

func TestRenderCompilerRegisteredModule(t *testing.T) {
	text, ok := RenderCompilerRegisteredModule("Chan")
	if !ok {
		t.Fatal("Chan inspection missing")
	}
	for _, want := range []string{
		"not a valid .gomi seed",
		"fn recv [a any] (p0: RecvChan a) -> Option a",
		"// backing: github.com/podhmo/gom/rt.ChanRecv",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("Chan inspection missing %q:\n%s", want, text)
		}
	}
}

func TestRenderCompilerRegisteredModuleConstraintsAndAdditions(t *testing.T) {
	text, ok := RenderCompilerRegisteredModule("Go.Map")
	if !ok {
		t.Fatal("Go.Map inspection missing")
	}
	if !strings.Contains(text, "fn make [k comparable, v any] () -> Go.Map k v") {
		t.Errorf("Go.Map inspection does not expose the comparable constraint:\n%s", text)
	}

	text, ok = RenderCompilerRegisteredModule("List")
	if !ok {
		t.Fatal("List inspection missing")
	}
	if !strings.Contains(text, "fn view [a any] (p0: List a) -> View a") {
		t.Errorf("List inspection missing compiler-added view:\n%s", text)
	}
	if strings.Contains(text, "fn map ") {
		t.Errorf("List inspection duplicates .gomi-owned members:\n%s", text)
	}
}

func TestRenderGoIntrinsicInspection(t *testing.T) {
	text, ok := RenderCompilerRegisteredModule("Go")
	if !ok {
		t.Fatal("Go namespace inspection missing")
	}
	for _, want := range []string{
		"row namespace Go - compiler-owned Go interop namespace",
		"row type Func1 - raw Go func type constructor; details: gom info Go.Func1",
		"row adapter func1 - Gom-to-Go function adapter; details: gom info Go.func1",
		"row adapter fn1 - Go-to-Gom function adapter; details: gom info Go.fn1",
		"row special conv - explicit conversion form `Go.conv e : T`",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("Go namespace inspection missing %q:\n%s", want, text)
		}
	}

	text, ok = RenderCompilerRegisteredModule("Go.Func1")
	if !ok {
		t.Fatal("Go.Func1 inspection missing")
	}
	for _, want := range []string{
		"row type Func1 - raw Go func type constructor",
		"row property parameters - 1 raw Go-view type argument",
		"row property results - 0..8 raw Go-view type arguments",
		"row relation adapters - Go.func1 (Gom to Go), Go.fn1 (Go to Gom)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("Go.Func1 inspection missing %q:\n%s", want, text)
		}
	}

	text, ok = RenderCompilerRegisteredModule("Go.func1")
	if !ok {
		t.Fatal("Go.func1 inspection missing")
	}
	for _, want := range []string{
		"row adapter func1 - convert an unlabeled 1-parameter Gom function value to a raw Go func value",
		"row property direction - gom-to-go",
		"row property output - Go.Func1 raw-view value",
		"row property use - apply directly as `Go.func1 f`; the adapter name is not a first-class function value",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("Go.func1 inspection missing %q:\n%s", want, text)
		}
	}
}

func TestRenderGoIntrinsicInspectionAllArities(t *testing.T) {
	for n := 0; n <= types.GoFuncMaxArity; n++ {
		for _, name := range []string{
			fmt.Sprintf("Go.Func%d", n),
			fmt.Sprintf("Go.func%d", n),
			fmt.Sprintf("Go.fn%d", n),
		} {
			if _, ok := RenderCompilerRegisteredModule(name); !ok {
				t.Errorf("%s inspection missing", name)
			}
		}
	}
}

func TestCompilerRegisteredModuleNames(t *testing.T) {
	names := CompilerRegisteredModuleNames()
	seen := map[string]bool{}
	for _, name := range names {
		seen[name] = true
	}
	for _, want := range []string{"Chan", "Task", "Panic", "Ptr", "Ref", "Array", "View", "Scope", "Go", "Go.Map", "Go.Slice", "Go.Func1", "Go.func1", "Go.fn1", "List", "Option", "Result"} {
		if !seen[want] {
			t.Errorf("registered module names missing %s: %v", want, names)
		}
	}
}
