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

These numbers were measured in the compiler repository's generated-code
benchmark suite with `go1.27.1 linux/amd64`. The baseline allocation and
dispatch runs used `COUNT=3 BENCHTIME=0.2s`; the inline-boundary
comparison used `COUNT=5 BENCHTIME=0.2s`. Treat the ratios as relative
evidence, not portable absolute costs.

| Workload (generated vs handwritten) | Ratio | Notes |
| --- | ---: | --- |
| cons-building list recursion (`Allocation/8`, `/64`) | 1.02× | identical B/op and allocs/op |
| curried alias vs handwritten closure (`Dispatch`) | 1.09× | identical allocations |
| `match` type switch, called through a function value after lazy invalid-variant errors (`InlineBoundary/opaque`) | 0.99× | neither side relies on inlining |
| same `match`, called directly after lazy invalid-variant errors (`InlineBoundary/direct`) | 1.04× | before the fix: 1.69× |

With eager invalid-variant formatting, `go test -gcflags=-m=2` reported
inline cost 104 for the generated two-variant match function, above the
budget of 80, and cost 23 for the handwritten one. The type switch was
not the cause. The cold fallback arm eagerly constructed the
`fmt.Errorf` payload. Making `rt.InvalidVariant` lazy lowered the same
function to cost 54 and made direct-call performance approximately
handwritten in that benchmark. Payload extraction still leaves generated
cost above the handwritten 23. Measure the target before designing
around any particular number.

Practical consequences:

- A tiny helper that only matches and returns a field can still use
  more inline budget than handwritten Go because of payload extraction,
  even after the invalid-variant fix. This matters only in measured hot
  loops. It does not justify replacing sum types with integer tags.
- Direct calls can be cheaper than calls through function values for both
  Gom and Go. In a hot loop, prefer calling a named `fn` over a partial
  application stored in a variable.


## Witness records and parser-internal trees

Use a witness tree when a parser or analyzer otherwise decodes the finished
AST again only to recover a shape it already knew while constructing the
node. Keep the witness specific to the decision it serves. For recursive
children, use explicit indirection such as `Ptr T`; a closed sum type plus
`Ptr` is enough to represent the tree without making every node mutable.
Do not widen one witness into a general expression tree: each added field
increases record width and constructor/copy cost, and reuse for unrelated
heuristics couples decisions that should evolve separately.

Project expensive positions lazily or incrementally. The generated-code
benchmark `BenchmarkWitnessProjection` builds a deep binary-node chain with
witness widths of 1/4/8 integer fields. In the measured lazy shape, each
node reads the child root position already stored in its witness. In the
eager shape, construction recomputes the root position by walking the left
chain. On `go1.27.1 linux/amd64` (`COUNT=5 BENCHTIME=0.1s`, medians):

| depth / width | lazy | eager | allocation bytes |
| --- | ---: | ---: | ---: |
| 8 / 1 field | 219 ns | 260 ns | 320 B |
| 8 / 4 fields | 399 ns | 491 ns | 544 B |
| 8 / 8 fields | 410 ns | 402 ns | 832 B |
| 32 / 1 field | 986 ns | 1,895 ns | 1,280 B |
| 32 / 4 fields | 1,134 ns | 2,249 ns | 2,080 B |
| 32 / 8 fields | 3,273 ns | 10,379 ns | 3,136 B |
| 128 / 1 field | 3,991 ns | 27,467 ns | 5,120 B |
| 128 / 4 fields | 4,356 ns | 25,762 ns | 8,224 B |
| 128 / 8 fields | 6,044 ns | 27,350 ns | 12,352 B |

Allocation counts are almost identical between lazy and eager; allocation
bytes grow with witness width. Time at depth 8 is noise-dominated, depth
32 already shows the eager walk, and depth 128 makes it dominate even
though the allocation profile is unchanged. The one-field case is a Gom
zero-cost wrapper rather than a struct record, so use the 4/8-field rows
for record-width scaling.

Practical pattern:

- store the small amount of shape needed by the heuristic in the node or
  witness when construction already knows it;
- if a diagnostic needs a derived position only on a rare path, compute it
  there instead of eagerly for every node;
- centralize wide witness construction in one helper so adding a field
  produces compile errors at every construction site rather than silent
  drift.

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
  for i in List.range 0 ~hi: n { Array.set buf i (i * i) }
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
