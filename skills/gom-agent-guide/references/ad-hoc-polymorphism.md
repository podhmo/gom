# Typeclass-like behavior (dictionary passing)

Gom does not have typeclasses (rejected in the 2026-11-19 decision).
When you want to vary behavior by type, use **dictionary passing**:
pass a record value bundling the operations to the function. No extra
language feature is needed — records and ordinary arguments are enough.

A verified working example lives in `experiments/w23/typeclass/dict/`.

The basic form is already in the stdlib as the `cmp` module bundled
with the toolchain (`import "cmp"`): the `cmp.Eq a` / `cmp.Ord a`
dictionary types, per-scalar instances (`cmp.int_ord` and friends;
byte has eq only), the collection operations `cmp.sort` / `cmp.min` /
`cmp.max` / `cmp.member` that take the dictionary as the first argument
and the collection last, and the dictionary composers `cmp.desc` /
`cmp.eq_of`. They pipe nicely: `xs |> cmp.sort cmp.int_ord`; membership spells its searched value as a label, as in `xs |> cmp.member cmp.int_eq ~x: 2`.

## Basic pattern

```gom
// Dictionary type: a record bundling the operations (kept polymorphic
// with a type variable)
type Ord a = { lt: a -> a -> Bool }

// Internal helpers take only the component function, not the dictionary
fn insert (lt: a -> a -> Bool) (x: a) (xs: List a) -> List a = match xs {
  [] -> [x]
  [y, ..rest] -> if lt x y { [x, ..xs] } else { [y, ..insert lt x rest] }
}

// The caller-facing function takes the dictionary as its first argument
fn sort (ord: Ord a) (xs: List a) -> List a = match xs {
  [] -> []
  [x, ..rest] -> insert ord.lt x (sort ord rest)
}

// Concrete dictionaries are ordinary let values; one type may have several
let int_ord : Ord Int = { lt = fn a b -> a < b }
let desc_ord : Ord Int = { lt = fn a b -> b < a }

test "sort by dictionary" {
  assert_eq (sort int_ord [3, 1, 2]) [1, 2, 3]
  assert_eq (sort desc_ord [3, 1, 2]) [3, 2, 1]
}
```

- Extract operations through record field access (`ord.lt`). Internal
  helpers that need only some operations take the raw functions rather
  than the dictionary (see `insert (lt: a -> a -> Bool)` above)
- A dictionary is an ordinary typed value, so you can return it from a
  function, store it in a record, or import it from another package
  (exporting it is just writing it as a value in `.gomi`)

## Types with multiple "instances"

You can define as many dictionaries as you like for the same type —
this is the biggest difference from typeclass coherence (one instance
per type).

- Orderings: `int_ord` / `desc_ord` / a length-first `string_by_len`,
  and so on
- Monoid equivalents: define several instances of
  `type Monoid a = { empty: a, append: a -> a -> a }` such as
  `sum_monoid` / `product_monoid` / `list_monoid`. No newtype wrappers
  are needed
- Replacement implementations for tests are just another dictionary
  defined under a different name and passed explicitly

```gom
type Monoid a = { empty: a, append: a -> a -> a }

let int_sum : Monoid Int = { empty = 0, append = fn a b -> a + b }
let int_prod : Monoid Int = { empty = 1, append = fn a b -> a * b }
let list_cat : Monoid (List a) =
  { empty = [], append = fn xs ys -> List.append ~prefix: xs ~suffix: ys }

fn concat (m: Monoid a) (xs: List a) -> a =
  List.fold m.append ~acc: m.empty xs
```

## Naming and placement

- Name dictionaries `<type>_<role>` (`int_ord`, `string_ord`) or by
  role (`desc_ord`). If there is a recommended "default dictionary",
  use `<type>_<abstraction>` (`int_ord`) for it
- Put the standard dictionary for a type **in the same package as the
  type**. Use-case-specific dictionaries may be defined in the
  consuming package
- Functions take the dictionary as the first argument (`sort ord xs`) —
  currying then gives partially applied APIs such as
  `let sort_int = sort int_ord`

## Limitations and caveats

- **The caller names the dictionary every time**. There is no implicit
  resolution, so deeply nested generic functions must carry dictionaries
  all the way down (as in the example where `insert` inside `sort`
  receives `lt`; extracting just the component from the record partway
  through keeps the threading shallow)
- Since callers can build a dictionary freely, there is no guarantee
  that a dictionary is "the correct one" for its type. Conventions
  (`int_ord` is `<`) are enforced through code review and tests
- Structural equality via `==`/`assert_eq` cannot be used on type
  variables (E0409). Abstractions that need equality take it as an
  `Eq a = { eq: a -> a -> Bool }` dictionary argument

## When you want deriving

Equality and display are minted by the compiler per type
(`gomEqualN`/`gomShowN`), so users do not write them. Automatic
dictionary generation (deriving equivalents) does not exist yet — when
composing a dictionary for a compound record by hand, a constructor
function taking the component dictionaries as arguments keeps nesting
shallow:

```gom
type Ord a = { lt: a -> a -> Bool }

fn pair_ord (o1: Ord a) (~o2: Ord b) -> Ord (a, b) =
  { lt = fn p q -> match (p, q) {
      ((x1, x2), (y1, y2)) ->
        if o1.lt x1 y1 { true } else {
          if o1.lt y1 x1 { false } else { o2.lt x2 y2 }
        }
    } }
```

## Dictionary-to-dictionary composition (stdlib/cmp composers)

For Option/List/tuple/Result, `cmp`'s composition functions eliminate
the manual work of building dictionaries with polymorphic fields. Each
takes component dictionaries as arguments and returns the finished
dictionary:

| Composer | Resulting dictionary | Convention |
| --- | --- | --- |
| `option_eq` / `option_ord` | `Eq (Option a)` / `Ord (Option a)` | None < Some |
| `list_eq` / `list_ord` | `Eq (List a)` / `Ord (List a)` | lexicographic (shorter first) |
| `pair_eq` / `pair_ord` | `Eq (a, b)` / `Ord (a, b)` | lexicographic by first then second component |
| `result_eq` / `result_ord` | `Eq (Result a e)` / `Ord (Result a e)` | Ok < Err; same constructor orders by payload |

```gom noexec
import "cmp"

let task_ord : cmp.Ord (Int, List String) =
  cmp.pair_ord cmp.int_ord ~ob: (cmp.list_ord cmp.string_ord)

fn sort_tasks (xs: List (Int, List String)) -> List (Int, List String) =
  cmp.sort task_ord xs
```

Composed dictionaries are ordinary values too, so pass them directly
to `sort`/`min`/`member`. Intermediate helpers stay shallow when they
carry only the `lt`/`eq` functions rather than the dictionary; keep those
loops private to the implementation.
