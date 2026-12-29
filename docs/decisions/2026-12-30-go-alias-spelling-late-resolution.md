# unexported/internal Go alias targetのemission spellingをsession snapshotから遅延解決する

- 状態: 採用（wave111 lane B。検証: [lane B検証](../sketch/2026-12-30-wave111-lane-b-alias-determinism-verify.md)）
- 日付: 2026-12-30
- Supersedes: [go-alias-emission-spelling](2026-12-29-go-alias-emission-spelling.md) のうち「alias packageより先にtarget occurrenceのtype handleが作られていた場合、既存handleへ遡ってspellingを付けない」部分

## 文脈

wave110 lane Aは、unexported/internal target occurrenceをimport sessionで最初に見たpublic alias spellingへ寄せた。ただしalias packageより先に作られたtarget type handleへは遡及しない制限を残した。wave111 lane Bのauditでは、producer packageがinternal targetを返し、consumerがproducerを先にimportしてからalias packageをimportする形でreproを確認した。producer側APIから作られたtarget handleはspellingを持たず、generic instantiationのtype argumentへinternal target名が残り、generated Goは外部consumerからcompileできなかった。

## 決定

canonical identityは変更しない。unexported/internal target occurrenceを表す`types.Go` handleは、direct spellingとは別に、所属するgoimport sessionのalias tableを読むimmutableな`SpellLookup`を持つ。alias table自体はcopy-on-write mapとし、atomic snapshot経由で読む。public aliasを登録するときは従来どおり最初に見たspellingだけを採用するが、登録済みtableをin-place mutationせず、新しいsnapshotへ差し替える。

このlookupはtype handleと`WithArgs` / substitution copyへ共有される。したがって、alias packageの読み込みがtarget handle作成より後でも、emission時点で同じsessionへaliasが登録されていれば、generated Go・診断表示・`.gomi` draftは同じpublic alias spellingを使う。directに書かれたexported aliasは従来どおり`Spell`として固定し、複数aliasのfirst-seen規則やtarget/aliasのcanonical identityは変えない。

sessionが一度も読まなかったpackageのaliasは発見しに行かない。compile unitがimportするalias packageはimport解決時にloadされ、body checkやcodegenより前に登録されるため、source内のimport順には依存しない。alias packageをimportしないcompile unitに対して、他packageのimportをglobalに探索する規則は追加しない。

## 根拠

generated Goのcompile correctnessはemission時のspellingだけに依存し、type identityには依存しない。target handleをimmutableなまま保ち、emission metadataだけをsession snapshotから遅延解決すれば、handleを遡及 mutation せずにimport順依存を除ける。copy-on-write snapshotにするのは、loaderを共有するparallel package compileでreader/writer間のdata raceを避けるためである。

globalにaliasを探索しないのは、module内の全package走査や依存関係にないpublic packageの発見コストが大きく、wave110 lane Aのscope外だったpublic target occurrenceのglobal canonicalizationへ近づくためである。

## 検証計画

- producer-first / style-firstの両import順で、generated Goと`.gomi` draftがinternal target spellingを出さず同じpublic alias spellingを使うfixture
- generated Goを外部consumer moduleで`go test`するfixture
- copy後のtype handleがalias登録後のspellingを解決しつつ、canonical equalityが変わらない`internal/types` fixture
- race detector付きのgoimport test

検証結果は [lane B検証](../sketch/2026-12-30-wave111-lane-b-alias-determinism-verify.md) に記録する。

## トレードオフ

- emission metadataの解決結果はsessionへaliasが登録されるまで確定しない。compile unitのimport解決が先に行われる通常経路では問題にならないが、alias packageをimportしないunitへのglobal discoveryは別問題として残る
- alias tableのsnapshot差し替えは小さいallocationを増やす。alias登録はpackage load時だけで、hot pathではない
- 複数public aliasの選択は従来どおりfirst-seenである。canonical identityの変更やalias優先順位のglobal規則はこのdecisionでは決めない
