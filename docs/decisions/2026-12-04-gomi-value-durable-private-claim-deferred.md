# `fn` / `let` のname-only durable private claimは現時点で導入しない

- 状態: 採用（調査済み、検証: [sketch](../sketch/2026-12-04-wave87-lane-b-value-durable-private-claim-investigation.md)）
- 日付: 2026-12-04
- 関連: [gomi-durable-private-type-claim](2026-12-04-gomi-durable-private-type-claim.md)

## Problem

`//gom:private type T` でtype名だけのdurable claimを導入したあと、`fn` / `let`にも同じ短い形が要るかが残件だった。value helperのexact private claimはsignatureが変わると公開面へ戻るため、internal helperを明示的に隠し続けたい用途ではdrift noiseがあり得る。

一方、`fn helper`や`let x`だけの形はinterface declarationとして成立しない。directive専用syntaxを足す価値があるかは、実際の負荷と意味の明確さを見て決める必要があった。

## Decision

現時点では`fn` / `let`のname-only durable private claimを導入しない。`//gom:private <declaration>`は従来どおりcanonical declarationを持つexact claimだけを意味し、signatureが変わればmemberは公開draftへ戻る。`//gom:private type T`のdurable type claimだけを残す。

再検討条件は次の両方を満たすこととする。

1. 実際の`.gomi`運用で、value helperのexact claimがsignature driftにより繰り返し公開面へ戻り、review noiseになっている証拠がある
2. malformedなexact claimと区別できる明示的なsyntax（例えば`value`を名乗る形など、要検討）と、`fn` / `let`のsurface kindをまたぐ場合の意味が小さく定まる

## 理由

- このrepo内の既存`//gom:private`は27件あり、最長でも70文字の1行だった。`fn` / `let`ではtype宣言のような長い本体を抱えず、name-only化しても行数は減らない。短縮効果はtype claimより小さい
- bench、tutorial、module-layout exampleの履歴では、これらのexact value claimは追加されて以降のrewrite/drift churnが見えなかった。少なくとも現時点では、新しいdirective syntaxを足す需要が弱い
- `let f = fn x -> x`はsurface上`fn`になり得るなど、実装上の`fn` / `let`境界は公開surfaceのkindと完全一致しない。name-onlyで`fn`と`let`を区別する意味が薄く、実質的には「value名で隠す」仕組みになる。ならば`fn` / `let`を並べた形が正しいsyntaxかは別途設計が要る
- `//gom:private fn helper`は現在は malformedなexact claimとして無視され、memberは公開側へ戻る。これをdurable claimへ読み替えると、書き損じた宣言が意図せずmemberを隠し続ける。fail-open寄りの現行挙動を変えるべきではない

## 採らなかった案

### `//gom:private fn helper` / `//gom:private let x`をそのままdurable claimにする

不採用。短いが、malformed exact claimとの区別がなく、kind semanticsも曖昧になる。需要の弱さに対してspecとguideへ残る規則が大きい。

### wildcard/grouped private claim

不採用。wave86と同じく、公開API候補を意図せず飲み込む危険が大きい。

### auto-generated exact claimを最初からdurableにする

不採用。compilerが審査前のhelperへ出すexact claimは、signature変化をauthorへ見せる安全側のseedである。authorが確認して書いたcompact claimとは区別する必要がある。

## 影響

現行のspec、guide、`gom info`出力は変わらない。`fn` / `let`を隠すには従来どおりcanonical declarationを持つ`//gom:private`行を使う。signature driftで公開面へ戻る挙動も変わらない。

## Verification

wave87 lane Bとして、repo内のprivate claim形状と履歴を調査した。実装は行わず、採否だけを決めた。詳細は[検証レポート](../sketch/2026-12-04-wave87-lane-b-value-durable-private-claim-investigation.md)。
