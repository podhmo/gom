# wave87 lane B: `fn` / `let` name-only durable private claim 調査

- 日付: 2026-12-04
- 対象: wave87 lane B（小〜中・調査中心、安全な限定scopeならprototype可）
- 入力: [wave86 lane B検証](2026-12-04-wave86-lane-b-durable-private-type-verify.md)、[wave85 lane F調査](2026-12-04-wave85-lane-f-gomi-regeneration-load.md)、[wave87 prompts](2026-12-04-wave87-prompts.md)

## 結論

`fn` / `let`のname-only durable private claimは現時点で導入しない。prototypeには進まず、見送りをdecision化した。type claimは長い本体を1行へ圧縮できるが、value claimはもともと1行で短く、repo内履歴にもdrift churnが見えなかった。さらに、自然な形`//gom:private fn helper`はmalformed exact claimとの区別が付かず、surface上の`fn` / `let`境界も安定しない。

## 調査

### 現在のprivate claimの形

repo内の`*.gomi`から`//gom:private`を数えた。

- 27件
- 最長70文字
- すべて1行のexact claim
- durable type claimの利用はまだない

代表的な長いもの:

```text
//gom:private fn normalize (style: CaseStyle) (text: String) -> String
//gom:private fn reduce (num: Int) (den: Int) -> Fraction
```

name-only化すると例えば`//gom:private fn normalize`へ短くなるが、行数は変わらない。type declarationのように本体shapeやfield列を抱えているわけではないため、wave86でtype claimを入れた動機ほど強くない。

### 履歴上のdrift churn

`bench/bench.gomi`、`tutorial/26-packages-tooling/fraction/fraction.gomi`、`examples/module-layout/textkit/textkit.gomi`のgit履歴を見ると、exact value claimは追加されただけで、signature driftによる書き換えや公開面への復帰は見えなかった。少なくともこのrepoの現状では、新しいdirective syntaxを足すだけの需要が観測できない。

wave86で採用した`//gom:private type T`自体もまだ運用実績がない。type claimの効果を踏まえて判断するという前提に対し、wave87開始時点では判断材料がほぼない。

### syntaxと意味の問題

自然なname-only形は`//gom:private fn helper` / `//gom:private let x`だが、これはinterface declarationとして成立しない。現在はどちらもmalformedなexact claimとして無視され、memberは公開draft側へ戻る。これをdurable claimへ読み替えると、signatureを書き損じた行がmemberを隠し続けるようになる。private claimはcompile時visibilityではないため事故は局所的だが、公開API reviewのfail-open寄りな性質を弱める。

また、`let f = fn x -> x`はsurface上`fn`として扱われ得る。name-onlyの`fn` / `let`をkind厳密にすると実装表現の変化で外れ、kindを無視すると実質「value名で隠す」仕組みになる。それなら`fn` / `let`を並べる形ではなく、明示的な`value`相当のsyntaxが要る可能性がある。この設計は「構文と意味が小さく定まる場合」には入らなかった。

## 判断

導入しない。再検討には次の証拠と設計が必要とdecisionへ書いた。

1. value helperのexact claimがsignature driftで繰り返し公開面へ戻り、実際のreview noiseになっていること
2. malformed exact claimと区別できる明示syntaxと、`fn` / `let`のsurface kindをまたぐ意味が小さく定まること

## 検証

調査のみで実装変更はない。既存挙動はwave86 lane Bのtestsで覆われており、このlaneではspec/testを変えない。

- private claim集計: 27件、最長70文字、全て1行
- `git log -p`による上記3ファイルのclaim diff確認: 追加のみ、rewrite/drift churnなし

## scope外・残件

- wildcard/grouped private claim（引き続き不採用）
- auto-generated exact claimのdurable化（審査前helperの安全側seedなので不採用）
- `value`相当の明示syntaxを伴う再検討（需要が観測された場合）
