package externaudit

import (
	"os"
	"path/filepath"
	"testing"
)

func writeExternPackage(t *testing.T, root, dir, impl string) {
	t.Helper()
	full := filepath.Join(root, dir)
	if err := os.MkdirAll(full, 0o755); err != nil {
		t.Fatal(err)
	}
	gom := `package sample

@extern
fn keep (f: Int -> Int) -> Int
`
	gomi := `package sample

//gom:noescape keep 0
fn keep (f: Int -> Int) -> Int
`
	for name, src := range map[string]string{"sample.gom": gom, "sample.gomi": gomi, "impl.go": impl} {
		if err := os.WriteFile(filepath.Join(full, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func scanOne(t *testing.T, impl string) scanReport {
	t.Helper()
	root := t.TempDir()
	writeExternPackage(t, root, "sample", impl)
	rep, err := scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Problems) != 0 {
		t.Fatalf("scan problems = %#v", rep.Problems)
	}
	if len(rep.Targets) != 1 {
		t.Fatalf("targets = %#v", rep.Targets)
	}
	return rep
}

func signalKinds(rep scanReport) map[string]int {
	out := map[string]int{}
	for _, sig := range rep.Signals {
		out[sig.Kind]++
	}
	return out
}

func TestScanDirectSynchronousCallHasNoRetentionSignal(t *testing.T) {
	rep := scanOne(t, `package sample

func Keep(f func(int64) int64) int64 {
	defer f(0)
	return f(1)
}
`)
	if len(rep.Signals) != 0 {
		t.Fatalf("signals = %#v", rep.Signals)
	}
}

func TestScanDetectsRequiredRetentionSignals(t *testing.T) {
	tests := []struct {
		name string
		impl string
		want string
	}{
		{"package-global-assignment", `package sample

var saved func(int64) int64
func Keep(f func(int64) int64) int64 {
	saved = f
	return 0
}
`, "package-global-assignment"},
		{"callback-return", `package sample

func Keep(f func(int64) int64) func(int64) int64 {
	return f
}
`, "callback-return"},
		{"returned-structure-storage", `package sample

type Box struct { fn func(int64) int64 }
func Keep(f func(int64) int64) Box {
	return Box{fn: f}
}
`, "returned-structure-storage"},
		{"channel-send", `package sample

func Keep(f func(int64) int64, ch chan func(int64) int64) int64 {
	ch <- f
	return 0
}
`, "channel-send"},
		{"detached-goroutine", `package sample

func Keep(f func(int64) int64) int64 {
	go func() { f(1) }()
	return 0
}
`, "detached-goroutine"},
		{"capturing-closure-return", `package sample

func Keep(f func(int64) int64) func() int64 {
	return func() int64 { return f(1) }
}
`, "capturing-closure-return"},
		{"closure-pass", `package sample

func apply(fn func()) {}
func Keep(f func(int64) int64) int64 {
	apply(func() { f(1) })
	return 0
}
`, "closure-pass"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rep := scanOne(t, tc.impl)
			got := signalKinds(rep)
			if got[tc.want] == 0 {
				t.Fatalf("signals = %#v, want kind %q", rep.Signals, tc.want)
			}
		})
	}
}

func TestScanSortByShapeReportsClosurePassWithCallee(t *testing.T) {
	rep := scanOne(t, `package sample

import "slices"

func Keep(lt func(int64, int64) bool, xs []int64) []int64 {
	out := slices.Clone(xs)
	slices.SortFunc(out, func(x, y int64) int {
		if lt(x, y) { return -1 }
		if lt(y, x) { return 1 }
		return 0
	})
	return out
}
`)
	var found *signal
	for i := range rep.Signals {
		if rep.Signals[i].Kind == "closure-pass" {
			found = &rep.Signals[i]
		}
	}
	if found == nil {
		t.Fatalf("signals = %#v, want closure-pass", rep.Signals)
	}
	if found.Detail != "slices.SortFunc" {
		t.Fatalf("closure-pass detail = %q, want slices.SortFunc", found.Detail)
	}
}

func TestValidateRegistryRequiresTargetsAndCurrentAllows(t *testing.T) {
	tg := target{Dir: "stdlib/list", Name: "sort_by", Index: 0, Backing: "SortBy"}
	rep := scanReport{
		Targets: []target{tg},
		Signals: []signal{{Target: tg, Kind: "closure-pass", Detail: "slices.SortFunc", File: "impl.go", Line: 10}},
	}
	withoutTarget := validateRegistry(rep, nil, "registry")
	if len(withoutTarget.problems) == 0 {
		t.Fatal("missing target registration did not fail")
	}
	targetReg := registration{kind: "target", dir: tg.Dir, name: tg.Name, index: tg.Index, backing: tg.Backing}
	unallowedRep := scanReport{
		Targets: []target{tg},
		Signals: []signal{{Target: tg, Kind: "closure-pass", Detail: "unknown.Apply", File: "impl.go", Line: 10}},
	}
	unallowed := validateRegistry(unallowedRep, []registration{targetReg}, "registry")
	if len(unallowed.problems) == 0 {
		t.Fatal("unregistered closure-pass signal did not fail")
	}
	compilerAllowed := validateRegistry(rep, []registration{targetReg}, "registry")
	if len(compilerAllowed.problems) != 0 {
		t.Fatalf("compiler helper allowance problems = %#v", compilerAllowed.problems)
	}
	allow := registration{kind: "allow", dir: tg.Dir, name: tg.Name, index: tg.Index, signal: "closure-pass", detail: "slices.SortFunc"}
	allowed := validateRegistry(rep, []registration{targetReg, allow}, "registry")
	if len(allowed.problems) != 0 {
		t.Fatalf("validated registry problems = %#v", allowed.problems)
	}
	stale := validateRegistry(scanReport{Targets: []target{tg}}, []registration{targetReg, allow}, "registry")
	if len(stale.problems) == 0 {
		t.Fatal("stale allow entry did not fail")
	}
}
