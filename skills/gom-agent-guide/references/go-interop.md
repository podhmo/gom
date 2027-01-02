# Gom ↔ Go interoperability

Condensed from the language spec, chapter 8. `import go "pkg"` reads the
package's types automatically via the Go toolchain — no declarations,
no bindings files.

## Calling Go

```gom
package main

import go "fmt"
import go "os"
import go "strconv"
import go "strings"

fn parse_sum (a: String) (b: String) -> Result Int GoError =
  strconv.Atoi a |?> fn x -> strconv.Atoi b |?> fn y -> Ok (x + y)

fn report () -> Unit = {
  let (home, ok) = os.LookupEnv "HOME"   // (T, bool) → tuple (T, Bool)
  if ok { ignore (fmt.Println "home: ${home}"); () } else { () }
  let shout = strings.Repeat (_, 3)      // `_` placeholder: one-hole fn
  ignore (fmt.Println (shout "go"))
  ()
}
```

Key rules:

- A Go function of n params looks like a Gom function taking **one
  n-tuple**: `f(a, b)` *is* the juxtaposed application `f (a, b)`.
  `strconv.Atoi(s)` and `strconv.Atoi s` are the same call. Zero-arg:
  `time.Now()` = `time.Now ()`.
- Go calls are **not curried** — no partial application; a missing
  labeled param on a Go call is E0404, not a closure.
- Go functions are values: `List.map strconv.Itoa xs`-style works.
- Variadic: `fmt.Println(a, b, c)` takes any count; spread a list
  into the tail with `f(..xs)` — `..xs` must be the **last** argument
  (E0505). A variadic call through `|>`/`<|` passes one element, not
  the argument list.
- Methods: `x.M(args)` on Go-typed values only (Gom types have no
  methods — E0502/E0401). Receiver comes from the Go value. A
  Unit-result pointer method called on a temporary value receiver —
  `counter.New ().Inc ()` — warns W0503 because receiver mutation is
  discarded with the temporary; bind the receiver first when the
  mutation is the point. A method value captured from a temporary
  receiver warns too when called through a simple `let` alias chain
  (`let inc = counter.New ().Inc; inc ()`). Result-returning calls,
  `Ptr T` receivers, bound variables, package variables, and field
  chains rooted in them stay silent.
- Go package vars/consts resolve too: `math.Pi`, `os.Args` —
  untyped constants adopt the expected Gom type. `os.Args` surfaces
  as `List String` — element access is `List.get n os.Args`.

## Result mapping — the important one

| Go signature | Gom view |
| --- | --- |
| `func f(a A, b B) R` | `(A, B) -> R` |
| `func f(...) (T, error)` | `... -> Result T GoError` |
| `func f(...) (T, bool)` | `... -> (T, Bool)` |
| `func f(...) error` | `... -> Result Unit GoError` — unless a declared view applies: `GoError` (never-nil claim, panic-checked at the boundary) or `Option GoError` (nil-able value). `errors.New`/`fmt.Errorf` are `GoError`, `errors.Join`/`errors.Unwrap` are `Option GoError` by standard binding |
| `func f(...)` (no results) | `... -> Unit` — `os.Exit` is `Int -> Unit` |
| `func f(...) (A, B)` (other multi-value) | `... -> (A, B)` |

A `(T, error)` call in `-> Unit` position still *produces* a
`Result` — discard with `ignore` or handle with `try`/`|?>`/`match`;
the Result is a real value, not an annotation.

```gom
import go "strconv"

fn parse (s: String) -> Result Int GoError =
  strconv.Atoi s |?> fn n -> Ok (n * 2)   // failure wraps "strconv.Atoi: %w"
```

`fmt.Errorf` with a `%w` verb works directly — Go-typed arguments
(an `error`, a named Go value) reach `any` parameters unboxed, so
`go vet`'s printf check sees the real `error` and accepts the
wrap; Gom values still box as before.

## Type mapping

