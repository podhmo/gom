# Choosing the Go boundary

The mechanics of each tool are in
[`gom-agent-guide` → go-interop](../../gom-agent-guide/references/go-interop.md).
This file is about **which** tool to reach for and where to put it.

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

- Keep `import go` in a few shell files of the package (files in one
  directory share scope, so a separate `io.gom` costs nothing).
- Shell functions take and return **Gom types**: they convert
  `(v, ok)`/nil into `Option`, `error` into a domain error (or keep
  `GoError` if the caller only logs), `[]T` into `List`.
- The domain core should not mention `Ptr`, `Go.Slice`, `Go.Map`,
  `Go.Any`, `GoError`, or Go named types unless the domain *is* the
  Go value (e.g. a `time.Duration` field is fine — it is a value
  type with no nil).

## Tool ladder (lightest first)

1. **Plain `import go`.** The default mapping already turns
   `(T, error)` into `Result T GoError` and `(T, bool)` into
   `(T, Bool)`. Use it as-is when that is the truth.
2. **`extern go` override.** When the default mapping is honest but
   not *precise*: `(T, bool)` → `Option T`, `*T` that may be nil →
   `Option (Ptr T)`, a lone `error` that is a value → `Option
   GoError`, an `error` that is guaranteed non-nil → `GoError`, or to
   add labels to a confusing parameter order. The compiler checks the
   override against the raw Go signature (E0509), so it is a cheap,
   safe way to write the contract down once.
3. **`@extern fn`.** Signature in Gom, body hand-written in Go in the
   generated package. Use it when Gom cannot express the Go side
   (unsupported types, arity > 3, generic constraints with methods,
   `unsafe`) or when a benchmark shows a hot path needs a Go shape.
   Drift is caught by `go build`/`go test`, not by `gom check`; keep
   these few and small. `gom test`'s evaluator cannot run the Go
   body, so test them through `go test`.
4. **`@method` on a record.** When a Go API wants your value as an
   interface. Only records of the same package, no generics, no
   `@extern` (E0420).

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

The copy means an in-place Go call (`sort.Strings xs`) on a `List`
has no visible effect; the compiler warns W0501. Either use the
returning form, or sort a `Go.Slice`.

## Designing a Gom package that Go calls

When the package is consumed from Go, the `.gomi` is a Go API too.
What Go sees (spec 8.7):

- Sum types are sealed interfaces with one struct per variant. Go
  type-switches on them **without exhaustiveness checking** — every
  new variant is a silent behavior change for Go callers. Keep Go-
  facing sums small and stable, or expose functions (`describe`,
  `is_ready`) instead of the sum itself.
- `Result a e` is a struct with `Ok`/`Err` constructors and
  `Tag()`/`Unwrap()`. Go callers usually prefer `(T, error)`: provide
  it through an `@method` returning `Result T GoError`, or an
  exported function shaped for Go.
- One-field records are Go defined types (`UserId(7)`, `int64(u)`) —
  pleasant for Go. Multi-field records are structs with exported
  fields.
- `List` arguments/results share backing with the Go caller and an
  exported `let` is a writable package `var`. Go must not write
  either; this is undiagnosed. Say so in the `///` doc comment.
- Abstract types (`type T` alone in the `.gomi`) are the best way to
  keep Go callers from constructing invalid values.
- A nil sum value passed in from Go panics at `match`
  (`rt.InvalidVariant`, with the type name) — the contract violation
  is loud, not silent.

## Errors across the edge

- Inside: domain error sums, matched by variant.
- At a Go call: `Result.map_err` once, right where the call is.
- Leaving to Go: a record with `@method ... error () -> String`, or
  `GoError` built with `errors.New` / `fmt.Errorf` (with `%w` to keep
  `errors.Is`/`As` chains).
- `|?>` step frames (`*rt.StepError`) are useful context in logs;
  read `.Step` via `errors.As` if you need it as data. Do not parse
  error *strings* to decide control flow.
