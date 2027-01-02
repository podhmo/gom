# Gom diagnostics

Condensed from the language spec, chapter 12. The authoritative
catalog is what `gom explain` prints (generated from the compiler's
error-code table).

## Stream shape

Diagnostic-producing commands such as `gom check` / `gom build` /
`gom test` write **JSON Lines** to stdout by default — one JSON object
per line. Artifact and inspection commands reserve stdout for their own
payload (`gom dump` IR, `gom inspect` JSON Lines, `gom surface`
inventory JSON) and write diagnostics to stderr instead:

```json
{"kind":"diagnostic","code":"E0301","severity":"error","message":"non-exhaustive match on `Shape`","span":{"file":"badmatch.gom","start":{"line":9,"col":3,"offset":145},"end":{"line":12,"col":4,"offset":199}},"data":{"scrutinee_type":"Shape","missing_patterns":["Empty"]},"details":[{"label":"patterns not covered","lines":["Empty"]}],"notes":[],"fixes":[{"title":"add the missing arms","applicability":"placeholder","edits":[{"file":"badmatch.gom","start":{"line":12,"col":3,"offset":198},"end":{"line":12,"col":3,"offset":198},"text":"Empty -> todo ()\n  "}]}]}
{"kind":"summary","ok":false,"errors":1,"warnings":0,"files":["badmatch.gom"],"outputs":[]}
```

- On diagnostic-message commands the last line is always
  `kind: "summary"`. Artifact/inspection stdout payloads do not carry
  that summary. Exit codes: `0` clean, `1` error diagnostics, `2` usage
  error / internal failure / unreadable input.
- `-format text` renders the same diagnostics for humans
  (`error[E0301]: ...` with source snippets and notes). On commands with
  `-format`, `GOM_REPORT_FORMAT=json|text` changes the default when the flag
  is absent; an explicit `-format` wins, and an invalid env value warns on
  stderr and falls back to JSON. The text rendering
  sanitizes human-facing free text and source snippets against terminal
  controls: C0 controls become visible control pictures (newline in note/
  fix free text becomes `␊`), DEL becomes `␡`, C1 becomes `�`, and tabs
  expand to four spaces. JSON Lines payloads, `data`, and fix edit text are
  machine-facing and stay exact.
- Positions: byte `offset` is canonical (UTF-8); `line`/`col` are
  1-based, col in code points.
- `data` carries the structured payload per code — `expected`/`got`
  types for E0401, `missing_patterns` for E0301, etc.
- `labels` carries secondary spans with short messages, such as the
  annotation that introduced an expected type. `details` carries
  human-oriented structured blocks, such as E0301's uncovered
  patterns; both are optional and code-dependent.

Type-error clues added by the current checker:

- E0401 can label the `let`/return annotation that supplied the
  expected type when the mismatch is in a direct block tail or an
  if/match arm fed by that annotation. Mismatches invented inside a
  call, lambda, record field, or operator do not blame that annotation.
- E0402 on a function-valued mid-block expression may add a note when
  the next statement in the same block is on a later line and indented
  more deeply, even across blank lines or comments. Use `|>` or
  parenthesize the whole application; indentation itself has no
  language meaning.
- E0401 adds a parenthesization note for two narrow shapes: an
  over-applied `()` after a zero-argument selector function whose type is
  embedded in the callee result (write `f (x.M ())`), and an application
  followed by an immediately adjacent positive numeric literal such as
  `f x -1` that type-checks as a function-valued subtraction (write
  `f x (-1)`). E0801 repeats the negative-literal note when the whole
  test body has that same shape.
- E0401 adds a stdlib migration recovery note when an application is a
  simple legacy positional call to a function in the finite
  `stdlib-labels` migration table and supplies at least one positional
  slot the rewrite labels. The first E0401 at the application or a top-level argument points at
  `gom fix -migration=stdlib-labels FILE|DIR...` and carries
  `data.migration` / `data.function`; already labeled calls, spreads,
  holes, over-application, local shadowing, and pipeline `List.append`
  do not get that note.
- E0407 ambiguous record literals list up to five candidate record
  declarations as secondary labels and put the full deterministic
  candidate list in `data.candidates` (`name`/`qual`). Overflow is
  summarized in an `and N more candidate records` note. Record-resolution
  failures no longer manufacture a secondary `got Unit` mismatch; treat
  remaining E0401s as independent type constraints, not recovery noise.