| Go | Gom |
| --- | --- |
| `int` / `int64` / `int32` / `float64` / `float32` | `Int` / `Int` / `Int32` / `Float` / `Float32` |
| `uint` / `uint64` | `Uint` / `Uint` |
| `byte` / `uint8` | `Byte` — `List Byte` is `[]byte` (byte I/O); no literals or arithmetic, `==`/`!=` only, convert with `Go.conv`; named ASCII/control constants live in `import "ascii"` |
| `string` / `bool` / `rune` | `String` / `Bool` / `Char` |
| `*T` | `Ptr T` (nil deref panics, as in Go; ops in the `Ptr` module) |
| `[]T` | `List T` at a signature boundary (param/result/member type — copied both ways); `Go.Slice T` when nested inside another type |
| `map[K]V` | `Go.Map K V` (opaque; `Go.Map.<op>` type-member ops) |
| `chan T` / `<-chan` / `chan<-` | `Chan T` / `RecvChan T` / `SendChan T` |
| `error` | `GoError` |
| `interface{}` / `any` | `Go.Any` |
| named type (`type UserID int64`) | nominal `pkg.UserID`; convert with `Go.conv`; if the underlying is numeric, `+ - * / %` and comparisons work on two values of the same named type, and an untyped literal conforms — `30 * time.Second` is `time.Duration` (mixing with `Int` is E0401, same as Go) |
| instantiated generic named type (`type Signal[T]`, used as `Signal[string]`) | nominal `pkg.Signal String`; type arguments are part of identity. Constructor results, annotations, fields, callbacks, and methods keep the same instantiation; write type application with exactly the declared arity |
| named struct | nominal `pkg.T`; exported fields read `v.Field` |
| interface (`io.Reader`) | nominal `io.Reader`; Go-assignable values pass |

- Implicit numeric conversion only where lossless: `Int ↔
  int/int64`, `Float ↔ float64`, `Float32 ↔ float32`. `Float` and
  `Float32` do not mix implicitly — write `Go.conv x : Float32` or
  `Go.conv x : Float` when crossing widths. Anything else is E0401 —
  write `Go.conv x : Int32` (checked against Go's conversion rules;
  invalid pairs are E0507). A one-field record (`type UserId = {
  value: Int }`) peels to its field type first — `Go.conv u : Int`
  and `Go.conv n : UserId` both work (emits `int64(u)` /
  `UserId(n)`), including imported records and chains. Exception: a
  record whose only field is a bare type parameter (`type Box a = {
  item: a }`) stays a Go struct (`type X[T] T` is forbidden), so no
  peel — `Go.conv b : Int` rejects. What passes is only what stays
  legal with a *named* operand: identical underlying, both-numeric,
  or `Chan`→`SendChan`/`RecvChan` narrowing (never back to `Chan`)
  with one literally-spelled side — List↔Go.Slice copies,
  named-to-named chan direction changes, and interface
  satisfaction still reject.
- `Go.Int` is a boundary-only spelling for raw Go `int` identity,
  mainly when a generic exact `int` union term must be selected.
  Create one explicitly with `Go.conv x : Go.Int` and convert back
  with `Go.conv x : Int`; integer literals do not default to it and
  it is not an arithmetic/ordering type. Ordinary imported `int`
  parameters/results still read as `Int` (`int64` in generated code)
  with boundary conversions inserted.
- `any`-typed parameters accept any Gom value — the only implicit
  boxing site.
- Go interface params accept Go-derived values satisfying `go/types`
  assignability (`*os.File` → `io.Writer`); the same rule applies at
  annotated bindings, returns, and Gom-param boundaries.
