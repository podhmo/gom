# wave85 lane A: error unitの独立宣言lower/codegen調査

- 日付: 2026-12-04
- lane: wave85 A
- decision: [error-unit-independent-lower](../decisions/2026-12-04-error-unit-independent-lower.md)
- 前提: [wave84 lane A検証](2026-12-04-wave84-lane-a-error-recovery-verify.md)、[error recovery suppression matrix](../decisions/2026-12-04-error-recovery-suppression-matrix.md)

## 目的

errorを含むunitでも、損傷していない宣言だけlower/codegenへ進められるかを調べる。宣言依存graphで損傷宣言だけ除外できるか、lower/codegen契約を宣言単位へ分解できるかを見る。error outputの利用価値が薄い場合は現状維持をdecision化する。

## 最小probe

依存側に診断が出るかを、2つの最小入力で確認した。probeは `/tmp/gom-wave85-probe` に置き、`go run ./cmd/gom check -format text <file>` で実行した。

### 値依存

```gom
package main

fn broken () -> Int = missing_name

fn use () -> Int = broken ()

fn independent () -> Int = 1

fn main () -> Unit = ()
```

結果は `missing_name` へのE0201だけだった。`use` は `broken` の宣言シグネチャから型付けできるため、依存側の本体には診断が出ない。診断spanが触れていない宣言をlowerへ通すと、`broken` を除いたunitに `use` だけ残す危険がある。

### 型依存

```gom
package main

type Bad = { value: a }

fn use (b: Bad) -> Int = 1

fn independent () -> Int = 1

fn main () -> Unit = ()
```

結果はtype variable `a`へのE0201だけだった。`use` は `Bad` の表現へ依存するが、診断は型宣言側にだけ出る。record/sum/aliasを含む型依存もgraphへ入れなければ unsafe である。

## 依存graphに必要な範囲

prototypeを本実装へ進める場合、少なくとも次をまたぐ宣言依存graphが必要になる。

- 値参照: `check.Var`、`check.Apply` のcallee、`check.MemberExpr`、pattern constructor
- 型参照: fn signature、let/test本体の式型、parameter/pattern type、type annotation、record/sum field type、alias body、型引数
- unit参照: sibling fileをまたぐfn/let/type/constructor参照
- lowering shape: generalized value-let thunk、static alias、extern declaration、method forwarding、test-only declaration

`internal/eval/buildInitGraph` はtyped declaration上のpackage initialization graphを既に持ち、`lower.CheckInitCycles` はlowered Core上の対応するgraphを持つ。ただしこれらは初期化順のためのvalue dependencyであり、型依存、test実行依存、type declaration自体の損傷伝播をカバーしない。そのまま宣言除外には使えない。

## lower/codegen契約の分解コスト

現行の `lower.File` は「file全体がtype/pattern checkを通った」ことを前提にし、unit sibling declarationを `Env.Siblings` として受け取る。そこから次を構築する。

- declaration arity/thunk/type/constructor table
- static alias分類
- file-local type/constructor oracle
- `core.File.Unit` のunit scope
- Core validation
- unit横断のinitialization cycle / mutual tailrec検査
- generic ADT instantiationのunit metadata overlay

損傷宣言だけ除くには、これらを個別宣言へ分解するのではなく、unit全体をfiltered universeとして一貫して再構成する必要がある。例えば `broken` を落として `use` を残せばundefined referenceになり、`Bad` を落として `use` を残せばrecord representation oracleが欠ける。依存graphで利用側も落とす場合でも、`.gomi` exported surface、ADT overlay、test artifact、package initialization checkerが同じfiltered universeを見なければ、出力はunitの一部であってもpackageとしては意味を持たない。

## artifactの利用価値

調査の決定的な点は、partial outputを作っても現行artifact contractではほぼ利用できないことだった。

- library package: `cmd/gom` の `checkInterfaces` はmember resultのいずれかにerrorがあるとgroupをerroredとみなし、そのpackageのinterface contractを検証できないため `failGroup` で全outputをwithholdする。partial outputをlower/codegenが作っても、`gom build` / `gom test` は書かない。
- package main: `.gomi` contractはないためoutputを書く余地はあるが、compile report自体はerrorで、`gom run` は実行しない。宣言が欠けたGo sourceは完全なpackageではなく、利用者が正規artifactとして消費する経路もない。
- editor/inspect: 編集中の利用者へ価値を返すのはdiagnosticsとinspectであって、欠けた宣言を含むgenerated Goではない。wave84のcross-phase recoveryはその価値を既に改善している。

したがって、宣言依存graphとlower/codegen filtered universeの実装費用に対し、得られるartifactの利用価値は小さい。

## 採否

不採用。errorを含むunitではlower/codegenへ進まない現状維持とする。decisionへ記録した。

## 検証コマンド

- `go run ./cmd/gom check -format text /tmp/gom-wave85-probe/value.gom`（exit 1、E0201は `missing_name` のみ）
- `go run ./cmd/gom check -format text /tmp/gom-wave85-probe/type.gom`（exit 1、E0201はtype variable `a`のみ）
- `go test ./internal/build -run TestSpec -count=1`（実装変更がないことの確認）

残件: なし。将来partial artifactの具体的な需要（例えばeditorが独立testだけを実行するworkflow）が出た場合でも、`.gomi` contractとunit-level invariantの再設計が前提になる。
