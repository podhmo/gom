# wave83 lane E: multi-module buildでのgoimport decode実測

- 日付: 2026-12-04
- lane: wave83 E
- 前提: [goimport-decode-sharing](../decisions/2026-12-03-goimport-decode-sharing.md)（process-wide共有は不採用。multi-module buildでdecode hotspotが実測された場合のみ再評価）

## 目的

wave82 lane E はmicrobenchmarkでdecodeの理論上限（独立importerで約18-23倍）を示したが、実際のmulti-module compileでdecodeがhotspotになるかは未測定だった。「複数module contextを1 invocationでcompileする実規模fixture」でdecode costをprofileする。

## fixture

go.work workspaceに `example.com/mod{a..h}` の8 moduleを作り、各moduleに `encoding/json`・`net/http`・`os`・`fmt` を `import go` するgom packageを1つ置いた。1 invocationで全8 moduleのlibを `gom check` する（`gom check ./moda/lib ... ./modh/lib`）。比較対照として、同じ4 packageを1 module内に置くsingle-module fixtureも用意した。`~/.cache/gom/build` を消去したcold compileを測定（`~/.cache/gom/goexport` のfile cacheは残す — それは合法なcross-invocation cache）。

測定上の注意: cross-moduleの依存gom packageは `.gomi` + generated `.go` artifactとして消費され再compileされないため、app module経由ではmulti-module compileは発生しない。1 invocationが複数module contextにまたがる実際の形は「異なるmoduleのdirectoryを同時にinputへ並べる」ケースで、これはcompile schedulerがloaderを `modKey` poolする単位そのもの。

## 測定結果

| 構成 | cold compile（3回） |
| --- | --- |
| 4 modules × 1 lib each | 0.03s / 0.02s / 0.02s |
| 4 packages in 1 module（対照） | 0.02-0.03s（初回0.08s） |
| 8 modules × 1 lib each | 0.34s / 0.07s / 0.05s |

- 4 moduleではsingle-module対照とほぼ差がない（20-30msのnoise範囲）
- 8 moduleで50-70ms。初回の0.34sは `go list` 系のcold workを含む。moduleあたりの限界costは数ms程度で、module数にほぼ線形
- wave82 microbenchmarkのdecode単体見積もり（10 package decodeで約7.5ms/round）と整合する絶対量で、stdlib表面が中規模（json/net/http/os/fmtの依存tree）でも1 moduleあたりの重複decodeは数msに留まる

## 評価

decode hotspotは実測されなかった。重複decodeは確かにmodule contextごとに発生するが、絶対量が1 module数msで、hotspotと言えるのは数十moduleを1 invocationでcompileする稀有な構成だけである。しかもその場合でも線形で、爆発的な増幅はない。type identityとfreshness generationの複雑さ（wave82 decisionの安全性評価）を正当化する実害はない。

process-wide共有は再び見送り、wave82 lane E decisionを維持する。

なお安全性側の根拠としてpodhmoの指摘（PR #542 review）を記録する: 別moduleは`go.sum`が別になりうるため、同一ライブラリでも選択されるversionがmodule contextごとに違いうる。decode共有は「同じpackage pathのexport dataは1つ」という前提を必要とするが、version選択がmoduleごとに異なる以上その前提は構造的に成り立たない。測定でhotspotが出なかった以上、このリスクを引き受ける理由はどこにもない。decisionの再評価条件（「multi-module buildのprofileでdecode costが実害として出た場合」）は依然未充足。

## 残件

- 数十module規模のworkspaceで実害が報告された場合は、このfixtureを拡張して再測定する。fixture構築手順はこのレポートに記録した
- benchmarkの恒久化は行わない（小さい場合のみ許可だったが、one-off fixtureで事足りた）

## 結論

multi-module buildでもdecode costは実害にならない。現行のmodule pool維持。実装変更なし。
