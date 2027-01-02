# wave127 lane B impact scan root discovery / target推論検証

- 日付: 2027-01-02
- lane: wave127 lane B
- TODO: `IMPACT-SCAN-ROOT-DISCOVERY-1`
- 入力: [wave127 prompts](2027-01-02-wave127-prompts.md)、[wave125 lane C検証](2027-01-02-wave125-lane-c-impact-analysis-verify.md)
- 状態: prototype実装済み、検証pass

## 実施内容

`internal/tool/impactaudit`へ`-scan-root DIR`を追加した。scan root配下のdirect `.gom` packageをwalkし、target import pathへのnon-Go direct importを持つpackageだけをconsumerとしてcompileする。target package自身はconsumer候補から外す。vendor、`.` / `_`始まりdirectoryはwalkせず、nested moduleはsingle module contract違反としてerrorにする。

scan modeのreportは`scope.kind="scan-root"`、`scope.scan_root`、観測した`scope.packages`、direct importがなくskipした`scope.skipped_packages`を出す。`external_consumers`は従来どおり`unknown`で、go.work siblingやmodule proxy外部consumerはscope外である。

target推論は次を実装した。

- `-target-dir`からnearest `go.mod`経由でtarget import pathを推論
- `-scan-root` + `-target`からmodule-relativeなtarget dirを推論
- `-scan-root` + hypothetical `.gomi` basenameがscan root内のbaseline `.gomi`へ一意に対応する場合だけ、target dirとtarget import pathを推論
- 推論できない場合は`-target` / `-target-dir`明示入力を要求

hypotheticalがbaseline `.gomi`そのものである場合は推論しない。baselineとhypotheticalが同じになり、simulationがno-opになるためである。

## red確認

最初のtest追加時点では次のcompile errorでredだった。

```text
internal/tool/impactaudit/main_test.go: unknown field scanRoot in struct literal of type config
internal/tool/impactaudit/main_test.go: rep.Scope.ScanRoot undefined
internal/tool/impactaudit/main_test.go: rep.Scope.SkippedPackages undefined
```

hypothetical basename推論の追加testも、実装前は次でredだった。

```text
target directory cannot be inferred; pass -target-dir, or pass -target with -scan-root in the target's module
```

実装後は`go test ./internal/tool/impactaudit -count=1`がpassする。redを再現できなかった項目はない。

## controlled fixture結果

temporary module `example.com/m`にtarget `lib`、alias importする`app`、default importする`deep/consumer`、targetをimportしない`other`を置いた。hypotheticalでは`fn normalize`だけを消した。

manual CLI runは次の結果だった。

```text
scope.kind = scan-root
packages = [example.com/m/app example.com/m/deep/consumer]
skipped_packages = [{package: example.com/m/other reason: no-direct-target-import}]
summary = {consumers: 2 baseline_failed: 0 affected: 1 unchanged: 1 unchecked: 0}
finding = example.com/m/app E0201 direct-member-use
```

unit testでは次も確認した。

- nested moduleを含むscan rootは`single module` / `nested`を含むerrorになる
- direct target consumerの後半に構文errorがあっても、先頭importがpartial parseできればskipせず`baseline_failed`へ入る
- `-target-dir`だけからtarget import pathを推論できる
- `-scan-root` + `-target`だけからtarget dirを推論できる
- hypothetical basename `lib.gomi`がscan root内で一意なら、temp dirにあるhypotheticalからtarget dir / import pathを推論できる
- 同名baselineが複数ある場合、またはhypotheticalがbaseline file自身なら推論せず明示入力を要求する

## lane内で決めたこと

- scan modeとconsumer FILE / DIR positional inputは同時に指定できない
- scan rootはmodule rootでなくてもよいが、その配下だけを見る
- nested moduleはskipではなくerrorにする
- target package自身は`packages` / `skipped_packages`のどちらにも入れない
- direct import判定はalias / default importのbinding名に依存しない
- `import go`はGom target packageへのdirect importとして扱わない
- scan root内で同名`.gomi`が複数ある場合はtargetを推論しない

## repo checks

- `gofmt -l .`: 出力なし
- `git diff --check`: pass
- `go vet ./...`: pass
- `sh scripts/check-staticcheck.sh`: pass
- `sh scripts/check-sumtype.sh`: pass（既知のcanary出力あり）
- `go test ./...`: pass

## 残件・境界

- reverse dependencyの全module graph、go.work sibling、vendor横断、module proxy外部consumerはscope外
- test-only consumerの自動分類はしない。`_test.gom`は従来どおりpackage compileへ含まれる
- scanは直列である。consumer数が増えた場合の並列化やcacheは未実装
- report schemaはexperimentalな`gom.impact.v1`のままで、公開安定化は未決
