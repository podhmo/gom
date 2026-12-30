# wave113 lane B検証 — lowercase / unexported Go method emit decision

- 日付: 2026-12-30
- lane: [wave113 prompts](2026-12-30-wave113-prompts.md) B
- decision: [lowercase / unexported Go methodをimplementation-onlyでemitする](../decisions/2026-12-30-lowercase-go-method-emit.md)
- 入力: [wave113 lane A surface report audit](2026-12-30-wave113-lane-a-surface-report-audit.md)

## lane問いと範囲

lane Bの問いは、implementation-onlyのlowercase verbatim emitを許すか、workaroundに留めるかである。generated Go physical surfaceの強い隠蔽保証、external interfaceのmethod set全般、method call syntaxはscope外である。結論は、lowercase verbatim emitをimplementation-onlyで導入し、interface conformance oracleではunexported required methodをconservativeに不適合とする形になった。

## lane Aからの入力確認

lane Aのsurface matrixでは次がそろっていた。

- goparserの`Pos`/`End`は、package-level function visibilityを`.gomi`で隠しつつ、generated Go methodはexportedのまま残す意図的なGo APIである
- selfishの`fakeTransport.RoundTrip`はhidden receiverでもexported methodが必要なpublic interface実装である
- したがってlowercase emitを`.gomi` visibilityやreceiver visibilityから推測する規則は成立しない

またlane Aが分けた4 facet（receiver type、`.gomi` package function、`.gomi` method oracle、generated Go method）は、lowercase emitの採否がsurface reportの代替ではないことも確認した。lowercase emitは観測後にphysical method名を変える制御機能であり、観測手段そのものではない。

## Go package identity probe

`/tmp/gom-methodpkgprobe`で次の最小moduleを作った。

- package `p`: `type I interface { m() }`と`func (T) m()`
- package `q`: `example.com/methodprobe/p`をimportし、別途`func (T) m()`を定義する

結果:

```text
ok   example.com/methodprobe/p
ok   example.com/methodprobe/q

cross-package compile probe:
q/q.go:11:13: cannot use T{} (value of struct type T) as p.I value in variable declaration: T does not implement p.I (unexported method m)
```

同じpackage内では`m()`を持つinterfaceへ適合するが、別packageでは同名lowercase methodを実装しても適合しない。これはGom固有ではなくGoのpackage identityである。

`go/types`側も小さいprobeで確認した。`type I interface { m(); M() }`では、exported method `M`のidentityは`M`、unexported method `m`のidentityは`example.com/p.m`だった。したがって、method name文字列だけの照合ではGoの意味を再現できない。

## red-first reproduction

まずparserだけをlowercase identifierへ広げ、interface conformance guardを入れる前にfixtureを実行した。

- `ok_go_method_lowercase`: pass — `@method(serve)`をparse/checkできる
- `E0401_go_iface_unexported_method`: expected 1 diagnosticに対して0 diagnostics — `goiface.SealedStringer`が要求する外部packageのunexported method`sealed`を、local recordの同名lowercase methodで満たしたかのように判定した

このredは、lane promptsが警戒したcross-package oracleへの誤接続をそのまま再現したものである。あわせて`@method(defer)`のfixtureはvalidation前にinvalid generated Go（`func (g greeter) defer()`）へ到達し、verbatim lowercaseでもGo keywordは受理できないことを確認した。

## 採用した修正

implementation-onlyのlowercase verbatim emitを導入した。

1. `@method(GoName)`の引数はuppercase / lowercaseのGo identifierを受ける。lowercaseもverbatimにemitする。整数literalやGo keywordなどmethod名として使えない引数だけがE0101である
2. codegenは既存のverbatim伝搬でlowercase methodをemitする。defaultの`core.ExportName`導出は変えない
3. interface conformanceでは、required methodがunexportedなら同名のGom methodがあっても適合しないと判定する。`import go`で見えるinterfaceはcross-package boundaryなので、このconservative rejectionはGoのpackage identityと矛盾しない
4. same-package handwritten interfaceへの適合はGom oracleへ入れず、generated Goを含むpackageをtypecheckするGo compilerへ委ねる
5. `.gomi`はlowercase verbatim argumentをroundtripできるが、unexported method行はcross-package interface contractを意味しない

fullなpackage identity照合は入れなかった。`InterfaceMethod`へdeclaring packageを載せてGom typeの所属packageと比較するのは、same-package handwritten interfaceをGom oracleへ入れる将来設計である。

## fixture / probe verification

実施:

```text
go test ./internal/build -run 'TestSpec/(ok_go_method_lowercase|ok_gomi_method_lowercase|E0401_go_iface_unexported_method|E0401_gomi_lowercase_cross_package_iface|E0101_method_arg_nonident)$' -count=1
go test ./internal/build -run 'TestGolden/go_method_lowercase$' -count=1
go test ./cmd/gom -run 'TestInfo(Carries|Drafts)LowercaseMethodName$' -count=1
(cd /tmp/gom-lowercase-iface-probe && go test ./...)
```

結果: すべてpass。

固定した内容:

- `ok_go_method_lowercase`: `@method(serve)`を持つimplementationがcompileできる
- `ok_gomi_method_lowercase`: `.gomi`がlowercase verbatim argumentをimplementationと照合できる
- `go_method_lowercase.golden.go`: package-level implementation functionとは別に`func (g greeter) serve() string`をemitする
- `E0401_go_iface_unexported_method`: local recordの`sealed`が外部`goiface.SealedStringer`のunexported requirementを満たさない
- `E0401_gomi_lowercase_cross_package_iface`: imported `.gomi`のmethod tableにlowercase methodがあっても、third packageのsealed interfaceを満たさない
- `E0101_method_arg_nonident`: `@method(123)`は`the "@method" argument must be a Go identifier`で拒否する
- `E0101_method_arg_go_keyword`: `@method(defer)`はinvalidなgenerated methodになる前にE0101で拒否する
- `TestInfoCarriesLowercaseMethodName` / `TestInfoDraftsLowercaseMethodName`: `gom info`再生成とfresh draftが`@method(serve)`を保持する

same-package integration probeでは、`go_method_lowercase.golden.go`をmoduleへコピーし、同じpackageのhandwritten Goに`type server interface{ serve() string }`と`var _ server = greeter("")`を置いた。`go test ./...`がpassし、generated unexported methodがsame-package handwritten interfaceへ物理的に適合することを確認した。

## repo verification

実施:

```text
git diff --check
gofmt -l .
go vet ./...
go test ./... -count=1
```

結果: `git diff --check`はpass、`gofmt -l .`の出力は空、`go vet ./...`はpass、`go test ./... -count=1`は全package pass。

## 残る制限・scope外

- cross-package interfaceのunexported methodは引き続き実装不可である。今回のconservative rejectionは診断を親切にするものではなく、false positiveを防ぐ境界である
- same-package handwritten interfaceの適合可否はGom oracleでは分からない。generated Goと同じpackageのGo compilerが確認する
- lowercase methodはGom sourceのmethod call syntaxを生やさない。Gom内では従来どおりpackage-level functionとして呼ぶ
- `.gomi`のlowercase method行はroundtripとimplementation metadataのためで、cross-package interface contractではない
- generated Go physical surfaceの強い隠蔽保証、surface report implementation、cross-package method call syntaxは別lane/open questionである