- **Records can implement Go interfaces via `@method`**: write the
  receiver first — `@method fn (g: Greeter) string () -> String` —
  and the emit is dual: a plain `string` function (Gom call sites
  stay `string g`) plus a forwarding `func (g Greeter) String()`.
  The record then satisfies `fmt.Stringer`/`error` at interface
  boundaries (`let st : fmt.Stringer = g`). Method names follow the
  Go convention (`string` → `String`) — for names ExportName
  cannot produce (initialisms like `ServeHTTP`, `URL`, `ID`), pin
  the emitted name verbatim: `@method(ServeHTTP) fn (h: Handler)
  serve_http ...`. A lowercase verbatim argument such as
  `@method(serve)` emits an unexported Go method. This only changes the
  physical Go surface: it does not add receiver-method call syntax or a
  cross-package method contract. Use it for a same-package handwritten
  Go interface with unexported methods, or for helper methods that
  should stay out of the exported Go API; an interface in another
  package remains unimplementable when it requires an unexported
  method. If method shape is unnecessary, a private package-level
  function is still simpler. `Unit` params drop out of the method;
  `Ptr T` receivers land on the pointer only. Constraints (E0420):
  in an implementation the receiver must be a record of the same
  package (generic receiver types are outside the current
  emission surface), no `@extern`. A one-field record whose Go emission
  is a defined type with an interface or pointer underlying type is
  rejected at check time (Go methods cannot use either receiver base
  type); use a multi-field record wrapper there — a real second field
  when one exists, otherwise a documented marker field. The pointer
  check follows one-field chains and transparent aliases, and rejects a
  named Go type only when the Go type oracle proves pointer underlying;
  instantiated generic named types are judged at their generic origin.
  A foreign abstract underlying is rejected too because even the
  implementation compile cannot prove that the hidden type is not an
  interface. In a `.gomi`, the receiver may instead be a bare abstract
  type: the declaration keeps the representation hidden
  while requiring the implementation to be a record carrying that
  method contract.
  Inside the same package, call the emitted plain Gom function
  (`file_path c name`), not method syntax. A cross-package Gom caller
  does not get receiver-method syntax for the emitted Go method. The
  canonical cross-package call surface is the positive `@method`
  declaration in `.gomi`: consumers call the ordinary package-level
  function as `pkg.file_path c name`. When only the receiver method
  contract is needed for Go interface satisfaction, declare it with
  `//gom:role-method <name> [note]` in the contiguous comment run
  directly above `@method` — for example
  `//gom:role-method marshal_text as encoding.TextMarshaler or a
  similar role`. The consumer cannot call the package-level function,
  but the imported record still satisfies the Go interface. The note is
  human documentation, not a nominal interface constraint. A missing or
  mismatched guard, or placement on a non-`@method`, warns W0011 in the
  main module instead of silently keeping the package-level function
  public. This does not hide
  the generated Go function or method. Use a thin exported wrapper
  only when the public name/signature should differ or the method body
  should stay private; do not write one merely to make a method
  cross-package callable. Keep the wrapper narrow rather than
  duplicating the method implementation.
  `Result _ GoError` returns are allowed and unwrap —
  `Result T GoError` emits `(T, error)`, `Result Unit GoError` /
  `Result (Option T) GoError` emit `error`/`(T, error)`, covering
  interfaces like `io.Writer` or `UnmarshalText([]byte) error`;
  a non-`GoError` payload is still E0420. So is an `Option T` payload
  whose `T` cannot hold nil in its raw Go view — `None` would have no
  generated Go representation.
  Width matters at the boundary: the conformance check compares
  against the interface's raw Go signature, so positions the Go
  side spells `int`/`uint` want gom `Int`/`Uint` and positions spelled `int64`/`uint64`
  want `Int64`/`Uint64` — `io.Seeker`'s `Seek(int64, int)` is
  `(offset: Int64) (whence: Int)`. A root `Int`/`Uint` result crosses
  the wrapper through Go's `int(v)`/`uint(v)` conversion; on a 32-bit
  target that conversion may narrow a 64-bit value. Use `Int64`/`Uint64`
  in both the method and the Go interface when fixed width is required.
  Writing `Int` at an `int64`
  position fails E0401 instead of passing a method set the
  generated Go would not carry. The width rule mirrors the emit:
  inside containers the element emits through goType, so a nested
  `int64`/`uint64` position (`[]int64`/`[]uint64`) accepts either spelling (`List Int`/`List Uint`
  conforms) while a nested `int`/`uint` position is inexpressible — such
  methods are not even exposed.
- Exported struct fields read via `v.Field` (promoted fields and Go's
  ambiguity rules apply; unexported fields are invisible). Through
  `Ptr T` (T a named Go struct) they also write — `p.Field = v` —
  which with `Ptr.new ()` covers construction like
  `http.Client{Timeout: ...}`; composite literals still don't exist
  (decisions/2026-11-19-struct-field-write).
- Exactly `os.File.Fd` is a narrow exception to the `uintptr` rule:
  it is exposed as `-> Int` so the fd can feed Go APIs whose fd
  parameters are ordinary ints. The result is a borrowed descriptor /
  handle — do not close it, and do not use it after the `File` closes or
  its finalizer runs. This does not expose general `uintptr` or unsafe
  pointer arithmetic.
