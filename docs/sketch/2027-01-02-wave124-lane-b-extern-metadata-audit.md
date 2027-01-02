# wave124 lane B extern callback metadata stale検出audit

- 日付: 2027-01-02
- lane: wave124 lane B
- 入力: [wave124 prompts](2027-01-02-wave124-prompts.md)、[wave116 lane E検証](2026-12-31-wave116-lane-e-stdlib-noescape-verify.md)、[extern directive carry decision](../decisions/2026-11-25-gomi-extern-directive-carry.md)、[extern backing validation boundary](../decisions/2026-11-29-extern-backing-validation-boundary.md)
- 状態: audit完了。implementationはしない

## 結論

`noescape` / `result-notaint` のstale検出を完全な自動証明にするのは現実的ではない。whole-program escape analysisやGo generalityのownership解析が必要で、dynamic dispatch、goroutine/channel、unknown callee、reflectionを保守的に扱うしかない。一方、人間レビューだけではdirectiveがfail-openで残る。現行の`gom info`はextern directiveをcanonical signatureが同じ限り引き継ぐため、handwritten Go implementationだけがunsafe側へ変わったdiffではmetadataが更新されない。

最小CI oracleとしては、Go compilerのescape出力を正にするより、**Go ASTベースのretention signal scanner + reviewed signal registry**が適している。これは安全性を証明しないが、callback保持につながる構文signalが増えた時点でCIを落とし、人間がdirective contractを再評価したことをregistryへ明示させる。repoには同じ発想の`internal/tool/raceaudit`と`scripts/race-targets.txt`がある。

優先度は`noescape`が高い。現行stdlibのextern callback metadataでは、意味のあるstale riskの中心はcallback closure自体を保持するかどうかだからである。`result-notaint`の自動検査はdirect value-flowのtripwireまでなら可能だが、現行externで意味のあるclaimはほぼなく、full dataflowはcostが高い。第一段では`noescape`だけを対象にするのがよい。

## 現行contractとfail-open点

`//gom:noescape <name> <index>`は、import側が「calleeが当該parameterを保持しない」前提でScope capture closureを渡してよいかを決める。`//gom:result-notaint`は、当該parameterの生産物がcalleeのresultへ載らないことを表す。本体のあるGom宣言は`gom info`が再推論するが、`@extern fn`と関数型`@extern let`にはinspectできるGom本体がないため、同一directory・同一canonical signatureのdirectiveを引き継ぐ。

extern backing validation boundaryも、Go compilerに任せるのはbacking existenceとsignature driftまでである。backing本体のescape/retention semanticsは検査しない。したがって次の2段階でfail-openになる。

1. 初回に人間が正しくdirectiveを付ける
2. handwritten Go implementationだけがcallbackを保持する形へ変わる
3. `.gom` signatureと`.gomi` directiveは変わらないので、`gom info`はstale directiveをそのまま引き継ぐ
4. import側はstale directiveを正としてE0419判定を緩める

## controlled probe

`/tmp/extern-meta-probe`に次の意図的にunsafeなbackingを置いた。

```go
var saved func(int64) int64

func Keep(f func(int64) int64) int64 {
	saved = f      // noescape違反: callback自体を保持
	return f(1)    // result-notaint違反: callbackの生産物を返す
}
```

seed `.gomi`には`//gom:result-notaint keep 0`と`//gom:noescape keep 0`を両方書いた。`go run ./cmd/gom info /tmp/extern-meta-probe`はexit 0、warnings 0で、両directiveをそのまま保持した。これは既知のdesignどおりだが、implementation-only driftが現在のtoolchainでは検出されないことを確認する。

## 現行inventory

repo内でfunction parameterを持つ`@extern fn`はstdlibに7件ある。first-party consumerのgom-usecasesにもextern shimはあるが、string/byte変換などでhigher-order callbackはない。

| backing | directive | implementation形 |
|---|---|---|
| `List.map` | `noescape 0` | `f`を各要素へ同期的に適用し、結果をoutputへ入れる |
| `List.filter` | `noescape 0` | `f`を同期的に適用し、boolだけを分岐へ使う |
| `List.filter_map` | `noescape 0` | `f`を同期的に適用し、payloadをoutputへ入れる |
| `List.find_map` | `noescape 0` | `f`を同期的に適用し、結果値をreturnへ使う |
| `List.traverse_result` | `noescape 0` | `f`を同期的に適用し、payload/errorをreturnへ使う |
| `List.sort_by` | `noescape 0`、`result-notaint 0` | `lt`をcaptureするcomparator closureを`slices.SortFunc`へ渡す |
| `cmp.sort_by` | `noescape 0` | `List.sort_by`と同じ形 |

