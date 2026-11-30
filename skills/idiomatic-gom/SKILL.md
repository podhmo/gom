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
therefore looks different from both typical Go and typical OCaml.

Choose Gom for the part of a program that owns decisions over a closed
set of states or outcomes. A Go service can keep its framework lifecycle
and resources in Go and call Gom for those decisions.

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

Guards are conditions, not coverage. If the guard is really a state
distinction, prefer moving that distinction into the type.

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

`nil` is a Go-boundary concept. Gom admits it for nil-able Go views
because Go can produce it, but do not use nil as the internal missing
value representation. Convert or reject it at the boundary.

Use `Ptr.to_option` when you need a copy of a nullable pointee. Use
`Ptr.is_nil` and keep the pointer when identity or shared mutation matters.
A Go interface holding a typed nil pointer can itself be non-nil. Check
the concrete pointer before boxing it when you own the producer. If an
external interface contract permits typed nils, normalize the relevant
concrete types in a Go adapter before passing the value into the core.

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

```gom
package main

import go "strconv"

type RawLimit = { text: Option String }
type Limit = { value: Int }

fn positive_int (s: String) -> Result Int String = match strconv.Atoi s {
  Ok n -> if n >= 1 { Ok n } else { Err "limit must be >= 1" }
  Err _ -> Err "limit expects an integer"
}

fn validate_limit (raw: RawLimit) -> Result (Option Limit) String = match raw.text {
  None -> Ok None
  Some text -> match positive_int text {
    Ok n -> Ok (Some { value = n })
    Err e -> Err e
  }
}
```

To preserve the positive limit invariant across a Gom package boundary,
declare `type Limit` without a body in `.gomi` and expose validated
construction and any operations callers need. Expose a sum's constructors
when callers should own their own exhaustive decisions. Keep its
representation abstract when the defining package owns those decisions.

## Put Go interop at ownership boundaries

Direct `import go` is a feature, not a failure of abstraction. The
design question is where Go values are allowed to live.

Use a thin boundary when Go objects are mutable, resource-owning, or
callback-driven:

- construct the Go object close to its use;
- copy or convert data into Gom values before it enters the core;
- do not share mutable `Ptr`, `Go.Map`, slices, or client objects
  across goroutines unless Go documents that sharing is safe;
- convert Go's `(T, error)` to `Result` immediately and use `try` or
  `|?>` at the operation boundary.

Direct interop is fine for small scripts and CLI edges. A separate
adapter package earns its cost when the same external object crosses
several features or when its lifecycle/invariants are non-local.

When Gom code converts between `List` and `Go.Slice`, only the outer
slice is copied. For example, the inner slices of `List (Go.Slice T)`
can still share Go storage. A Go caller of a generated Gom API passes
or receives the Gom representation directly, so it must treat shared
`List` backing as read-only.

For package APIs, treat `.gomi` as the designed public surface. Hide
implementation helpers rather than letting regeneration accidentally
publish them. Generated `.go` is a build artifact consumers compile,
not the place to design the API by hand.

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
zero-cost. The important caveats are:

- curried functions can allocate or cross inline boundaries when stored
  as function values;
- a generated `match` and its handwritten equivalent can have different
  inlining costs;
- boundary conversions can copy slices or box values;
- the invalid-variant fallback is intentionally present because Go can
  construct values outside Gom's contract.

Measure before contorting source. The repository's
[benchmark harness](../../bench/README.md) compares generated and
handwritten shapes. Use before/after medians on the same machine and
separate direct calls from opaque function-value calls when inlining
matters. If a direct-call gap shrinks with opaque calls, check the Go
compiler's `-gcflags=-m=2` output for inlining
decisions before changing the match. Compare `ns/op`, `B/op`, and
`allocs/op` with `-benchmem`, including any conversions paid by the
production call site.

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
