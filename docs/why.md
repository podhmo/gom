# Why Gom

Gom is for the parts of a Go system where type checking can enforce rules
that handwritten Go usually enforces by convention. It is not a blanket
replacement for Go, and it is not meant to make every program ML-shaped.
The intended adoption unit is a component whose domain decisions are worth
making explicit.

## What Gom adds

| In typical Go | In Gom |
| --- | --- |
| mutually exclusive states are booleans, tags, or sentinel values | constructors in a sum type |
| adding a state requires remembering every `switch` | exhaustive `match` reports the missing decision sites |
| nil can mean absence, zero value, or an implementation leak | `Option` is the domain meaning; nil is quarantined at Go boundaries |
| validation is repeated because nothing proves it happened | a narrower type can carry proof when construction is controlled |
| positional arguments or omitted struct fields rely on convention | required labeled arguments and total record construction make intent part of the checked interface |
| expected failure is hidden behind sentinel values or panics | expected failure is explicit `Result` data flow |

These are design constraints, not merely syntax. They work best when the
program can move domain facts into types, validate once at a boundary, and
let exhaustive `match` expose every place affected by a later design
change.

Go cannot make a positional parameter explain its role at the call site,
and a struct literal can omit a field that the surrounding design actually
requires. Gom's `~name` parameters make important roles visible and
mandatory at every call, while record construction must supply every
declared field. The point is not verbosity for its own sake: names and
totality are checked interface facts, so a later API change fails at the
call site whose meaning must be revisited.

## Good fit

Gom is usually a good fit for a component that owns decisions over a closed
set of states or outcomes:

- domain validation and state transitions in a larger Go service;
- protocol or workflow logic whose cases must stay exhaustive;
- CLI or batch-tool cores where parsing, validation, and error cases are
  the real complexity;
- adapters that need a clear separation between Go resources and immutable
  domain values.

In a larger Go service, the framework lifecycle, database handles, network
servers, and other resources can remain in Go. Gom can own the decision
core behind a narrow boundary.

## Weak fit

Gom is usually a weak fit when:

- the program is only a thin mutable wrapper around a Go API;
- a measured hot loop needs hand-controlled Go representation;
- the resulting artifact must be maintained directly as idiomatic Go by
  people who do not use Gom;
- the project's main interface is itself a hand-designed Go package API.

Generated Go is consumable and debuggable, and `//line` directives map back
to `.gom` source. It is still generated output: inspect it, debug it, and
call it from Go where appropriate, but do not treat it as the primary
source to maintain by hand.

## Adoption shape

A low-risk adoption path is:

1. choose one bounded decision-heavy component;
2. keep framework/resource lifecycle in Go;
3. validate external input once and construct narrower domain types;
4. expose a small Go-facing boundary rather than publishing every internal
   representation;
5. measure generated-code performance before optimizing by hand.

Once Gom is adopted for that component, design questions move from "why use
Gom" to "how do we represent this boundary idiomatically". The latter is
the scope of [`skills/idiomatic-gom`](../skills/idiomatic-gom/SKILL.md);
the syntax and toolchain reference is
[`skills/gom-agent-guide`](../skills/gom-agent-guide/SKILL.md).
