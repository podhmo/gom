# wave85 lane F: `.gomi` 再生成の実運用負荷調査

- 日付: 2026-12-04
- 対象: wave85 lane F（調査のみ。実装は次wave以降）
- 入力: goast main 追従再評価で見えた `Mode` alias spelling喪失と、大きな private type/helper claim

## 結論

2つの問題は別々に扱うべきで、同じ「`.gomi` が大きい」対策へまとめない。

1. **alias spelling喪失**は API 表現力の問題。次wave候補は、prior `.gomi` の公開宣言にあるalias spellingを、expanded signatureが変わっていない範囲で carry する小さめのprototypeから始める。型表現へalias provenanceを足すのは大きすぎる。
2. **private claimの大きさ**は regeneration seed の記述形式の問題。次wave候補は、authorが書いた短い private-name claim（少なくとも `//gom:private type T`、必要なら `fn` / `let` のname-only形）を、durableな非公開意思として解釈するprototype。compilerが未審査helperへ自動生成するexact claimは現行のまま残す。

lane Fでは実装しない。以下は調査根拠と次waveへ渡すscopeである。

## 1. `Mode` alias spelling喪失

### 現状

`internal/iface/draft.go` の `writeType` は `types.Chase` 済みの型をrenderする。checker側でも `applyTypeCtor` がalias参照を即座に展開するため、`fn parse_file (mode: Mode)` の `Mode` はtyped signatureでは `Int` になっている。`.gom` source ASTにはannotation上の `Mode` が残るが、`gom info` が使う正はtyped declarationであり、どの型位置がalias綴りだったかの対応はない。

goast再評価ではこのため `type alias Mode = Int` を公開しても、`parse_file` やmode constantsが `Int` でdraftされ、public APIの意図が薄れた。透過aliasなので型の同一性には影響しないが、`.gomi` は人が読むAPI境界でもあり、spellingの情報価値がある。

### 実装選択肢

| 案 | 概要 | コスト/評価 |
| --- | --- | --- |
| A. typed typeへalias provenanceを残す | alias展開前の形をtype表現またはside metadataとして保持 | 大。unification/equality/lower/codegenは透明aliasをcanonical型として扱う前提が広く、意味へ影響しないよう分離する設計が要る |
| B. surface annotationをrenderへ使う | `.gom` のfn/let annotation ASTからalias綴りを拾う | 中。明示annotationには効くが、inferred signatureとの合成、curried/labeled parameterの対応付け、import canonicalizationが要る。body推論で現れたaliasは拾えない |
| C. prior `.gomi` のspellingをcarryする | 前回 `.gomi` に書かれた公開宣言を、展開後の型が変わっていない限り再利用 | 小〜中。compiler coreへ触れず `internal/iface` に閉じる。初回draftや未修正draftでは `Int` のままだが、一度 `Mode` へ直せば再生成で失われない運用にできる |

### 判断材料

alias spellingは conformance 上の意味を持たない。`type alias Mode = Int` は transparentで、`Mode` と `Int` は同じ型である。したがって型検査の正へprovenanceを入れる案Aは、得るものに対して広すぎる。案Bは「実装annotationに書いた意図」を尊重できる一方、public APIの意図は最終的に `.gomi` 側の所有物なので、案Cのほうが `.gomi` 所有モデルと整合する。

次wave候補は案Cのprototypeである。必要な正規化は、少なくとも同じprior `.gomi` で公開されている透明aliasを展開した比較。最初は同packageのarity-0 aliasだけに限定できる。aliasをmember signatureで使う初回draft改善は別問題として扱う。

## 2. 大きな private type/helper claim

### 現状

`//gom:private <declaration>` は `internal/iface/private.go` でparseされ、canonical declarationと再生成candidateが一致したときだけmemberを隠す。signatureが変わるとmemberは公開面へ戻る。これは誤ってhelperを公開する事故を防ぐ一方、goast規模では次の負荷がある。

- internal typeを隠すには `//gom:private type ParserState = { ... }` のような長い宣言を書く
- 新規 lowercase `fn` / 単一名 `let` には、審査前でもcanonical宣言付きのprivate claimが自動生成される
- helperが多いと `.gomi` diffの大部分がprivate claimになり、公開API差分が読みにくい

重要な点として、このdirectiveはcompile時のvisibilityそのものではない。memberが公開されるかは `.gomi` の公開宣言の有無が決め、`//gom:private` は `gom info` regenerationのseedである。したがって記述形式の改善は `internal/iface` に局所化できる。

### 実装選択肢

| 案 | 概要 | コスト/評価 |
| --- | --- | --- |
| A. 全新規memberをclaimなしで隠す | regeneration defaultを「公開追加は常に手動」へ変える | 小さく見えるが、workflowを大きく変える。初めて公開するhelperを `.gomi` へ足し忘れやすく、既存decisionが重視したAPI stabilityを弱める |
| B. wildcard/grouped private claim | `parse_*` や複数memberを1行で隠す | 中。行数は減るが、境界が曖昧になり意図せず公開API候補を飲み込む。specへ新しいpattern semanticsを足す割に安全性が下がる |
| C. 短い durable private-name claim | authorが `//gom:private type T` やname-only `fn` / `let` を書いた場合、宣言文言が変わっても隠し続ける | 小〜中。`internal/iface`中心。長いtype claimは大きく減る。auto-generated exact claimは残せる |
| D. abstract typeで代替する | internal typeを `type T` の抽象公開にする | 非公開とは意味が違う。type名自体が公開APIへ出るため、goastのinternal typeには合わない |

### 判断材料

`//gom:private type T` はinterface syntax上すでにabstract type declarationとしてparseできる形なので、scannerの拡張は小さい。ただし現在はcanonical declaration比較に使うため、concrete implementation declarationと一致せず隠さない。これを「type名だけのdurable private claim」と定義すれば、goastの長いinternal type claimはほぼ1行へ縮む。

`fn` / `let` のname-only形はinterface declarationとしては成立しないため、directive専用の軽いparserが必要になる。安全性は下がるが、auto-generated exact claimとauthor-written compact claimを区別すればよい。未審査の新規helperは従来どおりexact claimで出し、authorが確認してcompact claimへ書き換えたものだけsignature driftでも隠し続ける。この区別なしに全private claimを緩めるのは避けるべきである。

## 次waveへ渡す候補

1. `.gomi` alias spelling carry prototype（案C）: 同packageのarity-0 transparent aliasだけを対象にし、prior公開宣言のspellingを保持する。仕様変更は「spellingは意味ではなくdocumentation」であることを明確にする必要がある
2. durable private-name claim prototype（案C）: まず `//gom:private type T` を対象にし、効果とbackward compatibilityを見る。`fn` / `let` のname-only形は別decisionへ分ける

両方を1つのlaneへ混ぜると、alias spellingはpublic APIの表現、private claimはhidden implementationのseedという別責務なのにreviewしにくい。次waveでは別laneへ分けるのがよい。

## 今回やらないこと

- compiler coreへalias provenanceを足すこと
- private defaultの公開/非公開方針そのものを変えること
- wildcard/grouped private claimの導入
- lane Fでの実装
