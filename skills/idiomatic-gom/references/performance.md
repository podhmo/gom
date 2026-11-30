# Generated-code performance

Gom's design goal for output is readable, debuggable Go usable from
Go. It is not fastest-possible Go. Some generated shapes are close to
handwritten Go, but the measurements are workload-specific. This file
lists where they differ, what was measured, and how to check your own
code.

Measure before changing a design for speed. A sum type that makes
illegal states unrepresentable is usually worth more than a nanosecond
in an unmeasured path.

## Cost model: generated output

Check any of these yourself by running `gom build` and reading the
`.go`, or by running `gom dump -phase=core file.gom` for the IR it came
from.

| Gom | Generated Go | Cost note |
| --- | --- | --- |
| `fn add (a: Int) (b: Int) -> Int` | `func add(a, b int64) int64` | flat, not curried |
| `add 1 2` (saturated call) | `add(1, 2)` | direct call, inlinable by Go |
| `add 1` (partial) / passing `add` as a value | a `func` closure | closure creation; indirect call |
| a declared parameter of type `A -> B -> C` | flat calling convention | `f a` alone delays the call and returns a residual closure |
| `type S = \| A ... \| B ...` | interface + one struct per variant | constructing a variant into the interface may heap-allocate, as in Go |
| `match s { ... }` on a sum | type switch + `default: panic(rt.InvalidVariant(...))` | see the inline caveat below |
| recognized `match xs { [] -> ...; [x, ..rest] -> ... }` self-recursion | `for` loop, `xs[1:]` re-slice | no copy, no stack growth |
| self tail call | `for` loop (`@tailrec` makes it mandatory) | |
| `List T` | immutable slice (`list.List[T]`) | cons/append copy: O(n) each |
| `Array T` | `[]T` | O(1) `set`, `Array.to_list` freezes without copying |
| `List` ↔ Go `[]T` at a call | copy | O(n) per crossing |
| `Option T` | generic sealed interface (`option.Option[T]`, `Option_Some`/`Option_None`) | same cost profile as a user sum type |
| `Result a e` | tagged generic struct (`result.Result[T, E]`) | a plain value; no interface boxing |
| one-field record | Go defined type (`type UserId int64`) | zero-cost wrapper |

## Measured caveats

These numbers come from the Gom repository's local `bench/` suite
with `go1.27.1 linux/amd64`. The baseline allocation and dispatch runs
used `COUNT=3 BENCHTIME=0.2s`; the wave66 inline-boundary comparison
used `COUNT=5 BENCHTIME=0.2s`. Treat the ratios as relative evidence,
not portable absolute costs. See
`bench/README.md` and the sketches
`docs/sketch/2026-11-29-wave63-lane-e-benchmark-baseline-verify.md`,
`docs/sketch/2026-11-30-wave65-lane-c-inline-boundary-verify.md`, and
`docs/sketch/2026-11-30-wave66-lane-a-invalid-inline-verify.md`.

| Workload (generated vs handwritten) | Ratio | Notes |
| --- | ---: | --- |
| cons-building list recursion (`Allocation/8`, `/64`) | 1.02× | identical B/op and allocs/op |
| curried alias vs handwritten closure (`Dispatch`) | 1.09× | identical allocations |
| `match` type switch, called through a function value after lazy invalid-variant errors (`InlineBoundary/opaque`) | 0.99× | neither side relies on inlining |
| same `match`, called directly after lazy invalid-variant errors (`InlineBoundary/direct`) | 1.04× | before the fix: 1.69× |

Before wave66 lane A, `go test -gcflags=-m=2` reported inline cost 104
for the generated two-variant match function, above the budget of 80,
and cost 23 for the handwritten one. The type switch was not the cause.
The cold fallback arm eagerly constructed the `fmt.Errorf` payload.
Making `rt.InvalidVariant` lazy lowered the same function to cost 54 and
made direct-call performance approximately handwritten in that
benchmark. Payload extraction still leaves generated cost above the
handwritten 23. Re-measure before designing around any particular
number.

Practical consequences:

- A tiny helper that only matches and returns a field can still use
  more inline budget than handwritten Go because of payload extraction,
  even after the invalid-variant fix. This matters only in measured hot
  loops. It does not justify replacing sum types with integer tags.
- Direct calls can be cheaper than calls through function values for both
  Gom and Go. In a hot loop, prefer calling a named `fn` over a partial
  application stored in a variable.

## Allocation and complexity traps

These effects are algorithmic. As inputs grow, they often matter more
than call-shape effects:

- `List.append` accumulation is O(n²). A fold that appends one
  element per step rebuilds the list each time. Mutual recursion that
  accumulates through `List.append` has the same cost. The compiler
  recognizes a narrow self-recursive `match`-cons shape and compiles it
  to a buffer loop. That recognized shape does not have this quadratic
  cost, but shapes outside the recognized pattern remain ordinary
  recursion.
- Build big lists in an `Array`, then freeze:

```gom
package main

fn squares (n: Int) -> List Int = {
  let buf = Array.make n 0
  for i in List.range 0 n { Array.set buf i (i * i) }
  Array.to_list buf            // zero-copy freeze: do not write buf afterwards
}
```

- Repeated `List` ↔ `[]T` crossings copy the outer container each
  time. If a large slice goes back and forth between Go calls, keep it
  as `Go.Slice` in the shell and convert once.
- `Go.Any` and `any` parameters box Gom values. For example,
  passing a record to `fmt.Println` boxes it. This is usually irrelevant
  for logging, but avoid it in hot paths.

## How to measure your own code

1. `gom build` the package; it is now a normal Go package.
2. Write a `_test.go` benchmark in Go against the generated functions.
   Add a handwritten mirror when a comparison is needed.
3. `go test -run '^$' -bench . -benchmem -count 5` for time and
   allocations; compare medians on the same machine.
4. `go test -run '^$' -bench . -gcflags=-m=2 2>&1 | grep <func>` to
   see inlining decisions and escapes.
5. If one function really needs a handwritten Go shape, give it an
   `@extern fn` signature and write the body by hand in Go. The rest of
   the code stays in Gom and is type-checked against that signature.
