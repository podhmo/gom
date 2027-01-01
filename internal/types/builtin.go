package types

import "fmt"

// Builtin types of spec section 3.1, as nullary constructors. They
// are shared for convenience only — Equal is structural, so
// &Con{Name: "Int"} from anywhere equals Int. They all live in the
// builtin scope, i.e. Qual == "" (see Con).
var (
	Unit    Type = &Con{Name: "Unit"}
	Bool    Type = &Con{Name: "Bool"}
	Int     Type = &Con{Name: "Int"}
	Int32   Type = &Con{Name: "Int32"}
	Int64   Type = &Con{Name: "Int64"}
	Uint    Type = &Con{Name: "Uint"}
	Uint64  Type = &Con{Name: "Uint64"}
	Float   Type = &Con{Name: "Float"}
	Float32 Type = &Con{Name: "Float32"}
	Char    Type = &Con{Name: "Char"}
	String  Type = &Con{Name: "String"}

	// Byte is Go's `byte` (`uint8`) — a boundary type for byte
	// slices (`List Byte` = `[]byte`). It has no literals or
	// arithmetic; equality works and `Go.conv` moves it through
	// the numeric conversions (spec section 8.3).
	Byte Type = &Con{Name: "Byte"}

	// GoError is Go's `error` (docs/spec.md sections 3.1 and 8.3).
	GoError Type = &Con{Name: "GoError"}

	// Scope is the cleanup-stack handle of `Scope.run`
	// (decisions/2026-11-21-scoped-cleanup).
	Scope Type = &Con{Name: "Scope"}
)

// Constructor helpers for the builtin type constructors of spec
// sections 3.1 and 8.3.

// List returns `List t` — the immutable list.
func List(t Type) Type { return &Con{Name: "List", Args: []Type{t}} }

// Option returns `Option t`.
func Option(t Type) Type { return &Con{Name: "Option", Args: []Type{t}} }

// Result returns `Result t e`.
func Result(t, e Type) Type { return &Con{Name: "Result", Args: []Type{t, e}} }

// Ref returns `Ref t` — the mutable reference cell.
func Ref(t Type) Type { return &Con{Name: "Ref", Args: []Type{t}} }

// Array returns `Array t` — the mutable array.
func Array(t Type) Type { return &Con{Name: "Array", Args: []Type{t}} }

// Ptr returns `Ptr t` — Go's `*T` (docs/spec.md section 8.3).
func Ptr(t Type) Type { return &Con{Name: "Ptr", Args: []Type{t}} }

// Chan returns `Chan t` — the bidirectional channel.
func Chan(t Type) Type { return &Con{Name: "Chan", Args: []Type{t}} }

// RecvChan returns `RecvChan t` — Go's `<-chan T`.
func RecvChan(t Type) Type { return &Con{Name: "RecvChan", Args: []Type{t}} }

// SendChan returns `SendChan t` — Go's `chan<- T`.
func SendChan(t Type) Type { return &Con{Name: "SendChan", Args: []Type{t}} }

// Task returns `Task t` — the spawned-task handle of spec section 10.
func Task(t Type) Type { return &Con{Name: "Task", Args: []Type{t}} }

// GoSlice returns `Go.Slice t` — a Go-owned mutable slice
// (docs/spec.md section 8.5).
func GoSlice(t Type) Type { return &Con{Qual: "Go", Name: "Slice", Args: []Type{t}} }

// View returns `View t` — the read-only partial view of a List
// (decision 2026-11-18-list-view). A plain builtin qualifier: `View`
// is shadowable like `List`.
func View(t Type) Type { return &Con{Name: "View", Args: []Type{t}} }

// GoMap returns `Go.Map k v` — the opaque map type of spec
// section 8.3.
func GoMap(k, v Type) Type {
	return &Con{Qual: "Go", Name: "Map", Args: []Type{k, v}}
}

