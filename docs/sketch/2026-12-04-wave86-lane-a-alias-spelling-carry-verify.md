# wave86 lane A: prior `.gomi` transparent alias spelling carry 検証

- 日付: 2026-12-04
- 対象: wave86 lane A（小〜中・条件付き実装）
- 入力: [wave85 lane F調査](2026-12-04-wave85-lane-f-gomi-regeneration-load.md)、[wave86 prompts](2026-12-04-wave86-prompts.md)

## 結論

同じ package の arity-0 transparent aliasを使う公開宣言について、prior `.gomi` の宣言が意味する expanded signature / type bodyが実装と変わっていない範囲で、再生成draftへalias spellingをcarryするprototypeを採用した。compiler coreへalias provenanceは足さず、`gom info` がprior `.gomi`をinterfaceとしてcompileしたtyped surfaceと`internal/iface`のregeneration層で完結する。

## red確認

実装前に `TestInfoCarriesPriorAliasSpelling` を追加し、次の出力でredを確認した。

```text
fn parse (mode: Int) -> Int
```

prior `.gomi` は `fn parse (mode: Mode) -> Int` を公開宣言に持つが、typed signatureでは `Mode` が `Int` へ展開されるため、従来どおりexpanded spellingへ戻っていた。

## 実装

- `runInfo` は既存 `.gomi`を読めたとき、それをinterface inputとしてcompileし、エラーがなければ `iface.Surface` を `iface.DraftWithPriorSurface` へ渡す
- `internal/iface` はprior `.gomi`の公開宣言textをmember名で索引し、同じpackageのarity-0 transparent aliasを使う宣言だけをcarry候補にする
- carry候補でも、prior typed surfaceとimplementation surfaceが同じcontractでなければ再利用しない。`fn`はarity narrowingをcarryしないようarity一致を要求し、abstract type bodyは既存のexplicit abstract claim側へ残す
- 再利用した宣言のimport qualifierは、再生成draftが選んだimport aliasへ書き換える
- parameterized aliasはlaneの明示scope外なのでcarryしない

## 検証

- `TestInfoCarriesPriorAliasSpelling`: `type alias Mode = Int`を使うprior公開宣言の `Mode` が再生成後も残ること。alias targetを `String` へ変えたあとは `Mode` spellingが残らず、expanded signatureへ戻ること
- `TestInfoCarriesPriorAliasSpellingInTypeBody`: record type body内の `Mode` spellingもcarryされること
- `TestInfoCarriedAliasSpellingFollowsChangedImportAlias`: member名との衝突で `time` importが `time2` になる再生成でも、carryした宣言内の `time.Duration` が `time2.Duration` へ追随し、2回目の再生成も安定すること
- `TestInfoDoesNotCarryParameterizedAliasSpelling`: `type alias Box a = a`のようなparameterized aliasはscope外でcarryしないこと
- `TestInfoDoesNotCarryAliasSpellingWhenAliasTargetDrifts`: fn側のexpanded typeが偶然同じでも、使っているalias自体のtargetがdriftしたときはcarryしないこと。これを確認しないと、regeneration後のalias宣言と組み合わせてsignatureの意味が変わる
- `TestCheckReportsAliasTargetMismatchWithoutPanic`: 調査中に見つかった既存bugとして、interface/implementationのalias target不一致が `typeMismatch` のnil dereferenceでpanicしていたものを、E0603になること
- `go test ./internal/iface ./cmd/gom -count=1`: pass

## scope外・残件

- compiler coreへalias provenanceを残すことは引き続き行わない
- parameterized aliasとimported aliasのspelling carryは対象外
- `@method` / `@extern`などattributeを持つfn宣言はattributeがsyntax span外なのでcarry対象外にした。通常のalias使用で必要になったら別途attribute spanを含むcarryへ拡張する必要がある
- 複数名を束ねる`let`はregenerationがmemberごとに分けるためcarry対象外
- prior `.gomi`がinterfaceとしてcompileできない場合はcarryせず、従来のbyte scanによるdirective引き継ぎだけを行う