- Not representable → hidden + reason on use (E0501): `uint16`/`uint32`, other `uintptr`, `int8`/`int16`,
  complex, `[N]T` arrays, `unsafe.Pointer`, constrained generic type constructors, instantiated generic types whose type arguments cannot be represented, funcs
  with arity > 3 or labeled params, anonymous interfaces with
  methods, 3+ return values. Func params/returns of arity 0–3
  surface as `Go.FuncN` raw views — a `func(...)` param accepts a
  Go-derived func value; pass a Gom fn via `Go.funcN f` (explicit
  adapter, E0510 on non-fn/wrong-arity input). The reverse
  direction is `Go.fnN f` — it turns a `Go.FuncN` value (e.g. a
  callback returned by a Go API) into an ordinary curried Gom fn.
  `gom info Go` indexes this namespace, while `gom info Go.Func1` /
  `gom info Go.func1` / `gom info Go.fn1` show the minimal synthetic
  rows for one arity. In detail:
  `func() error` reads as `Result Unit GoError`,
  `func(A) (T, error)` as `Result T GoError`, and a nil-able
  interface payload wraps in `Option` (`(nil, nil)` → `Ok None`).
  A method-less named func type (`context.CancelFunc`,
  `fs.WalkDirFunc`) reads as its `Go.FuncN`, so `Go.fn0 stop` calls
  `WithCancel`'s stop directly and a `Go.func0` value feeds a named
  param. Where the nominal spelling survives inside a container —
  commonly a variadic option element such as `opts ...OptionFunc` —
  a raw `Go.FuncN` value converts implicitly at the value position
  (arguments, annotations, record fields, returns). The reverse —
  a method-less named func value at a raw `Go.FuncN` position —
  also needs no user-written cast. This does not
  make `[]func(...)` and `[]OptionFunc` the same type. A
  method-bearing one (`http.HandlerFunc`) stays a named type —
  `Go.fnN` rejects it, its methods work, and `Go.conv f : pkg.F`
  casts a `Go.FuncN` into it; that explicit conversion is also the
  way to satisfy a method interface.
  Named Go slice/map types follow the same value-position
  assignability for their whole underlying collection: a raw
  `Go.Slice T` value converts implicitly to `type S []T`, and a raw
  `Go.Map K V` to `type M map[K]V` (and back to the raw spelling).
  Thus `Go.Slice.empty ()` can directly satisfy `sort.Float64Slice`
  and `Go.Map.make ()` can directly satisfy `http.Header`. A `List T`
  value — commonly the Gom view of a Go `[]T` result — also converts
  one way into a named Go slice type whose whole underlying is `[]T`;
  the compiler first copies it across the `List` → `Go.Slice`
  boundary, then applies the named conversion, so mutation of the
  named slice cannot reach the original `List`. This also applies to
  method-bearing collections, but not inside other type constructors
  and never with element covariance or width conversion. Neither the
  raw nor the `List` chain converts into a method-interface expected
  type — bind the named collection first or use `Go.conv` there. The
  reverse named-slice → `List` chain is not implicit; write `Go.conv`
  when that copy is intentional.
  `Go.funcN` is deliberately narrower than "any thunk": only the
  supported `Result _ GoError` shapes remap to Go `(T, error)` results.
  Type variables inside an expected `Go.FuncN` parameter do participate
  in inference — `ProtectResult[T](func() (T, error))` accepts a
  shape-matched `Go.func0` thunk and solves `T` from the callback —
  except when a generic Go callee exposes that type variable in a direct
  result payload — including a direct element of a plain multi-result tuple —
  while dropping the callback payload's `Option` wrap. The
  rejection applies whether inference solves the variable at that call or
  another argument already bound it (E0510; use a concrete Go adapter
  there). This does not widen the adapter shapes. A
  `Unit -> Result X DomainError` function is just a Gom function
  returning a `Result` value, so it cannot adapt a generic Go helper
  such as `Protect[T](func() T) (T, error)`. For a panic-capture or
  callback adapter with domain errors, write a small `@extern fn`
  whose backing is hand-written Go, convert the error at that
  boundary, and keep the adapter thin.
