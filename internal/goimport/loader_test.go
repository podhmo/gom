package goimport

import (
	"fmt"
	"go/importer"
	"go/types"
	"io"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/podhmo/gom/internal/check"
	"github.com/podhmo/gom/internal/core"
	"github.com/podhmo/gom/internal/resolve"
	gt "github.com/podhmo/gom/internal/types"
)

// loaderFor builds a Loader that resolves packages through the
// ambient toolchain (`go` on PATH, current directory as the module
// context). Standard-library packages work from anywhere; module
// packages need the repository module — tests run inside it.
func loaderFor(t *testing.T) *Loader {
	t.Helper()
	return New(nil)
}

// membersOf loads path and fails the test on error.
func membersOf(t *testing.T, l *Loader, path string) *resolve.Package {
	t.Helper()
	pkg, err := l.Load(path, true)
	if err != nil {
		t.Fatalf("Load(%q) failed: %v", path, err)
	}
	return pkg
}

func TestLoadStrconvMembers(t *testing.T) {
	t.Parallel()

	l := loaderFor(t)
	pkg := membersOf(t, l, "strconv")
	for _, name := range []string{"Atoi", "Itoa", "ParseBool", "FormatInt"} {
		if pkg.Members[name] == nil {
			t.Errorf("member %s missing from strconv", name)
		}
	}
	atoi := pkg.Members["Atoi"]
	if atoi == nil {
		t.Fatal("Atoi missing")
	}
	if !atoi.IsGo || atoi.Package != "strconv" || atoi.Kind != resolve.KindFunc {
		t.Errorf("Atoi symbol = %+v, want an IsGo KindFunc of package strconv", atoi)
	}
	if atoi.Hidden != "" {
		t.Errorf("Atoi hidden: %s", atoi.Hidden)
	}

	sig, ok := l.SignatureOf(atoi)
	if !ok {
		t.Fatal("SignatureOf(Atoi) not found")
	}
	if got := sig.Type.String(); got != "String -> Result Int GoError" {
		t.Errorf("Atoi signature = %s, want `String -> Result Int GoError`", got)
	}

	gs, ok := l.GoSigOf(atoi)
	if !ok {
		t.Fatal("GoSigOf(Atoi) not found")
	}
	if gs.Arity != 1 || gs.Variadic || gs.Results != core.GoResultsErr {
		t.Errorf("Atoi GoSig = %+v, want arity 1 non-variadic (T,error)", gs)
	}
	// The raw result is Go's `int` while the Gom view says Int —
	// the `int`/`int64` conversion lowering must record.
	if len(gs.ResTypes) != 2 || !gt.Equal(gs.ResTypes[0], gt.GoInt) {
		t.Errorf("Atoi raw results = %v, want [Go.Int, GoError]", gs.ResTypes)
	}
	if len(gs.Params) != 1 || !gt.Equal(gs.Params[0], gt.String) {
		t.Errorf("Atoi raw params = %v, want [String]", gs.Params)
	}
}

func TestLoadItoaRawInt(t *testing.T) {
	t.Parallel()

	l := loaderFor(t)
	pkg := membersOf(t, l, "strconv")
	itoa := pkg.Members["Itoa"]
	sig, ok := l.SignatureOf(itoa)
	if !ok {
		t.Fatal("SignatureOf(Itoa) not found")
	}
	if got := sig.Type.String(); got != "Int -> String" {
		t.Errorf("Itoa signature = %s, want `Int -> String`", got)
	}
	gs, _ := l.GoSigOf(itoa)
	if gs.Results != core.GoResultsOne || len(gs.Params) != 1 || !gt.Equal(gs.Params[0], gt.GoInt) {
		t.Errorf("Itoa GoSig params = %v, want [Go.Int]", gs.Params)
	}
}

