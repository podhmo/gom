# wave73 lane E goimport cold export-data cost 検証

## 対象と前提

`import go` の型情報は `go list -export` が返す compiled export dataを正にする。cold build cacheでは `go list` が依存packageをcompileするため、大きな依存グラフでは初回costになる。subprocess batchingとprocess越しfile cacheは既に入っているので、この lane では残る cold compile 自体を gom側で特別扱いするかを見る。

## 実測方法

compiler binaryを先に `go build -o /tmp/gom-wave73 ./cmd/gom` で作り、`GOCACHE` と `GOM_GOIMPORT_CACHE_DIR` の両方を新規空dirにして `gom check` を測った。binary自体のcompile時間は含めない。

| 測定 | true cold | warm |
| --- | ---: | ---: |
| `gom check examples/rgrep` | 2.52s | 0.02s |
| `gom check examples/linkcheck` | 5.70s | 0.03s |
| `go list -export -deps net/http` | 5.49s | 0.07s |

`linkcheck` は `net/http`を使い、cold 5.70sのうち直接 `go list` で5.49sだった。cold costの大半はgomの loader/prefetchではなく、Go toolchainの依存compileである。

## 観察

- `examples/rgrep` でもstdlib依存のcold compileがあり2.52sかかるが、warmでは0.02sに落ちる
- 現行の compile前 `Loader.Prefetch` は複数 `import go` missを1回の `go list -export -deps`にまとめる。独立packageへ追加並列化しても、`net/http`の依存鎖やbuild cache内compileそのものは消えない
- export dataはpackage単位で、使うmemberだけを部分的にcompileする経路はない
- source-based loaderは一見compileを避ける選択肢に見えるが、`go/packages` 自体が既定では package metadata/dependency resolutionに `go list` を使う。独自実装も同じ解決を自前化するか `go list` へ落ちるため、cold compileを避ける独立経路にはならない

## 決定と同期

[cold export-data cost decision](../decisions/2026-12-01-goimport-cold-export-data-cost.md) に従い、cold compileはGo build cacheへ委ねて許容する。`docs/design.md` §2.5にこの境界を追記し、open questionをarchiveへ移した。実装変更はない。

## 検証

- `go generate ./internal/tool/decisionsdoc` pass
- 実測は上表どおり
- lane完了前の通常checkはこのreportの対象外として別途実行