- E0201 module-member misses suggest up to three distance-1 member names
  in a `did you mean ...?` note and in `data.candidates`
  (`name`/`edit_distance`). This covers ordinary modules and the
  `Go.Map`/`Go.Slice` operation tables; no automatic fix is attached.
  Bare value-level misses use the same distance/limit over visible
  variables, functions, constructors, and builtins, but constructor
  candidates are omitted when their owning type is shadowed or otherwise
  not visible at the reference, and input names shorter than three
  characters get no bare candidates. An unresolved
  module qualifier can additionally point at an unimported Gom stdlib
  module (`list`/`option`/`result`/`cmp`/`str`). Exact matches and
  distance-1 spellings appear with `path`/`match` in `data.candidates`;
  if the package is not already imported, both exact and typo matches
  also add an `add import` note, and the first candidate carries a safe
  fix that inserts the default short-name import in canonical import
  order. The fix is withheld when the edit cannot preserve comment
  ownership or canonical ordering (for example around block comments or
  an already unsorted import list). When the same stdlib package is
  already imported, only the typo note remains.
- `fixes`: `applicability` is `safe` | `placeholder` | `unsafe`.
  `placeholder` inserts `todo ()` — compiles, panics at run time.
- `kind` values per command: `diagnostic` + `summary` everywhere;
  `build` adds `outputs` in summary; `fmt --check` adds
  `unformatted`; `test` adds `test`; `fix` adds `applied`.
- Go toolchain failures come back with `"source": "go"` (E0001). Many are
  compiler bugs, but module-resolution failures are actionable consumer
  setup errors. A missing checksum is reported as
  `missing go.sum entry for PACKAGE` plus the exact `go get ...`
  command, and the JSON diagnostic carries `missing_package`,
  `imported_by` when known, and `add_command`; run that command in the
  consuming module and retry. An `import go` failure can also be E0203
  with class `export_data_version_mismatch`: the dependency's export
  data was produced by a newer Go toolchain than the one that built the
  running `gom` binary. Use a `gom` binary built with the producing
  toolchain or newer, or when the module permits it rerun with
  `GOTOOLCHAIN` pinned as the diagnostic's `next_action` says.
  Import failures that leave the package member table unavailable carry
  `data.dependent_inference = "unavailable"` and a note; downstream
  inference errors that require the missing signature are suppressed,
  so fix the import first rather than chasing phantom annotations.

When `gom test` fails before any test binary runs (for example because
`go test` cannot load the package), `-format text` includes the captured
pre-run stderr as a `go test output:` detail block instead of showing only
an otherwise empty error header.

## Exact-position inspection

Use `gom inspect` when a diagnostic or source position needs compiler-aware
type/definition information:

```sh
gom inspect hover --loc main.gom:10:5 --json
gom inspect peek-def --loc main.gom:10:5 --json
```

- `hover` answers "what is here?": the smallest typed expression, binder,
  field, type occurrence, or type/constructor declaration name at `FILE:LINE:COL`, plus doc/symbol information when known.
- `peek-def` answers "where is it defined?" for the same hit. It exits 1 when
  the hit has no definition (for example a declarationless builtin type).
- `--loc` uses the same 1-based line and Unicode code-point column as
  diagnostics. Inspect the expression/callee/operand/binder named by the
  relevant `gom explain` entry, not automatically the diagnostic span start.
- Repeat `--loc` for a batch of exact positions in the same package unit.
  The unit compiles once and stdout carries one JSON object per input
  position in input order; each object echoes its input as `loc`. If any
  position misses (or lacks a definition for `peek-def`), all objects are
  still printed and the exit code is 1.
- `compile_ok: true` means the package unit type-checked. `compile_ok: false`
  is a best-effort answer from a failed compile: use it as a clue, not as a
  proof of the intended type. Parse errors do not reach the typed AST at all.

## jq recipes

```sh
gom check f.gom | jq -r 'select(.kind=="diagnostic") | .code + " " + .message'
gom check f.gom | jq -r 'select(.code=="E0401") | .data'          # inspect payloads
gom check f.gom | jq -r '.fixes[]? | select(.applicability=="safe")'
gom check f.gom | jq -r 'select(.kind=="summary") | .ok'          # gate on ok
```

## Reading codes

