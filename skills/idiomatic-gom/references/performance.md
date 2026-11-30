# Generated-code performance

Gom's design goal for output is "readable, debuggable Go usable from
Go", not "fastest possible Go". In practice the generated shapes are
close to handwritten Go; this file lists where they differ, what was
measured, and how to check your own code.

**Rule zero: measure before changing a design for speed.** A sum type
that makes illegal states unrepresentable is worth more than a
nanosecond almost everywhere.

## Cost model (what the output looks like)

Check any of these yourself with `gom build` and reading the `.go`,
or `gom dump -phase=core file.gom` for the IR it came from.

| Gom | Generated Go | Cost note |
| --- | --- | --- |
| `fn add (a: Int) (b: Int) -> Int` | `func add(a, b int64) int64` | flat, not curried |
| `add 1 2` (saturated call) | `add(1, 2)` | direct call, inlinable by Go |
| `add 1` (partial) / passing `add` as a value | a `func` closure | closure creation; indirect call |
| a declared parameter of type `A -> B -> C` | flat calling convention | `f a` alone only builds a residual |
| `type S = \| A ... \| B ...` | interface + one struct per variant | constructing a variant into the interface may heap-allocate, as in Go |
| `match s { ... }` on a sum | type switch + `default: panic(rt.InvalidVariant(...))` | see the inline caveat below |
| `match xs { [] -> ...; [x, ..rest] -> ... }` self-recursion | `for` loop, `xs[1:]` re-slice | no copy, no stack growth |
| self tail call | `for` loop (`@tailrec` makes it mandatory) | |
| `List T` | immutable slice (`list.List[T]`) | cons/append copy: O(n) each |
| `Array T` | `[]T` | O(1) `set`, `Array.to_list` freezes without copying |
| `List` ↔ Go `[]T` at a call | copy | O(n) per crossing |
| `Option T` | generic sealed interface (`option.Option[T]`, `Option_Some`/`Option_None`) | same cost profile as a user sum type |
| `Result a e` | tagged generic struct (`result.Result[T, E]`) | a plain value; no interface boxing |
| one-field record | Go defined type (`type UserId int64`) | zero-cost wrapper |

## Measured caveats

From the Gom repository's `bench/` suite (local, `go1.27.1
linux/amd64`, `COUNT=3 BENCHTIME=0.2s`; relative numbers matter,
absolute numbers do not). See `bench/README.md` and the sketches
`docs/sketch/2026-11-29-wave63-lane-e-benchmark-baseline-verify.md`
and `docs/sketch/2026-11-30-wave65-lane-c-inline-boundary-verify.md`.

| Workload (generated vs handwritten) | Ratio | Notes |
| --- | ---: | --- |
| cons-building list recursion (`Allocation/8`, `/64`) | 1.02× | identical B/op and allocs/op |
| curried alias vs handwritten closure (`Dispatch`) | 1.09× | identical allocations |
| `match` type switch, called through a function value (`InlineBoundary/opaque`) | 1.00× | ~2.35 ns vs ~2.34 ns |
| same `match`, called directly (`InlineBoundary/direct`) | 1.74× | ~2.06 ns vs ~1.19 ns — handwritten inlines, generated does not |

Reading the inline result: `go test -gcflags=-m=2` reported the
generated 2-variant match function at inline cost 104 (budget 80)
and the handwritten one at 23. The type switch itself is as fast as
handwritten; what is lost is Go inlining the small function into
its caller. The suspected cause is the `rt.InvalidVariant` call in
the fallback arm, and reducing it is tracked work — **re-measure
before designing around it.**

Practical consequences:

- A tiny helper that only `match`es and returns a field may not be
  inlined today. This matters only in loops that run it hundreds of
  millions of times; it does not justify replacing sum types with
  integer tags.
- Direct calls beat calls through function values for both Gom and
  Go. In a hot loop, prefer calling a named `fn` over a partial
  application stored in a variable.

## Allocation and complexity traps

These are algorithmic, not micro-level, and matter more:

- **`List.append` accumulation is O(n²).** A fold that appends one
  element per step, or mutual recursion that conses, rebuilds the
  list each time. A self-recursive `match`-cons function is
  compiled to a buffer loop and is fine.
- **Build big lists in an `Array`, then freeze:**

```gom
package main

fn squares (n: Int) -> List Int = {
  let buf = Array.make n 0
  for i in List.range 0 n { Array.set buf i (i * i) }
  Array.to_list buf            // zero-copy freeze: do not write buf afterwards
}
```

- **Repeated `List` ↔ `[]T` crossings** copy each time. If a large
  slice goes back and forth between Go calls, keep it as `Go.Slice`
  in the shell and convert once.
- **`Go.Any` / `any` parameters box** Gom values (`fmt.Println` of a
  record, for example). Irrelevant for logging; avoid in hot paths.

## How to measure your own code

1. `gom build` the package; it is now a normal Go package.
2. Write a `_test.go` benchmark in Go against the generated
   functions (or a handwritten mirror for comparison).
3. `go test -run '^$' -bench . -benchmem -count 5` for time and
   allocations; compare medians on the same machine.
4. `go test -run '^$' -bench . -gcflags=-m=2 2>&1 | grep <func>` to
   see inlining decisions and escapes.
5. If one function really needs a Go shape, give it an `@extern fn`
   signature and write the body by hand in Go — the rest of the code
   stays Gom and type-checked against that signature.