// A variadic signature keeps the Go slice in both views; the arity
// counts the single declared (variadic) parameter.
func TestLoadSprintfVariadic(t *testing.T) {
	t.Parallel()

	l := loaderFor(t)
	pkg := membersOf(t, l, "fmt")
	sprintf := pkg.Members["Sprintf"]
	if sprintf == nil {
		t.Skip("Sprintf not exported")
	}
	sig, ok := l.SignatureOf(sprintf)
	if !ok {
		t.Fatal("SignatureOf(Sprintf) not found")
	}
	if !sig.Variadic {
		t.Error("Sprintf signature must be variadic")
	}
	if got := sig.Type.String(); got != "String -> List Go.Any -> String" {
		t.Errorf("Sprintf signature = %s, want `String -> List Go.Any -> String`", got)
	}
	gs, _ := l.GoSigOf(sprintf)
	if !gs.Variadic || gs.Arity != 2 {
		t.Errorf("Sprintf GoSig = %+v, want arity 2 variadic", gs)
	}
}

// Members Gom cannot represent stay bound but Hidden — references
// produce E0501 with the reason.
func TestHiddenMembers(t *testing.T) {
	t.Parallel()

	l := loaderFor(t)
	pkg := membersOf(t, l, "math/bits")
	// Len32 takes a uint32 — uint32 is unmapped.
	au := pkg.Members["Len32"]
	if au == nil {
		t.Skip("Len32 not exported")
	}
	if au.Hidden == "" {
		t.Errorf("Len32 should be Hidden, got %+v", au)
	}
	if _, ok := l.SignatureOf(au); ok {
		t.Error("SignatureOf must not answer a hidden member")
	}
}

// An untyped int constant outside int64's range cannot back the
// `Int` (`int64`) the Gom view would claim — `math.MaxUint` is
// `1<<64 - 1`, and `int64(math.MaxUint)` does not compile — so the
// member stays bound but Hidden (E0501 at use sites). The in-range
// untyped int consts (`math.MaxInt`, `math.MinInt`, `strconv.IntSize`)
// stay exposed.
func TestOverflowIntConstHidden(t *testing.T) {
	t.Parallel()

	l := loaderFor(t)
	mp := membersOf(t, l, "math")
	mx := mp.Members["MaxUint"]
	if mx == nil {
		t.Skip("MaxUint not exported")
	}
	if mx.Hidden == "" {
		t.Errorf("MaxUint should be Hidden, got %+v", mx)
	}
	if _, ok := l.SignatureOf(mx); ok {
		t.Error("SignatureOf must not answer a hidden member")
	}
	for _, name := range []string{"MaxInt", "MinInt"} {
		if s := mp.Members[name]; s == nil {
			t.Skip(name + " not exported")
		} else if s.Hidden != "" {
			t.Errorf("%s should stay exposed, hidden: %s", name, s.Hidden)
		}
	}
}

// A Go named type maps to a types.Go NamedRef with method lookup.
func TestLoadNamedTypeAndMethods(t *testing.T) {
	t.Parallel()

	l := loaderFor(t)
	pkg := membersOf(t, l, "bytes")
	bufSym := pkg.Members["Buffer"]
	if bufSym == nil {
		t.Fatal("Buffer missing from bytes")
	}
	sig, ok := l.SignatureOf(bufSym)
	if !ok {
		t.Fatal("SignatureOf(Buffer) not found")
	}
	bufT, isGo := sig.Type.(*gt.Go)
	if !isGo || bufT.Ref.Path != "bytes" || bufT.Ref.Name != "Buffer" {
		t.Fatalf("Buffer type = %v, want bytes.Buffer handle", sig.Type)
	}
	msym, msig, ok := l.MethodOf(bufT, "WriteString")
	if !ok {
		t.Fatal("MethodOf(bytes.Buffer, WriteString) not found")
	}
	if msym.Kind != resolve.KindMethod || !msym.IsGo || msym.Package != "bytes" {
		t.Errorf("WriteString symbol = %+v, want an IsGo KindMethod of bytes", msym)
	}
	// (int, error) → Result Int GoError.
	if got := msig.Type.String(); got != "String -> Result Int GoError" {
		t.Errorf("WriteString signature = %s, want `String -> Result Int GoError`", got)
	}
	// The Go view keeps the raw `int` result.
	gs, ok := l.GoSigOf(msym)
	if !ok || gs.Results != core.GoResultsErr || !gt.Equal(gs.ResTypes[0], gt.GoInt) {
		t.Errorf("WriteString GoSig = %+v, want (T,error) with Go.Int payload", gs)
	}
	// Second lookup reuses the symbol.
	msym2, _, ok := l.MethodOf(bufT, "WriteString")
	if !ok || msym2 != msym {
		t.Error("MethodOf must intern method symbols per (package, type, name)")
	}
	// A pointer receiver method surfaces through a Ptr receiver.
	gtPtr := gt.Ptr(bufT)
	if _, msig2, ok := l.MethodOf(gtPtr, "Reset"); !ok {
		t.Error("MethodOf(*bytes.Buffer, Reset) not found")
	} else if got := msig2.Type.String(); got != " -> Unit" {
		t.Errorf("Reset signature = %s, want ` -> Unit`", got)
	}
}

