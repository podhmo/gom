# wave79 lane A `gom inspect` cross-package implementation jump 検証

- 日付: 2026-12-03
- lane: wave79 A（INSPECT-IMPL-JUMP）
- 対象: [gom-inspect-next-vertical-slice](../decisions/2026-12-03-gom-inspect-next-vertical-slice.md) の実装

## 実装

dependency symbolのdefinitionが `.gomi` を指すとき、その `.gomi` と同じ directory の direct sibling `.gom` をparseし、対応 declaration へjumpする。

- 対象: `fn`（name ident）、`let`（VarPat binder）、type（type name）、sum variant constructor（variant name。owner type名がsymbolにあれば優先照合）
- `.gom` のparseはdirectoryごとにcache。implementationがない（hand-written Go stdlib等）・parseできない・対応を特定できない場合は `.gomi` definitionへfallback
- doc commentはimplementation declaration側を優先し、なければ `.gomi` 側
- response shapeは変更なし（`symbol.definition` が `.gom` fileを指すだけ）

## 検証

- `cmd/gom` test: `TestInspectHoverDependencyImplementationJump` — fn `add` が `dep.gom:4` へ、constructor `Circle` が variant行 `dep.gom:7` へjumpすること、implementation docが返ることを確認。`.gom` を持たないdepは従来test（`TestInspectHoverDependencyGomiDefinition`）のまま `.gomi` fallbackを確認
- module-layout dogfood（`/tmp/gomnew`）:
  - `textkit.make_slug` (main.gom:7:22) → `textkit.gom:15:4`（implementation。wave78 I2では `textkit.gomi:12` だった）
  - constructor `textkit.Lower` (main.gom:7:40) → `textkit.gom:5:5`（`| Lower` variant行）
  - `textkit.slug_text` (main.gom:8:31) → `textkit.gom:17:4`

## spec / docs

- spec §12の `gom inspect` 項を更新: `.gom` implementation jumpを持つこと、fallback規則、残り非対象（references/rename/workspace fuzzy search/registry doc search）を明記。従来の「implementation jumpは持たない」を撤回
- decision [gom-inspect-next-vertical-slice](../decisions/2026-12-03-gom-inspect-next-vertical-slice.md) の状態を実装済みへ更新

## checks

- `gofmt -l .` — 空
- `go vet ./cmd/gom` — pass
- `go test ./cmd/gom` — pass
- `go test ./...` — pass（CI相当）
