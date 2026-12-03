# wave80 lane B `gom inspect` implementation jump dogfood 検証

- 日付: 2026-12-03
- lane: wave80 B（inspect implementation jump の dogfood）
- 対象: wave79 lane A で実装した cross-package implementation jump。production code は変えず、実利用に近い探索で fallback 経路を観測する

## 方法

`go build -o /tmp/gom-wave80 ./cmd/gom` で作った lane branch の binaryを使い、次の探索を行った。

1. `examples/module-layout` の consumer から `textkit.make_slug` の実体を読む
2. tutorial/14 から `cmp.sort` / builtin `Result` / `List` の実体を読む
3. `testdata/multifile` の dependencyで、複数 file implementation・constructor・`let` memberを辿る
4. `/tmp` に置いた copyで implementation 不在・parse不可・対応 declaration 不在を再現し、`.gomi` fallbackを確認する

## 観測

### 正向きに辿れたもの

| 探索 | 結果 |
| --- | --- |
| `gom-app/main.gom:7:22` の `textkit.make_slug` | `textkit/textkit.gom:15:4` へjump。`.gomi` では見えない本体 `{ value = normalize style text }` と private helper 名が読める |
| 同 `textkit.Lower` / `textkit.slug_text` | constructorはvariant行 `textkit.gom:5:5`、functionは `textkit.gom:17:4` へjump |
| `textkit.gom` 内の `normalize` 使用 | same-package inspectionで宣言 `textkit.gom:13:4` へ戻れる。ただし `@extern` 宣言なので実際の正規化処理は `shim.go` 側 |
| `tutorial/14-stdlib/main.gom:56:36` の `cmp.sort` | `stdlib/cmp/cmp.gom:182:4` へjump。`sort` が `sort_by ord.lt xs` へ委譲することが読める |
| `stdlib/cmp/cmp.gom:182:47` の `sort_by` | 同file内の `@extern` 宣言 `188:4` へjump。docに `impl.go` とあるが、toolはGo backingへは進まない |
| `testdata/multifile` の `shapes.area` / `shapes.scale` | `area` は `shapes.gom:8:4`、`scale` は sibling `ops.gom:13:4` へjump。複数file implementationは正しく横断できる |
| value positionの `shapes.Circle` | variant行 `shapes.gom:5:5` へjumpし、owner typeのdocも返る |

dependencyの公開signatureではなく本体へ入れること自体は、repo-local dependencyと普通のstdlib import（`cmp` / `str`）では機能した。特に `cmp.sort` のように薄いwrapperを辿る探索では、`.gomi` だけより実装依存関係が分かりやすい。

### fallback / 到達できないもの