// `(*os.File).Fd` is the one supported uintptr bridge: Gom sees the
// fd as the small integer handle `Int`, while lowering keeps the raw
// uintptr view so the boundary conversion is explicit.
func TestMethodOfOSFileFdNarrowBridge(t *testing.T) {
	t.Parallel()

	l := loaderFor(t)
	pkg := membersOf(t, l, "os")
	fileSym := pkg.Members["File"]
	if fileSym == nil {
		t.Fatal("File missing from os")
	}
	sig, ok := l.SignatureOf(fileSym)
	if !ok {
		t.Fatal("SignatureOf(os.File) not found")
	}
	fileT, isGo := sig.Type.(*gt.Go)
	if !isGo || fileT.Ref.Path != "os" || fileT.Ref.Name != "File" {
		t.Fatalf("File type = %v, want os.File handle", sig.Type)
	}
	msym, msig, ok := l.MethodOf(gt.Ptr(fileT), "Fd")
	if !ok {
		t.Fatal("MethodOf(*os.File, Fd) not found")
	}
	if msym.Hidden != "" {
		t.Fatalf("Fd must stay exposed through the narrow bridge, hidden: %s", msym.Hidden)
	}
	if got := msig.Type.String(); got != " -> Int" {
		t.Errorf("Fd signature = %s, want ` -> Int`", got)
	}
	gs, ok := l.GoSigOf(msym)
	if !ok || gs.Results != core.GoResultsOne || len(gs.ResTypes) != 1 || !gt.Equal(gs.ResTypes[0], gt.GoUintptr) {
		t.Errorf("Fd GoSig = %+v, want one raw Go.Uintptr result", gs)
	}

	// The bridge does not make uintptr a generally supported boundary
	// type: unsafe.Sizeof still hides on its uintptr result.
	upkg := membersOf(t, l, "unsafe")
	sizeof := upkg.Members["Sizeof"]
	if sizeof == nil {
		t.Fatal("Sizeof missing from unsafe")
	}
	if sizeof.Hidden == "" {
		t.Error("unsafe.Sizeof must stay hidden on its uintptr result")
	}

	// The file-mode half of the terminal use case is outside this
	// bridge: syscall.Open still hides on its uint32 permission parameter.
	spkg := membersOf(t, l, "syscall")
	open := spkg.Members["Open"]
	if open == nil {
		t.Skip("Open not exported by syscall on this platform")
	}
	if open.Hidden == "" {
		t.Error("syscall.Open must stay hidden on its uint32 permission parameter")
	}
}

// A Go const/var member maps like a value — math.Pi is an untyped
// float const that behaves as `float64`.
func TestLoadConst(t *testing.T) {
	t.Parallel()

	l := loaderFor(t)
	pkg := membersOf(t, l, "math")
	pi := pkg.Members["Pi"]
	if pi == nil {
		t.Skip("Pi not exported")
	}
	sig, ok := l.SignatureOf(pi)
	if !ok {
		t.Fatal("SignatureOf(Pi) not found")
	}
	if !gt.Equal(sig.Type, gt.Float) {
		t.Errorf("Pi type = %s, want Float", sig.Type)
	}
}

