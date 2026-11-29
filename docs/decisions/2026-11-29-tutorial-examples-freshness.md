# tutorial/examples freshness audit と更新方針

- 状態: 採用（監査済み・wave61 lane A–E として採択済み）
- 日付: 2026-11-29

## 決定

wave25–59 の user-visible delta を tutorial/examples に反映する責務は、次の優先順位で持つ。

1. **既存 step の事実誤認を直す**ことを最優先とする。特に step 5 の「`List.map` and friends — is not implemented yet」は stdlib 実装後の stale な記述であり、wave61 では必ず修正する
2. 言語の基本を教える番号付き step には、新機能を網羅させない。日常利用で必須なものだけ既存 step に小さく足し、運用・大規模構造は別 step または example に分ける
3. examples は新機能のカタログにしない。実用コードとして明確に簡潔になる箇所だけを改修し、動作している大規模書き換えは見送る

## 分類

| topic | audit | 分類 | wave61 案 |
| --- | --- | --- | --- |
| stdlib traversal/filter 系 | step 14 は `map`/`filter`/`fold` まで。wave44 の `List.filter_map`/`find_map`、wave49 の `List.traverse_result`/`Result.sequence` は未紹介 | 既存 step 更新 | step 14 に短く追加。`filter_map`/`find_map` は Option 畳み込み、`traverse_result`/`sequence` は失敗する traversal の代表例として扱う |
| record literal / 文脈推論 | wave49 の型名前置 record literal、wave50/53/54 の expected-type propagation は spec の主要機能だが tutorial にない。step 5 は `type Point` があるのに前置形を教えない | 既存 step 更新 | step 5 に `Point { x = ..., y = ... }`、same-shaped record での E0407 回避、期待型がある bare literal、constructor application が優先される境界を小さく追加 |
| `@method` 境界 | step 20 は basic な `fmt.Stringer`/`error` のみ。wave38 の `@method(GoName)`、wave44 の `Result ... GoError` unwrap、wave45 の raw width 規則がない | 既存 step 更新 | step 20 に `@method(GoName)` と `Result` 返りを足し、`int`/`int64`・`uint`/`uint64` の raw width 書き分けは注意として明示する |
| 整数幅 | step 19 は `Int32` conversion を 1 行で使うが、wave45–47 の `Int`/`Int64`・`Uint`/`Uint64`・literal range の意味論は README だけでは追えない | 既存 step 更新 | step 19 の `Go.conv` 節へ範囲判定と width spelling の最小例を足す。全幅表は spec へ委ねる |
| `str` | wave48 の stdlib `str`（byte length/get/slice/runes）は tutorial/examples 未紹介。Go `strings` と責務が違う | 新規 step（wave61 lane C 採択） | 短文 step。byte index 前提であること、`runes` が Char decode、invalid UTF-8 が U+FFFD である点だけに絞る |
| snapshot | step 17 は wave46/47 を反映済みで、`snapshot`/`--update`/baseline を教えている | 現状維持 | assert_eq diff の読み方を必要ならコメント 1–2 行で補強する程度。wave61 の主対象にしない |
| 診断 UX | step 10 は E0301/fix のみ。wave55–59 の candidate labels、typo candidates、type provenance、`gom explain` 誘導は README に触れがあるだけ | 既存 step 更新（低優先） | step 10 のコメントに text/JSON の読みどころを足す。新規 step は作らない |
| panic observer | step 18 は `Task` の再 panic だけ。wave59 の `Panic.install`、observer-only、Task 二重報告抑制、wave60 lane E の plaintext mixed stream 境界は未紹介 | advanced な新規 tutorial step（wave61 lane D 採択） | concurrency の基本 step には混ぜず、JSON Lines report・rethrow・plaintext が混ざる運用境界を教える |
| multi-file / `.gomi` / `@extern` / tooling | README の注意と examples の multi-file だけ。2026-11-24 gap 列挙で価値が確認された abstract record/package interface、`gom info`、transitive emit、`@extern` shim の教材責務は executable な教材がない | 新規 tutorial step（wave61 lane E 採択） | 小さい library package + `.gomi` + main package で abstract record invariant、`gom info` 再生成、依存 emit を通す。`@extern` は最小 shim 1 つに限定し、言語機能カタログにしない |

## examples の分類

| example | audit | 分類 |
| --- | --- | --- |
| `examples/linkcheck` | `read_all`/`await_all` は手書き recursion で、`List.traverse_result Task.await` に寄せられる可能性がある。`refs_for` は dedup/order 要件があり単純な filter_map 化は読みやすくならない | 小さい rework 候補。await 部分だけ modernize を試し、読みにくければ見送る |
| `examples/gist-cli` | argument/config 構築は状態を畳むため現行 recursion が自然。wave25–59 の新機能で全面改修する必然性はない | 見送り |
| `examples/rgrep` | multi-stage pipeline/cancellation の教材価値は残る。`str` は byte 操作の例になる可能性があるが、Go `strings` を置き換える必然性はない | 見送り。`str` step で扱うなら examples 側は触らない |

## wave61 採択結果

採用順は [wave61 prompts](../sketch/2026-11-29-wave61-prompts.md) のとおり A → B → C → D → E → DIAG-4。

1. lane A: step 5 stale 修正と step 14/19/20/10 の既存 step 更新
2. lane B: record literal/context inference を step 5 へ小さく追加
3. lane C: `str` 短文 step を追加
4. lane D: panic observer の advanced step を追加。wave60 lane E の mixed plaintext 境界を必ず明示する
5. lane E: multi-file/`.gomi`/tooling capstone step を追加。`@extern` は最小 shim 1 つだけ含める

見送り: examples 全面改修、snapshot 再説明、診断 UX の独立 step、tutorial への新機能カタログ化、`linkcheck` await modernize。

監査記録: [sketch/2026-11-29-wave60-lane-f-tutorial-examples-audit](../sketch/2026-11-29-wave60-lane-f-tutorial-examples-audit.md)。
