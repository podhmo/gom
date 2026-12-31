# stdlib signature label audit

- 日付: 2026-12-31
- 対象: main `ee46eafa`。`v0.2.0..main`で`stdlib/`に差分はない
- 関連: [non-leading label style decision](../decisions/2026-12-31-non-leading-label-style.md)

## scope

`gom list`でimportableな`.gomi` stdlib package（`cmp` / `list` / `option` / `result` / `str`）をauditした。compiler-ownedな`Go.Map` / `Go.Slice`やbuiltin member surface（`Array` / `Ref`など）は対象外である。これらは個別に決められたmember/container-first規約を持ち、`.gomi` stdlib moduleのdata-last規範とは別にauditする必要がある。

適用した規範は「先頭引数はpositional、非先頭のprincipal dataではない引数はlabel、principal dataは末尾positional。ただし同格で自然な先頭がない引数は両方label」である。したがって`str.slice lo hi s`は`str.slice lo ~hi s`が規範形で、`lo`までlabel化する形ではない。`s |> str.slice 0 ~hi: 3`と`str.slice 0 ~hi: 3 s`の形はv0.2.0 compilerで型検査が通ることをscratch moduleで確認した。一方、末尾parameterがlabelの関数へ`x |> f 0`とするとE0401になることも確認した。`|>`は`x |> f y`を`f y x`へ展開するだけで、labeled parameterはpositionalに埋められない。

## 結論

現行stdlibはdata-last pipelineには概ね沿っているが、non-leading label規範は導入前の公開面なので適用候補がある。ただし全件label化ではなく、次の3類に分かれる。

1. **規範をそのまま適用できる候補** — pipeline dataや先頭引数を動かさず、途中の引数だけlabel化できる
2. **意味・引数順の判断が先に必要な候補** — 両方の引数が同じcontainerでprincipal dataが一意でない
3. **公開するか自体を見直す候補** — implementation helperらしき関数が`.gomi`に残っている

## 規範をそのまま適用できる候補

| package | 現行 | 規範形候補 | 観察 |
| --- | --- | --- | --- |
| `str` | `slice (lo: Int) (hi: Int) (s: String)` | `slice (lo: Int) (~hi: Int) (s: String)` | 同型の`lo` / `hi`が並ぶ最有力候補。`s`は末尾positionalに残す |
| `list` | `range (lo: Int) (hi: Int)` | `range (lo: Int) (~hi: Int)` | pipeline対象がないので、non-leadingの`hi`だけlabel化する |
| `list` | `fold (f: b -> a -> b) (acc: b) (xs: List a)` | `fold (f: b -> a -> b) (~acc: b) (xs: List a)` | `acc`の役目がcall siteで見える。`xs`は末尾positionalに残す |
| `cmp` | `member (e: Eq a) (x: a) (xs: List a)` | `member (e: Eq a) (~x: a) (xs: List a)` | dictionaryは先頭positional、collectionは末尾positional、探索値`x`はlabel候補 |
| `cmp` | `pair_eq (ea: Eq a) (eb: Eq b)` | `pair_eq (ea: Eq a) (~eb: Eq b)` | pipeline dataを持たない辞書合成なのでnon-leadingをlabel化する |
| `cmp` | `pair_ord (oa: Ord a) (ob: Ord b)` | `pair_ord (oa: Ord a) (~ob: Ord b)` | 同上 |
| `cmp` | `result_eq (ea: Eq a) (ee: Eq e)` | `result_eq (ea: Eq a) (~ee: Eq e)` | 同上 |
| `cmp` | `result_ord (oa: Ord a) (oe: Ord e)` | `result_ord (oa: Ord a) (~oe: Ord e)` | 同上 |

これらは「変更候補」であって即時変更ではない。labelは関数型の一部で、v0.2.0で公開済みのsignatureを変えるとconsumer sourceの修正が必要になる。

## 現行形のままでよいもの

1引数だけの関数、または先頭引数の次が末尾のprincipal dataだけの関数は、今回の規範で新しくlabel化する対象がない。

- `list`: `of`、`cons`、`rev`、`is_empty`、`length`、`head`、`tail`、`get`、`take`、`drop`、`last`、`last_n`、`map`、`filter`、`iter`、`find`、`filter_map`、`find_map`、`traverse_result`、`concat`、`sort_by`、`sum`、`sum_int`
- `option`: `is_some`、`is_none`、`get`、`get_or_else`、`map`、`and_then`、`or_else`、`filter`、`flatten`、`iter`、`to_result`、`traverse_result`
- `result`: `is_ok`、`is_err`、`get`、`get_or_else`、`get_err`、`map`、`map_err`、`and_then`、`or_else`、`iter`
- `cmp`: `desc`、`eq_of`、`min`、`max`、`option_eq`、`option_ord`、`list_eq`、`list_ord`、`sort`、`sort_by`
- `str`: `length`、`get`、`runes`

たとえば`List.get n xs`の`xs`は非先頭だがprincipal dataなのでlabel化しない。`xs |> List.get 1`の形を残す。

## 意味・引数順の判断が先に必要な候補

| package | 現行 | 論点 |
| --- | --- | --- |
| `list` | `append (xs: List a) (ys: List a)` | 両方が同じ型で、principal dataが一意でない。しかも現行では`xs |> append ys`が`append ys xs`、つまり`ys ++ xs`になるためpipelineでは逆に見える。`append (~prefix: List a) (~suffix: List a)`のように両方label化するか、pipeline優先で引数順を作り直すか、現行のまま例外にするかを決める必要がある |
| `list` | `rev_append (xs: List a) (onto: List a)` | `rev xs ++ onto`のhelper的APIで、同じく両端がlist。両方label化するより先に、public APIとして残すかを決めるべき |

`append`を安易に`append xs ~ys`へ変えても、`ys`というlabel名は役目をあまり説明しない。両方label化するなら`~prefix` / `~suffix`のような意味のあるlabel名にし、pipelineに乗らないことを明示するほうがよさそうである。

## 公開するか自体を見直す候補

label規範とは独立に、implementation helperらしき関数が`.gomi`の公開面に残っている。

- `stdlib/list/list.gom`は`length_go` / `sum_go` / `sumi_go`を`// --- private helpers ---`の下に置くが、`stdlib/list/list.gomi`は3つとも公開している
- `stdlib/cmp/cmp.gomi`は`fold_min` / `fold_max` / `list_eq_loop` / `list_lt_loop`を公開している。`cmp.gom`にはprivateと明記されていないものの、publicな組み合わせAPIというよりmodule内部のloop/helperに見える

もしこれらを公開し続けるなら、`fold_min lt best xs`は`fold_min lt ~best xs`が規範形候補になる。ただし公開面を縮めるほうが先なら、label化する意味はない。positive-only regenerationの運用上も、初期draftから残った公開か意図した公開かを区別して決める必要がある。

## 次の判断材料

stdlib migrationを実施する場合は、少なくとも次を決める。

1. `str.slice` / `List.range` / `List.fold` / `cmp.member` / 辞書合成関数群を新規範へ変えるか
2. `List.append` / `rev_append`を例外的に現行維持するか、両方label化するか、pipeline優先の引数順へ変えるか
3. helperらしき公開関数を`.gomi`から外すか、public APIとして明確に残すか
4. v0.2.0 consumerに対するmigration順序と、breaking changeとしてのrelease version
