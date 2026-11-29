# wave63 lane B: generated `.go` placement / ephemeral build 境界調査

- 日付: 2026-11-29
- 状態: 調査記録（規範ではない）
- lane scope: 調査と decision のみ。実装しない

## 結論

beside-source emit を canonical placement として維持し、`gom run` / CI / cache 向けの out-of-tree overlay は v1 の既定経路にしない。commit/ignore は利用境界で分け、external module から使う library は `.gomi` と generated `.go` を artifact として publish する。決定は [generated `.go` placement / ephemeral build 境界](../decisions/2026-11-29-generated-go-placement-boundary.md) に記録した。

## 現行形の確認

- spec §5 は generated `.go` を入力 `.gom` と同じ directory に書く契約を持つ。`gom build -o` は利用者が明示した入力だけを移し、自動追加 dependency は常にソースの隣へ書く
- `expandModuleLocalDeps` は同一 main module 内 import を辿り、dependency dir の direct child `.gom` を auto input として closure 収集する。workspace sibling・module cache・replace 先・stdlib には書かない（[module-local-transitive-emit](../decisions/2026-11-26-module-local-transitive-emit.md)）
- `gom run` は compile 後に generated `.go` をソースの隣へ書き、`go build` で temp binary へリンクする。`cmd/gom/run_test.go` は `shapes/shapes.go` / `shapes/ops.go` / `gomapp/main.go` ができることを固定している
- `gom test` も generated `.go` / `_test.go` を in-place に書く。tutorial harness は run 後に元状態へ戻し、clean checkout の見え方を保つ
- build cache は manifest と fingerprint の cache であり、generated output の artifact store ではない。cache hit は recorded output が disk に残っている前提で output path を報告する

## tutorial / clean checkout / lint

`tutorial/.gitignore` は `[0-9]*/*.go` と step 26 nested generated output を ignore し、step 27 の handwritten `shim.go` だけを negate している。clean checkout で実際に確認すると、step 27 の Go package は `shim.go` だけだった:

```text
$ go list -f '{{.ImportPath}} GoFiles={{.GoFiles}}' ./tutorial/27-extern-shim
github.com/podhmo/gom/tutorial/27-extern-shim GoFiles=[shim.go]
```

この状態では staticcheck は generated `main.go` の caller を見られない。step 27 は `//lint:ignore U1000 hashString is called from generated main.go.` で、その理由を shim 側へ明示している。`testdata/multifile` は generated output がないと import が解けない fixture なので `.staticcheck-skip` を持ち、`scripts/check-staticcheck.sh` が module 単位で skip する。

つまり lint 問題は 2 種類ある。

1. **生成すれば解ける**: application / tutorial の generated caller を先に emit してから lint する
2. **fixture として generated caller を残さない**: 理由付き lint ignore か module skip を置く

どちらも compiler が generated caller を out-of-tree に仮想化しなければ解けない問題ではない。Go lint が disk 上の package しか見ない以上、ignore 運用を選んだ project では分析条件を project 側で明示する必要がある。

## out-of-tree overlay probe

Go `-overlay` は disk にない `.go` を package 内へ仮想的に足せることを小さい temp module で確認した。

```text
plain:   main.go:5:3: no required module provides package example.com/ovtest/lib
overlay: success
```

probe は `lib/lib.go` を backing file へ overlay し、存在しない dependency package file を `go build` から見せた。したがって technical feasibility はある。一方で `go help build` の制約と Go module model から、次は overlay では解けない。

- gom を介さない plain `go test` / `go build` は overlay file を知らない
- editor/gopls は別途 overlay 設定が要り、CLI overlay の運用をそのまま引き継がない
- module zip や downstream consumer には overlay backing file が入らない
- GOMODCACHE 内 file は overlay で replace できない
- `go test` / `go run` の実行時パスや test binary 生成には制約がある

dependency を cache dir に materialize して overlay する設計は、`gom` がすべての Go 起動を仲介する閉じた面では成立しうる。しかし Gom の generated Go は Go toolchain から直接使える成果物という design 目標と衝突し、interop/debugging の面を狭める。

## 比較

| 案 | 利点 | 問題 | 判定 |
| --- | --- | --- | --- |
| beside-source emit（現行） | Go tool/IDE/debugger が同じ package layout を見る。`@extern` drift を通常の `go build` が拾う。module-local emit が自然 | generated file が worktree に出る。commit/ignore 運用が要る | 採用 |
| generated `.go` を常に commit | clean checkout で Go tool/lint が完結。external module consumer に配れる | application/tutorial では diff noise と stale 管理が増える。生成物の手編集防止は別途要る | library boundary では必須、application では任意 |
| generated `.go` を常に ignore | worktree が源ソース中心。再現性は compiler から得られる | lint/typecheck/IDE は生成後でないと見えない。external module publish では link 不可 | main module 内 app/fixture に限定 |
| out-of-tree overlay/cache | worktreeを汚さず `gom run` を高速化できる可能性 | plain Go tool・editor・module zip・GOMODCACHE を救えない。artifact store/copy-back/overlay 管理が要る | v1 不採用 |
| module copy/scratch build | source tree を完全に read-only にできる | module 全体 copy、replace/workspace/embedded asset path の再構成が重い。`gom run` ごとの cost が大きい | 不採用 |

## cache と CI の境界

現行 build cache は compile を skip するための manifest cache であり、generated `.go` を保存しない。hit 時は output が既に disk にあることを前提にする。この形は beside-source emit と整合する。artifact store 化しても copy-back すれば同じ generated file を作るため worktree 上の見え方は変わらず、copy-back しなければ overlay が必要になる。

CI については、generated output を ignore する project では `gom build` / `gom test` を Go lint/typecheck より先に実行するのが素直な順序である。ただしこの repository の tutorial harness は generated output を run 後に消して clean checkout の状態を保つため、step 27 のような fixture は lint 注記のほうが安定する。CI 側で生成物を残す順序へ変えると、test harness の restore 方針と lint 対象が暗黙に結び付く。

## D-4 への入力

- tutorial/examples の application layout は generated output ignore を選んでよいが、`gom build`/`gom test` が生成先であることを quick start で明示する必要がある
- library/module boundary example を作るなら、`.gomi` だけでなく generated `.go` を publish する layout にする。そうでなければ external module consumer が Go link できない
- `.staticcheck-skip` は test fixture 向けの escape hatch であり、ユーザー向け canonical layout にはしない
- `gom install` や external dependency artifact を扱うまでは、out-of-tree materialization を D-4 の前提に入れない

## 残件

- 実装なし。spec §5 へ external module artifact の境界を反映済み。design / guide 側の追加同期が要るかは closeout の索引 sweep で確認する
- external artifact distribution（`gom install` 相当）や LSP 上の go-tool 診断を設計するときに、overlay/virtual filesystem を別 decision として再評価する余地がある
