# errorを含むunitでは宣言単位のlower/codegenを行わない

- 状態: 不採用（調査済み、検証: [sketch](../sketch/2026-12-04-wave85-lane-a-independent-lower-verify.md)）
- 日付: 2026-12-04

## Problem

wave84 lane Aでresolve/checkからpatternまでの診断回復を採用した結果、1回のcompileで独立した診断は集まるようになった。一方で、errorを含むunitでも損傷していない宣言だけをlower/codegenへ進めれば、生成Goやtest artifactの一部を残せる可能性は残っていた。wave85 lane Aでは、宣言依存graphで損傷宣言だけ除外できるか、lower/codegenの入力契約を宣言単位へ分解できるかを調査する。

## 調査結果

最小probeでは、依存側の宣言に診断が出ないことを確認した。

```gom
fn broken () -> Int = missing_name
fn use () -> Int = broken ()
```

E0201は `broken` 内の `missing_name` にだけ出る。`use` は `broken` の宣言シグネチャから型付けできるため、診断spanの所在だけでは損傷宣言を特定できない。同様に、

```gom
type Bad = { value: a }
fn use (b: Bad) -> Int = 1
```

ではE0201は `Bad` の型変数 `a` にだけ出るが、`use` は `Bad` の表現へ依存する。したがって除外には少なくとも次をまたぐ依存graphが必要になる。

- fn/let/test本体の値参照（直接呼び出し、関数値、member選択、pattern constructor）
- シグネチャ、型注釈、pattern、型宣言本体、alias展開前後の型依存
- 同一unitのsibling fileをまたぐ参照
- generalized let/thunk、static alias、extern、method、test-only declarationのlower上の形状差

依存graphそのものは実装可能だが、それだけではlower/codegen契約の分解にならない。現行のlowerはfile全体とunit sibling declarationを入力に、arity/thunk/type/constructor table、static alias分類、unit scope、Core validation、ADT metadata overlay、package initialization cycle、相互tailrec検査を構築する。損傷宣言を落とす場合は、参照側だけでなくこれらのunit-level oracleと検査を同じfiltered universeで再構成しなければ、欠けた宣言を参照するCoreや初期化順の偽装を作る。

さらに生成artifactの利用価値が薄い。library packageでは `gom build` / `gom test` の `.gomi` 適合passがmemberのいずれかのerrorを検出するとgroup全体をfailedにし、interface contractを検証できないpackageのoutputを書かない。これはerror unitのpartial outputを残しても、現行contractでは利用できないことを意味する。package mainには `.gomi` contractがないが、compile自体はerrorで失敗し、`gom run` は実行しない。生成されても宣言が欠けたGo sourceは、editor inspectionやincremental buildの正規artifactではなく、Go側で後続compileへ使える完全なpackageでもない。

## Decision

errorを含むunitで独立宣言だけlower/codegenへ進める案は不採用とする。resolve/check/patternのいずれかにerrorがある限りlower/codegenへ進めず、生成outputを出さない現行契約を維持する。

宣言依存graphの構築費用と、lower/codegenのunit-level invariantをfiltered universeへ分解する費用に対し、残るartifactの利用価値が小さい。診断回復の価値はwave84 lane Aのresolve/check→patternまでの独立診断収集で既に得られている。

## 採らなかった案

### 診断spanが触れていない宣言だけlowerする

不採用。上のprobeどおり、`fn use () -> Int = broken ()` や `fn use (b: Bad) -> Int = 1` は損傷へ依存しながら診断spanを持たない。span基準ではunsafeなpartial outputになる。

### package mainだけpartial outputを許す

不採用。実装境界はpackage種別で分岐するほど単純ではなく、出力はerrorを含む不完全なmain packageに留まる。`gom run` は実行せず、利用者がその `.go` を正規artifactとして使う経路もない。

### `.gomi` contractをpartial outputに合わせて緩める

不採用。`.gomi` はpackage全体の公開面の契約であり、error時だけmember欠落を許すと生成artifactの意味が入力sourceと大きくずれる。error中の編集作業を助ける価値は、compiler diagnosticsとinspectが担う。

## 影響

言語・CLIの利用者向け挙動は変わらない。`gom check` / `gom build` / `gom test` はerror unitの診断を報告し、lower/codegenへ進まず生成outputを書かない。wave84 lane Aのsuppression matrixと独立診断収集はそのまま維持する。

## Verification

wave85 lane Aとして、依存側宣言に診断が出ない最小probe、依存graphに必要な対象、lower/unit-level invariant、`.gomi` output withholdingのartifact contractを調査した。詳細は [検証レポート](../sketch/2026-12-04-wave85-lane-a-independent-lower-verify.md)。
