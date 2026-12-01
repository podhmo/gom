# goimport の cold export-data compile cost は Go build cache へ委ねる

- 状態: 採用
- 日付: 2026-12-01

## 文脈

`import go` は Go package の公開型を正確に読むため、`go list -export` が返す compiled export data を `go/importer.ForCompiler` で読む。export data が Go build cache にない最初の実行では、`go list` が依存 package を compile する。特に `net/http` のような依存の大きい package では、typecheck 前の初回待ち時間として利用者に見える。

既に個別の overhead は減らしている。process をまたぐ `go list` 繰り返しは exportCache が吸収し、compile 前の `Loader.Prefetch` は複数 `import go` の miss を 1 回の `go list -export -deps` にまとめる。wave73 lane E の問いは、これらの上に残る **cold compile 自体** をさらに特別扱いするかである。

## 実測

wave73 lane E で compiler binaryを先に build し、`GOCACHE` と `GOM_GOIMPORT_CACHE_DIR` の両方を空にして `gom check` を測った。

| 対象 | true cold | warm |
| --- | ---: | ---: |
| `examples/rgrep` | 2.52s | 0.02s |
| `examples/linkcheck` (`net/http` を使用) | 5.70s | 0.03s |
| 直接 `go list -export -deps net/http` | 5.49s | 0.07s |

`linkcheck` の cold 5.70s うち直接 `go list` が 5.49s を占め、残りは Gom 側の小さい overheadにすぎない。つまり現状の dominant cost は gom の loader/prefetch 実装ではなく、Go toolchain が必要な依存 export data を作る処理そのものである。

## 比較

### Go build cache前提で許容する

利点: Go toolchain の module resolution、build tags、cgo、compiler 最適化、cache invalidated の意味論をそのまま使う。正確さを落とさず、初回以降は file cache + build cache でほぼ消える。

問題: 初回だけ数秒かかる。利用者には gom が遅いように見えることがある。

### 追加の prefetch / 並列化

compile 前 prefetch は既にある。複数 `import go` は1回の `go list` にまとまり、その `go list` は内部で依存 compile を並列化する。独立 package 毎に複数 `go list` を並列起動しても、同じ build cache へ向かう compile を分割するだけで、net/http の依存鎖自体は短くならない。cache lock競合と重複compileの危険があるため採用しない。

### 利用範囲縮小 / lazy loading

export dataは package単位で、使う member だけを部分compileする仕組みはない。`fmt` から1関数だけ使う場合でも package export dataと依存の型情報が必要である。lazy importは既に必要な packageだけを読んでおり、これ以上の縮小は意味論を変えずには得られない。

### 別 loading 経路（source-based loader）

一見compileを避ける選択肢に見えるが、`golang.org/x/tools/go/packages` は独立した loading 経路ではない。既定 driver は package metadata の列挙と依存解決に `go list` を使い、export dataが必要な modeでは結局 `go list -export` 相当へ落ちる。sourceを parse/typecheckする modeでも module resolution・build constraints・generated file・cgoの正は `go list` 側に残る。独自 source importerも同じ解決を自前で再実装するか、やはり `go list` へ落ちる。したがって cold compile を避ける別経路にはならず、自前実装分だけ正確性リスクが増える。

### install/init時 prewarm

`gom init` 時点では利用者が将来どの Go package を importするか分からず、stdlib全体を温めるのは過剰である。必要 packageが分かるのは sourceを読んだ後なので、現行の compile時 prefetchが自然な位置である。prewarmは costを減らさず早めに移すだけなので採用しない。

## 決定

cold export-data compile costは **Go build cacheへ委ね、v0.1.0では許容する**。新しい loading経路、追加の並列 `go list`、init/install prewarm は入れない。

1. `go list -export` と `go/importer.ForCompiler` を型情報の正として維持する
2. cost削減の境界は従来どおり subprocess batching、process越し file cache、decoded type identity共有に限定する
3. cold compileは toolchainの依存compileであり、gom独自の最適化対象として扱わない。warm時に異常な待ちが残る場合だけ、個別に profileして別問題として扱う
4. designにはこの境界を明記し、初回 `import go` が数秒かかりうることを隠さない

## 影響

v0.1.0では正確性とGo toolchain互換性を優先し、cold start UXは変更しない。`net/http`級の依存では初回数秒、2回目以降は通常数十ms級になる。将来 source-based loading や Go tool側の新しい cache APIを採る場合は、型 identity と module/build semantics の一致を検証する別 decision として扱う。

検証: [wave73 lane E verification](../sketch/2026-12-01-wave73-lane-e-export-data-cost-verify.md)