// A Go package var or const answers SignatureOf with the Gom view
// and GoSigOf with the raw Go type — a zero-arity, single-result
// "signature" — so lowering can place the int/int64 conversion a
// reference needs (spec 8.1.5). Regression: a reference used to die
// on an internal E0901 in core validation.
func TestLoadPkgVars(t *testing.T) {
	t.Parallel()

	l := loaderFor(t)
	os := membersOf(t, l, "os")

	// O_RDONLY is a typed `int` const: Int to Gom, Go.Int raw —
	// the reference must lower to `int64(os.O_RDONLY)`.
	rdonly := os.Members["O_RDONLY"]
	if rdonly == nil {
		t.Skip("O_RDONLY not exported")
	}
	if rdonly.Kind != resolve.KindVar || !rdonly.IsGo || rdonly.Package != "os" {
		t.Errorf("O_RDONLY symbol = %+v, want an IsGo KindVar of package os", rdonly)
	}
	sig, ok := l.SignatureOf(rdonly)
	if !ok || !gt.Equal(sig.Type, gt.Int) {
		t.Errorf("O_RDONLY signature = %v, want Int", sig)
	}
	gs, ok := l.GoSigOf(rdonly)
	if !ok || gs.Results != core.GoResultsOne || len(gs.ResTypes) != 1 || !gt.Equal(gs.ResTypes[0], gt.GoInt) {
		t.Errorf("O_RDONLY GoSig = %+v, want a single Go.Int result", gs)
	}

	// Args is a real var of type []string — `List String` to Gom at
	// the boundary, `Go.Slice String` in the raw view, so a
	// reference lowers to `list.FromSlice(os.Args)`.
	args := os.Members["Args"]
	if args == nil {
		t.Skip("Args not exported")
	}
	sig, ok = l.SignatureOf(args)
	if !ok || sig.Type.String() != "List String" {
		t.Errorf("Args signature = %v, want `List String`", sig.Type)
	}
	gs, ok = l.GoSigOf(args)
	if !ok || len(gs.ResTypes) != 1 || !gt.Equal(gs.ResTypes[0], gt.GoSlice(gt.String)) {
		t.Errorf("Args GoSig = %+v, want a single Go.Slice String result", gs)
	}

	// Untyped consts take their Go default type — and the untyped
	// int default is `int`, so strconv.IntSize splits the views
	// like a typed `int`: Int to Gom, Go.Int raw, the reference
	// lowered to `int64(strconv.IntSize)`.
	sp := membersOf(t, l, "strconv")
	isz := sp.Members["IntSize"]
	if isz == nil {
		t.Skip("IntSize not exported")
	}
	sig, ok = l.SignatureOf(isz)
	if !ok || !gt.Equal(sig.Type, gt.Int) {
		t.Errorf("IntSize signature = %v, want Int", sig.Type)
	}
	gs, ok = l.GoSigOf(isz)
	if !ok || len(gs.ResTypes) != 1 || !gt.Equal(gs.ResTypes[0], gt.GoInt) {
		t.Errorf("IntSize GoSig = %+v, want a single Go.Int result", gs)
	}

	// math.Pi is an untyped float const: Float in both views.
	mp := membersOf(t, l, "math")
	pi := mp.Members["Pi"]
	if pi == nil {
		t.Skip("Pi not exported")
	}
	gs, ok = l.GoSigOf(pi)
	if !ok || len(gs.ResTypes) != 1 || !gt.Equal(gs.ResTypes[0], gt.Float) {
		t.Errorf("Pi GoSig = %+v, want a single Float result", gs)
	}
}

