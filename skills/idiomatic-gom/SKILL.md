---
name: idiomatic-gom
description: Use when designing, reviewing, or refactoring Gom application code — choosing domain representations, error and nil boundaries, Go interop ownership, mutation/concurrency structure, or performance trade-offs. Complements gom-agent-guide, which is the syntax and toolchain reference.
---

# Idiomatic Gom

This is the design judgment skill for codebases that have already chosen
Gom. Read [`gom-agent-guide`](../gom-agent-guide/SKILL.md) first for
syntax and toolchain facts. The two skills are references, not mutually
exclusive modes: if the agent runtime activates only one, read the other
through its file path or through `gom guide` in the installed binary.
This file assumes that reference instead of
repeating it. It intentionally does not carry the pre-adoption pitch:
whether Gom is a good fit for a project or component belongs to the
user-facing [Why Gom](https://github.com/podhmo/gom/blob/main/docs/why.md)
document, not to this post-adoption design guide.

Although Gom uses ML-style types and pattern matching, it is not simply
Go with ML spelling. Its leverage comes from moving domain facts into
types, validating once at boundaries, and letting exhaustive `match`
expose every place affected by a design change. These constraints make
idiomatic Gom different from both typical Go and typical OCaml. Inside a
component that already uses Gom, let Gom own the decisions over a closed
set of states or outcomes while the framework lifecycle and resources
remain in Go.

## The core shape

Prefer this pipeline:

1. Represent the domain as precise types.
2. Validate input at the boundary and construct those types once.
3. Transform immutable values in the core.
4. Run effects at the edges through explicit Go interop.
5. Handle expected failure as `Result`; reserve panic for contract
   violations and programmer errors.

If those answers are missing, the representation and boundary still
need design work. Design broad structure before local convenience: boundaries,
ownership, state space, and error flow first; helper records, naming, and
small formatting patterns after that.

## Put Go interop at ownership boundaries

Direct `import go` is a supported design choice. The design question
is where Go values are allowed to live and which tool states the
contract. Prefer the lightest tool that states the contract accurately:

1. Plain `import go` — use the default mapping when `(T, error)`
   and `(T, Bool)` really are the contract.
2. `extern go` — refine a Go function signature once: `(T, bool)`
   as `Option T`, nil-able `*T` as `Option (Ptr T)`, a lone error as
   `GoError`/`Option GoError`, or clearer labels. The compiler checks
   the declared shape against the raw Go signature (E0509).
3. `@extern fn` — put only the signature in Gom and write a small
   Go body when Gom cannot express the shape. The same tool is appropriate
   when a measured hot path needs handwritten Go.
4. `@method` — make a Gom record satisfy a Go interface when a Go
   API requires one.
5. `.gomi` — design what other packages, including handwritten Go
   callers, are allowed to see and construct.

Use a thin boundary when Go objects are mutable, resource-owning, or
callback-driven:

- construct the Go object close to its use;
- copy or convert data into Gom values before it enters the core.
  Conversion copies only the outer container. For example, the inner
  slices of `List (Go.Slice T)` still share Go storage unless they are
  converted too;
- do not share mutable `Ptr`, `Go.Map`, slices, or client objects
  across goroutines unless Go documents that sharing is safe;
- convert Go's `(T, error)` to `Result` immediately and use `try` or
  `|?>` at the operation boundary.

In the other direction, generated Gom APIs do not defend Go callers by
default. A `List` shares its backing with Go, an exported `let` is a
writable Go `var`, Go type switches over exported sums are not checked
for exhaustiveness, and a nil sum value panics as `rt.InvalidVariant`.
Publish operations or abstract types when those facts would make the
Gom-facing contract unclear. Abstract types do not by themselves defend
handwritten Go callers; use `internal/` package layout, usually with a
facade, when Go-side encapsulation matters.

Direct interop is appropriate for small scripts and CLI edges. A
separate adapter package earns its cost when the same external object
crosses several features or when its lifecycle and invariants are
non-local. For the detailed tool ladder, copy and sharing table, and
Go-facing API caveats, read
[references/go-boundary.md](references/go-boundary.md).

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
permission end?" If the answer is unclear, the ownership boundary needs
to be redesigned or documented.

`Ref.as_ptr` is for the narrow case where a cell primarily owned by
Gom must be shared with a Go `*T` API. Treat the conversion as the
point where Go gains write access. If the object is a Go-owned output
cell from the start — flag parsing is the typical case — allocate it as
`Ptr` instead of converting a `Ref`.

## Design concurrency around ownership

Gom's channels and `Task` do not remove Go's data-race rules. Prefer
sending immutable values or transferring ownership clearly. If a worker
constructs a Go client or buffer, keep that object inside the worker.
When results must be ordered, carry an index or key through the work
item. Goroutine scheduling does not provide result ordering.

Panic observers are observability, not recovery. They report structured
panic information; the original panic still propagates. Do not use them
as a replacement for `Result`.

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
explicit constructor arms let the compiler enumerate the places that
must make a decision. A wildcard arm is sometimes right for infinite
scalar domains or genuinely irrelevant cases. On an owned sum type, it
also prevents future variants from producing missing-case diagnostics.

The checker verifies this behavior. If `Done` exists but no arm
handles it, it reports E0301:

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

When several constructors really share one decision, use an
or-pattern. A future constructor then still has to be considered:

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

Name a complex scrutinee before matching. If the scrutinee is a multi-argument
or effectful application, bind it with `let` and match the local name. `gom
fmt` intentionally does not extract bindings, and a long direct application is
canonicalized as a parenthesized application broken inside the call, which
makes the `match` head hard to scan:

```gom
package main

type Start =
  | A Int
  | B Int

fn parse_start (x: Int) -> Start = if x == 0 { A x } else { B x }

fn parse_statement (parser_state: Int) -> Int = {
  let start = parse_start parser_state
  match start {
    A n -> n
    B n -> n
  }
}
```

Keep a direct scrutinee when it is already a small value: a name, field,
tuple, or short conversion.

Transparency is itself a boundary decision. Export a transparent sum
when each consumer should make its own variant decision and future
variant additions should become E0301 at every consumer `match`. Export
an abstract type plus constructors and observers when the package must
own the representation invariant for Gom consumers or centralize the
state decisions.
Matching convenience inside the implementation package is not enough
reason to make every sum transparent.

## Errors are data flow, not hidden control flow

Use `Result` for expected failure. Go libraries commonly return
`(T, error)`; handling every step with a separate `match` or `try` makes
the operation chain disappear into plumbing. Use `try` when the function's own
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
programmer errors. An invalid value entering Gom through Go is a contract
violation. Do not add defensive runtime branches for states that Gom
types already make impossible.

## Validate once, then trust the type

Parsing and validation should produce a narrower type. After that, the
core should not re-check the same fact.

A good pattern is raw input → validated domain input → command/state:

```gomi
package limits

// Only the operations are public. Gom callers cannot write
// `{ value = -5 }` because the representation is abstract outside this package.
type Limit

fn parse_limit (text: String) -> Result Limit String
fn limit_value (limit: Limit) -> Int
```

The implementation can use a one-field record internally. The abstract
`.gomi` declaration makes the validation constructor the only public way
to create the type:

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

The exact constructors are less important than the direction. Once a
`Limit` exists, functions accepting `Limit` do not parse or range-check
it again. If validation is expensive or easy to forget, make the type
boundary explicit. Use abstract package interfaces for invariants that
Gom consumers must not bypass. They do not physically hide a record
representation from handwritten Go consumers; use `internal/` package
layout, usually with a facade, for that. A transparent one-field record documents
the invariant but does not enforce it. For a DMMF-style application of
this boundary — JSON DTOs, bounded-context visibility, and money as integer
minor units — see the repository's [DMMF boundary guide](https://github.com/podhmo/gom/blob/main/docs/ja/dmmf-boundary-guide.md).

## Use records for products and newtypes

A record groups facts that belong together in one value. Give fields
meaningful names and keep the record narrow. When a scalar has a domain
meaning, such as a user id, port, timeout, or path, a monomorphic
one-field record becomes a defined type in generated Go. Callers cannot
accidentally pass an unrelated integer where that domain meaning is
required.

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

`nil` is a Go-boundary concept. Values declared by Gom do not use nil
as a domain value. Nil enters through Go-shaped types: `Ptr`,
`Go.Slice`, `Go.Map`, `Chan`, `Go.Any`, `GoError`, Go interfaces, Go
function types, and named Go types whose underlying representation is
nil-able. Convert or reject it at the boundary instead of letting it
represent absence inside domain code.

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

Choose the nil test before boxing into a Go interface. A typed nil,
such as a nil pointer stored in `io.Reader`, makes the interface itself
non-nil. A later `x == nil` check cannot recover the original fact.
When you control the Go producer, test before assigning to the
interface. When an external API can return typed nil, follow that API's
contract and normalize it in a thin Go adapter before the value enters
Gom.

`Ptr.to_option` and `Ptr.is_nil` are not interchangeable:

```gom
package main

fn read_copy (p: Ptr Int) -> Option Int = Ptr.to_option p

fn has_pointee (p: Ptr Int) -> Bool = if Ptr.is_nil p { false } else { true }
```

`read_copy` copies the pointee into the `Option`; use it for read-side
extraction. `has_pointee` keeps pointer identity, which matters when
later mutation or sharing is intentional.

## Write flow as pipelines

Prefer a pipeline over nested parentheses when a value flows through several
operations. `|>` keeps the data on the left and the transformations in reading
order; the standard library takes the data as its last argument so this shape
composes directly. Use `<|` when the final argument is a long lambda or block
and parentheses would hide it. Split pipeline stages across lines; when an
application cannot be written as a pipeline, parenthesize it and then split it
across lines.

## Label non-leading arguments, except pipeline data

For a new free function, keep the leading argument positional and label later
arguments that are not the principal data. The data itself stays positional and
last so a pipeline can fill it: `|>` only expands `x |> f y` to `f y x`, so it
cannot fill a final labeled parameter. Prefer a shape like
`fn f (first: A) (~option: Opt) (data: Data)` and a call like
`data |> f first ~option: v`. When there is no pipeline data, label
every non-leading argument. Thus `str.slice lo ~hi s` is the preferred shape
for a slice-like API, while `xs |> List.get 1` keeps `xs` unlabeled because it
is the pipeline data.

If the arguments are coequal and no argument naturally owns the leading
position, do not force one to stay positional merely to follow the rule: label
all of them with meaningful names. Such an all-labeled API intentionally does
not compose with `|>`.

Variant constructors follow free functions: the first payload may stay
positional, and later payloads should be labeled. When payloads are coequal
and no first payload is natural, label all of them. If several same-rank values
are being carried, consider a record instead of a long positional payload list.
Do not rewrite an existing public API mechanically: labels are part of the
function type, and omitting one produces a partial application rather than an
immediate missing-argument error. Apply this as the default for new APIs and as
a migration criterion for old APIs, not as a reason to make every parameter
labeled.

Function composition (`>>` / `<<`) is for naming a reusable transformation,
not for making every one-off pipeline point-free.

## Performance: measure generated code, do not guess

Generated Go is meant to be readable and interoperable; it is not
zero-cost merely because it is generated. Saturated calls to top-level
functions are flat direct Go calls. A partial application or a function
passed as a value creates a closure and can make the call indirect.
Calling `add 1 2` directly does not pay that closure cost. Sum types are
interfaces with per-variant structs, while `Result` is a tagged struct.

Generated-code benchmark measurements from 2026-11-30 produced these
relative results. Cons-building list recursion cost 1.02× the
handwritten baseline, curried alias dispatch cost 1.09×, and after lazy
invalid-variant errors the small `match` inline-boundary benchmark was
1.04× for direct calls and 0.99× for opaque calls. Before that fix the
direct case was 1.69× because the cold fallback eagerly formatted the
panic payload. Payload extraction still adds inline cost. Treat these as
dated measurements and measure your own generated code before designing
around them.

As inputs grow, algorithmic traps often cost more than call-shape
effects:

- building through repeated `List.append` is O(n²); accumulate in
  `Array` and freeze with `Array.to_list` for large/hot builds;
- the compiler recognizes a narrow self-recursive `match`-cons shape as
  a loop, and `[x, ..rest]` re-slices rather than copying;
- at a direct parameter or result position, every `List` ↔ Go `[]T`
  crossing copies the outer list or slice;
- nested slices are not deep-copied merely because the outer container
  was converted.

Measure with `go test -run '^$' -bench . -benchmem -count 5`. Include
the conversions paid by the production call site, and inspect inlining
and escapes with `-gcflags=-m=2`. If one measured hot path truly needs a
handwritten Go shape, use `@extern fn` for that function rather than
distorting the domain model. See
[references/performance.md](references/performance.md) for the cost
model, benchmark details, and measurement recipe.

## Keep local invariants in small records

When a shape has an invariant a builtin container cannot express, define a
small local record instead of weakening the type. A non-empty sequence is the
canonical example: `List a` includes `[]`, so a parser or tokenizer that
always returns at least one item can keep that fact in the type:

```gom
package main

type NonEmpty a = { first: a, rest: List a }

fn to_list (xs: NonEmpty a) -> List a = [xs.first, ..xs.rest]

fn head (xs: NonEmpty a) -> a = xs.first
```

Use the record inside the algorithm and convert with `to_list` only at a
boundary that genuinely accepts empty input. Do not add a catch-all empty
case just to satisfy `match`; that recreates an unreachable state the type
could have ruled out. A project may reuse this small shape locally, but the
standard library does not yet claim one universal non-empty list API.

## Decision checklist

When designing or reviewing Gom code, ask:

1. Which facts are alternatives? Are they constructors rather than
   booleans/sentinels?
2. Which facts coexist? Are they one record with meaningful fields?
3. Where is input validated, and what narrower type carries that proof?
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
