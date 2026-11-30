---
name: idiomatic-gom
description: Use when designing or reviewing Gom code rather than just making it compile — choosing how to model a domain (sum types vs records vs flags), where `Option`/`Result` belong, how to keep Go `nil` out of Gom code, where to draw the `import go` / `extern go` / `@extern` / `.gomi` boundary, whether Gom is the right tool for a component, or when generated-Go performance (inlining, allocation, `List` copies) matters. Assumes the syntax from `gom-agent-guide`.
---

# Idiomatic Gom

This skill is about **decisions**, not syntax. Read
[`gom-agent-guide`](../gom-agent-guide/SKILL.md) first for how to
write Gom that compiles; come here when you have to choose *what* to
write: which type to declare, where a Go value stops, what to expose
to Go, and what the generated Go will cost.

Audience: people and agents **using** Gom. Nothing here describes
compiler internals beyond what you need to predict the generated
Go. Nothing here changes the language — every claim is either
normative (`docs/spec.md`) or a measurement with a date attached.

Every `gom`-fenced block is verified by `gom check` in CI; blocks
marked `fail` are verified to produce the named diagnostic.

# Why write it in Gom

Gom earns its keep where a Go program would otherwise rely on
discipline:

| Go relies on discipline for… | Gom makes the compiler check it |
| --- | --- |
| "every `switch` handles every kind" | `match` on a sum type is exhaustive; a missing case is E0301 with counterexamples |
| "this pointer/interface is never nil" | Gom-declared values have no nil; absence is `Option`, failure is `Result` |
| "`err` was checked before `v` was used" | `Result` is a value; `try` / `\|?>` are the only ways to get at `v` |
| "only valid states are constructed" | sum types carry exactly the data each state needs; abstract `.gomi` types hide constructors |
| "nobody mutated the shared slice" | `List`, records and variants are immutable; mutation is explicit (`Ref`, `Array`, `Ptr`, `Go.Slice`) |

…and you still ship **plain Go**: the output is an ordinary package,
callable from Go, built and deployed with the Go toolchain, with
`//line` directives back to the `.gom` source.

When Gom is a weak fit — say so rather than forcing it:

- **Thin glue over mutation-heavy Go APIs** (struct literals,
  pointer graphs, `sync` primitives, in-place slice algorithms). You
  will write `Ptr.new ()` + field writes and `Go.Slice` everywhere
  and gain little checking. Keep that part in Go and call it.
