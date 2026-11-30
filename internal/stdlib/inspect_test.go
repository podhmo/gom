package stdlib

import (
	"strings"
	"testing"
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

func TestCompilerRegisteredModuleNames(t *testing.T) {
	names := CompilerRegisteredModuleNames()
	joined := strings.Join(names, " ")
	for _, want := range []string{"Chan", "Task", "Panic", "Ptr", "Ref", "Array", "View", "Scope", "Go.Map", "Go.Slice", "List", "Option", "Result"} {
		if !strings.Contains(joined, want) {
			t.Errorf("registered module names missing %s: %v", want, names)
		}
	}
}
