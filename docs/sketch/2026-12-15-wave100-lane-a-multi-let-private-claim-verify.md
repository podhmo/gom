# wave100 lane A 複数名top-level `let`のexact private claim検証

- 日付: 2026-12-15
- lane: wave100 A（小〜中・実装）
- prompts: [wave100 prompts](2026-12-06-wave100-prompts.md)

## 目的

interface生成が実装側の `let (a, b)` を `a` / `b` ごとのmemberへ展開するのに合わせ、regenerationのexact private claim判定もmember単位で行う。E0006のrepairとして参照memberを隠すとき、実装側の複数名`let`を単一`let`へ分けなくてよいことを確認する。

## red確認

実装前に次の2 testを追加し、いずれも意図どおり失敗することを確認した。

```sh
go test ./cmd/gom -run 'TestInfo(CarriesMultiLetPrivateClaimsPerMember|DefaultsNewMultiLetMembersToPrivatePerMember)' -count=1
```

失敗内容は、prior `.gomi` の `//gom:private let helper : Int` / `//gom:private let other : Int` が落ち、両memberが公開draftへ出るものだった。その後、specの「複数名を束ねる `let` はprivate default対象外」という既存方針をlane scopeへ混ぜないことにし、stdout用testはexact claimのmember単位適用（mixed public/private）へ修正した。

## 実装

- `internal/iface/draft.go` で複数名`let`のrender済み行をbound memberごとに保持し、private claim判定・prior spelling carry・private reference conflict判定・出力をmember単位へ分けた
- exact private claim処理を `hideByPrivateClaim` へ寄せ、単一memberと複数memberで同じcanonical comparison / contradiction / repair規則を使うようにした
- 複数名`let`にnew member private defaultを広げる変更は入れていない。specどおり型宣言と複数名`let`はprivate default対象外のまま
- spec §7と付録Aに、複数名を束縛する実装`let`へはmemberごとのexact private claimを対応づけることを明記した

## 検証

追加したCLI test:

- `TestInfoCarriesMultiLetPrivateClaimsPerMember`: write modeで両memberのexact private claimが残り、public surfaceへ出ない
- `TestInfoMultiLetPrivateClaimsRepairPrivateReferenceConflict`: private `Hidden`を参照する複数名`let`をmemberごとのexact private claimで隠すrepair形がE0006なしで再生成できる
- `TestInfoCarriesMultiLetPrivateClaimsPerMemberStdout`: stdout modeで一方をprivate claim、他方をpublic宣言にするmixed visibilityがmember単位で保たれる
- `TestInfoDoesNotCarryAliasSpellingWithVanishedTypeArgumentImport`: phantom type argumentにだけ現れるimportがregenerationで消える場合、prior alias spellingをcarryせずexpanded spellingへfallbackし、無効な`.gomi`を書かない
- `TestInfoCarriesAliasSpellingWithBuiltinGoAny`: builtin pseudo-package `Go`はimport不要求なので、`Go.Any`を含むalias spellingをcarryできる
- `TestInfoCarriesAliasSpellingWithCommentedDeclaration`: declaration内commentの`v1.2`のような表記をimport qualifierと誤認せず、comment付きalias spellingをcarryできる
- `TestInfoDoesNotCarryQualifiedSpellingSplitByCommentWithoutImport`: `time/*comment*/.Duration`のようにtriviaを挟むqualified typeもimport必須と判定し、importが残らない場合はexpanded spellingへfallbackする
- `TestInfoCarriedAliasSpellingIgnoresQuotesInComments`: comment内の引用符に惑わされず、alias rewrite後のimport qualifierを使う
- `TestPriorQualifierImportsPresentDistinguishesImportedGoAlias`: imported alias `Go`とbuiltin pseudo-package `Go`を区別する

対象test:

```sh
go test ./cmd/gom -run 'TestInfo(MultiLetPrivateClaimsRepairPrivateReferenceConflict|CarriesMultiLetPrivateClaimsPerMember|CarriesMultiLetPrivateClaimsPerMemberStdout)' -count=1
go test ./cmd/gom -run 'TestInfo' -count=1
```

いずれもpass。完了前確認の `go test ./...`、`go vet ./...`、`gofmt -l .` は本ファイルのcommit時点の結果をPRへ記載する。

## review対応

Devin Reviewで、複数名`let`のpublic memberがphantom type argumentを持つsame-package alias spellingをcarryすると、type argumentにだけ現れるimportが落ちて無効な`.gomi`になる事例が指摘された。`Box a = Int`と`Box time.Duration`でredを再現し、carry前にprior declarationのimport qualifierがregeneration後のimport tableへ残ることを要求するようにした。残らない場合はspelling carryを諦め、意味上同じexpanded spellingを出力する。

続くreviewでは、このguardがbuiltin pseudo-package `Go`をimport扱いすること、declaration内commentをqualifierと誤認することが分かった。`Go`を exemptし、commentをscannerでskipして修正した。さらにcomment/string-awareなqualifier scannerへ寄せ、修飾子とdotの間のcomment、comment内の引用符、imported alias `Go`とbuiltin `Go`の区別をtestで固定した。一方、後続declarationで登録されるimportを先のdeclarationのcarry判定から見えない点は、alias spellingがbest-effortのdocumentationでありexpanded spellingも同じ意味を持つため、このlaneでは保守的fallbackを許容する。

## 残件

なし。TODOとimplementation gapの解消チェックはこのlaneで更新し、archive GCはcloseoutで行う。
