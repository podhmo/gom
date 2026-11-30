---
name: idiomatic-gom
description: Use when designing, reviewing, or refactoring Gom application code — choosing domain representations, error and nil boundaries, Go interop ownership, mutation/concurrency structure, or performance trade-offs. Complements gom-agent-guide, which is the syntax and toolchain reference.
---

# Idiomatic Gom

This is the **design judgment** skill. Read
[`gom-agent-guide`](../gom-agent-guide/SKILL.md) first for syntax and
toolchain facts; do not use this file as a language reference.

Gom is not "Go with ML spelling". Its leverage comes from moving domain
facts into types, validating once at boundaries, and letting exhaustive
`match` expose every place affected by a design change. Idiomatic code
therefore looks different from both typical Go and typical OCaml. In a
larger Go service, Gom fits the component that owns decisions over a
closed set of states or outcomes; framework lifecycle and resources can
remain in Go.

## When Gom is worth writing

Choose Gom when the compiler can carry a discipline Go leaves to
convention:

| In typical Go | In Gom |
| --- | --- |
| mutually exclusive states are booleans, tags, or sentinel values | constructors in a sum type |
| adding a state requires remembering every `switch` | exhaustive `match` reports the missing decision sites |
| nil can mean absence, zero value, or an implementation leak | `Option` is the domain meaning; nil is quarantined at Go boundaries |
| validation is repeated because nothing proves it happened | a narrower type proves validation happened |
| error handling is hidden behind sentinel values or panics | expected failure is explicit `Result` data flow |

Gom is usually the wrong tool when the program is only a thin mutable
wrapper around a Go API, when a measured hot loop needs hand-controlled
Go representation, or when the artifact must be maintained directly as
idiomatic Go by people who do not use Gom. Generated Go is consumable
and debuggable, but it is not a hand-written Go API design surface.

## The core shape

Prefer this pipeline:

1. **Represent** the domain as precise types.
2. **Validate** input at the boundary and construct those types once.
3. **Transform** immutable values in the core.
4. **Run effects** at the edges through explicit Go interop.
5. **Handle expected failure** as `Result`; reserve panic for contract
   violations and programmer errors.

If a design cannot answer "where is this value validated?" or "which
variant represents this state?", it is not yet a Gom design.

## Model alternatives as sum types

Use a sum type when values are mutually exclusive alternatives: command
verbs, protocol states, outcomes, errors the caller can react to, or a
state machine. Use a record when all fields coexist. Do not encode
alternatives as booleans, sentinel strings, integer constants, or a
record full of mutually exclusive `Option` fields.

```gom
package main

import go "fmt"

type Command =
  | Help
  | Check Options

type Options = { files: List String, concurrency: Int }

fn describe (cmd: Command) -> String = match cmd {
  Help -> "help"
  Check opts -> "check ${List.length opts.files} file(s)"
}

fn main () -> Unit = {
  ignore fmt.Println (describe (Check { files = ["a.txt"], concurrency = 4 }))
  ()
}
```

Exhaustive `match` is a refactoring tool. When a new variant is added,
explicit constructor arms make the compiler enumerate the places that
must make a decision. A wildcard arm is sometimes right for infinite
scalar domains or genuinely irrelevant cases, but it gives up that
variant-driven reminder for future alternatives.

This is compile-checked behavior, not just a style preference. If
`Done` exists but no arm handles it, the checker reports E0301:

```gom fail=E0301
package main

type State =
  | Idle
  | Running Int
  | Done

fn label (state: State) -> String = match state {
  Idle -> "idle"
  Running n -> "running"
}
```

When several constructors really share one decision, use an or-pattern
rather than a wildcard so a future constructor still has to be considered:

```gom
package main

type Delivery =
  | Pending
  | Shipped String
  | Delivered String
  | Canceled

fn is_open (delivery: Delivery) -> Bool = match delivery {
  Pending | Shipped _ -> true
  Delivered _ | Canceled -> false
}
```

Guards are conditions, not coverage. If the guard is really a state
distinction, prefer moving that distinction into the type.

Transparency is itself a boundary decision. Export a transparent sum
when each consumer should make its own variant decision and future
variant additions should become E0301 at every consumer `match`. Export
an abstract type plus constructors/observers when the package must own
the representation invariant or centralize the state decisions. Do not
make every sum transparent merely because matching is convenient inside
the implementation package.

## Use records for products and newtypes

A record is the Cartesian product of facts that belong together. Give
meaningful field names and keep the record narrow. When a scalar has a
domain meaning — user id, port, timeout, path — a one-field record is a
newtype-like defined type in generated Go. It prevents accidentally
passing the wrong integer without adding notation at use sites.

Do not create a record merely because every language object "needs a
struct". Small tuples are fine for short-lived local groupings; promote
them to records when names carry meaning or the value crosses a package
boundary.

## Absence is `Option`, not a sentinel

Inside Gom, represent absence as `Option a`. Empty strings, zero,
`-1`, empty lists, and nil are not interchangeable with "absent".

```gom
package main

type RawArgs = { pattern: Option String }

fn require_pattern (args: RawArgs) -> Result String String = match args.pattern {
  Some pattern -> Ok pattern
  None -> Err "pattern is required"
}
```

