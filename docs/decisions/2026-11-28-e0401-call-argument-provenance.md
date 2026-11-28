# E0401 call argument provenance

- 状態: 採用・実装済み（wave59 lane C）
- 日付: 2026-11-28

## 決定

E0401 provenance を呼出し引数へ広げる。ただし v1 は **statically resolved な Gom callee** に限定し、parameter type を明示注釈で宣言した parameter だけを対象にする。対応する argument の最終 conformance mismatch に、その parameter type annotation の位置を `expected type declared here` label として付ける。

対象:

- local / imported `.gomi` / stdlib の `fn` symbol。`@extern fn` も Gom 側 signature が contract なので含める
- user-defined constructor。payload slot の宣言位置を parameter annotation 相当として扱う
- curried / flattened parameter、labeled argument、partial application で供給済みの argument

対象外:

- Go function / Go method / Go interface method。Go source position は `.gom` 位置へ戻せない
- `@method` 経由の method call。receiver を落とした index mapping が別途必要
- function value / alias / unknown callee。callee symbol から宣言へ辿れない
- deferred member replay。現行の deferred member は record/Go struct field か Go method に確定し、対象となる Gom `fn` / constructor callee には到達しない。function-typed field も callee symbol が fn/ctor ではないため function value と同じ扱いとする
- over-applied argument、unmapped/duplicate label、error recovery slot
- builtin constructor など `.gom` / `.gomi` の宣言位置を持たない callee
- parameter type が callee の type parameter を含む場合。`x: a` は `Int` を直接宣言していないので、record field と同じく単一 provenance では事実として偽になる
- generic record field。従来どおり別論点

## parameter span ownership

`types.FuncParam` は型だけを持ち span を持たない。型表現へ span を混入させず、callee symbol から宣言 syntax へ辿って flattened parameter index に対応する provenance table を作る。

`resolve.Symbol.Def` は local `fn` では `syntax.FnDecl` を指し、imported `.gomi` でも loader が同じ symbol identity を保持するため interface file 内の declaration node に辿れる。v1 の table は次の規則で作る。

1. `FnDecl.Params` の明示 `Type` annotation は、flattened index の先頭 `len(Params)` 件に対応する
2. `Ret` が `TypeFn` を返す場合、その `TypeFn.Params` を再帰的に flattened parameter list へ連結する。type alias や named type の内側に隠れた parameter には provenance を付けない
3. parameter 自体に明示注釈がない、または宣言型が callee の type parameter を含む場合は、その index を absent にする
4. constructor では payload `fieldInfo.sp` を使い、record field provenance と同じ型パラメータ判定で absent にする

この table は type ではなく checker の付加メタデータとして持ち、instantiation 後の型から逆引きしない。

## index mapping

`checkGomApply` / `replayGomApply` は argument ごとに flattened parameter index `pi` を既に計算している。provenance lookup は `ArgToParam` を後読みせず、この `pi` を直接使う。labeled argument が returned-function level を埋める場合も、同じ flattened index domain に従う。spread expansion が `pi` を保存する経路でも同じ規則を使う。

## 対象外にする理由

partial に見えるが、callee symbol と flattened index が両方ある範囲では false positive を避けられる。逆に function value まで広げると、型だけでは「どの宣言が expected type を導入したか」を一意に決められない。Go callee に広げるには Go source position mapping が必要で、今回の `.gom` provenance とは別基盤になる。

検証記録: [調査](../sketch/2026-11-28-wave58-lane-e-call-argument-provenance-verify.md)、[実装検証](../sketch/2026-11-28-wave59-lane-c-call-provenance-verify.md)。