| 経路 | 観測 |
| --- | --- |
| implementation 不在 | `/tmp` copyから `textkit.gom` を除くと、`make_slug` は `textkit.gomi:12:4` へfallback。`compile_ok` は `true` のまま |
| implementation parse不可 | `/tmp` copyで `ops.gom` を severe に壊すと、そのfileにある `scale` は `.gomi` fallback。parse可能な sibling `shapes.gom` の `area` / `Circle` はimplementation jumpのまま。consumer compileは `.gomi` ベースなので `compile_ok` は `true` |
| 対応 declaration 不在 | `/tmp` copyで implementation側だけ `make_slug` を `make_slug_impl` へrenameすると、`make_slug` は `.gomi` fallback。consumer側からは `compile_ok` のまま fallbackが起きる |
| builtin moduleのrelative path | `Result.map` / `Result.get_or_else` / `List.traverse_result` は、tutorial directoryから実行すると `stdlib/result/result.gomi` や `stdlib/list/list.gomi` へfallbackする。repo rootから実行すると同じ位置が `stdlib/result/result.gom` / `stdlib/list/list.gom` へjumpする。`List` / `Option` / `Result` はbuiltin moduleとして `stdlib/...` のlogical pathを持ち、implementation探索がprocess cwd依存になる |
| function-valued / generalized `let` | `shapes.twice`・`shapes.empty`・`shapes.ident` はimplementationに同名 `let` があるのに `.gomi` fallbackした。`.gomi` 側は `let` だが、consumer側symbolはfunction kindになり、implementation matcherが `fn` declarationだけを探すため対応づかない |
| compiler-owned forwarding member | `Result.sequence` は `symbol.name` / typeだけ返り、definitionがない。implementationは `stdlib/list` 側のbackingにあり、`stdlib/result/result.gomi` の通常memberとしては存在しない |
| type position | `fn describe (s: shapes.Shape)` の `shapes.Shape` 位置は `found:false`。type implementation jumpはmatcher上あるが、type annotationの参照は現在の exact-expression hit modelに入らない |
| constructor pattern | `match` 腕の `shapes.Circle r` / `shapes.Rect w h` 位置はconstructorへhitせず、外側の `match` expressionへhitする。value positionのconstructor使用ではjumpできる |
| `@extern` boundary | `normalize`、`str.runes`、`List.traverse_result`、`cmp.sort_by` は `.gom` のextern宣言へはjumpするが、実際の処理は handwritten Go backing（`shim.go` / `impl.go`）にある。docがbacking file名を書いていてもtoolはその先を解決しない |

parse不可の観測では、severeにparseできないfileだけがfallback対象になった。implementation jumpは `syntax.Parse` のdiagnosticsを見ずnon-nil ASTだけを使うため、末尾brace欠けのようなpartial parseでもdeclarationが残ればfallbackせずimplementationへjumpする。

## implementation gap 登録

この lane で確認した仕様・実装のずれは `docs/implementation-gaps.md` へ登録した。

- builtin moduleのimplementation jumpがcwd依存になり、同じsource位置で `.gom` jumpと `.gomi` fallbackが分かれる
- function-valued / generalized `let` がimplementationに同名 `let` 宣言を持っても `.gomi` fallbackする
- type annotation / constructor pattern位置がhit modelに入らず、specが挙げる type / constructor jump対象の利用面とずれる

## reference index / rename / workspace search 再評価の材料

implementation jumpは「このAPIは実際には何をするか」というforward navigationには有効だった。一方、implementationへ入った次の問いは `normalize` や `sort_by` を誰が呼ぶか、backingを変えるとどこへ影響するかというreverse navigationになる。現状はそこで `rg` に切り替える必要がある。

ただし、今回のfixtureでは `rg "normalize"` / `rg "sort_by"` で足りる規模だった。compiler identityベースのreference indexがtext searchへ明確に勝つ場面（複数moduleの同名private helper、generalized `let`、pattern/type positionを含む全occurrence）は確認できたが、頻度までは示せていない。したがって、このdogfoodだけではreference indexの採否を変えるほどの材料は得られなかった。採用判断をするなら、まず上記のimplementation jump gapを埋め、もう少し大きいGom codebaseで逆方向探索の頻度を観測する必要がある。

- rename: exact referencesがない現状では前提不足という従来判断を変える材料なし
- workspace fuzzy search: 今回の欠けはfuzzy searchではなくexact identity navigationだった。editor/ripgrepに対する優位は見えず
- registry doc search: registry/distribution基盤の欠如を変える観測なし

## 残件・scope外

- production code修正はしない。gapの修正は後続laneまたはwave81候補
- `@extern` backing Go sourceへのjumpはimplementation jumpの範囲外として観測したが、`@extern` が多いstdlibでは実用価値を大きく左右する
- open questions / TODO の台帳更新はcloseoutで行う

## checks

調査lane。production code変更なし。manual dogfoodは `/tmp/gom-wave80` で実施。`git diff --check`、`gofmt -l .`（空）、`go vet ./...`、`sh scripts/check-sumtype.sh`、`go test ./...` はすべてpass。
