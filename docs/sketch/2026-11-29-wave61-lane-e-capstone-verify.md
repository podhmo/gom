# wave61 lane E: multi-file/.gomi/tooling capstone 検証

- 日付: 2026-11-29
- 状態: 検証記録（規範ではない）
- lane scope: 新規 tutorial step。examples 拡張ではない。初版は `@extern` 最小 shim 1 つ込みだったが、merge 前 feedback で step 27 へ分離

## 変更内容

- `tutorial/26-packages-tooling` を追加
- `fraction/` を 2 file（`fraction.gom` / `ops.gom`）の library package とし、`main.gom` から import する capstone にした
- `Fraction` を `.gomi` で `//gom:abstract Fraction` の抽象 record として公開し、`positive` / `gcd_impl` / `reduce` を `//gom:private` で隠した
- invariant は reduced fraction + positive nonzero denominator。client は field access も direct construction もできず、`make` / `add` 経由になる
- gcd は capstone 内では普通の Gom 再帰関数として実装し、step 26 は package / `.gomi` / tooling だけを教える形に絞った
- `@extern` は独立した `tutorial/27-extern-shim` へ分離した。`main.gom` は signature-only declaration、root-level handwritten `shim.go` が FNV-1a hash body を供給する
- tutorial harness を拡張し、nested `.gom` を持つ step では `gom info` の regeneration stability、dependency emit、`gom run tutorial/<step>` を検査するようにした。`run.sh` も同じ分岐に同期
- root-level step では generated `.gom` 対応 output / `*_test.go` を除外し、handwritten `.go` shim を scratch module へ copy するようにした。`27-extern-shim/shim.go` は `.gitignore` の broad generated-output rule から明示的に除外して commit 対象にした

## 検証

- `gom check tutorial/26-packages-tooling/fraction tutorial/26-packages-tooling` — pass
- `gom run tutorial/26-packages-tooling` — 実出力が `expected.txt` と一致
- `gom info tutorial/26-packages-tooling/fraction` — private intent 追加後は byte-identical で稳定
- abstract 確認 probe: client 側の `f.num` は `Fraction has no field or method num` で E0401
- clean checkout 相当（generated `main.go` / `fraction.go` / `ops.go` 削除）で `go test ./tutorial -count=1` — pass。`26-packages-tooling` / `27-extern-shim` を両方含む
- `go test -race ./internal/build -run FuzzCompile -count=1` — pass。multi-package seed に加え、handwritten Go backing を持つ `@extern` seed も single-file compile oracle から除外
- `sh scripts/check-staticcheck.sh` — pass。generated caller を commit しない root-level shim では U1000 になるため、step 27 では generated `main.go` から呼ばれる旨の `//lint:ignore` を shim 側へ置く

## 観測

- `gom info` の draft は private directives を type declaration より前に canonical ordering する。最初に手書きしたコメント位置は保存されないため、committed `.gomi` は regenerate-stable な canonical 形に合わせた
- `gom run` は same-module dependency を発見し、`fraction/fraction.go` / `fraction/ops.go` / `main.go` を source tree へ emit して link した
- `package main` の `@extern fn` は exported API がないため lowercase emitted name になる。step 27 では `hash_string` → `hashString` を shim 側で使い、library package では `.gomi` 公開面が exported Go name になる旨をコメントで示した
- handwritten shim は scratch module harness が自動で copy しないと single-file tutorial では成立しない。generated output と handwritten source の区別は「same-directory `.gom` 由来の file 名か」で判定する
- FuzzCompile は generated Go を単体で typecheck するため、`@extern` backing の handwritten Go が見えない。multi-package dependency emit と同じく driver-level input なので、compile fuzz seed policy 側で責務を分離した

## 残件

- lane F の DIAG-4 実装
- closeout で round/TODO GC/guide 同期
