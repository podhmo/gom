# Gom tutorial FAQ

Questions that are easy to hit while reading the executable tutorial.
This file is descriptive: the normative language rules live in
[`docs/spec.md`](../docs/spec.md), and the offline guide embedded in the
installed toolchain is available through `gom guide`.

## Is there a rule behind `make` and `new`?

Not a single language-wide rule. They are ordinary module functions, and
their names follow the underlying operation or the convention of the type —
not a universal "empty vs initialized" convention.

| spelling | meaning |
| --- | --- |
| `Ptr.new ()` | Go's `new(T)`: allocate a zero `T` and return `Ptr T` — mainly for out-pointer APIs and Go struct construction |
| `Ptr.make v` | allocate a fresh copy of `v` and return its pointer (`&v`) |
| `Ref.new v` | allocate a fresh mutable cell initialized to `v` (like OCaml's `ref v`) |
| `Array.make n init` | allocate a mutable build buffer of length `n`, filled with copies of `init` |
| `Go.Map.make ()` | allocate an initialized empty Go map (`make(map[K]V)`) |
| `Chan.make n` | allocate a channel with buffer size `n` |

So `Ref.new 0` is initialized even though it says `new`, and
`Go.Map.make ()` is empty even though it says `make`. Use the operation
listing below rather than inferring meaning from the verb alone.

## How do I construct a one-field record if it becomes a Go defined type?

A one-field record is the newtype spelling:

```gom
type UserId = { value: Int }

let a : UserId = { value = 0 }  // record spelling
let b : UserId = 0               // bare literal in a declared-type position
let next : UserId = a + 1
```

Both `a` and `b` are the same value. In the emitted Go this is
`type UserId int64`, not `struct { Value int64 }`, because the idiomatic Go
representation of "same representation, distinct type" is a defined type.
Field projection still uses the Gom record spelling: `a.value`.

There is currently no opt-out that forces a concrete one-field record to
emit as a Go struct. If the exact Go ABI must be a struct, define that
struct and its factory in handwritten Go and import it, or use a record
with two or more fields. The generic fallback is not a workaround to rely
on: `type Box a = { value: a }` stays a struct only because Go cannot use
a bare type parameter as a defined type's underlying type.

See [step 23](../tutorial/23-defined-types/main.gom) for the full example.

## How do I list the available `Ptr` / `Go.*` operations?

Use `gom info` for compiler-registered type members:

```sh
gom info Ptr
gom info Go.Map
gom info Go.Slice
```

These commands print read-only synthetic interface listings. The same form
also works for other builtin containers such as `Ref`, `Array`, `Chan`,
and `Task`:

```sh
gom info Ref
gom info Array
gom info Chan
gom info Task
```

`Go` itself is not a package or module, so `gom info Go` does not exist.
`Go.` is a compiler namespace for interop forms. The important pieces are:

- type spellings: `Go.Slice T`, `Go.Map K V`, `Go.Any`, and `Go.Func0`
  through `Go.Func3`
- conversions and literals: `Go.conv`, `Go.nil ()`
- function adapters: `Go.func0` through `Go.func3` (Gom function → Go func)
  and `Go.fn0` through `Go.fn3` (Go func → Gom function)
- type-member operations: `gom info Go.Map` and `gom info Go.Slice`

The detailed ownership/copying rules are in
[`references/go-interop.md`](../skills/gom-agent-guide/references/go-interop.md)
— offline: `gom guide gom-agent-guide/references/go-interop.md`.

## Why does `Go.conv` exist? How is it different from calling `strconv`?

`Go.conv` is Go's type conversion operation `T(x)` made explicit in Gom:

```gom
let x32 = Go.conv x : Int32
let user_id = Go.conv n : UserId
```

It exists because this is a type-level conversion, not an ordinary function
call. The compiler knows both the input and target types, rejects pairs Go
cannot convert (E0507), handles Gom defined types correctly, and preserves
the boundary rules for representations such as `List` ↔ `Go.Slice`.

`strconv` is different: it parses or formats text at runtime.

```gom
import go "strconv"

match strconv.Atoi s {
  Ok n -> n
  Err e -> 0
}
```

`strconv.Atoi` returns `(int, error)` in Go, so Gom reads it as
`Result Int GoError`. Use `strconv` when the input or output is decimal
text; use `Go.conv` when you already have a typed value and need Go's
`T(x)` conversion. `Go.conv` cannot parse a string, and `strconv` cannot
perform the type conversions that `Go.conv` checks.
