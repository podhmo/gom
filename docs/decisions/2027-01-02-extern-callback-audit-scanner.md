# extern callback metadataはAST retention signal scannerとreviewed registryで監査する

- 状態: 採用（wave125 lane B prototype、[検証](../sketch/2027-01-02-wave125-lane-b-extern-callback-audit-verify.md)）
- 日付: 2027-01-02

## 文脈

`//gom:noescape`はimport側がScope capture closureをextern calleeへ渡してよいかを決めるmetadataである。しかし`@extern fn`にはGom本体がなく、handwritten Go backingだけがcallbackを保持する形へ変わっても、canonical signatureが同じなら`gom info`はstale directiveを引き継ぐ。wave124 lane B auditは、Go compilerの`-gcflags=-m`出力をCIの正にするのではなく、Go ASTベースのretention signal scannerとreviewed registryを最小oracleにする方針を推奨した。

wave125 lane Bのscopeは`noescape`だけのrepo-internal prototypeである。`-gcflags=-m`のtext解析、whole-program escape analysis、Go generalityのownership解析、`result-notaint` value-flow解析は入れない。

## 決定

repo-internal tool `internal/tool/externaudit`とreviewed registry `scripts/extern-callback-audit.txt`をCI gateとして採用する。`sh scripts/check-extern-callbacks.sh`はlint jobと`make check`で実行する。

scannerは`stdlib`配下のpackageについて、`.gom`の`@extern fn`と`.gomi`の`//gom:noescape <name> <index>`をjoinし、`core.ExportName`規則でbacking Go functionを解決する。backing本体のGo ASTから、指定indexのcallback parameterについて次のsignalを検出する。

- package-level variable / global stateへの代入（`package-global-assignment`）
- callbackそのもののreturn（`callback-return`）
- returnされるstruct / slice / map / closureへの格納（`returned-structure-storage`）
- channel send（`channel-send`）
- detached goroutineへのcaptureまたはdirect call（`detached-goroutine`）
- callbackをcaptureするclosureのreturn（`capturing-closure-return`）
- callbackまたはcapturing closureのunknown calleeへのpass（`callback-pass` / `closure-pass`）
- local aliasやcontainerへの保守的なvalue use / storage

direct synchronous callとreturn前に実行される`defer f()`はretention signalにしない。capturing closureを`slices.SortFunc`のようなnon-retaining helperへ渡す形はsignalを消さず、registryの`allow` entryでreviewed contractにする。

registryは2種類のentryを持つ。

- `target DIR NAME INDEX BACKING [reason]`: scannerがcoverすべき`noescape` extern backing
- `allow DIR NAME INDEX SIGNAL DETAIL [reason]`: 人間がreviewして受け入れたsignal

scannerは未登録target、registryにだけ残るstale target、未登録signal、stale allowのいずれでもfailする。したがってbacking implementationのdiffがdirective contractへ影響しうるsignalを増やした場合、そのPRではregistry diffとreasonも必要になる。

build constraintはcurrent build contextだけを見る。これはrepo-internal stdlib監査のprototypeであり、user package向けの`gom extern audit`や`gom check`統合は別decisionとする。

## 理由

whole-program escape analysisやownership解析なしに安全性を証明することはできない。一方、現行stdlibのhigher-order externは7件で、direct synchronous callか`slices.SortFunc`へのcomparator passに集中している。AST signal scannerはproofではないが、callback lifetimeへ影響しうる構文変化を確実にreview surfaceへ出せる。registryがPR diffへ残るため、人間レビュー契約を暗黙知ではなく明示的な変更として扱える。

`-gcflags=-m`はcompiler version、inline、optimization、generic instantiation coverageで出力が変わる人間向けtextなので、唯一のCI truthにはしない。review補助としては使ってよい。

## 却下案

- **`-gcflags=-m`のtext解析をCI gateにする**: 不安定で、non-retainingでもcompilerが保守的ならleak扱いになる。generic backingはinstantiation coverageを別途作らないと出力がないことをsafeと誤読する
- **whole-program escape / ownership解析を初回から行う**: dynamic dispatch、reflection、channel、unknown callee、goroutine lifetimeを扱うcostが高く、repo-internal prototypeのscopeを超える
- **`result-notaint` value-flowも同時に入れる**: alias、branch join、helper経由を追うとdataflow解析になり、現行externには音響性へ効くclaimがほぼない
- **signalをscanner内のhard-coded allowlistで消す**: 人間のreview根拠がdiffへ残らず、allowlist変更がregistryほど明示的にならない

## 影響

CI lint jobと`make check`は`scripts/check-extern-callbacks.sh`を実行する。現行stdlibでは`stdlib/list`の6件と`stdlib/cmp`の1件がtargetで、`sort_by`の`closure-pass:slices.SortFunc`だけがallow付きsignalである。

このgateは`noescape` directiveが正しいことを証明しない。手動reviewを置き換えるのではなく、directiveをstaleにしうるimplementation diffを見逃さないためのtripwireである。

## 検証観点

- direct synchronous callはsignalなし
- global assignment、callback return、returned structure storage、channel send、detached goroutine、capturing closure returnを検出する
- `slices.SortFunc`へのcapturing closure passがcallee名付きで検出され、registryの`allow`でpassする
- 未登録signal、missing target、stale allowがfailする
- 現行stdlibに適用してtarget / signal / allowがregistryと一致する