This matters most at input parsing: an empty string can be a real
value, while `None` means the flag was absent. Keep that distinction
until validation has enough context to reject or default it.

`nil` is a Go-boundary concept. Values declared by Gom do not have nil
as a domain value. Nil enters through Go-shaped types: `Ptr`,
`Go.Slice`, `Go.Map`, `Chan`, `Go.Any`, `GoError`, Go interfaces, and
Go function types. Keep it out of domain code; convert or reject it at
the boundary.

Use the shape of the Go contract to choose the conversion:

| Go shape | Gom boundary |
| --- | --- |
| `(T, bool)` | declare `-> Option T` through `extern go` |
| `*T` that may be nil | declare `-> Option (Ptr T)` through `extern go` |
| a `Ptr T` already in hand | `Ptr.to_option` when copying the pointee is right; `Ptr.is_nil` when identity/shared mutation matters |
| map/slice lookup | use `Go.Map.get` / `Go.Slice.get`, both already return `Option` |
| `Go.Any` extraction | use `Go.try_as x : Option T` |
| lone `error` | default `Result Unit GoError`; `-> GoError` is a never-nil claim checked by panic at the boundary |
| deliberate nil for Go interop | `Go.nil ()` only at the interop edge, never as a domain sentinel |

For example, `flag.Lookup` returns `*flag.Flag`; the boundary can state
the nil-aware contract once:

```gom
package main

import go "flag"

extern go "flag" {
  fn Lookup (name: String) -> Option (Ptr Flag)
}

fn lookup (name: String) -> Option (Ptr flag.Flag) = flag.Lookup(name)
```

Choose the nil test before boxing into a Go interface. A typed nil such
as a nil pointer stored in `io.Reader` makes the interface itself
non-nil, so a later `x == nil` check cannot recover the original fact.
When you control the Go producer, test before assigning to the
interface. When an external API can return typed nil, follow that
API's contract and normalize it in a thin Go adapter before the value
enters Gom.

`Ptr.to_option` and `Ptr.is_nil` are not interchangeable:

```gom
package main

fn read_copy (p: Ptr Int) -> Option Int = Ptr.to_option p

fn has_pointee (p: Ptr Int) -> Bool = if Ptr.is_nil p { false } else { true }
```

`read_copy` copies the pointee into the `Option`, so use it for
read-side extraction. `has_pointee` keeps the pointer identity and is
the right shape when later mutation or sharing matters.

## Errors are data flow, not hidden control flow

Use `Result` for expected failure. Use `try` when the function's own
contract already returns the same error type; use `|?>` when the step
chain reads better as a pipeline. Choose the error type by who must
react:

- `String` when the only consumer is a human-facing CLI message.
- A sum type when callers distinguish cases programmatically.
- `GoError` when the Go cause must remain inspectable across interop.

Do not flatten every error to `String` deep in the program. Preserve
structure while decisions still depend on it; render text at the user
boundary. Conversely, do not leak `GoError` through a domain API merely
because the implementation happened to call Go.

`panic` is for broken representation contracts, impossible states, and
programmer errors. Invalid values entering through Go are contract
violations. Do not add defensive runtime branches for states Gom types
already make impossible.

## Validate once, then trust the type

Parsing and validation should produce a narrower type. After that, the
core should not re-check the same fact.

A good pattern is raw input → validated domain input → command/state:

```gomi
package limits

// Only the operations are public. Callers cannot write `{ value = -5 }`
// because the representation is abstract outside this package.
type Limit

fn parse_limit (text: String) -> Result Limit String
fn limit_value (limit: Limit) -> Int
```

The implementation can use a one-field record internally, but the
abstract `.gomi` declaration makes the validation constructor the only
public way to create the type:

```gom
package main

import go "strconv"

type RawLimit = { text: Option String }
type Limit = { value: Int }

fn positive_int (s: String) -> Result Int String = match strconv.Atoi s {
  Ok n -> if n >= 1 { Ok n } else { Err "limit must be >= 1" }
  Err _ -> Err "limit expects an integer"
}

fn parse_limit (text: String) -> Result Limit String =
  Result.map (fn n -> { value = n }) (positive_int text)

fn validate_limit (raw: RawLimit) -> Result (Option Limit) String = match raw.text {
  None -> Ok None
  Some text -> Result.map (fn limit -> Some limit) (parse_limit text)
}
```

The exact constructors are less important than the direction: once a
`Limit` exists, functions accepting `Limit` do not parse or range-check
it again. If validation is expensive or easy to forget, make the type
boundary explicit. Use abstract package interfaces for invariants that
must be impossible to bypass; a transparent one-field record only
documents the invariant and does not enforce it.

## Put Go interop at ownership boundaries

Direct `import go` is a feature, not a failure of abstraction. The
design question is where Go values are allowed to live and which tool
states the contract. Prefer the lightest tool that tells the truth:

1. **Plain `import go`** — use the default mapping when `(T, error)`
   and `(T, Bool)` really are the contract.