// The universe `error` interface's method set answers a GoError
// receiver — the GoError builtin is the one Go-typed receiver that
// has no types.Named entry in l.named. `e.Error()` used to fail
// E0401 "GoError has no field or method".
func TestMethodOfGoError(t *testing.T) {
	t.Parallel()

	l := loaderFor(t)
	msym, msig, ok := l.MethodOf(gt.GoError, "Error")
	if !ok {
		t.Fatal("MethodOf(GoError, Error) not found")
	}
	if msym.Kind != resolve.KindMethod || !msym.IsGo {
		t.Errorf("Error symbol = %+v, want an IsGo KindMethod", msym)
	}
	if got := msig.Type.String(); got != " -> String" {
		t.Errorf("Error signature = %s, want ` -> String`", got)
	}
	gs, ok := l.GoSigOf(msym)
	if !ok || gs.Arity != 0 || len(gs.ResTypes) != 1 || !gt.Equal(gs.ResTypes[0], gt.String) {
		t.Errorf("Error GoSig = %+v, want a single String result", gs)
	}
	// Second lookup reuses the interned symbol.
	msym2, _, ok := l.MethodOf(gt.GoError, "Error")
	if !ok || msym2 != msym {
		t.Error("MethodOf must intern method symbols")
	}
	// A `*error` receiver reaches the same interface method through
	// Go's implicit deref.
	if _, _, ok := l.MethodOf(gt.Ptr(gt.GoError), "Error"); !ok {
		t.Error("MethodOf(*GoError, Error) not found")
	}
	if _, _, ok := l.MethodOf(gt.GoError, "Nosuch"); ok {
		t.Error("MethodOf(GoError, Nosuch) must not answer")
	}
}

// A plain `import` never falls back to Go loading — E0203.
func TestLoadRefusesGomPackages(t *testing.T) {
	t.Parallel()

	l := loaderFor(t)
	if _, err := l.Load("strconv", false); err == nil {
		t.Error("Load(strconv, goPkg=false) must fail")
	}
}

// A zero-result function is distinct from one-result Unit-like Go
// values: `func() struct{}` keeps its single `struct{}{}` result —
// which is what the Gom `Unit` renders as — rather than collapsing
// to a no-result call.
func TestZeroResultShape(t *testing.T) {
	t.Parallel()

	l := loaderFor(t)
	runtime := membersOf(t, l, "runtime")
	sig, ok := l.GoSigOf(runtime.Members["Gosched"])
	if !ok || sig.Results != core.GoResultsNone || len(sig.ResTypes) != 0 {
		t.Fatalf("Gosched signature = %+v, %v", sig, ok)
	}
	fixture := membersOf(t, l, "github.com/podhmo/gom/testdata/voidhost")
	m := fixture.Members["UnitValue"]
	if m.Hidden != "" {
		t.Fatalf("struct{} result should load as Unit, hidden as %q", m.Hidden)
	}
	ck, ok := l.SignatureOf(m)
	if !ok {
		t.Fatal("UnitValue has no signature")
	}
	fn, isFn := gt.Chase(ck.Type).(*gt.Func)
	if !isFn || len(fn.Params) != 0 || !gt.Equal(fn.Ret, gt.Unit) {
		t.Fatalf("UnitValue signature = %v — want () -> Unit", ck.Type)
	}
}

