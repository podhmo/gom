# wave111 lane B検証 — Go alias emission spelling determinism

- 日付: 2026-12-30
- lane: [wave111 prompts](2026-12-29-wave111-prompts.md) B
- decision: [Go alias spelling late resolution](../decisions/2026-12-30-go-alias-spelling-late-resolution.md)
- 前置: [wave110 lane A検証](2026-12-29-wave110-lane-a-alias-emission-spelling-verify.md)

## audit結果

reproがあったため、audit-onlyではなく修正を実装した。

reproducerは次の形である。

- `internal/styleattr.Attr`がinternal target
- `producer.Target`が`styleattr.Attr`を返し、`producer.Identity[T]`がtype argumentをgenerated Goへ出す
- `style.Attr = styleattr.Attr`がpublic alias
- Gom sourceが`producer`を先に、`style`を後にimportする

implementation前の`producer_first`では、`producer.Target`のresult type handleが`style`読み込み前に作られ、generic instantiationへinternal target spellingが残った。

```go
import (
	styleattr "example.test/dependency/internal/styleattr"
	producer "example.test/dependency/producer"
	style "example.test/dependency/style"
)

func producerIdentity(name string) style.Attr {
	tmp1 := producer.Target(name)
	return producer.Identity[styleattr.Attr](tmp1)
}
```

このgenerated Goは外部consumer moduleから`example.test/dependency/internal/styleattr`をimportできない。逆順（`style` → `producer`）ではpassしていたため、generated outputがGom import順へ依存していた。

## 採用した修正

handle更新方式を採った。

- unexported/internal target occurrenceの`types.Go` handleは、canonical identity `Ref + Args`を変えず、emission metadataとして`SpellLookup`を持つ
- `SpellLookup`はloader sessionのalias tableを読むimmutable closureで、`WithArgs` / substitution copyへそのまま共有される
- loaderのalias tableはcopy-on-write mapをatomic snapshot経由で公開する。parallel package compileでtype handleやalias tableをin-place mutationしない
- directに書かれたexported aliasは従来どおり固定`Spell`が優先する
- 複数public aliasのfirst-seen規則、public target occurrenceの保持、canonical identityは変更しない
- sessionが読まなかったpackageのaliasは発見しない。compile unitがimportするaliasはbody check/codegen前にloadされるため、unit内のimport順には依存しない

## fixture

`TestModuleInteropAliasSpellingIndependentOfImportOrder`は`producer_first` / `style_first`の両方で次を固定する。

- generated Goが`internal/styleattr`と`styleattr.Attr`を出さず、`style.Attr`を使う
- `.gomi` draftもinternal target spellingを出さない
- generated Goを外部consumer moduleで`go test`するとpassする
- alias経由とproducer経由の値がGoで同じidentityとして使える

`TestGoAliasSpellLookupResolvesAfterCopy`は、`WithArgs` copy後のhandleがalias登録後のspellingを解決し、direct `Spell`がlookupへ優先し、`types.Equal`が変わらないことを固定する。

実施:

```text
go test ./internal/goimport -run TestModuleInteropAliasSpellingIndependentOfImportOrder -count=1
go test ./internal/types -run TestGoAlias -count=1
```

結果: pass。

## race / regression verification

race detector付きで関連testを実行した。

```text
go test -race ./internal/goimport -run 'TestModuleInteropAliasSpellingIndependentOfImportOrder|TestModuleInteropNonGenericAliasReexport|TestModuleSessionIdentity' -count=1
```

結果: pass。

回帰確認:

```text
go vet ./internal/goimport ./internal/types
go test ./internal/goimport ./internal/types ./internal/build ./internal/iface ./cmd/gom -count=1
```

結果: pass。`internal/build`のgolden/spec fixtureに差分は出なかった。

## repo verification

最終確認:

```text
gofmt -l .   # 出力なし
go vet ./... # pass
go test ./... -count=1 # pass
```

## 残る制限・scope外

- alias packageをcompile unitがimportせず、sessionにも登録されていないpackageのaliasは発見しない。module全体や依存関係にないpublic packageを走査するglobal discoveryは入れない
- 複数public aliasがあるtarget occurrenceの選択は従来どおりfirst-seenである。canonical priority規則は決めない
- public target occurrenceをfirst aliasへglobal canonicalizationする変更、aliasをcanonical identityへ昇格させる変更、Gom側`type alias`の意味変更はscope外
