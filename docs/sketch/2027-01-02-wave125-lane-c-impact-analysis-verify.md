# wave125 lane C impact analysis prototype検証

- 日付: 2027-01-02
- lane: wave125 lane C
- TODO: `IMPACT-ANALYSIS-PROTOTYPE-1`
- 入力: [wave125 prompts](2027-01-02-wave125-prompts.md)、[wave124 lane C audit](2027-01-02-wave124-lane-c-impact-analysis-audit.md)
- 状態: prototype実装済み、検証pass

## 実施内容

repo-internal tool `internal/tool/impactaudit`を追加した。入力はtarget import path、baseline `.gomi`を持つtarget dir、編集済みhypothetical `.gomi`、明示consumer FILE / DIRである。mutation DSLとworkspace scanは入れていない。

`gomimport.Config`へ`OverlayGomi` hookを追加し、target import pathだけdisk `.gomi`の代わりにhypothetical bytesをloadできるようにした。baseline / hypotheticalは別々のfresh loaderでcompileし、persistent build cacheは使わない。consumer FILEはGom package unitのため、そのfileを含むdirectoryのdirect `.gom`集合をtype-checkしつつ、report対象は指定FILEに限る。DIRはdirect `.gom`集合全体をreport対象にする。

出力はJSON `gom.impact.v1`で、mutated interfaceのvalidityとconsumer findingsを分ける。consumer diffはseverity / code / message / span / structured dataのmultiset差分で、新規または悪化した診断だけをfindingへ出す。

## red確認

実装前のtest追加時点では次のcompile errorでredだった。

```text
internal/gomimport/loader_test.go: unknown field OverlayGomi in struct literal of type Config
internal/tool/impactaudit/main_test.go: undefined: report
internal/tool/impactaudit/main_test.go: undefined: analyze
internal/tool/impactaudit/main_test.go: undefined: config
```

実装後は`go test ./internal/gomimport ./internal/tool/impactaudit -count=1`がpassする。redを再現できなかった項目はない。

## controlled fixture結果

temporary module `example.com/m`にtarget `lib`とconsumer `app`を作り、consumerではalias import `import tk "example.com/m/lib"`を使った。CLI prototypeでも同じfixtureを実行した。

| case | mutation | 結果 |
| --- | --- | --- |
| direct member use | `fn normalize`を消す | `affected=1`、E0201が`direct-member-use` / high。`data.in=tk`をconsumer fileのimport binding表から`example.com/m/lib`へ解決した |
| constructor use | `type CaseStyle = | Lower | Upper`をbare `type CaseStyle`へ変える | `affected=1`、E0201が`constructor-use` / high |
| representation use | `type Slug = { value: String }`をbare `type Slug`へ変える | `affected=1`、2件のE0401が`representation-use` / medium |
| invalid interface | `type Slug`だけを消し、`make_slug` / `slug_text`のsignature依存を残す | `hypothetical.status=invalid`、interface diagnostics 2件、consumer findings 0件、`unchecked=1` |
| no consumer use | 未使用の`fn normalize`を消す | `unchanged=1`、findings 0件 |

unit testでは次も確認した。

- `OverlayGomi`がdisk上の`before`ではなくhypotheticalの`after`をloadする
- warningからerrorへのseverity upgradeをdiffが新規として残す
- 同じ診断の発生回数が増えた場合をdiffが残す
- import binding表へtargetが解決できないE0201は`unclassified` / unknownになる
- consumer FILE指定ではsibling fileのnew diagnosticをreportせず、DIR指定ではreportする

## report shape

manual runのdirect member caseでは次のfindingが出た。`data.in`はcanonical pathではなくalias `tk`だが、import binding解決後にhigh confidenceへなっている。

```json
{
  "file": "/tmp/impact-manual/app/main.gom",
  "line": 6,
  "col": 14,
  "severity": "error",
  "code": "E0201",
  "message": "`tk` has no member `normalize`",
  "data": {"in": "tk", "name": "normalize", "namespace": "member"},
  "package": "example.com/m/app",
  "classification": "direct-member-use",
  "confidence": "high"
}
```

`scope.external_consumers`は`unknown`で、`limitations`には`unchanged`がcompatibility proofではないこと、external / handwritten Go / runtime behavior / complete interface-satisfaction classificationを含まないことを常に書く。

## 境界

- target dirとimport pathは明示入力である。workspace scan、reverse dependency graph、外部module resolution UXは未実装
- consumer FILEは単一fileだけを孤立compileするのではなく、Gom compile unitに合わせて所属directoryのdirect `.gom`集合をcompileし、report対象だけを指定FILEに限る
- handwritten Go consumer、runtime behavior、module proxy外部consumer、reflection、serialization、test挙動は対象外
- interface satisfaction loss、higher-order経由、alias / generic展開でtarget type名が出ないE0401は`unclassified`に残る
- consumer diagnostic比較はstructured data差分を同一視しない保守側である。無害なdata変化もfindingになりうる
- prototypeはrepo-internal toolであり、CI gateや公開`gom` subcommandではない

## repo checks

- `gofmt -l .`: 出力なし
- `git diff --check`: pass
- `go vet ./...`: pass
- `sh scripts/check-staticcheck.sh`: pass
- `sh scripts/check-sumtype.sh`: pass（既知のcanary出力あり）
- `go test ./...`: pass

## 残件・境界

- report schemaを公開安定化するかは未決
- target dir / import path推論、外部module target、go.work / vendor / nested moduleの明示contractは後段
- interface satisfaction lossの高確度分類には診断structured dataの拡張が必要になりうる
- batch mutation候補列挙や`gom surface`との接続は別lane
