# wave61 lane E: multi-file/.gomi/tooling capstone 検証

- 日付: 2026-11-29
- 状態: 検証記録（規範ではない）
- lane scope: 新規 tutorial step。examples 拡張ではない。`@extern` は最小 shim 1 つ

## 変更内容

- `tutorial/26-packages-tooling` を追加
- `fraction/` を 2 file（`fraction.gom` / `ops.gom`）の library package とし、`main.gom` から import する capstone にした
- `Fraction` を `.gomi` で `//gom:abstract Fraction` の抽象 record として公開し、`gcd_impl` / `reduce` を `//gom:private` で隠した
- invariant は reduced fraction + positive nonzero denominator。client は field access も direct construction もできず、`make` / `add` 経由になる
- `@extern` は `gcd_impl` 1 つだけ。handwritten Go shim `fraction/extern.go` は generated file が無い clean checkout でも独立に compile できる形にした
- tutorial harness を拡張し、nested `.gom` を持つ step では `gom info` の regeneration stability、dependency emit、`gom run tutorial/<step>` を検査するようにした。`run.sh` も同じ分岐に同期
- generated nested `.go` は tutorial `.gitignore` で明示的に除外し、handwritten `extern.go` は commit 対象に残した

## 検証

- `gom check tutorial/26-packages-tooling/fraction tutorial/26-packages-tooling` — pass
- `gom run tutorial/26-packages-tooling` — 実出力が `expected.txt` と一致
- `gom info tutorial/26-packages-tooling/fraction` — 初回は canonical ordering に正規化、2 回目以降 byte-identical で稳定
- abstract 確認 probe: client 側の `f.num` は `Fraction has no field or method num` で E0401
- clean checkout 相当（generated `main.go` / `fraction.go` / `ops.go` 削除）で `go test ./tutorial/26-packages-tooling/fraction ./tutorial -run 'TestTutorial/26-packages-tooling' -count=1` — pass

## 観測

- `gom info` の draft は private directives を type declaration より前に canonical ordering する。最初に手書きしたコメント位置は保存されないため、committed `.gomi` は regenerate-stable な canonical 形に合わせた
- `gom run` は same-module dependency を発見し、`fraction/fraction.go` / `fraction/ops.go` / `main.go` を source tree へ emit して link した
- `@extern` implementation が generated declaration を参照しない単純な Go function なら、generated files が無い状態でも package は compile できる。この形なら generated output を commit せずに tutorial を成立させられる

## 残件

- lane F の DIAG-4 実装
- closeout で round/TODO GC/guide 同期