// Go.Int is Go's `int` — the Go-side view kept next to the Gom view
// `Int` (which renders `int64`) so that loaded Go signatures can
// express where a real `int` conversion is required
// (docs/decisions/2026-11-03-go-types-mapping.md). Go.Uint is the
// same raw-view split for `uint` beside `Uint`/`Uint64` (uint64).
// Loaded Go signatures still read `int` as Gom `Int` and carry the
// raw view in the GoSig oracle for lowering; `Go.Int` becomes visible
// only when the user explicitly chooses the boundary scalar spelling
// (decisions/2026-12-29-go-int-boundary-type.md). `Go.Uint` remains
// internal-only.
var GoInt Type = &Con{Qual: "Go", Name: "Int"}
var GoUint Type = &Con{Qual: "Go", Name: "Uint"}

// GoUintptr is the raw view of Go `uintptr` for compiler-owned narrow
// bridges. It is deliberately absent from the reserved `Go` type
// namespace users can spell: general uintptr exposure remains outside
// the language boundary.
var GoUintptr Type = &Con{Qual: "Go", Name: "Uintptr"}

// GoFuncMaxArity is the largest parameter count a `Go.FuncN` type
// names — `Go.Func0` .. `Go.Func3` cover the standard library's
// callback surface (docs/decisions/2026-11-17-func-interop.md).
const GoFuncMaxArity = 3

// GoFunc returns `Go.FuncN p0 ... pN-1 r...` — a Go func type
// `func(p0,...,pN-1) (r...)` with the parameter count in the name
// and the trailing type arguments the Go-view results (0..8 of
// them, read back through the N-ary folding — a trailing `GoError`
// spells `Result ... GoError`, other multi-results a tuple;
// docs/decisions/2026-11-18-nary-go-results.md). Every argument
// is the raw Go view: `int` is `Go.Int`, `[]T` is `Go.Slice T`,
// `error` is `GoError`. It renders as a flat `func` type, not the
// curried value representation; `Go.funcN` is the only conversion
// that produces a value of it.
func GoFunc(n int, args ...Type) Type {
	return &Con{Qual: "Go", Name: fmt.Sprintf("Func%d", n), Args: args}
}

// GoFuncArity reads the parameter count out of a `Go.FuncN` type
// name — the arity lives in the name; the type arguments are the
// N raw-view parameters then 0..2 raw-view results.
func GoFuncArity(name string) (int, bool) {
	if len(name) != 5 || name[:4] != "Func" {
		return 0, false
	}
	d := name[4]
	if d < '0' || d > '0'+byte(GoFuncMaxArity) {
		return 0, false
	}
	return int(d - '0'), true
}

// Go.Any is Go's `any` — the empty interface. A wanted `Go.Any`
// accepts every argument (implicit boxing, spec 8.1.7); a `Go.Any`
// result is an opaque value that only flows back into `any`
// parameters.
var GoAny Type = &Con{Qual: "Go", Name: "Any"}

// GoNamed returns the Go-interop handle for the package-qualified
// named type or interface `path.Name` — `GoNamed("io", "Reader")`.
func GoNamed(path, name string) Type {
	return &Go{Ref: NamedRef{Path: path, Name: name}}
}

// P returns a positional function parameter of the given type —
// helper for writing Func literals.
func P(t Type) FuncParam { return FuncParam{Type: t} }

// LP returns a labeled function parameter `~label: t` — helper for
// writing Func literals.
func LP(label string, t Type) FuncParam { return FuncParam{Label: label, Type: t} }

// Fn returns the function type `p1 -> ... -> ret` in the canonical
// flat form: when ret is itself a *Func its parameters are absorbed,
// so the result's Ret is never a *Func (see Func for the invariant).
// A bound Meta is deliberately not chased — the meta node is
// inference's to keep.
func Fn(ret Type, params ...FuncParam) *Func {
	for g, ok := ret.(*Func); ok; g, ok = ret.(*Func) {
		ps := make([]FuncParam, 0, len(params)+len(g.Params))
		ps = append(ps, params...)
		params = append(ps, g.Params...)
		ret = g.Ret
	}
	return &Func{Params: params, Ret: ret}
}

// Tup returns the tuple type `(t, u, ...)`.
func Tup(elems ...Type) Type { return &Tuple{Elems: elems} }