- Generic Go functions and methods: callable when every constraint is `any`,
  `comparable`, a structural constraint (`S ~[]E`, `M ~map[K]V`),
  or a type-param-free union (`cmp.Ordered` and friends — including
  unions wrapped in a named interface). So `slices`/`maps`/`cmp`
  mostly work now. How they read:
  - `s S` under `S ~[]E` is a `Go.Slice E` parameter — a `List`
    argument crosses the boundary's copy, so the callee can't
    mutate your list; the copy means in-place shapes like
    `slices.Sort xs` warn W0501 (sort the `Go.Slice` itself).
  - Constraint-only type params (`maps.Equal`'s K/V) infer from
    ordinary argument conformance; union terms are judged on the
    emitted Go type — `Int` is `int64`, so `~int64` fits, `~int`
    does not. For an exact `int` term, select raw `int` identity
    explicitly with `Go.conv x : Go.Int`; `Float32` likewise fits an
    exact `float32` term, while a bare float literal still defaults
    to `Float` (`float64`) during type-argument inference. `~` approx
    terms also peel declared types that emit as defined types
    (`type UserId = {v: Int}` → `type UserId int64` fits `~int64`);
    exact terms and type-param unions reject that peel.
  - `comparable` folds declared types' emitted shapes: a sum is
    comparable only when every variant's payload is, `Option A`
    when `A` is, `Task` always (handle compare), imported decls'
    fields count too — so `slices.Contains` over a sum that
    carries a `List` payload is E0508, not a runtime panic.
  - Instantiated generic named types are opaque nominal types. Use
    Gom type application in annotations — `pkg.Signal String` for Go's
    `pkg.Signal[string]` — with exactly the declared arity. Methods and
    fields resolve through the instantiation. A generic type constructor
    itself is visible only when every type parameter constraint is
    `any`; constrained constructors stay E0501, while concrete
    instantiations already present in compiled Go signatures can be
    used. If a type argument cannot be represented at the Go boundary
    (for example a Gom-declared type), the method set is unavailable
    and reports E0501 rather than pretending the method is absent.
  - Generic methods use the same declared-order inference and E0508
    constraint validation as generic functions. Generated calls carry
    explicit method type arguments, so result-only type parameters do
    not depend on Go inference.
  - A public alias re-export such as
    `ui.Signal[T] = internal/reactive.Signal[T]` or
    `style.Attr = internal/styleattr.Attr` keeps the public alias
    spelling in generated code and `.gomi` output; the unimportable
    internal target is not emitted. Direct use of an exported public
    alias keeps that spelling for generic and non-generic aliases.
    Import order does not change the emitted spelling: once the alias
    package is part of the compile unit's imports, later emission uses
    the public alias even if the target handle was seen first.
  - A `List` type arg cannot satisfy a slice/map union term
    (`~[]byte`, `[]byte | string`) → E0508 — the output is named
    `list.List[T]` outside the term; write `Go.Slice Byte` where
    you need the anonymous form. Forwarding a Gom-generic's type
    var into a Go generic is also E0508 (no Go repr).
  - A union term may contain the callee's type parameter only in the
    narrow exact shapes needed by reactive/list APIs: slices,
    pointers, non-variadic non-generic func signatures, instantiated
    named types, and generic aliases — for example `[]T`,
    `func() []T`, or `*pkg.Signal[[]T]`. Validation happens after
    call-site inference substitutes the type arguments. When every
    union term is an exact type-parameter shape, a concrete items/source
    argument can also feed the element type forward: for the
    `*pkg.Signal[[]T]` shape, `*pkg.Signal[[]Item]` determines
    `T = Item`, so a later `Go.func1 (fn item -> ...)` callback does
    not need a parameter annotation. This is forward-only in argument
    check order; keep the annotation when the conversion appears before
    the determining argument. `List` is a
    named `list.List` at type-argument positions, so it does not fit
    an anonymous exact `[]T` term; use `Go.Slice`, a callback, or a
    signal/reactive holder shape.
  - Still hidden (E0506): constraints with methods, intersections
    of approx/union terms, approx terms containing type params,
    type params inside map/chan/array/struct/interface shapes,
    variadic/generic func shapes, recursive `S ~[]S`, and other type-set
    shapes. Type-parameter-free union terms may be instantiated generic
    named types; they match the exact emitted type including type
    arguments.
- `error` return values become `Result Unit GoError` (or `GoError`/
  `Option GoError` under a declared view — see the result table);
  call `.Error ()` for the message or wrap via `|?>`'s auto-wrap.

## `Ptr` module (pointer ops)

```gom
fn ptr_ops () -> Int = {
  let p : Ptr Int = Ptr.make 1   // pointer to a fresh copy — set never reaches the arg
  Ptr.set p (Ptr.get p + 1)      // *p = v / *p — nil panics, Go-style
  let t : Ptr Int = Ptr.new ()   // new(T) — out-pointer APIs (errors.As targets, decode destinations)
  let n : Ptr Int = Ptr.nil ()   // nil — optional *T params (tls.Dial's *tls.Config)
  let n2 : Ptr Int = Go.nil ()   // universal spelling — works for Ptr/Chan/Go.Slice/Go.Map/Go.Any/GoError/named Go types
  if Ptr.is_nil n {              // p == nil; to_option is the safe read (nil -> None)
    Ptr.get p + Ptr.get t
  } else {
    0
  }
}
```

`p1 == p2` on `Ptr` is Go pointer identity; nil tests go through
`is_nil`/`to_option`. Result payloads are verbatim too — a method
returning `(*T, error)` derives `Result (Ptr T) GoError` (n-ary
`(*T, *U, error)` folds the payload — `Result (Ptr T, Ptr U)
GoError` — and `try` yields every pointer). The nil-caring read is a
post-wrap: `let f = try os.CreateTemp ("", "x")` then
`match Ptr.to_option f { Some _ -> ..., None -> ... }` — note
`to_option` copies the pointee into `Some`, so it is the READ-side
nil guard; when pointer identity or mutation sharing matters, test
with `Ptr.is_nil` and keep the `Ptr`. Declare the `Option` view in
an `extern` only when a function (not a method) deserves it as its
contract. Passing a `Ptr` to an `any`/`Go.Any`
parameter is verbatim — `Ptr.new ()` + an annotation is the
`errors.As` target shape.

`Ref.as_ptr r` is the explicit one-way bridge from a Gom mutable
cell to this pointer surface. It is an identity conversion, not a
copy: use it when a Go `*T` API must write through the same cell,
and keep using `Ref.get`/`Ref.set` for the Gom-side view. It does
not make `Ref` implicitly assignable to `Ptr`, and there is no
reverse `Ptr` → `Ref` conversion.

## `Go.Any` extraction

```gom
fn extract (x: Go.Any) -> Option Int =
  Go.try_as x : Option Int         // v, ok := x.(int64) → Option
```

`Go.try_as x : Option T` is the only extraction surface from
`Go.Any` (the Go comma-ok type assertion). The target type is the
ascription's `T`; it fails cleanly to `None` on a mismatch (use
`Option.get` to panic). `Go.Any` and type parameters as the target
are E0514.


