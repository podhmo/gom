# wave82 lane E: goimport export data decode共有prototype

- 日付: 2026-12-03
- lane: wave82 E
- decision: [goimport-decode-sharing](../decisions/2026-12-03-goimport-decode-sharing.md)

## prototype

`importer.ForCompiler` に `go list -export -deps` で得たarchive pathを返す小さいbenchmarkを作り、`fmt` / `strings` / `bytes` / `strconv` / `errors` / `io` / `os` / `time` / `encoding/json` / `net/http` を20回importした。

| 構成 | 3回の計測 |
| --- | --- |
| package loopごとに新しいimporter | 147.2ms / 160.5ms / 153.0ms |
| 1つのshared importer | 7.7ms / 6.8ms / 8.5ms |

decodeそのものは繰り返すと約18–23倍の差が出る。つまり、無制限にLoaderを作る構成ではhotspotになりうる。

## 現行構成での効果範囲

`cmd/gom` のcompile schedulerはloaderをmodule context（`modKey`）でpoolする。同じmodule内の複数directory compileは1つのgoimport Loaderを使うため、stdlib archiveのdecodeもそのLoader内で既にdedupされる。したがってprocess-wide共有で新たに削れるのは、異なるmodule contextを同じCLI invocationでcompileする場合だけである。

## 安全性評価

shared importerでは同じpathの `*types.Package` identityを保てるが、次の問題がある。

1. gc importer内部cacheにはevictionやfreshness generationがない。export fileの内容が変わっても、同じpathは古いdecodeのまま返る
2. module contextごとに `replace`、workspace、build flags、Go versionが変わりうる。pathだけではdecoded packageの意味を一意にできない
3. stdlibだけを別importerへ寄せると、module packageのexport dataが参照するstdlib typeとidentityが分かれる可能性がある。gc importerは依存typeをそのimporter sessionで解決するため、安全な混在hookがない
4. compile中にsource/export fileが変わった場合、旧generationと新generationのtypeを混ぜないようcompile単位でfreezeする必要がある

これらは単なるreader cacheでは解決できない。export file path cacheとsubprocess batchingは既にあるため、追加するならdecoded object cacheのgeneration設計が必要になる。

## 結論

decode costの theoretical ceiling は高いが、通常のsingle-module buildでは現行poolが既に重複を除去している。multi-module buildの実測hotspotがない段階で、freshnessとtype identityの複雑さを持つprocess-wide共有は採用しない。詳細は [decision](../decisions/2026-12-03-goimport-decode-sharing.md)。