`result-notaint`について、`sort_by` / `filter`系のcallback resultは`Bool`でclosureを運べない。`map` / `filter_map` / `find_map` / `traverse_result`のようにcallback resultがgeneric valueになりうる関数では、実際にresultへ載るため`result-notaint`は付いていない。つまり現行externでは、falseな`result-notaint`があっても音響性へ効く実例はほぼない。これはwave116 auditで指摘されたnoise問題とも一致する。

## Go compiler escape analysisでどこまで見えるか

`/tmp/go-escape-probe`で`go build -gcflags='-m=2'`を試した。

| implementation pattern | 観測 |
|---|---|
| `return f(1)`だけの直接同期call | `f does not escape` |
| package-level variableへ`saved = f` | `parameter f leaks to {heap}` |
| `return f` | `parameter f leaks to ~r0` |
| callbackをcaptureするclosureを`slices.SortFunc`へ渡す | このprobeでは`lt does not escape` / comparator func literal non-escape。stdlib側inliningとexport dataが効く |
| 同moduleまたは別packageのnon-inlined non-retaining helperへ渡す | helper本体がnon-retainingなら`f does not escape`まで伝播した |
| non-retainingかどうか不明なhigher-order parameterやinterface methodへ渡す | `f`はleak扱い |
| `defer f()` | `f does not escape`。return前に実行されるのでretention違反ではない |
| local sliceへ入れても関数内だけで使う | `f does not escape` |

generic backingを使う`/tmp/go-generic-escape-probe`では、safeな`Map`には`parameter f leaks`が出ず、package-level variableへ保存する`RetainMap`にはshape instantiationとconcrete instantiationの両方で`parameter f leaks`が出た。ただしgeneric backingはinstantiateされないと分析されない。probeではpackage-levelの`var _ = RetainMap[int64, int64]`でもinstantiationが起きた。

したがってGo escape outputには検出価値がある。特に`does not escape`が出れば、そのcompiler version / optimization前提ではcallbackがbacking関数の外へ保持されない強いevidenceになる。一方でCI gateとしては次の限界がある。

- `-m`出力はcompiler診断用の人間向けtextで、安定したmachine-readable schemaではない
- inline / optimization / Go versionで結果が変わりうる。正しくnon-retainingでもcompilerが保守的ならleak扱いになる
- escapeとretention-after-returnは同義ではない。`sync.WaitGroup`でjoinするparallel mapのようにreturnまでに使い切る設計でもcompilerはgoroutine escapeをleak扱いしうる。さらに、join済みなら`noescape` contractを満たすとみなすか、callbackの並行実行自体を別制約として扱うかはspec側の未整理論点である
- generic backingはinstantiation coverageを別途作らないと、出力がないことをsafeと誤読する
- `result-notaint`のvalue-flowはescape analysisでは分からない

このため`-gcflags=-m`はreview補助やprototypeの参照oracleには使えるが、唯一のCI gateにはしない方がよい。

## ASTで検出できるpattern

`noescape`については、proofではなく「再reviewを要求するsignal」としてなら次を検出できる。

| signal | 判定 | 例 |
|---|---|---|
| package-level variable / global stateへの代入 | 高確度の違反 | `saved = f` |
| callbackそのもののreturn | 高確度の違反 | `return f` |
| callbackを返却されるstruct / slice / map / closureへ格納 | 高確度の違反または強い疑い | `out = append(out, f)` |
| channel send、`go`文、detached workerへのcapture | 強い疑い。joinしてもcompiler/ASTだけではlifetimeを証明できない | `ch <- f`、`go func() { f(x) }()` |
| callbackをcaptureするclosureを外部へ返す・保持する | 高確度の違反 | `return func() { f(x) }` |
| unknown function / dynamic interfaceへ渡す | indeterminate。callee contract次第 | `apply(f)`、`r.Run(f)` |
| 既知のnon-retaining helperへの一時的なpass | 許容可能だがregistryで明示 | `slices.SortFunc`へのcomparator closure |
| direct synchronous call | 違反ではない | `out[i] = f(x)` |
| `defer`でreturn前に実行 | retention違反ではないが、capture先には注意 | `defer f()` |

`result-notaint`については、direct value-flowだけなら検出できる。

- `return f(x)`
- `v := f(x); return v`
- `out[i] = f(x)` / `out = append(out, f(x))`
- callback resultのfield / variant payloadを取り出してreturned outputへ入れる