## `Go.Map` ops

```gom
fn map_ops () -> Int = {
  let m = Go.Map.make ()           // make(map[K]V) — never nil
  Go.Map.set m "k" 3               // m[k] = v — nil map panics, like Go
  let v = match Go.Map.get m "k" { // v, ok := m[k] — nil map ok
    Some x -> x
    None -> 0
  }
  Go.Map.delete m "k"              // nil map is a no-op
  v + Go.Map.length m              // len(m) — nil map is 0; to_list snapshots pairs
}
```

`k` is `comparable` — a `List` key (or any non-comparable Go
representation) is E0508. Nil-map semantics are Go's: get/delete/
length work, set panics.

## `Go.Slice` ops (read-only)

```gom
fn empty_strings () -> Go.Slice String =
  Go.Slice.empty ()                     // []T{} — non-nil; JSON []

fn slice_ops (gs: Go.Slice Int) -> Int = {
  let n = Go.Slice.length gs            // len(s) — nil is 0
  let first = match Go.Slice.get gs 0 { // None on out-of-bounds / negative
    Some v -> v
    None -> 0
  }
  let tail : Go.Slice Int =
    Go.Slice.slice gs 1 n               // s[lo:hi] — shared view, panics on bad bounds
  let total = Go.Slice.fold tail (fn acc v -> acc + v) 0  // left fold; nil -> acc
  first + total + List.length (Go.Slice.to_list tail)     // snapshot into a List
}
```

`Go.Slice.empty ()` is the constructor for a non-nil empty slice
(`len`/`cap` 0); use `Go.nil ()` only when nil itself is meaningful.
Like `Go.Map.make ()`, the element type comes from an annotation,
return type, or argument expectation — an unannotated `let xs =
Go.Slice.empty ()` is E0407. A named Go collection expected type
(`type S []T`, `type M map[K]V`) also supplies that element type
through its underlying collection, so the empty constructors satisfy
it directly:

```gom
import go "sort"
import go "net/http"

fn empty_float_slice () -> sort.Float64Slice =
  Go.Slice.empty ()                         // JSON []

fn empty_header () -> http.Header =
  Go.Map.make ()                            // JSON {}
```

When a Go API returns an unnamed `[]T`, Gom reads the result as
`List T`. That value can be passed where a named Go slice type is
expected; the conversion copies the list before handing the mutable
named slice to Go. When the value came directly from a Go `[]T` result, both boundary copies happen: the import first materializes an immutable `List`, and the chain copies it back into a Go-owned slice:

```gom
import go "sort"
import go "strings"

fn imported_strings () -> sort.StringSlice =
  strings.Split "a,b" ","                   // []string result → copy → sort.StringSlice
```

The read members do not mutate;
`to_list` is the only one that copies. `for x in gs { ... }` iterates
a `Go.Slice` directly — index order, nil iterates zero times, same as
Go's `range []T` — so `Go.Slice.append` is Go's `append`: it returns
the appended slice and shares backing when capacity allows. `Go.Slice.fold` /
`Go.Slice.to_list` are needed only for the fold result or a snapshot.
The exclusions: `Go.Map` stays E0401, named
Go slice types (`Go.Named`-style handles) are out of scope, and
`Go.String`/`Go.Bytes` iteration is deferred. To mutate, do it on
the Go side or copy into a `List`; `Go.conv` between `List` and
`Go.Slice` copies both ways (the same semantics as the implicit
boundary). `Go.Slice`-to-`Go.Slice` forwarding and `Go.Slice.append`
are the no-copy paths — append follows Go's backing-sharing rules.

## Copied-`List` warning (W0501)

A `List` crossing into a `[]T` parameter copies — so a Unit-result
Go call that could only matter by mutating that parameter
(`sort.Strings`) has no effect on the Gom value, and W0501 warns
at the argument. Read-only consumers return values
(`strings.Join`), so they stay silent; `signal.Notify`-style
Unit-but-non-mutating calls can still warn (wording is
conditional). When you own the Go callee, declare the narrow contract
in its doc comment instead of suppressing every caller:

```go
// Set stores items without mutating the backing array.
//
//gom:slice-nonmutating items
func (s *Store) Set(items []int64) { s.items = items }
```

