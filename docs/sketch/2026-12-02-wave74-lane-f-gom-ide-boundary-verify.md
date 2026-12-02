# wave74 lane F `gom ide` 拡張境界調査

## 対象と前提

現行 `gom ide` は same-package unitの `hover` / `peek-def` exact-position inspectionである。wave74 lane Fでは、unit外 definition、cross-package jump、references、rename、workspace fuzzy search、registry doc searchの需要と実装成本をdogfood観点で分類し、次waveで採るべき1つのvertical sliceかdogfood観測継続かを提案する。production統合・CLI実装・採用実装はしない。

## 現行境界の確認

`examples/module-layout/gom-app/main.gom:7:25` の `textkit.make_slug` に対して現行 `gom ide hover` は type `example.com/gom-textkit.CaseStyle -> String -> example.com/gom-textkit.Slug` を返すが、`symbol.definition`を返さない。

一方、dependency `.gomi` のsymbol自体にはdefinition情報が残っている。調査用のuncommitted probeで `ideDefSpan` がmissing dependency fileをdisk fallbackでreadするようにだけ変えると、同じuse位置で次が返った（probeはrevert済み、compiler変更なし）。

```json
"definition":{"file":"/home/ubuntu/repos/gom/examples/module-layout/textkit/textkit.gomi","start":{"line":12,"col":4,"offset":161},"end":{"line":12,"col":13,"offset":170}}
```

implementation根拠として、`compileInputs` は既に invocation-scopedな `gomiSourceCache` を返し、diagnostics側にはdependency `.gomi` を読む `diskFallbackResolver` もある。現行 `runIDE` はそのcacheを使わず、unit inputだけの `lineIndexes` で `ideDefSpan` を解決している。

## small experiment

`experiments/ide-cross-package-def/` に `.gomi` backed cross-package definition probeを残した。production統合ではなく、current `gom ide` outputにdependency `.gomi` のdefinitionを後付けで合成する。

```sh
python3 experiments/ide-cross-package-def/probe.py
```

run結果の要点:

- current IDE responseは `definition`を持たない
- consumer moduleの `replace example.com/gom-textkit => ../textkit` から dependency interface `examples/module-layout/textkit/textkit.gomi` を解決できる
- `fn make_slug` は `textkit.gomi:12:4-13` にあり、typeと合わせて jump targetとして表示できる

詳細は [experiment README](../../experiments/ide-cross-package-def/README.md)。

## 候補の需要・成本分類

| 候補 | dogfood需要 | 実装成本 | 判断 |
| --- | --- | --- | --- |
| unit外 definition（dependency `.gomi` へのdefinition表示 / peek-def） | 高い。module-layoutやstdlib利用で typeだけ見えて定義へ行けない落差が頻繁に出る | 低い。imported symbolの `Def` spanと `.gomi` source cacheは既にある。IDE側のline index解決とdoc抽出を広げる中心 | **最有力。次waveのvertical slice候補** |
| cross-package implementation jump（`.gom` 実装本体へjump） | 高いが主にrepo内dogfood。library consumerには `.gomi` jumpでも価値がある | 中〜高。import pathからmodule/source dir解決、replace/module cache/stdlib、multi-package unit、private/hidden decl、interfaceとimplementationの対応づけが要る | `.gomi` jumpの次。まずlocal module sourceに限定した調査が要る |
| references | 中〜高。影響範囲確認に欲しいが、hover/definitionほど頻繁ではない | 高い。同一unit内でも全occurrence indexが必要。cross-packageではdependent側の探索範囲・module境界・test/generated file扱いが未決 | 単独vertical sliceには早い。definition導線のdogfood後に再評価 |
| rename | 中。あると便利だが利用頻度は低め | 非常に高い。正確なreferences、shadowing/conflict、import alias、複数file編集、安全なrollbackが前提 | referencesが安定するまで採らない |
| workspace fuzzy search | 低〜中。editor/ripgrepが既に強い | 中。workspace discoveryとrankingは作れるがcompiler固有の差別化が薄い | 優先しない。symbol indexができた後なら自然に乗る |
| registry doc search | 低〜中。stdlib/.gomi docを横断検索できれば便利 | 中〜高。registryの定義・index更新・doc正規化が必要。そもそもregistry workflowが未確立 | v0.1.0後のdistribution/docs基盤と一緒に考える |

## 提案

次waveでは **unit外 definitionのvertical slice** を採ることを提案する。dogfood観測継続だけに留めない。対象は dependency `.gomi` に対する `hover` / `peek-def` のdefinition表示であり、implementation `.gom` jumpやreferencesは含めない。

期待する最小形:

1. imported Gom package memberの `hover` で、現在表示できるtype/docに加え `.gomi` definition spanを返す
2. `peek-def` も同じspanへjumpできる
3. `.gomi` sourceが invocation cache / disk fallbackから読めない場合は、現行どおりdefinition省略で gracefulに返す
4. `.gom` implementation jump、references、rename、workspace searchはscope外

このsliceなら compiler architectureを大きく変えず、dogfoodで最も頻繁な「imported symbolの型は分かるが定義へ行けない」を潰せる。implementation jumpが本当に必要かは、この `.gomi` jumpを使ったdogfoodで分ける。

## checks

- `python3 experiments/ide-cross-package-def/probe.py` pass
- uncommitted probeで dependency `.gomi` definition spanの存在を確認後、revert済み
- production code / CLI implementation変更なし
- `go test ./cmd/gom -run TestIDE -count=1` pass
- `gofmt -l .` 出力なし
- `go vet ./...` pass
- `go test ./...` pass
- `sh scripts/check-sumtype.sh` pass
- `sh scripts/check-staticcheck.sh` pass
- `git diff --check` pass