// Generic Go functions keep their declared type-parameter order on
// Signature.TypeParams with the constraint classification on
// GoConstraints; the widened set (spec 8.5) admits structural
// ~[]E shapes and concrete-term unions, while a method-set
// constraint still hides the callee under E0506.
func TestGenericSignatureViews(t *testing.T) {
	t.Parallel()

	l, _ := moduleLoader(t)
	p := membersOf(t, l, "example.test/dependency/model")

	sig, ok := l.SignatureOf(p.Members["Identity"])
	if !ok || sig.Type.String() != "T -> T" {
		t.Fatalf("Identity = %v, want T -> T", sig)
	}
	if len(sig.TypeParams) != 1 || sig.TypeParams[0].Name != "T" ||
		len(sig.GoConstraints) != 1 || sig.GoConstraints[0].Kind != check.GoConstraintAny {
		t.Fatalf("Identity generics = %v %v, want [T][any]", sig.TypeParams, sig.GoConstraints)
	}

	// Declared order (A, B) wins over first-occurrence order (B, A).
	sig, ok = l.SignatureOf(p.Members["Second"])
	if !ok || sig.Type.String() != "B -> A -> A" {
		t.Fatalf("Second = %v, want B -> A -> A", sig)
	}
	if len(sig.TypeParams) != 2 || sig.TypeParams[0].Name != "A" || sig.TypeParams[1].Name != "B" {
		t.Fatalf("Second TypeParams = %v, want [A B]", sig.TypeParams)
	}
	gs, ok := l.GoSigOf(p.Members["Second"])
	if !ok || len(gs.TypeParams) != 2 || gs.TypeParams[0].Name != "A" {
		t.Fatalf("Second GoSig TypeParams = %v, want [A B]", gs.TypeParams)
	}

	sig, ok = l.SignatureOf(p.Members["Count"])
	if !ok || sig.Type.String() != "List E -> E -> Int" {
		t.Fatalf("Count = %v, want List E -> E -> Int", sig)
	}
	if len(sig.GoConstraints) != 1 || sig.GoConstraints[0].Kind != check.GoConstraintComparable {
		t.Fatalf("Count constraints = %v, want [comparable]", sig.GoConstraints)
	}

	sig, ok = l.SignatureOf(p.Members["Lookup"])
	if !ok || sig.Type.String() != "Go.Map K V -> K -> (V, Bool)" {
		t.Fatalf("Lookup = %v, want Go.Map K V -> K -> (V, Bool)", sig)
	}
	if len(sig.GoConstraints) != 2 || sig.GoConstraints[0].Kind != check.GoConstraintComparable || sig.GoConstraints[1].Kind != check.GoConstraintAny {
		t.Fatalf("Lookup constraints = %v, want [comparable any]", sig.GoConstraints)
	}

	// The structural ~[]E constraint makes Index's S a slice
	// constraint referencing E — admitted under spec 8.5's widened
	// set; membership is judged at the call site (E0508).
	sig, ok = l.SignatureOf(p.Members["Index"])
	if !ok || sig.Type.String() != "S -> E -> Int" {
		t.Fatalf("Index = %v, want S -> E -> Int", sig)
	}
	if len(sig.GoConstraints) != 2 ||
		sig.GoConstraints[0].Kind != check.GoConstraintSlice || sig.GoConstraints[0].Elem != 1 ||
		sig.GoConstraints[1].Kind != check.GoConstraintComparable {
		t.Fatalf("Index constraints = %+v, want [~[]E comparable]", sig.GoConstraints)
	}

	// Concrete-term unions are callable too: Clamp's ~int and G's
	// int|string map to union constraints.
	for _, name := range []string{"Clamp", "G"} {
		s := p.Members[name]
		if s.Hidden != "" {
			t.Fatalf("%s = %+v, want callable (union constraint)", name, s)
		}
		sig, ok = l.SignatureOf(s)
		if !ok || len(sig.GoConstraints) != 1 || sig.GoConstraints[0].Kind != check.GoConstraintUnion ||
			len(sig.GoConstraints[0].Terms) == 0 {
			t.Fatalf("%s constraints = %+v, want a non-empty union", name, sig.GoConstraints)
		}
	}
	// The ui.For-shaped mixed union keeps V callable and records that
	// its exact terms depend on T (declared index 0). Membership is
	// still judged after call-site inference settles.
	sig, ok = l.SignatureOf(p.Members["ForEach"])
	if !ok || len(sig.TypeParams) != 3 || len(sig.GoConstraints) != 3 ||
		sig.GoConstraints[2].Kind != check.GoConstraintUnion ||
		len(sig.GoConstraints[2].TypeParamRefs) != 1 || sig.GoConstraints[2].TypeParamRefs[0] != 0 {
		t.Fatalf("ForEach constraints = %+v TypeParams=%v, want V union depending on T", sig.GoConstraints, sig.TypeParams)
	}

	// Run's method-set constraint still hides the callee (E0506).
	run := p.Members["Run"]
	if run.Hidden == "" || run.HiddenCode != "E0506" {
		t.Fatalf("Run = %+v, want hidden under E0506", run)
	}
	if _, ok := l.SignatureOf(run); ok {
		t.Fatal("SignatureOf must not answer a hidden member")
	}
	sig, ok = l.SignatureOf(p.Members["First"])
	if !ok || sig.Type.String() != "T -> T -> T" ||
		len(sig.GoConstraints) != 1 || sig.GoConstraints[0].Kind != check.GoConstraintComparable {
		t.Fatalf("First = %v %v, want T -> T -> T [comparable]", sig, sig.GoConstraints)
	}

	// An Int/Go.Int view split inside a container hides the member —
	// the element-wise conversion the boundary cannot spell.
	for _, name := range []string{"Sum", "Tally"} {
		s := p.Members[name]
		if s.Hidden == "" || !strings.Contains(s.Hidden, "element-wise") {
			t.Fatalf("%s = %+v, want hidden for the container view split", name, s)
		}
		if _, ok := l.SignatureOf(s); ok {
			t.Fatalf("SignatureOf must not answer hidden %s", name)
		}
	}
	// Nested slices whose elements agree stay exposed: [][]string is
	// List (Go.Slice String) in the Gom view.
	sig, ok = l.SignatureOf(p.Members["Dup"])
	if !ok || sig.Type.String() != "List (Go.Slice String) -> List (Go.Slice String)" {
		t.Fatalf("Dup = %v, want List (Go.Slice String) -> List (Go.Slice String)", sig)
	}
}