Only copied slices passed to the named parameters are exempted; other
parameters still warn, and the copy itself does not disappear. The
compiler scans only the non-test Go files `go list` selected for the
compile (`GoFiles` plus `CgoFiles`), so custom build tags and GOFLAGS
follow the real file selection and directives in inactive files are not
read. The contract is implementation-side only: `.gomi` files and Go
interface method declarations do not propagate it, and interface-valued
calls still warn because dynamic dispatch cannot prove the selected
implementation is non-mutating. Unknown or malformed parameter names
fail closed back to the warning. For
third-party callees, or a callee that intentionally mutates its own
copy, use caller-side `//gom:allow W0501` as before. The same warning
applies when a `List` chains into a
named Go slice parameter: that conversion also hands over a copy.
The escape hatch is verbatim `Go.Slice`: declare the
parameter `Go.Slice` via `extern` and pass a `Go.Slice` value, or
spread/fill with `..gs` / `...[]T` element — bare `Go.Slice`
arguments never copy. A `List` argument warns even into a
`Go.Slice`-declared parameter (it still copies).

## `_` placeholder (cute)

```gom
import go "strconv"
import go "strings"

let shout = strings.Repeat (_, 3)          // fn s -> strings.Repeat(s, 3)
let parse_i64 = strconv.ParseInt (_, 10, 64)
```

- Exactly one `_` per call, Go calls only (E0504).
- Non-`_` arguments are evaluated **once at function-creation time**
  (Scheme `cute` semantics) — not per call.

## extern (signature override)

```gom
package main

extern go "io" {
  fn Copy (~dst: Writer) (~src: Reader) -> Result Int64 GoError
}

fn main () -> Unit = ()
```

`extern go "pkg" { fn sig }` overrides one exported **function**
member's imported signature. The declaration is validated against
the raw Go signature (mismatch → E0509): same parameter count,
compatible types per position, monomorphic only, and a result the
raw shape admits — `(T, bool)` → `Option T` or `(T, Bool)`, `*T` →
`Option (Ptr T)` (payload keeps the pointer), `(T, error)` →
`Result T GoError`, a lone `error` → `Result Unit GoError` (the
default), `Option GoError` (nil-able value, same
`option.FromGo(v, v != nil)` materialization), or `GoError` (a
never-nil claim — the call emits `if v == nil { panic(...) }`), and
`(A, B)` → `(A, B)`. Parameter and result positions also admit the
named/raw collection equivalence of ordinary value positions: a raw
`Go.Slice T` / `Go.Map K V` spelling pairs with a named Go collection
whose whole underlying matches, including method-bearing collections.
Elements, keys and values stay invariant, and the `List` copy
conversion does not chain through this rule. The generated call stays
`pkg.F(args)`; `Option` over `*T` materializes as
`option.FromGo(v, v != nil)`, and a named collection contract emits
the Go type conversion `pkg.S(x)` / `pkg.M(x)` — a backing-sharing
type conversion, not a collection copy. Type/var/const/method members
cannot be overridden; generics neither. A zero-parameter Go function
is declared `fn F () -> T` (or `(u: Unit)`), and the call spells
`pkg.F ()` like any Go call.

The override is shared by the whole package unit: declare it in one
sibling `.gom` file and every sibling importing that Go package sees
the declared signature view. An override declared in a `_test.gom`
file is the test-only exception: only references from test-only files
use it, while production files keep the raw Go signature and do not
fail with E0802 merely because the test file declared the override.
This is file-based rather than test-context-based: a `test` block or
`@test` helper in an ordinary `.gom` file does not use the `_test.gom`
override either. If production code needs the adjusted signature,
declare the override in an ordinary `.gom` file.
The import alias itself remains file-local, so each file that
references the member still writes its own `import go`. Do not copy
the same override into sibling files — a duplicate override of the
same Go function is E0202 even when the spelling is identical,
because unqualified names inside the signature are resolved in each
file's local scope and identical text need not mean identical types.
The one-override-per-package-unit rule also applies across ordinary
and test-only files.

**Standard bindings** are compiler-curated declared views through
the same admission: `errors.New` and `fmt.Errorf` are `-> GoError`,
`errors.Join` and `errors.Unwrap` are `-> Option GoError`. An
explicit extern wins — `extern go "errors" { fn New (msg: String)
-> Result Unit GoError }` restores the default. (P3-5 +
error-result-bindings — compiler decisions, Nov 2026.)

For a third-party error constructor that returns a lone `error`, the
same override avoids a handwritten Go shim. `github.com/pkg/errors.Errorf`
otherwise imports as `Result Unit GoError` (a fallible operation), even
though it always constructs a non-nil stack-carrying error. `pkg/errors` is
in maintenance mode, so treat this as the recipe for projects that already
use it or explicitly choose stack-carrying errors — not as a recommendation
to add the dependency to every new project. Rebind it as never-nil and call
it with ordinary variadic syntax:

