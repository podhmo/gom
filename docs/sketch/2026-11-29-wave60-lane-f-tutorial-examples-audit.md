# wave60 lane F: tutorial/examples freshness audit

- 日付: 2026-11-29
- 状態: 調査記録（規範ではない）
- 対象: wave25–59 の user-visible delta と `tutorial/`、`examples/gist-cli`、`examples/linkcheck`、`examples/rgrep`
- 正本の decision: [tutorial/examples freshness audit と更新方針](../decisions/2026-11-29-tutorial-examples-freshness.md)

## 方法

1. `docs/sketch/2026-11-2*-wave*-round.md` から wave25–59 の user-visible delta を辿る
2. `tutorial/README.md`、各 step、examples の `.gom` / README を対象 topic で照合する
3. 2026-11-24 の gap 列挙（[sandbox 不足機能の整理](2026-11-24-sandbox-missing-features-run2.md)）で残った multi-file / `.gomi` / `@extern` / tooling の教材責務を再評価する
4. 「既存 step 更新 / 新規 step / example rework / defer」に分類し、wave61 の実装案へ落とす

実装修正は lane scope 外なので、tutorial/examples の `.gom` や expected output は変更していない。

## 観測

### 明確な stale

- `tutorial/05-lists-records/main.gom` は「`List.map` and friends — is not implemented yet」と書く。現行では `List.map`/`filter`/`fold` だけでなく、`filter_map`/`find_map`/`traverse_result` もある。実際の矛盾なので最優先で直す
- `tutorial/README.md` は step 14 で stdlib combinators を参照するため、step 5 の文脈で recursion を教える意図自体は残せる。消すのは「not implemented yet」であって、手書き recursion の教材価値ではない

### wave25–59 の主な user-visible delta と coverage

| topic | 現在の教材状態 | 判定 |
| --- | --- | --- |
| `List.filter_map` / `find_map` / `List.traverse_result` / `Result.sequence` | step 14 未収載。stdlib surface にはある | 既存 step 14 更新 |
| 型名前置 record literal・record contextual inference | spec §1.2/§3.3 にある。step 5 未収載 | 既存 step 5 更新 |
| `@method(GoName)`・`Result` 返り・raw width | step 20 は basic `@method` のみ | 既存 step 20 更新 |
| `Uint`/`Uint64` と integer width/range | step 19 の `Int32` 例はあるが、width/range の利用者向け境界は薄い | 既存 step 19 へ最小追加 |
| stdlib `str` | 未収載。byte index 前提で Go `strings` と役割が違う | 新規短文 step 候補 |
| snapshot | step 17 が wave46/47 後の形で収載済み | 現状維持 |
| 診断 UX（candidate label / typo / provenance / explain） | step 10 は E0301 と fix のみ。README が `gom explain`/`gom fix` を案内 | 低優先で step 10 補強 |
| panic observer | step 18 は `Task` のみ。`Panic.install` と rethrow/observer-only はない | advanced step/example 候補 |
| multi-file / `.gomi` / `@extern` / tooling | README に注意はあるが executable な教材はない。examples は multi-file だが `package main` で `.gomi` の責務を教えない | capstone step/example 候補 |

### examples

- `examples/linkcheck/files.gom` の `await_all` は `List.traverse_result` 候補に見える。ただし `Task.await` が effectful で、現行の逐次性を保ったまま簡潔になるかは実装時に確認する。`refs_for` は dedup/order 要件があるため、安易に `filter_map` へ直さない
- `examples/gist-cli` の引数解析は状態を持つ recursion で、新しい traversal helper を入れても本質的に単純化しない。全面改修は defer
- `examples/rgrep` は cancellation/pipeline の教材価値が残る。`str` への置き換えは byte index の教材にはなるが、この example の主題ではない。defer

### 2026-11-24 gap 列挙の再評価

- transitive emit / module 配置 / `.gomi` metadata は wave48 以降に改善したが、tutorial が教えるのは single-file step が中心で、README の説明だけでは利用者が自分の package を作れない
- abstract record を `.gomi` で公開しない DMMF 的パターンは、gap 列挙で「型で強制できる」と確認済み。これは examples の現行 3 本では教えていない
- `@extern` は tutorial の早期 step に入れると core language より toolchain detail が先に来る。capstone 側で必要最小限に教えるのが適切

## 結論

- decision どおり、stale 修正と既存 step 更新を先に行い、大きい構造教材は capstone として分ける
- wave61 実装案は decision の 5 lane（B: 既存 step 更新、C: record literal、D: `str`、E: panic observer、F: multi-file/`.gomi`/tooling capstone）を採用案とする
- examples 全面改修は行わない。linkcheck の await 部分だけ小さい rework 候補として残す
