# wave74 prompts

- 日付: 2026-12-01
- 状態: 草案（採否インタビュー未実施）
- 入力: [wave73 round](2026-12-01-wave73-round.md)

## A. nested result shapeの nilable payload validationを決めて実装する（中）

wave73 lane Aは direct `T` / trailing-error `Result` payloadを実装したが、plain multi-result `(T, int64)` の direct tuple要素と `([]T, error)` の container内露出は未判定のまま diagnosticsなく通る。plain tuple direct要素を single-result `T` と同じ規則で拒否するか、container内露出まで同じ provenance規則を広げるかを決め、採用範囲を実装する。positive/negative spec fixtureとopen question更新を含める。

## B. codegen emission記述を現行 hybrid emissionへ合わせる（小）

TODO CODEGEN-DOC-1。design/spec が `Core IR → go/ast` / `go/printer` output と読める記述を、statement構造と `//gomsrc` sentinelを `bytes.Buffer` へ書き、`go/ast` / `go/printer` を式・型 fragment renderingへ使う現行実装へ合わせる。implementation-gapsの対応entryを解消する。codegen実装は変えない。

## C. 公開docs siteの versioning方針を決める（小）

現行 Pages は main由来の latest/unversioned入口。v0.1.0固定版にするか、latestのままにするか、landing/whyはlatestでinstall/specだけ版付きにするかを決める。必要ならgenerator/workflow/READMEへの最小反映を行う。large static-site dependencyは入れない。

## D. D-3 README最終化とD-4 module配置の v0.1.0向け判断を進める（中）

wave73 lane Rは README最小版と module配置の仮置きまで。D-3の十分性判定、D-4で残した generated `.go` commit/ignore policy、copy template時の `replace`除去/version書き換え、external dependency/multi-package/workspace例の優先度を決める。最終整理そのものは大きいので、v0.1.0に必要な最小判断と公開docs/README反映に絞る。

## E. match constructor matrix benchmarkを実測する（小〜中）

wave72/73で見送り。generated matchの constructor数・payload数・nested match有無で generated/handwritten ratioを測り、payload extraction loweringを最適化するか、performance suite拡張を保留するかを分ける。CI閾値や大規模suite恒久化は入れない。

## F. `gom ide` の次の拡張境界を決める（小）

wave73で見送り。wave72 lane Bは single-unit exact-position inspectionに限定した。unit外 definition、cross-package jump、references、rename、workspace fuzzy search、registry doc searchのどれを需要ベースで進めるか、あるいは dogfoodで不足を集める段階かを決める。採用時は1つの小さい vertical sliceに限定する。
