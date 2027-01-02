# Choosing the Go boundary

The mechanics of each tool are in
[`gom-agent-guide` → go-interop](../../gom-agent-guide/references/go-interop.md).
This file explains which tool to reach for and where to put it.

## Layering

```text
   Go callers  ──►  .gomi surface (Go-facing API)
                         │
                   domain core (pure Gom: sums, records, Option, Result)
                         │
                   shell files (import go / extern go / @extern)
                         │
                   Go libraries, OS, network
```

- Keep `import go` in a few shell files of the package. Files in one
  directory share scope, so a separate `io.gom` costs nothing.
- Shell functions take and return Gom types. They convert `(v, ok)` and
  nil into `Option`, convert `error` into a domain error, keep `GoError`
  when the caller only logs, and convert `[]T` into `List`.
- The domain core should not mention `Ptr`, `Go.Slice`, `Go.Map`,
  `Go.Any`, `GoError`, or Go named types unless the domain value is the
  Go value itself. A `time.Duration` field is acceptable because it is a
  value type with no nil.

## Tool ladder, lightest first

1. Plain `import go`. The default mapping already turns
   `(T, error)` into `Result T GoError` and `(T, bool)` into
   `(T, Bool)`. Use it unchanged when that mapping states the contract.
2. `extern go` override. Use this when the default mapping is
   honest but not precise. It can state `(T, bool)` as `Option T`, a
   nil-able `*T` as `Option (Ptr T)`, a lone error value as
   `Option GoError`, or a guaranteed non-nil error as `GoError`. It can
   also add labels to a confusing parameter order. The compiler checks
   the override against the raw Go signature and reports E0509 on a
   mismatch, so the contract is written once without giving up checking.
3. `@extern fn`. Put the signature in Gom and write the body in Go
   in the generated package. Use it when Gom cannot express the Go side,
   such as unsupported types, func types outside the supported `Go.FuncN`
   shape, generic constraints with methods, or `unsafe`. It is also
   appropriate when a benchmark shows that a hot path needs a handwritten
   Go shape. `gom check` still checks the Gom-side signature, while
   `go build` and `go test` check the Go body. Keep these functions few
   and small. `gom test` compiles the package and runs `go test`, so it
   exercises the Go backing. Platform-specific implementations are
   also a canonical use: put one `@extern fn` signature in Gom and
   write the bodies in hand-written `*_linux.go` / `*_windows.go`
   files of the same package. Build constraints belong to the Go
   files; the Go toolchain checks platform coverage at `go build`
   time, and Gom never interprets them.
4. `@method` on a record. Use this when a Go API wants your value
   as an interface. The receiver must be a record of the same package,
   generic records are unsupported, and `@extern` cannot be combined
   with it. Violations are E0420. `@method` on a one-field record
   whose Go emission is a defined type with an interface underlying
   type is rejected at check time. A foreign abstract underlying is
   rejected too because even the implementation compile cannot prove
   that the hidden type is not an interface. Use a multi-field record
   wrapper there — a real second field when one exists, otherwise a
   documented marker field.

```gom
package main

type NotFound = { key: String }

// NotFound now satisfies Go's `error` interface.
@method fn (e: NotFound) error () -> String = "not found: ${e.key}"

// …so it can leave the domain as a GoError without losing its type
// (Go callers can `errors.As` it back into a NotFound).
fn as_go (e: NotFound) -> GoError = e
```

## Data crossing the boundary

| Value | Gom → Go call | Go → Gom result | Advice |
| --- | --- | --- | --- |
| `List T` ↔ `[]T` (top-level param/result) | copied | copied | fine for small/medium data; for large or hot data keep a `Go.Slice` |
| `Go.Slice T` | shared | shared | the explicit no-copy, Go-owned view; read with `Go.Slice.*`, mutate on the Go side |
| `[]T` nested in another type | — | `Go.Slice T`, shared | convert with `Go.Slice.to_list` when it enters the domain |
| `Go.Map K V` | shared | shared | read with `Go.Map.get` (→ `Option`); keep it in the shell |
| records / sums | by value (Go struct / interface) | by value | Go sees sealed interfaces; see below |

