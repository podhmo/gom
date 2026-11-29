# examples の残 freshness audit と modernization 境界

- 状態: 採用
- 日付: 2026-11-29

## 文脈

wave61 で tutorial step 1–27 の主要 freshness は埋まった。wave62 lane F では examples / experimental fixture 側に残る差分だけを調査する。examples は新機能カタログではなく、実用コードとして読むべき realistic pattern を残すのが目的である。実装は lane scope 外。

## 決定

### localized modernization 候補

次の 2 箇所だけは、wave49–61 で入った stdlib traversal へ寄せる価値がある。全面改修ではなく、小さい follow-up として扱う。

- `examples/gist-cli/files.gom` の `read_all` は、basename 付けを `Result.map` した後に `List.traverse_result` へ寄せられる。順序と最初の Err で止まる意味は現行 recursion と同じ
- `examples/linkcheck/files.gom` の `read_all` / `await_all` は、`List.map Task.spawn` の結果へ `List.traverse_result Task.await` を適用する形へ寄せられる。`Task.await : Task a -> a` の `a` がここでは `Result` なので、await 順・inner error の short-circuit・panic propagation は現行 recursion と同じ

どちらも behavior 変更ではなく、stdlib traversal の実用例になる。wave62 では実装しない。

### experimental fixture の範囲

living fixture は `experiments/dmmf-fit` とする。wave54 lane B で recommended form は更新済みで、wave62 の監査では新たな教材化差分を採用しない。`experiments/p0` / `p5` / `w23` / `defer` は decision 検証用の時点固定 probe であり、freshness 更新の対象外とする。

### examples 側で維持する realistic pattern

- `gist-cli`: argument/config の畳み込み、`Ptr.new` + field write の HTTP client、bounded response read、Go.Map JSON adapter、multi-file pure test + integration test の責務分離は残す。`read_all` 以外を stdlib へ機械的に寄せる必要はない
- `linkcheck`: spawn-per-target + semaphore、deadline collect、first-seen order restore、mutable client non-sharing は concurrency 教材として残す。`refs_for` は dedup/order 要件があるため単純な `filter_map` 化はしない。`ordered_outcomes` の Go.Map も Array 化で Option 操作が増えるだけなので残す
- `rgrep`: multi-stage pipeline、fixed worker pool、send-side cancellation、single closer、SIGINT fallback は残す。stdlib `str` は byte 面の教材であって、regexp/strings を使うこの example の置き換え理由にならない
- panic observer は examples へ入れない。tutorial step 25 が運用境界を教える場であり、examples は普通の crash/propagation を残す

### D-4 の扱い

D-4（tutorial/examples module 配置の最終整理）はまだ開始しない。次の材料が揃ってから、D-3 README/quick start と同じ wave で扱う。

- generated `.go` placement / ephemeral build boundary の open question が未決。tutorial capstone は generated output を ignore し、clean checkout では handwritten shim だけが残るため、fuzz seed policy と staticcheck 注記が必要だった
- examples の `build.sh` は compiler binary を scratch に build し、generated Go を source tree へ置かず ad-hoc に link する。integration test は compiler pipeline を direct に呼び、scratch module を合成する。どちらも現在は意図どおり動くが、「利用者が examples を repository 内教材として読む」のか「project template として copy する」のかで正しい module story が変わる
- 現在の examples は third-party Go dependency を持たない。`gom init` と external dependency の quick start を決める前に examples 側だけ module 配置を確定できない

## 却下した案

- examples 全面改修 → 新機能カタログ化し、実用コードとしての責務分離を壊す
- `linkcheck` の await modernize を wave62 で実装 → lane F は調査専用。小さい follow-up candidate として TODO に登録する
- D-4 を今回開始 → generated `.go` placement と quick start 方針が未決のまま module 配置だけ先に決めることになる

## 検証

監査記録: [wave62 lane F examples freshness verify](../sketch/2026-11-29-wave62-lane-f-examples-freshness-verify.md)。
