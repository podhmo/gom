# generated `.go` placement / ephemeral build 境界

- 状態: 採用
- 日付: 2026-11-29

## 状況

`gom build` / `gom test` / `gom run` は生成 `.go` を入力 `.gom` の隣へ書く。同一 main module 内の依存 package も driver が推移的に compile し、依存 output は常にソースの隣へ置く。tutorial や test fixture では生成物を gitignore しているため、clean checkout には `.gom` と handwritten `.go` shim だけが残り、Go lint からは将来の generated caller が見えない。

一方で Go 側の package identity は directory 上の `.go` ファイル集合である。`.gomi` は Gom 側の typecheck boundary だが、Go linker / `go/types` / gopls / module zip は `.gomi` から implementation を復元しない。

## 決定

generated `.go` の canonical placement は **beside-source emit のまま維持**する。`gom run` や CI 向けに out-of-tree overlay/cache を既定経路へは導入しない。

1. `gom build` / `gom test` / `gom run` は生成 `.go` をソースの隣へ書く現行契約を変えない。module-local dependency emit も同じ。生成物は人が編集するソースではないが、Go toolchain から見える実 artifact としてその場に置く
2. commit/ignore の境界は利用境界で決める
   - main module 内だけで使う application / tutorial / test fixture は、生成物を ignore してよい。ただし Go lint や手動の `go test` を通す前に `gom build` / `gom test` で生成する運用が要る
   - external module・workspace sibling・replace 先など main module の外から利用する library package は、`.gomi` と generated `.go` を artifact として publish する。v1 の実用的な形は generated `.go` を commit すること。gom は別 module の dir へ生成物を書かず、module cache を書き換えないため、`.gomi` だけの source-only publish では Go link が成立しない
   - compiler 同梱 stdlib は toolchain artifact なので generated `.go` を commit し続ける
3. ephemeral build に伴う lint 境界は project 側の運用として扱う。generated caller がない clean checkout で handwritten backing が unused に見える場合は、生成してから lint するか、fixture のように根拠を書いた scoped `//lint:ignore` / `.staticcheck-skip` を使う。compiler が存在しない caller を lint へ見せる汎用機構は持たない
4. Go `-overlay` は missing file を仮想的に足せるが、すべての `go` 起動を gom が仲介する場合だけの仕組みであり、plain `go test`、editor/gopls、module zip、GOMODCACHE 内 package を救えない。v1 の既定にはしない。build cache も generated output の artifact store へ拡張せず、実 output が disk にある前提の compile-skip manifest に留める
5. D-4 module 配置整理はこの境界を前提にする。application example は generated output ignore を許し、library/module boundary example は generated `.go` と `.gomi` を publish する layout を示す

## 理由

- beside-source emit は generated Go が readable/debuggable で、panic stack、debugger、`go build`、IDE、handwritten Go consumer が同じ directory layout を見る。`@extern` backing の signature drift も通常の Go compiler boundary で検出できる
- Go package identity は directory identityなので、dependency output だけを `-o` や cache dir へ flatten すると import path と一致しない。overlay なら仮想化できるが、gom が呼ばない Go command・editor・ downstream module consumer には効かない
- generated output を artifact store に入れて copy-back しても、最終的には同じ beside-source file を作る。compile を省く cache と worktree を汚さない目的は両立せず、copy-back しないなら overlay/virtual filesystem の複雑さが要る
- clean checkout の lint 問題は compiler placement の欠陥ではなく、generated caller を commit しない ephemeral fixture の分析条件である。scoped lint 注記や CI 順序のほうが小さい

## 将来の余地

`gom install`、external dependency artifact、LSP の go-tool 診断を本格化するときに out-of-tree materialization を再評価してよい。採用条件は、少なくとも `go build` / `go test` / gopls / module zip / GOMODCACHE の境界をまたいだ end-to-end prototype で、beside-source emit と診断位置が劣化しないことを確認すること。

調査記録: [sketch/2026-11-29-wave63-lane-b-generated-placement-verify](../sketch/2026-11-29-wave63-lane-b-generated-placement-verify.md)。
