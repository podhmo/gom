# prior `.gomi` の transparent alias spellingを再生成draftへcarryする

- 状態: 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave86-lane-a-alias-spelling-carry-verify.md)）
- 日付: 2026-12-04

## Problem

`type alias Mode = Int`のようなtransparent aliasは型の同一性へ影響しないが、公開APIの読み手には意味のある名前である。いったん `.gomi` の公開宣言を `fn parse (mode: Mode) -> Int` へ整えても、`gom info` の再生成はtyped signatureのexpanded形だけを見るため `fn parse (mode: Int) -> Int` へ戻していた。wave85 lane Fでは、このspelling喪失がgoast規模の `.gomi` 再生成diffを読みにくくすることが分かった。

一方、compiler coreの型表現へalias provenanceを残すのは、transparent aliasをcanonical型として扱うunification/equality/lower/codegenの前提へ触れるため過大だった。

## Decision

`gom info` の再生成では、prior `.gomi` の公開宣言が同じpackageのarity-0 transparent aliasを使っている場合に限り、その宣言が意味するexpanded signature / type bodyが実装と変わっていないとき、priorの宣言文言を再生成draftへcarryする。

正規化の正はtextual normalizationではなくtyped surfaceである。`runInfo`は既存 `.gomi`をinterfaceとしてcompileし、エラーがなければ`iface.Surface`を`internal/iface`のdraft生成へ渡す。draft側はprior/implementationの両surfaceが同じcontractを示すときだけprior文言を使う。alias spellingはdocumentationであり、conformance上の意味へ格上げしない。

安全側の制限として、parameterized aliasとimported aliasは対象外、`fn`のarity narrowingはcarryしない、abstract type bodyは既存のexplicit abstract claimへ任せる、attributeを持つ`fn`と複数名`let`はcarryしない。carryした文言のimport qualifierは再生成draftのimport aliasへ書き換える。

## 採らなかった案

### typed typeへalias provenanceを残す

不採用。transparent aliasをcanonical型として扱うcompiler core全般へ影響する。spellingは型の意味ではないので、得るものに対して広すぎる。

### implementation `.gom` のsurface annotationから拾う

不採用。explicit annotationには効くが、inferred signatureとの合成やcurried/labeled parameterの対応付けが要る。公開APIの意図は最終的に `.gomi` 側の所有物なので、prior `.gomi`を種にする方が所有モデルに合う。

### canonical textを文字列比較してaliasだけ展開する

不採用。type expressionの構文位置やimport qualifierの衝突を文字列だけで扱う必要があり、normalized formの曖昧さが残る。interfaceをcompileしたtyped surfaceなら、transparent alias展開とimport identityを既存のcheckerへ任せられる。

## 影響

一度 `.gomi` で整えたarity-0 transparent alias spellingは、expanded signatureが変わらない限り`gom info`再生成で失われない。alias targetやsignatureが変われば従来どおりexpanded形へ更新される。`gom check` / conformanceの意味は変わらない。

この lane の検証中に、interface/implementationのalias target不一致がE0603になる前にpanicする既存bugが見つかった。これはspelling carryの安全条件（expanded signatureが変わったとき更新されること）を検証する経路だったため、同じlaneで診断へ修正した。

## Verification

wave86 lane Aとして、red fixture先行で `Mode` spelling喪失を確認し、carry・import alias追随・expanded signature変化での不carry・parameterized alias除外を `cmd/gom` testsで確認した。詳細は [検証レポート](../sketch/2026-12-04-wave86-lane-a-alias-spelling-carry-verify.md)。
