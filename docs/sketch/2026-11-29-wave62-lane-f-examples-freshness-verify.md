# wave62 lane F: tutorial/examples 残 freshness 監査

- 日付: 2026-11-29
- 状態: 検証記録（規範ではない）
- lane scope: 調査のみ。examples / experimental fixture を監査し、実装しない。ここで experimental fixture は living fixture の `experiments/dmmf-fit` を指す。`experiments/p0` / `p5` / `w23` / `defer` は decision 検証用の時点固定 probe であり、freshness 更新対象ではない

## 確認したもの

- `examples/gist-cli` / `examples/linkcheck` / `examples/rgrep` の README、build script、`.gom` source、integration test harness
- wave60 freshness decision と wave61 round の残件
- tutorial generated `.go` ignore 境界と D-4 / generated output placement の open question
- stdlib `List.traverse_result` / `Result.map` の signature

## 実行確認

3 つの user-facing build script は現行 compiler で成功した:

- `examples/gist-cli/build.sh <tmp>/gist-cli` — pass
- `examples/linkcheck/build.sh <tmp>/linkcheck` — pass
- `examples/rgrep/build.sh <tmp>/rgrep` — pass

生成 Go は source tree に残さない script 経路である。integration tests は別途 compiler pipeline を direct に呼び、scratch module を合成する。用途が違う二重経路だが、一方は利用者向け binary build、もう一方は hermetic test なので stale とは判断しなかった。

## experimental fixture

`experiments/dmmf-fit` を確認した。wave52 lane D で不足分類、wave54 lane B で recommended form 更新まで済んでおり、wave62 lane A–E の変更で教材化が必要な新しい差分は見つからなかった。`List.traverse_result` modernization は examples 側の通信/並行処理教材に限り、dmmf-fit の domain/order taking fixture へ広げない。時点固定 probe（`experiments/p0` / `p5` / `w23` / `defer`）は decision 当時の evidence なので、現行記法へ追従させず残す。

## 残差分

### stdlib traversal へ寄せられる localized modernization

1. `examples/gist-cli/files.gom` の `read_all`

   現行は list recursion + `try` で順序を保ち、最初の Err で止まる。`read_text` の成功側へ basename tuple を付ける helper を作れば、`List.traverse_result` と同じ意味になる。`Result.map` も既にあるため、小さい modernization 候補として成立する。

2. `examples/linkcheck/files.gom` の `read_all` / `await_all`

   現行は `List.map Task.spawn` した task を input order に await し、inner `Result` を `try` で short-circuit する。`Task.await : Task a -> a` の `a` が `Result (String, String) GoError` なので、`List.traverse_result Task.await` は同じ型・同じ順序・同じ first-error 意味を持つ。panic はこれまでどおり await で rethrow され、traversal helper の意味に入らない。

どちらも wave62 では実装しない。behavior 変更ではなく、stdlib traversal の実用例としての follow-up 候補である。

### 残すべき realistic pattern

- gist-cli の argument/config recursion、HTTP transport policy、Go.Map JSON adapter、multi-file pure/integration test 分割は実用例として成立している
- linkcheck の spawn-per-target + semaphore、deadline collect、first-seen order restore、non-shared client は concurrency 教材の核心。`refs_for` は dedup/order 要件があり、Go.Map placement table は Array + Option 化より読みやすい
- rgrep の multi-stage pipeline、send-side cancellation、single closer、SIGINT fallback は現行のまま残す。stdlib `str` は regexp/strings の置き換え理由にならない
- panic observer は tutorial step 25 の題材であり、examples に混入しない

## D-4 材料

D-4 は開始しない判断を維持する。理由:

- tutorial capstone の generated `.go` は `tutorial/.gitignore` で ignore され、clean checkout には存在しない。local で `gom test` / harness を走らせた tree にだけ現れる
- この ignore/ephemeral 境界が、fuzz seed policy（multi-package tutorial / `@extern` shim）と staticcheck U1000 注記を必要にした。generated `.go` placement / ephemeral build boundary は open question のまま
- examples の build script は generated Go を source tree に置かない。integration test は scratch module。利用者にどちらを canonical project layout として見せるかは quick start / `gom init` story と一体
- examples は third-party dependency を持たないため、external dependency を含む module story の検証材料にはならない

したがって D-4 は D-3 README/quick start と同じ wave で、generated output placement の decision が付いたあとに入れるのがよい。

## 登録

- decision: `docs/decisions/2026-11-29-examples-remaining-freshness.md`
- follow-up TODO: gist-cli/linkcheck の `read_all` を `List.traverse_result` へ寄せる小さい modernization
