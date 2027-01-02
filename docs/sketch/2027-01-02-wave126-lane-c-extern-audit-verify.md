# wave126 lane C: extern audit user-facing統合の検証

- 日付: 2027-01-02
- lane: wave126 lane C
- TODO: `EXTERN-AUDIT-USER-INTEGRATION-1`
- decision: [extern audit user integration](../decisions/2027-01-02-extern-audit-user-integration.md)

## 実装内容

repo-internal scannerを`internal/externaudit`へ移し、`internal/tool/externaudit`のrepo CI wrapperとuser-facing`gom extern audit`で共有する形にした。`gom extern audit [DIR]`はread-onlyで、`gom.externaudit.v1` JSONをstdoutへ出す。`gom check` diagnosticへは統合しない。

project-local registryの既定はscan root直下の`extern-callback-audit.txt`。target identityの`dir`はscan root基準のslash相対pathにし、repo-internal wrapperだけは既存`stdlib/...` keyを維持する。registry entry formatは既存の`target` / `allow`行を再利用する。

compiler同梱のnon-retaining helperは`slices.SortFunc`だけ。`closure-pass` / `callback-pass`のdetailが`slices.SortFunc`ならproject registryの`allow`なしで`compiler-allowed`になる。backing fileのimport表を見て`sl "slices"`のようなaliasもcanonical spellingへ正規化する。

## red-first

実装前に追加した`cmd/gom/extern_test.go`は、command未実装のため次でredだった。

```text
gom extern audit exit 2
gom: unknown command "extern"
```

実装後に同じtest群がgreenになった。

## end-to-end確認

temporary user projectで、`sample/sort_with`の`//gom:noescape sort_with 0`とtarget registryだけを用意し、handwritten backingが`sl "slices"` alias経由で`sl.SortFunc`へcapturing closureを渡す形を確認した。

```text
exit=0
schema=gom.externaudit.v1 ok=true
summary={targets:1 signals:1 allowed_signals:1 unregistered_signals:0 problems:0}
signal={kind:closure-pass detail:slices.SortFunc status:compiler-allowed}
```

同じfixtureのbackingをcallbackそのものの`return`へ変えると、exit 1になり、`callback-return` signalが`status=unregistered`、problemへ`unregistered callback-return signal`が出た。

malformed registryもJSON artifactの`problems`へ入り、exit 1になることをtestした。registry未作成でtargetがある場合も同じくJSON problemになる。targetがないprojectではregistryなしで成功する。

## `gom extern audit` / `gom check`のlane内decision

`gom check` diagnosticへは統合しない。理由は次の通り。

- auditは`.gom` compile unitではなく、project treeの`.gom` / `.gomi` / handwritten Go backing / registryを読むreview gateである
- failureは型エラーではなく、人間のreview registryがimplementation driftへ追従していないことを示す
- `.gom`位置を持たないproblemをdiagnostic streamへ写すと、warning / error / strictの意味論を歪める
- `gom surface`と同じく、stdoutのdeterministic JSON artifactとstderrの人間向けerrorへ分ける方がagent / CI双方で扱いやすい

## 検証コマンド

- `go test ./cmd/gom -run 'TestExternAudit' -count=1`: pass
- `go test ./internal/externaudit ./internal/tool/externaudit -count=1`: pass
- `sh scripts/check-extern-callbacks.sh`: pass（repo-internal stdlib registryは従来どおり）
- `gofmt -l .`: 出力なし
- `git diff --check`: pass
- `go vet ./...`: pass
- `go test ./...`: pass
- `sh scripts/check-sumtype.sh`: pass（canary検出あり、exit 0）
- `sh scripts/check-staticcheck.sh`: pass

## 残件・境界

- scannerはGo AST heuristicであってlifetime proofではない。unknown callee、channel、goroutine、container storageは保守的なreview signalである
- build constraintはcurrent build contextだけを見る。multi-GOOS / custom build tagの全variant監査は別laneである
- compiler同梱helperは`slices.SortFunc`だけ。`slices.SortStableFunc`等へ広げる場合は個別reviewとdecision更新が必要である
- join済みgoroutineを安全扱いするlifetime解析、`result-notaint` value-flow解析は入っていない
- target登録はuser projectごとのreview責任である。compilerが全`noescape` externを自動承認するわけではない