- **The tightest inner loops**, once a benchmark says the generated
  shape matters (see [Performance](#performance-of-generated-go)).
- **Code humans must maintain as Go source.** Generated Go is a
  readable, debuggable artifact, not a source to hand-edit.

The sweet spot: a domain core with many states and many ways to fail
(parsers, protocol/state machines, validation, workflow/business
rules, CLIs that orchestrate Go libraries) wrapped around Go I/O.

# Principle 1: model with sum types, then let `match` work

## Replace flags and optional fields with variants

```gom
package main

// Weak: 2 × 2 × 2 combinations, most of them meaningless. Nothing
// stops `connected = false` together with a `session`.
type ConnFlags = { connected: Bool, retrying: Bool, session: Option String }

// Strong: each state carries exactly the data it needs; the
// meaningless combinations cannot be written down.
type Conn =
  | Disconnected
  | Connecting (attempt: Int)
  | Connected (session: String)

fn describe (c: Conn) -> String = match c {
  Disconnected -> "offline"
  Connecting n -> "connecting (attempt ${n})"
  Connected s -> "online as ${s}"
}
```

Smells that ask for a sum type: a `Bool` that changes which other
fields are meaningful, an `Option` field that is `Some` only in some
"mode", a `String`/`Int` "kind" or "status" compared against
constants, a record whose doc comment says "only one of these is
set".

## Keep `match` exhaustive — avoid `_` on your own sum types

Exhaustiveness is the payoff. A trailing `_` arm on a type *you*
own throws it away: the next variant you add lands in the wildcard
silently. List the variants (or-patterns keep it short):

```gom
package main

type Conn =
  | Disconnected
  | Connecting (attempt: Int)
  | Connected (session: String)

// Fragile: a future `Closing` variant is silently "not online".
fn online_fragile (c: Conn) -> Bool = match c {
  Connected _ -> true
  _ -> false
}

// Robust: a future variant makes this function fail E0301.
fn online (c: Conn) -> Bool = match c {
  Connected _ -> true
  Disconnected | Connecting _ -> false
}
```

Adding a variant then turns into a compiler-driven to-do list:

```gom fail=E0301
package main

type Conn =
  | Disconnected
  | Connecting (attempt: Int)
  | Connected (session: String)
  | Closing                      // new variant

fn online (c: Conn) -> Bool = match c {
  Connected _ -> true
  Disconnected | Connecting _ -> false
}                                // E0301: `Closing` not covered
```

Run `gom check`, fix each E0301 site, done. `_` is still right for
types with unbounded domains (`Int`, `String`, literals) and for
foreign types you do not control.

Related rules that keep the check honest:

- **Guards never count for coverage.** End with an unguarded arm for
  the same constructor rather than relying on a guard's logic.
- **Prefer patterns to payload field reads.** `s.radius` on a sum
  type compiles when exactly one variant declares `radius`, but
  panics on any other variant (spec 3.2 / 8.6). `match` cannot.
- **Return a sum instead of a `Bool` + side channel.** `validate ->
  Bool` forces the caller to re-derive why; `validate -> Result
  Valid Problem` hands it over.

## Parse at the edge, carry proof inside

Convert raw input into a type that can only hold valid values,
once, at the boundary — and make the constructor unreachable for
everyone else with an **abstract type** in the `.gomi`:

```gomi
package email

/// A validated address. Abstract: only `parse` can build one.
type Email

fn parse (raw: String) -> Result Email String
fn to_string (e: Email) -> String
```

```gom
package email

import go "strings"

type Email = { value: String }

fn parse (raw: String) -> Result Email String = {
  let s = strings.TrimSpace raw
  if strings.Contains (s, "@") { Ok { value = s } } else { Err "missing @: ${raw}" }
}

fn to_string (e: Email) -> String = e.value
```

Downstream functions take `Email`, not `String`, and never
re-validate. A transparent sum in the `.gomi` (constructors listed)
is the opposite choice: callers may build and `match` it. Pick
transparent for *data* the caller should inspect, abstract for
*invariants* the caller must not break.

## Distinct meaning, distinct type — usually for free

`type UserId = { value: Int }` is a new nominal type; mixing it with
an `OrderId` is a type error. A one-field record emits a Go defined
type (`type UserId int64`), so the wrapper has no runtime cost and
same-type arithmetic/comparison still works. `type alias X = T` is
the opposite: the same type under another name — use it for
readability only, never to separate meanings.

```gom
package main

type UserId = { value: Int }
type OrderId = { value: Int }

fn next_user (u: UserId) -> UserId = u + 1
```

## Errors: a domain sum inside, `GoError` at the edge

`GoError` is the right type where Go errors come from and go to. In
the domain, give failures their own sum type so callers can `match`
on *what* went wrong instead of comparing strings:

```gom
package main

import go "strconv"

type ConfigError =
  | BadPort (raw: String)
  | MissingKey (key: String)

fn parse_port (raw: String) -> Result Int ConfigError =
  strconv.Atoi raw |> Result.map_err (fn _ -> BadPort raw)
```

- `try` propagates the error unchanged; `|?>` wraps `GoError`
  failures in a step frame (`strconv.Atoi: ...`) — good for logs at
  the edge, noise inside a domain error.
- Convert once, where the Go call happens (`Result.map_err`), not at
  every caller.
- When the result must go back to Go as `error`, give the domain
  error an `@method fn (e: ...) error () -> String` on a record so it
  satisfies Go's `error` interface (see
  [references/go-boundary.md](references/go-boundary.md)).

# Principle 2: nil stays at the Go edge

**Gom-declared values are never nil.** Records, sum types, tuples,
`List`, `Option`, `Result`, `Ref`, `Array` — none has a nil form,
and `Ref`/`Array` are always initialized. Absence is `Option`.

nil can only enter through **Go-typed values**: `Ptr T`,
`Go.Slice`, `Go.Map`, `Chan`, `Go.Any`, `GoError`, Go interfaces,
Go func types (spec 8.6). Using a nil one panics exactly as in Go —
Gom adds no hidden checks. So the idiom is: **turn possible-nil into
`Option` as soon as the value arrives, and never let raw Go nil-able
types into domain signatures.**

| Go shape | Idiomatic Gom read |
| --- | --- |
| `v, ok := f()` | default `(T, Bool)`; declare `-> Option T` in an `extern` |
| `func f() *T` that may return nil | declare `-> Option (Ptr T)` in an `extern` |
| `*T` already in hand | `Ptr.to_option p` (copies the pointee) or `Ptr.is_nil p` (keeps identity) |
| `m[k]` | `Go.Map.get m k : Option V` |
| `s[i]` | `Go.Slice.get s i : Option T` |
| `x.(T)` | `Go.try_as x : Option T` |
| `func f() error` that returns nil-able *values* | declare `-> Option GoError` |

```gom
package main

import go "flag"

// Declare the contract once; every caller gets an Option.
extern go "flag" {
  fn Lookup (name: String) -> Option (Ptr Flag)
}

extern go "os" {
  fn LookupEnv (key: String) -> Option String
}

fn flag_value (name: String) -> Option String = match flag.Lookup name {
  Some f -> Some f.Name
  None -> None
}
```

Cautions:

- `-> GoError` (a never-nil claim) and the standard bindings
  `errors.New`/`fmt.Errorf` panic at the boundary if Go breaks the
  claim. Make that claim only when the Go contract guarantees it.
- `Go.nil ()` exists to *feed* nil to Go APIs that want it
  (`tls.Dial`'s optional config). It does not belong in domain code
  — that is what `None` is for.
- The other direction: Go code calling a generated Gom package must
  not pass a nil sum value (it panics at `match` with
  `rt.InvalidVariant`) or write into a `List` it received (spec 8.7;
  undiagnosed). Document that on the Go-facing API.

# Principle 3: choose the Go boundary deliberately

Default shape: **functional core, Go shell.** Gom types and pure
functions in the middle; a thin layer of files that `import go`,
convert nil and errors, and hand Gom values inward.

Pick the lightest tool that states the contract:

| Need | Tool |
| --- | --- |
| Call a Go function whose default mapping is fine | `import go "pkg"` and call it |
| The default mapping lies about the contract (nil-able result, `(T, bool)`, never-nil `error`) | `extern go "pkg" { fn F ... }` override — checked against the raw Go signature (E0509) |
| Gom cannot express it (unsupported types, arity > 3, generics with method constraints) or a measured hot path | `@extern fn` — signature in Gom, body hand-written in Go in the same package |
| A Go API wants *your* value as an interface (`fmt.Stringer`, `error`, `io.Writer`, `http.Handler`) | `@method` on a record |
| Go code should call *your* Gom package | a library package with a `.gomi`; design that surface for Go readers |

Details, data-copy rules, and the Go-facing API checklist are in
[references/go-boundary.md](references/go-boundary.md).

# Performance of generated Go

The defaults are good: most Gom code compiles to the same shape a Go
programmer would write. Know the few places where it does not, and
**measure before changing design** for performance.

What to expect (verified against current output):

- A top-level `fn` called with **all** its arguments is a direct,
  flat Go call — `add 1 2` emits `add(1, 2)`. Currying costs nothing
  unless you use it.
- A **partial application** (`let inc = add 1`) or a function passed
  as a value builds a Go closure. Fine in general; avoid creating one
  per element in a hot loop.
- A sum type is a Go interface + one struct per variant; `match` is a
  type switch with a `default: panic(rt.InvalidVariant(...))` arm.
- A `match`-cons self-recursion and self-tail-recursion become Go
  loops; `[x, ..rest]` is a slice re-slice (no copy). `@tailrec`
  makes the loop a requirement.
- `List` is an immutable slice. Building one with `List.append` in a
  fold, or through mutual recursion, is O(n²); accumulate into
  `Array` and freeze with `Array.to_list` for large or hot builds.
- A `List` crossing into Go's `[]T` is **copied** (both ways).

Measured caveats (2026-11-30, `bench/` in the Gom repository, small
local benchmarks — relative numbers, not guarantees):

- **Inline boundary:** a small generated `match` function was *not*
  inlined by the Go compiler (cost 104 > budget 80) while the
  handwritten equivalent was (cost 23). Called directly: ~2.06 ns vs
  ~1.19 ns. Called through a function value, where neither inlines:
  ~2.35 ns vs ~2.34 ns. The `InvalidVariant` fallback arm is the
  main suspect and is being worked on, so re-measure before relying
  on this.
- **Allocation:** a cons-building list recursion matched the
  handwritten loop (1.02×, identical B/op and allocs/op).
- **Dispatch:** a curried alias vs a handwritten closure: 1.09×, same
  allocations.

Details, measurement recipe, and the escape hatches are in
[references/performance.md](references/performance.md).

# Decision checklist

Before writing a new component:

1. Is the core state machine/validation/rules heavy? → Gom. Is it
   mostly mutation over Go structs? → keep it in Go, call it.
2. List the states. Each becomes a variant carrying only its data.
3. List the failures. Each becomes a variant of a domain error type.
4. Where can a value be missing? → `Option` in the signature.
5. Which Go calls can return nil or `(v, ok)`? → `extern` override or
   immediate `Option` conversion, in the shell layer.
6. Which types must callers not construct? → abstract in the `.gomi`.
7. Does Go call this package? → design the `.gomi` surface for Go
   (see go-boundary reference).
8. Is any path hot? → write a Go benchmark against the generated
   package before restructuring.

When reviewing Gom code, flag: `_` arms on owned sum types,
`Bool`/`String` "kind" fields, sum payload field reads (`s.field`),
`Ptr`/`Go.Map`/`Go.Slice`/`GoError` in domain signatures, `Go.nil ()`
outside the shell, `List.append` accumulation in loops, and
`GoError` strings compared with `==` where a domain error sum would
do.

# References (load on demand)

| Topic | File |
| --- | --- |
| Boundary tools, `List`/`Go.Slice` copies, errors across the edge, Go-facing API design | [references/go-boundary.md](references/go-boundary.md) |
| Generated-code cost model, benchmark numbers, how to measure, escape hatches | [references/performance.md](references/performance.md) |
| Syntax, toolchain, common mistakes | [`gom-agent-guide`](../gom-agent-guide/SKILL.md) |
