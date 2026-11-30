# instantiated named Go type の method-set は go/types instantiation で判定し、不明と反証を分ける

- 状態: 採用（prototype 検証済み）
- 日付: 2026-12-01

## 文脈

wave70 lane C は declared Gom concrete type の type-test implementability を exact 化したが、`*types.Go` の `Args` を持つ instantiated named Go type は boundary oracle が reconstruct できず、type-test では常に unproven として possible に残っていた。

残量調査では、現在の公開面では generic named type 自体も instantiated generic type も `goimport` の型写像で hidden になることを確認した。したがってユーザープログラムから到達する false negative は現時点で 0 件だが、`types.Go.Args` は内部表現と将来の generic named type 対応の受け皿として既に存在し、そのままでは対応を入れた瞬間に type-test の false negative が顕在化する。

## 決定

instantiated named Go type の boundary reconstruction に `go/types` の instantiation を載せる。

- loader は generic named type を公開写像では拒否したまま、その `Named.Origin()` を named table に登録する
- `boundaryType` は `types.Go{Args: ...}` の各 type argument を boundary type へ写像し、全員写像できたときだけ `types.Instantiate` で generic origin を instantiate する
- assignability oracle は boolean だけでなく `(decided, assignable)` を返す経路を持つ。type argument が写像できない、arity が合わない、constraint validationに失敗する場合は反証ではなく undecided
- type-test は opaque target についてだけ tri-state oracle を参照する。decided なら go/types の verdictどおり impossible/possible を決め、undecided は従来どおり possible に残す
- generic named type の公開 admission は広げない。`import go` でそれらの型名が hidden になる現状は変えない

## 性能上の境界

ここで使う `go/types` は `golang.org/x/tools/go/packages` ではなく、Go標準ライブラリの型表現 APIである。`import go` loaderは lane B以前から `go list -export` で得た compiled export dataを `go/importer` 経由で `go/types` の型として decodeしている。したがって lane Bは依存 packageの loading/typechecking経路を新規追加しない。

cold build cache時に依存がcompileされる costは既存の `go list -export` 経路にあり、この変更で増えない。`types.Instantiate` は既に decodeされた type object上で generic originへ type argumentを適用し constraint validationを行う in-memory操作で、`go` subprocessや package source loadを起動しない。同一loader内での繰り返し instantiationを軽くするため `types.Context` を保持し、go/typesが identity dedupeできるケースでは instanceを再利用する。大きな依存グラフの cold-cache cost自体は import loading mechanismと export cacheの責務として従来どおり扱う。

## 却下した案

- `InterfaceAssignable` の false を反証とみなす: unmappable type argument まで impossible と誤診する
- method table を自前で substituting reconstruct する: go/types の instantiation semantics・constraint validation・method substitutionを再実装することになり drift しやすい
- generic named type 対応まで oracle実装を完全に保留する: 公開面からは到達しないが、内部表現が先に存在しており、将来の対応時に type-testだけが取り残される

## 検証

[wave71 lane B verification](../sketch/2026-12-01-wave71-lane-b-methodset-oracle-verify.md)。method-bearing generic named typeの positive/negative verdict、unmappable type argumentの undecided、checker側の decided/undecided 分岐を unit testで確認した。公開面では generic named typeが hidden のままなので spec fixture は追加していない。