`LCCNN`: `L` severity (`E`/`W`/`N`), `CC` category, `NN` serial.
Codes are stable: never re-meaned, never reused (retired codes stay
marked).

| Category | Area | Examples |
| --- | --- | --- |
| `00xx` | toolchain | E0001 go-toolchain error on generated code, E0002 invalid input path |
| `01xx` | syntax | E0101 generic parse error, E0102 unterminated string, E0103 unterminated block comment, E0104 bad escape, E0105 bad literal byte, E0106 reserved word used as a name |
| `02xx` | resolve (number range) | E0201 undefined name, E0202 duplicate, E0203 bad import, E0204 unknown `@attr` (emitted in syntax phase) |
| `03xx` | patterns | E0301 non-exhaustive, E0302 unreachable arm, E0303 refutable let, E0304 or-pattern binds, E0305 (retired) |
| `04xx` | typing | E0401 mismatch, E0402 non-Unit mid-block, E0403 missing else, E0404/5/6 label args, E0407 annotation needed, E0408 labeled call on unknown type, E0409 `==` on fn type, E0410/11 `try` boundary/type, E0412 unbound type var, E0413 record self-by-value, E0414 div by const 0, E0415 builtin shadowed, E0416 generic instantiation cycle, E0417 literal overflows its type, E0420 invalid `@method`, E0421 type members collide in Go |
| `05xx` | Go interop | E0501 unrepresentable symbol, E0502 method on Gom value, E0504 misplaced `_`, E0505 misplaced `..`, E0506 generic constraint, E0507 bad `Go.conv`, E0508 unsatisfied Go constraint, E0509 extern signature mismatch, E0510 bad `Go.funcN` input; W0501 copied-`List` into a mutating Go param, W0502 `errors.As` target fails Go's contract |
| `06xx` | packages/.gomi | E0601 missing `.gomi`, E0602 disallowed decl in `.gomi`, E0603 impl↔iface mismatch, E0604 stray `.gomi`, E0605 package-name conflict, E0606 import cycle, E0607 emitted-name collision |
| `07xx` | concurrency | E0701 `go` non-Unit, E0702 `try` across `go`, E0703 double default, E0704 recv-arm pattern, E0705 empty select; W0701/2 mutable sharing |
| `08xx` | tests | E0801 test body type, E0802 `@test` leak, E0803 assert outside test code, E0804 fixture captures test context |
| `09xx` | lowering | E0901 IR invariant (compiler bug), E0902–E0905 `@tailrec` violations, E0906 eq-comparator budget, E0907 initialization cycle; W0901 discarded function value |
| `90xx` | evaluator | E9001–E9006 interpreter limits/invariants (test harness) |

Callee-identity warnings (W0701/W0501/W0502) see through `let
mk = Chan.make`-style value aliases, including multi-hop chains.

## `//gom:allow` and `--strict`

A `//gom:allow CODE...` comment in a `.gom` file demotes a
relaxable code to a warning at that file's occurrences (never
silent — the diagnostic still prints). Relaxable codes: E0301,
E0302. Naming a warning code drops that warning from the report
entirely — e.g. `//gom:allow W0901` silences the discard lint when
dropping a function value is intentional. Unknown, non-relaxable,
or malformed directives warn W0003. Misplaced or ineffective known
directives warn W0009, malformed known-directive payloads W0010, and an
unusable `//gom:role-method` claim W0011 in the main module or explicit
input; external dependency `.gomi` files ignore those metadata warnings
for forward compatibility. Spec appendix A indexes every
`//gom:` directive with its arguments and attachment rules.

`gom check|build|test --strict` exits non-zero when any warning
was emitted — use it in CI so warnings can't land silently.
`--strict=CODES` (e.g. `--strict=W0701,W0501`) limits the exit
to the listed codes; other warnings still print but don't fail.
`--strict` disables `gom build`'s incremental cache (a cached
pass must not mask warnings).

## Diagnostic work loop

1. `gom check f.gom` → read first error only (phases stop at the
   first error boundary — later messages are often downstream noise).
2. `gom explain CODE` prints the code's full write-up + example; `gom explain --search QUERY` / `--concept NAME` searches the smaller concept catalog behind related codes.
3. If the error doesn't match what this guide promises, trust the
   check — documentation may lag the compiler.
4. `gom dump -phase=check f.gom` shows the typed AST the checker
   produced when you need the compiler's view.
