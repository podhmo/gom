# wave86 lane B: durable private-name claim 検証

- 日付: 2026-12-04
- 対象: wave86 lane B（小・条件付き実装）
- 入力: [wave85 lane F調査](2026-12-04-wave85-lane-f-gomi-regeneration-load.md)、[wave86 prompts](2026-12-04-wave86-prompts.md)

## 結論

`//gom:private type T` をauthor-writtenなdurable private-name claimとして採用する。同名の実装型があれば、record/sumなどの本体形状や型パラメータ数が変わっても公開面へ戻さない。`fn` / `let` のname-only形はこのlaneでは実装しない。auto-generated exact claimの規則も変えない。

## red確認

実装前に `TestInfoDurablePrivateTypeClaimSurvivesShapeChange` を追加し、最初の再生成時点でredを確認した。prior `.gomi` が `//gom:private type Secret` を持っていても、canonical declaration `type Secret = { x: Int }` と一致しないため、従来どおり `Secret` が公開面へ出た。

```text
package lib

type Secret = { x: Int }

//gom:result-notaint public 0
fn public () -> Int
```

## 実装

- `scanPrivate` は `//gom:private type T` をinterface syntaxのabstract type declarationとして従来どおりparseできることを利用し、型パラメータを持たないabstract形を `durableType` claimとして識別する
- regenerationでは、同名の実装型があればcanonical declaration比較をせず隠し、claimを次のdraftへcarryする
- explicit public declarationが同名にある場合は従来どおり公開宣言を優先し、矛盾するprivate claimは落とす
- concrete declarationを持つexact private claimの比較は変更しない
- `fn` / `let` のname-only形はinterface declarationとして成立せず、directive専用parserが要るため対象外

## 検証

`TestInfoDurablePrivateTypeClaimSurvivesShapeChange` で確認した。

1. `type Secret = { x: Int }` が `//gom:private type Secret` で隠され、claimがcarryされる
2. 実装をsum type `type Secret = | Token String | Missing` へ変えても公開面へ戻らず、claimが残る
3. 実装をparameterized record `type Secret a = { x: a }` へ変えても公開面へ戻らず、claimが残る

あわせて既存の `TestInfoCarriesPrivateClaims` / `TestInfoPublicDeclarationOverridesPrivateClaim` で、exact claimと公開宣言優先の挙動が変わっていないことを確認した。

- `go test ./cmd/gom -run 'TestInfo' -count=1`: pass
- `go test ./internal/iface -count=1`: pass

## scope外・残件

- `fn` / `let` のname-only private claim（例: directive専用の軽いparserが必要な形）は未実装。type claimの運用効果を見て別decisionへ分ける
- wildcard/grouped private claimは明示的な見送りのまま
- auto-generated exact claimは変更していない。新規lowercase `fn` / 単一名`let`には従来どおりcanonical宣言付きclaimが出る
- 実装型が消えた場合はcarry対象のmemberがないためclaimも再生成で落ちる。durableなのは宣言shapeの変化に対してであって、削除後の永続化ではない