```gom skip
import go "github.com/pkg/errors"

extern go "github.com/pkg/errors" {
  fn Errorf (format: String) (args: List Go.Any) -> GoError
}

fn missing () -> GoError = errors.Errorf("missing %s: %d", "gist", 42)
```

The variadic parameter keeps the imported list shape in the extern
declaration; callers still write `errors.Errorf("...", a, b)`. `%+v`
prints the package's stack trace, and generated `//line` pragmas let the
frame point at the `.gom` source. Use `@extern` + handwritten Go only
when adapting behavior beyond this signature re-view.

Evaluator note: `gom test`/eval does not run the Go side, so an
extern-bound member still needs a stub — and the stub returns the
*declared* shape directly. For `Option`/`Result` overrides that
means a `Some`/`None`/`Ok`/`Err` variant value (`VCtor`), never a
raw pointer or `(T, error)` pair; eval has no conversion path for
extern result rewrites.

## @extern fn (hand-written Go body)

`@extern` on a `fn` declaration makes it signature-only — `= body`
is forbidden and every parameter plus the result needs an
annotation. Resolution, type checking, `.gomi` conformance, and
call-site output are identical to a normal `fn`; the declaration
just emits no code. The body is a hand-written Go function in the
generated package with the emitted name. That name follows normal
export rules: a `.gomi`-exported `fn map` is `func Map`, while an
unexported/package-main `fn hash_string` is `func hashString`.
A Gom `Unit` parameter is emitted as Go's empty struct parameter, so
`@extern fn protect (thunk: Unit -> Result T GoError) -> Result T GoError`
needs a backing shaped like `func protect(thunk func(struct{}) ...)`.
Name/signature drift is reported by `go build`/`go test`, not
Gom. Generated code includes an unused type witness for every
non-embed extern declaration, so even an otherwise unused backing is
checked. stdlib uses it to give the cons-built combinators buffer
loops (`stdlib/list/impl.go`). Not allowed in `.gomi`
(decisions/2026-11-18-cons-buffer-array-extern-impl.md).

## @extern let + //gom:embed

`@extern` on a `let` marks the binding Go-supplied: the Gom side
declares name and type, the generated file emits nothing for it,
and a hand-written Go `var` in the same package provides the value
(drift is caught by `go build`, same as `@extern fn`).

```gom
//gom:embed hello.txt
@extern let greeting : String

@extern let token : String   // supplied by a Go-side var
```

A `//gom:embed <patterns>` comment immediately above the decl
(same contiguous comment run — a blank line detaches it) emits
`//go:embed` + `var` instead; the type must be `String`,
`Go.Slice Byte`, or a named Go type such as `embed.FS` (E0512).
Named-type admissibility is nominal only — Gom cannot see the
underlying type, so an incompatible named type (e.g. `time.Time`)
passes check and fails at `go build`. Patterns follow Go's quoting
rules — `"a b.txt"` and `` `c d.txt` ``. `_ "embed"` is added
automatically; `import go _ "path"` also works as a general blank
import (decisions/2026-11-23-extern-let-embed.md).

An `@extern let` *without* `//gom:embed` emits no value
implementation, but generated code still includes an unused type
witness assigning the backing variable to the declared type. Missing
or drifting backing therefore fails `go build`/`go test` even when no
Gom caller references it. (An embed extern is different: the compiler
emits the backing `var` itself because `//go:embed` needs it.)

## nil and contract boundaries

- Go-side `nil` on `*T`/interface values panics on use, Go-style —
  Gom doesn't add null checks.
- A Gom ADT value received from Go holding `nil`/an invalid variant
  panics at `match` with a type-named message (`rt.InvalidVariant`).
- Top-level `[]T` parameters and results copy to/from `List` at the
  boundary; a `[]T` nested inside another type stays `Go.Slice T`
  (no copy). `Go.Slice` is the explicit no-copy mutable view —
  `Go.conv` between `List` and `Go.Slice` copies both ways like
  the implicit boundary, so only `Go.Slice`-to-`Go.Slice`
  forwarding shares backing. Read a `Go.Slice` in place with the
  `Go.Slice.<op>` members above.
- `Go.Map.entries m` snapshots a map as a `List (k, v)`; entry order is
  unspecified, like Go map iteration.
- Generated `.go` is a normal package: Go code calls Gom functions
  directly; ADTs surface as sealed interfaces (type-switch them);
  `Result` is a tagged struct via `Ok`/`Err`/`Tag()`/`Unwrap()`.
- At that generated API surface (Go calling Gom) the boundary places
  no copies: `list.List[A]` args and results share backing with the
  caller, and an exported `let` appears as a writable Go package `var`.
  The contract (spec §8.7) forbids Go from writing elements or
  rebinding — violations are undiagnosed, like OCaml's FFI posture.
