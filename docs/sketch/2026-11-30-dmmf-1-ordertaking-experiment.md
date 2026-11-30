# DMMF-1 experiment: OrderTaking bounded context by clean-env subagents

- Date: 2026-11-30
- TODO item: DMMF-1
- Branch: `devin/1796024281-wave67-closeout` (post-wave67 — record literal
  inference improvements, `List.traverse_result`, `Result.sequence`, E0301
  text, short-circuit `&&`/`||`, `@extern`/`@method` all landed)
- Issue: https://github.com/podhmo/gom/issues/401 (per-arm comments)
- Materialized module: [experiments/dmmf-order-taking](../../experiments/dmmf-order-taking/)
- Prior art: [fit report](ja/2026-11-26-dmmf-order-taking-fit.md)

## Method

Same clean-environment scheme as the GUIDE-DIST-1 wordfreq arms: three
background subagents, one identical task (`task.md` written as functional
requirements — staged records, opaque value types, two-package visibility,
Go-facing `(T, error)` entry, JSON DTO + tagged-union events, panic-capture
adapter — without naming the `.gomi`/`@extern`/literal-prefix mechanisms).
Workdirs under `/tmp/gom-dmmf-exp/arm-{a,b,c}/work/` with `replace
github.com/podhmo/gom => /tmp/gom-dmmf-exp/gomlib` (rt/ + stdlib/ extracted,
simulating a published runtime module). Reading the gom repo, other arms,
and prior experiment dirs was forbidden; gomlib dependency source was
allowed as normal dependency reading.

| Arm | Documentation given | gom invocations | Result |
| --- | --- | --- | --- |
| A | none (binary + gomlib only) | ~38 | success — all 7 requirements, 7 tests |
| B | gom-agent-guide | ~26 | success — 1 blocking diagnostic total |
| C | gom-agent-guide + idiomatic-gom | 27 | success |

All three produce `domain`/`workflow`/`api` gom packages plus hand-written
Go adapters, `go test ./...` green. arm-A's journal (~200 lines), arm-B's
(~170) and arm-C's (~210) were the primary data; `experiments/dmmf-order-taking/`
materializes arm-C's implementation (the most idiomatic: `@method` Go
entry, `@extern` panic adapter, `Failure` record implementing `error`).

## The 9 fit-report frictions, after real work

| # | Friction | Verdict after DMMF-1 |
| --- | --- | --- |
| 1 | record literal inference | **Mostly dissolved.** B/C used `Type { ... }` prefixes and expected-type inference freely — zero E0407 between them. arm-A (no guide, never discovered the prefix syntax — it is not exercised in stdlib) hit E0407 twice and **changed the model** (distinct field names) to escape — the residue is discoverability, not capability |
| 2 | type-name module | Still absent; **E0607 made it worse than expected** — `fn string50` collides with `type String50` in emitted Go, forcing `new_*`/`make_*` names (all 3 arms). The F#-style `String50.create` module *and* the natural lowercase ctor name are both unavailable |
| 3 | friend visibility | `.gomi` = airtight **gom-level** boundary (verified by negative-test packages in A/B). **Go-side sealing is impossible**: abstract types still emit exported variant structs/defined types, and `.gomi`-unlisted *types* emit exported Go names too (only `fn`/`let` lowercase). arm-A closed scalars by wrapping hand-written sealed interfaces (`type String50 = { s50: values.String50 }` → named type over sealed iface) — airtight except nil/zero value and sum-type variant structs |
| 4 | traverse helpers | **Dissolved** — all arms used `List.traverse_result` (`Result.sequence` unused but present) |
| 5 | panic capture | Writable but **the top fight** (all 3 arms): `Protect[T](func() T)` can't be called through `Go.func0` — the adapter insists on remapping `Result` returns to Go `(T,error)`, so `func() Result[X, NonGoError]` thunks are impossible (E0510); generic `Protect[T]` via `import go` also fails (`Go.Func0 ?1` never unifies, gom lambdas don't auto-adapt to `Go.Func0` params). Both workarounds landed: record-boxed thunk (B) and `@extern` + `func(struct{})` backing (A, C) |
| 6 | JSON tagged union | Hand-written conversion required, as designed — B used Go-side `json.Marshaler`, C used `Go.Map String Go.Any` map-of-tag→payload, A used `Ptr`+`omitempty` DTO. All hit the **1-field-record→defined-type trap**: json tag silently drops (spec-documented but not guide-documented) |
| 7 | exact decimal | All three chose int64 cents independently — the recommended alternative holds |
| 8 | constructor name collision | Did not trigger (only one `Validation` case needed), but the *emitted-name* collision axis (E0607, member vs type) hit all three — the collision problem in practice is member-vs-type, not ctor-vs-ctor |
| 9 | zero value bypass | Confirmed real: `.gomi` stops gom consumers only; `Ptr.new`, `json.Unmarshal`, and exported variant structs all bypass validation on the Go side. Mitigations are convention (DTO boundary) or arm-A's sealed-interface wrap |

## New findings beyond the 9

- **E0510/Go.funcN Result-remap wall** — `func() Result[X, NonGoError]`
  thunks unadaptable; `Go.Func0 ?1` (generic func param) never unifies;
  `Unit -> T` emits `func(struct{}) T`, not `func() T`. The panic-adapter
  pattern needs `@extern` — undocumented in the guide.
- **E0607 member/type emitted-name collision** — `new_*`/`make_*` ctor
  naming is forced, not stylistic.
- **1-field record → defined type interactions**: drops `json` tags
  (spec-documented), and `@method` on one over an interface underlying
  passes `gom check` but fails `go build` (no method on defined type over
  interface) — check-vs-build drift.
- **Doc drift in gom-agent-guide**: "fn → curried `func(A) func(B) C`" —
  top-level fns emit flat; curry adapters materialize at value-use sites.
- **Newline rules cover expressions only**: `fn` signatures can't break
  between param groups (E0101 ×54 for arm-C), and multi-line record *type*
  declarations need a trailing comma before a `}` on its own line.
- **Cross-package variant names in patterns need `pkg.` qualification**
  (arm-A, E0201 — discovered by error).
- Discovery paths work without docs: `gom explain` catalog + stdlib
  source reading taught arm-A `.gomi`, `@extern`, `Go.funcN`, struct
  tags — but type-prefixed record literals went undiscovered (stdlib
  doesn't exercise them).

## Verdict

DMMF OrderTaking is **writable end-to-end** — all three arms shipped a
working bounded context including panic capture and Go-facing `(T,
error)` APIs. The remaining real friction concentrates on the
**Go-side boundary** (no emitted-name sealing; `Go.funcN` thunk
adaptation), not on the domain-modeling surface. Skill documentation
cuts the cost ~30% (38 → 26/27 invocations) and idiomatic-gom steered
the panic adapter to the cleaner `@extern` solution — the doc gaps it
left are itemized in docs/implementation-gaps.md.