2. **`extern go`** — refine a Go function signature once: `(T, bool)`
   as `Option T`, nil-able `*T` as `Option (Ptr T)`, a lone error as
   `GoError`/`Option GoError`, or clearer labels. The compiler checks
   the declared shape against the raw Go signature (E0509).
3. **`@extern fn`** — put only the signature in Gom and write a small
   Go body when Gom cannot express the shape or a measured hot path
   needs handwritten Go.
4. **`@method`** — make a Gom record satisfy a Go interface when a Go
   API requires one.
5. **`.gomi`** — design what other packages, including handwritten Go
   callers, are allowed to see and construct.

Use a thin boundary when Go objects are mutable, resource-owning, or
callback-driven:

- construct the Go object close to its use;
- copy or convert data into Gom values before it enters the core, while
  remembering that conversion copies only the outer container — for
  example, the inner slices of `List (Go.Slice T)` still share Go
  storage unless converted too;
- do not share mutable `Ptr`, `Go.Map`, slices, or client objects
  across goroutines unless Go documents that sharing is safe;
- convert Go's `(T, error)` to `Result` immediately and use `try` or
  `|?>` at the operation boundary.

In the other direction, generated Gom APIs do not magically defend Go
callers: a `List` shares its backing with Go, an exported `let` is a
writable Go `var`, Go type switches over exported sums are not checked
for exhaustiveness, and a nil sum value panics as `rt.InvalidVariant`.
Publish operations or abstract types when those facts would make the
Go-facing contract unclear.

Direct interop is fine for small scripts and CLI edges. A separate
adapter package earns its cost when the same external object crosses
several features or when its lifecycle/invariants are non-local. For
the detailed tool ladder, copy/sharing table, and Go-facing API
caveats, read [references/go-boundary.md](references/go-boundary.md).

## Immutability first; mutation has a scope

Gom values are immutable by default. Shadow a variable rather than
reassigning it. Use mutable representations only when the scope of
mutation is clear:

- `Array` for linear construction, then freeze with `Array.to_list`.
- `Ref` for a local mutable cell.
- `Ptr` for interoperating with Go objects whose construction or API is
  mutable.
- channels for ownership transfer between goroutines, not as a way to
  make shared mutable state feel safe.

A useful review question is: "Who may mutate this, and when does that
permission end?" If the answer is unclear, the boundary is wrong.

## Design concurrency around ownership

Gom's channels and `Task` do not remove Go's data-race rules. Prefer
sending immutable values or transferring ownership clearly. If a worker
constructs a Go client or buffer, keep that object inside the worker.
When results must be ordered, carry an index or key through the work
item rather than relying on goroutine scheduling.

Panic observers are observability, not recovery. They report structured
panic information; the original panic still propagates. Do not use them
as a replacement for `Result`.

## Performance: measure generated code, do not guess

Generated Go is meant to be readable and interoperable, not magically
zero-cost. Saturated calls to top-level functions are flat direct Go
calls; currying costs something when a partial application or function
value is stored or passed, not when `add 1 2` is simply called. Sum
types are interfaces with per-variant structs, while `Result` is a
tagged struct.

Measured caveats from the repository's local `bench/` suite
(2026-11-30, relative numbers only): allocation-heavy list construction
matched handwritten Go at 1.02×, curried alias dispatch was 1.09×, and
after lazy invalid-variant errors the small `match` inline-boundary
benchmark was 1.04× direct / 0.99× opaque. Before that fix the direct
case was 1.69× because the cold fallback eagerly formatted the panic
payload. Payload extraction still adds inline cost, so treat these as
dated measurements and re-run the benchmark before designing around
them.

Algorithmic traps matter more:

- building through repeated `List.append` is O(n²); accumulate in
  `Array` and freeze with `Array.to_list` for large/hot builds;
- self-recursive `match`-cons compiles to a loop and `[x, ..rest]`
  re-slices rather than copying;
- every `List` ↔ Go `[]T` crossing copies the outer list/slice;
- nested slices are not deep-copied merely because the outer container
  was converted.

Measure with `go test -run '^$' -bench . -benchmem -count 5`, include
the conversions paid by the production call site, and inspect
inlining/escapes with `-gcflags=-m=2`. If one measured hot path
truly needs a handwritten Go shape, use `@extern fn` for that function
rather than distorting the domain model. See
[references/performance.md](references/performance.md) for the cost
model, benchmark details, and measurement recipe.

## Decision checklist

When designing or reviewing Gom code, ask:

1. Which facts are alternatives? Are they constructors rather than
   booleans/sentinels?
2. Which facts coexist? Are they one record with meaningful fields?
3. Where is input validated, and what narrower type proves it?
4. Is absence represented by `Option` inside the program?
5. Which failures are expected, and can callers react to their error
   type programmatically?
6. Which Go values cross the boundary, who owns them, and are they
   mutable/shared?
7. Does every wildcard arm intentionally give up future exhaustiveness
   reminders?
8. Is mutation scoped and ended before sharing?
9. If performance matters, is there a generated/handwritten benchmark
   or compiler inlining evidence rather than intuition?

If these answers are visible from the types and boundaries, the design
is probably idiomatic Gom.