// goMethodSig must spell signatures exactly the way reflect spells a
// bound method — the eval implements check compares the strings.
func TestGoMethodSigReflectParity(t *testing.T) {
	imp := importer.Default()
	for _, tc := range []struct {
		pkgPath string
		iface   string
	}{
		{"io", "Closer"},
		{"io", "Reader"},
		{"io", "ReadWriter"},
		{"fmt", "Stringer"},
		{"sort", "Interface"},
	} {
		pkg, err := imp.Import(tc.pkgPath)
		if err != nil {
			t.Fatalf("import %s: %v", tc.pkgPath, err)
		}
		it, ok := pkg.Scope().Lookup(tc.iface).Type().Underlying().(*types.Interface)
		if !ok {
			t.Fatalf("%s.%s is not an interface", tc.pkgPath, tc.iface)
		}
		riface := reflectIface(t, tc.pkgPath, tc.iface)
		for i := 0; i < it.NumMethods(); i++ {
			m := it.Method(i)
			sig, ok := m.Type().(*types.Signature)
			if !ok {
				t.Fatalf("%s.%s is not a signature", tc.iface, m.Name())
			}
			got := goMethodSig(sig)
			rm, _ := riface.MethodByName(m.Name())
			want := rm.Type.String()
			if got != want {
				t.Errorf("%s.%s.%s: goMethodSig = %q, reflect = %q", tc.pkgPath, tc.iface, m.Name(), got, want)
			}
		}
	}

	// reflect drops result names — `Lookup(string) (ok bool)` spells
	// `func(string) bool`, not `func(string) (bool)`.
	named := types.NewSignatureType(nil, nil, nil,
		types.NewTuple(types.NewVar(0, nil, "key", types.Typ[types.String])),
		types.NewTuple(types.NewVar(0, nil, "ok", types.Typ[types.Bool])),
		false)
	if got := goMethodSig(named); got != "func(string) bool" {
		t.Errorf("named single result = %q, want %q", got, "func(string) bool")
	}
}

// reflectIface resolves a stdlib interface's reflect type by name.
func reflectIface(t *testing.T, pkgPath, name string) reflect.Type {
	t.Helper()
	switch pkgPath + "." + name {
	case "io.Closer":
		return reflect.TypeOf((*io.Closer)(nil)).Elem()
	case "io.Reader":
		return reflect.TypeOf((*io.Reader)(nil)).Elem()
	case "io.ReadWriter":
		return reflect.TypeOf((*io.ReadWriter)(nil)).Elem()
	case "fmt.Stringer":
		return reflect.TypeOf((*fmt.Stringer)(nil)).Elem()
	case "sort.Interface":
		return reflect.TypeOf((*sort.Interface)(nil)).Elem()
	default:
		t.Fatalf("no reflect case for %s.%s", pkgPath, name)
	}
	return nil
}
