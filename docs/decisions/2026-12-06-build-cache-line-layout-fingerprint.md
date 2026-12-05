# build cache line-layout fingerprint

- 状態: 採用（wave95 lane B、[検証](../sketch/2026-12-06-wave95-lane-b-cache-line-layout-verify.md)）
- 日付: 2026-12-06
- Supersedes: [incremental-build-cache](2026-11-18-incremental-build-cache.md)の「`.gom` inputの位置情報はcache keyから完全に除外する」部分

## 決定

`gom build` cacheの`.gom` input fingerprintを2部構成にする。

1. 従来のcanonical token hash（comment・blank・位置を除いた意味部分。`test` / `@test`宣言はdrop）
2. 実tokenの開始行・終了行だけを並べたline-layout fingerprint（同じくtest宣言はdrop。columnとbyte offsetは入れない）

generated Goは`//line file:N`でsource行へ戻るため、commentやblank lineの追加で宣言行が動いたときは意味が同じでもartifactを再生成する。一方、trailing comment追加や行内spacing変更のように行位置が動かない編集ではcache hitを維持する。

`.gomi` dependencyのfingerprintは従来どおり意味部分だけにする。依存先interface自身の行位置はconsumerのgenerated `//line`へ写らないためである。

## 境界

- test宣言の内部編集は意味hashを動かさないが、その編集が後続のimplementation tokenの行を動かせば再生成する。generated artifactに写るのはimplementation側の行位置なので、このmissはartifact freshnessに必要である。
- test宣言が後続implementation tokenの行を動かさない編集ではhitする。
- line layoutはtoken単位の開始/終了行だけを見る。複数行stringの終了行はconstruct end positionへ影響し得るので終了行も残す。

## 却下した案

- raw source hash: commentや行内formattingだけでも全てmissし、formatting-only editをcache hitさせる元設計を失う。
- positionを完全に無視する従来方式: cache hitが古い`//line`を残し、Go toolchain diagnostic/debugger/profilerの位置がsemantic regenerationまでずれる。
