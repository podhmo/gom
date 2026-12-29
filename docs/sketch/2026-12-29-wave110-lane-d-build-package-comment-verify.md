# wave110 lane D: internal/build package comment検証

- 日付: 2026-12-29
- lane: wave110 lane D（`internal/build` package commentをcache配置の実装へ合わせる）

## 採用案

`internal/build`の責務を「1 package compile unitで6 phaseを束ねること」へ限定し、module-local dependency expansion、topological/parallel schedule、永続build cache、`.gomi` regenerationは`cmd/gom` driver側の責務であることをpackage commentへ明記する。cacheが`internal/build`にないことを未実装ではなく配置decisionとして説明する。

## red-first

このlaneはGo package commentだけを修正するdocs laneで、spec fixtureや診断fixtureの足場がない。したがってred-first testは追加していない。ずれのredに相当する事実はimplementation-gapsの記録どおり、旧commentがpackage graph/cachingを`internal/build`の責務と述べつつ`cmd/gom`をthin layerと呼び、採用済みdecision・`cmd/gom/buildcache.go`・design.md §3と矛盾していたことである。

## 検証

変更後のcommentは以下と一致する。

- [incremental build cache decision](../decisions/2026-11-18-incremental-build-cache.md): cacheはdriver側に置く
- `cmd/gom/buildcache.go`: persistent cacheの実装
- design.md §3: `cmd/gom`がmodule-local依存展開・並列スケジュール・永続build cache・`.gomi`再生成を持つ

実施コマンド:

```console
gofmt -l .
go vet ./...
go test ./...
```

結果: `gofmt`出力なし、vet/testともpass。