Because the outer slice is copied, an in-place Go call such as
`sort.Strings xs` has no visible effect on a `List`; the compiler warns
W0501. Use the returning form or sort a `Go.Slice`. If you own the Go
callee and it merely stores or reads the slice without in-place mutation,
declare `//gom:slice-nonmutating <param>` in its doc comment; do not use
that contract to hide a callee whose mutation the caller is meant to observe.
The directive counts only in files selected by `go list` for the compile,
so build-tag-inactive files do not apply it.

## Designing a Gom package that Go calls

When the package is consumed from Go, the `.gomi` is also a Go API.
Spec 8.7 defines what Go sees:

- Sum types are sealed interfaces with one struct per variant. Go
  type switches on them receive no exhaustiveness checking, so every new
  variant can change behavior without a compile error in Go callers.
  Keep Go-facing sums small and stable, or expose functions such as
  `describe` and `is_ready` instead of the sum itself.
- `Result a e` is a struct with `Ok` and `Err` constructors plus
  `Tag()` and `Unwrap()`. Go APIs conventionally expose failure as
  `(T, error)`. Provide that shape through an `@method` returning
  `Result T GoError` or through an exported function shaped for Go.
- One-field records are Go defined types, so Go can write
  `UserId(7)` or convert back with `int64(u)`. Multi-field records are
  structs with exported fields.
- `List` arguments and results share backing with the Go caller. An
  exported `let` is a writable package `var`. Go must not write either
  one, but the compiler does not diagnose such writes. State the
  read-only contract in the `///` doc comment.
- An abstract type is `type T` alone in the `.gomi`. It is the best way
  to keep *Gom* callers from constructing invalid values. Abstract sum
  variant structs and unlisted types are package-private in generated Go,
  but abstraction is not general Go ABI hiding: a public abstract record
  still has exported fields or, for a one-field record, a convertible
  defined type, and an exported `let` remains a writable Go `var`. When
  Go callers must not bypass smart constructors, place the generated
  implementation package behind `internal/`, exposing a small facade or
  sealed Go adapter as needed, instead of treating `.gomi` as a complete
  Go visibility mechanism.
- A nil sum value passed in from Go panics at `match` through
  `rt.InvalidVariant` with the type name. The contract violation is
  reported loudly instead of passing silently.

## Errors across the edge

- Inside the domain, use error sums matched by variant.
- At a Go call, apply `Result.map_err` once at the call site.
- When an error leaves for Go, use a record with
  `@method ... error () -> String` or a `GoError` built with
  `errors.New` or `fmt.Errorf`. Use `%w` when the `errors.Is` and
  `errors.As` chain must be preserved.
- `|?>` step frames are `*rt.StepError` values and provide useful log
  context. Read `.Step` through `errors.As` when it is needed as data.
  Do not parse error strings to decide control flow.

- If the automatic `|?>` wording is not what a consumer should see, choose
  the boundary deliberately: read `Step` plus the wrapped error through
  `errors.As` and render your own text; attach your own frame with
  `rt.StepErr` through `Result.map_err` (declare its result as never-nil
  `GoError`); or avoid `|?>` for that operation and use `try` + `match`.
  There is no pipe syntax or directive for custom wording.

## Scope cleanup at resource boundaries

`Scope.run_result` and `Scope.defer_err` join cleanup failures only as
`GoError`. Keep domain error types outside that join: map the final result
with `Result.map_err`, or convert a cleanup callback's domain error into
`GoError` before registering it.

When acquisition and registration recur together, write a small project
helper instead of weakening the scope rules: open the resource, immediately
register its close with `Scope.defer`, then return the resource to the scoped
body. The helper can accept the scope handle because `Scope` values may flow
through non-escaping calls. Do not store the handle or pass it to Go,
goroutines, or task spawns; those escapes are type errors.