ただしalias、branch join、type assertion、helper経由、interface conversionを追うと急速にdataflow解析になる。またcallback resultが`Bool` / `Int` / `Unit`ならclosureを運べず、音響性上の意味はない。第一段で扱う価値は低い。

## 最小CI oracleの提案

`internal/tool/raceaudit`と同じ形で、次のscannerをprototypeする価値がある。

1. `.gom`の`@extern` declarationと`.gomi`の`noescape` directiveから、監視対象のbacking functionとcallback parameter indexを作る
2. `core.ExportName`規則でbacking Go functionを解決する
3. backing function本体のGo ASTを走査し、callback parameter自体またはそれをcaptureするclosureについて、上表のretention signalを列挙する
4. signalを`scripts/extern-callback-audit.txt`のようなregistryと突合する
5. 未登録signalがあればCI failure、registryにだけ残るstale entryもfailureにする
6. `slices.SortFunc`のようなnon-retaining helperへ渡す形は、signalを消すのではなく`allow ... reason`としてreviewed contractにする

これはcorrectness proofではない。価値は、implementation diffがdirective contractへ影響しうることを必ずreview surfaceへ出す点にある。registry更新がPR diffへ出るため、人間レビュー契約を暗黙知から明示的な変更へ変えられる。

prototype概算は、repo-internal / stdlib限定なら小〜中。一般user packageへ提供するなら中。主なcostはAST walkそのものより、`.gom` / `.gomi` / backing名 / flattened parameter indexのjoin、build-tag付きGo fileの扱い、closure captureとlocal aliasをどこまで保守的にsignal化するかの整理である。

## false positive / false negative境界

- **false positiveまたはcontract未整理**: non-retainingなopaque helper、joinするparallel worker、compiler optimizationには見えない短生命closure。parallel workerはretentionしていなくてもcallbackの並行実行を`noescape` contractへ含めるかを先に決める必要がある。registry exemptionで吸収できるが、exemptionは人間の保証なので増やしすぎるとoracleが空洞化する
- **false negative**: reflection、interface type assertion経由の保持、複雑なhelper chain、build tagで有効になる別implementation、callbackを一度別名へ入れてから保持する高度なdataflow。第一段のAST scannerでは「直接名またはcapture closure」程度しか追えない
- **indeterminate**: unknown calleeへのpassは安全側へ倒してsignalにするべきである。silent passにするとhelperが将来retaining implementationへ変わったときに取りこぼす
- **`result-notaint`**: direct flow以外を扱わないならfalse negativeが多い。現行externには有意なclaimが少ないので、partial scannerを安全性証明のように見せないことが重要である

## 人間レビュー契約で十分な境界

現時点のfirst-party evidenceでは、higher-order externはstdlibの7件だけで、形も「直接同期call」か「`slices.SortFunc`への comparator pass」に集中している。この規模なら、人間レビューでも当面は運用できる。ただしそれは「7件の形を全部見る」レビューが行われる前提であり、`.gomi` diffや`gom info`は補助証拠にならない。

人間レビューだけで十分なのは、implementationがdirect synchronous callか、明示的にallowlistされたnon-retaining helperへのpassだけの場合である。package-level state、channel、goroutine、unknown helper、dynamic interface、返却closureが入った時点で、レビューだけではlifetime判断が脆い。少なくともその種のsignalをCIでvisibleにする必要がある。

## 推奨する次段

1. **小〜中lane候補**: stdlib / repo-internalに限定したAST signal scannerとregistryをprototypeする。対象は`noescape`だけ。`raceaudit`の運用形を再利用する
2. **中lane候補**: prototypeが有効なら、user package向けの`gom extern audit`または`gom check`統合をdecisionする。その時点でbacking解決、build tag、registry位置、diagnostic schemaを言語toolingとして設計する
3. **延期**: `result-notaint`の自動検査。direct value-flowのtripwireは追加可能だが、現行externには音響性へ効くclaimがほぼない。意味のあるextern callbackが出てからでも遅くない
4. **採用しない**: `-gcflags=-m`をそのままCI gateにする案。manual reviewやprototype比較には使ってよいが、不安定なtext出力とgeneric instantiation coverageをproduct contractにしない

## 残る論点

- signal registryをrepo-internalなscripts運用に留めるか、Gom project一般へ配布するtool contractにするか
- build tag付きbackingで複数implementationがある場合、current build contextだけを見るか、全variantを別signalとして見るか
- non-retaining helperのallowlistをcompiler同梱にするか、project-local registryにするか
- `noescape`の意味を「return後に保持しない」だけでなく「join済みgoroutineでの一時利用も許す」と明文化するか。これはspec §6.1のreview論点である
