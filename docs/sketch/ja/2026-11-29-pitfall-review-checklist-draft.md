# pitfall review checklist ドラフト

- 日付: 2026-11-29
- 目的: wave round に散在する pitfalls を、レビュー時に必要な分だけ取り出せる checklist として再構成する。あわせて lint/vet 風の使い方の草案を示す
- 関連: [調査レポート](2026-11-29-wave-pitfalls-investigation.md)、[wave-process](../../ja/wave-process.md)、`docs/sketch/*wave*-round.md`
- 状態: ドラフト。規範ではない

## 使い方

この checklist は全項目を毎回読むものではない。lane 実装・セルフレビュー・Devin Review 対応で、**触った領域に対応する 3–7 件だけ**を選んで確認する。

1. lane 開始時: diff が触りそうな領域の trigger を見て、関係する項目を lane ノートへ写す
2. 実装後: 各項目について evidence（test / fixture / golden / decision）または「対象外」の理由を確認する
3. PR review 時: レビュー指摘が checklist 項目の再発なら、単に直すだけでなく test/decision へ落とせないか見る
4. closeout: 新しい pitfall を追加する前に、既存項目へ統合できるか、もう test/decision へ転写済みで退役させられるかを確認する

「round に書いたことを全員が覚えている」ことを前提にしない。checklist は記憶ではなく、確認質問の表として使う。

## A. wave 運用・レビュー共通

| trigger | 確認質問 | 主な出典 |
| --- | --- | --- |
| 診断・fixture・meta-test を変える | 期待値を先に red にしたか。red を再現できない理由を検証レポートへ書いたか | wave50–55 |
| lane scope 外の問題を見つけた | lane では実装せず、検証レポートへ具体的に残したか。TODO/open-questions への登録は closeout へ送ったか | wave50 |
| spec/実装/文書のずれを見つけた | closeout に送らず `docs/implementation-gaps.md` へ即時登録したか | wave50 |
| 調査 lane | 動く positive probe だけでなく、まだ失敗する negative probe と推奨代替を残したか | wave52 |
| 生成索引・生成文書を変える | 生成物を直接直さず、生成元と生成コマンドを直したか | wave55 |
| chained PR / 調査 lane の review | base 差分込みで読んで、実装修正と closeout 記録を混ぜていないか | wave56 |

## B. fixture / test harness

| trigger | 確認質問 | 主な出典 |
| --- | --- | --- |
| `testdata/spec` の positive/negative fixture | 例は self-contained で、目的の診断へ到達するか。前段の syntax/type error で無効化されていないか | wave43, wave53 |
| notes/labels/fixes が「出ない」ことを確認したい | フィールドを省略せず explicit empty (`[]`) で固定したか | wave55 |
| fixture update | compiler wire の byte order/escaping を保つか。意味的再エンコードで無関係差分を出さないか | wave55 |
| fixture portability | machine-local absolute path を書かないか。escaping 後の wire form でも portable か。`-update` が書き戻さないか | wave56–58 |
| `-update` 実行後 | `git status` で無関係 fixture の churn を revert したか | wave38 |
| rollback/atomicity test | 成功だけでなく失敗経路に到達することを assertion で pin したか | wave52–53 |
| coverage evidence | evidence の存在だけでなく assertion の polarity と意味を review で説明できるか | wave51 |

## C. 診断 UX / candidate / provenance

| trigger | 確認質問 | 主な出典 |
| --- | --- | --- |
| typo candidate を追加・変更 | candidate source は小さく閉じた同 namespace 集合か | wave55 |
| typo candidate | spelling だけでなく、visibility/kind/context で使える候補か。hidden/TestOnly/誤った namespace を勧めていないか | wave56 |
| candidate merge | exact resolution の優先順を模倣しているか。実際には届かない fallback を出していないか | wave58 |
| candidate cap | 最終 filter の後に cap しているか。shadowed/unusable candidate が枠を消費していないか | wave59 |
| candidate visibility | 生成元ではなく参照位置の意味的 visibility で判定しているか | wave60 |
| provenance | `types` の意味表現に provenance を埋めず、owner/checker metadata から引いているか | wave58 |
| provenance | alias expansion 後では宣言 surface の由来が失われないか。expansion 前の情報を保存しているか | wave59 |
| provenance label | declaration/type argument/use site が分かれる mismatch を single label に押し込んでいないか。複合 provenance が無理なら no label を選んだか | wave60 |
| error recovery | recovery artifact を `Unit` などの具体型へ bind していないか。quiet にしつつ independent mismatch まで消していないか | wave54–55 |
| 誤パース診断 | suppression より先に、最初のエラーへ修正方向を出しているか | wave54 |
| sanitization | 1 診断だけでなく renderer-wide に扱っているか。JSON payload/data と text rendering の責務を混ぜていないか | wave56, wave60 |
| structured output | structured report が正しくても process output 全体が structured とは限らないことを明示したか | wave60 |

## D. type inference / checker

| trigger | 確認質問 | 主な出典 |
| --- | --- | --- |
| speculative inference | trial inference が外側 meta を汚染しないか。clone/rollback の境界があるか | wave49 |
| speculative diagnostics | trial の診断抑制が後続へ伝播して必要な mismatch を消していないか | wave49 |
| expected type/context | 式の契約ではない文脈情報を inference variable へ直接 bind していないか | wave50 |
| propagation | open だから全否定/全適用にせず、constructor・型引数・関数 tail など構造ごとに merge しているか | wave50 |
| label/context | accept に使う label を inference contract にしていないか。推論 view と最終 conformance を分けているか | wave51–52 |
| hard/soft hint | pipe や boundary retry の柔らかい hint を通常適用の hard expectation へ混ぜていないか | wave53 |
| ambiguity | speculative propagation を ambiguity で止め、片側へ過剰決定していないか | wave53 |
| conformance | 成功 conformance、失敗、型不等を区別しているか。回復診断を suppress する場合も失敗 trace が残るか | wave51 |
| check と emit | 「受理するか」と「どう emit するか」を独立に検証したか | wave38 |

## E. codegen / runtime / interop

| trigger | 確認質問 | 主な出典 |
| --- | --- | --- |
| Go 境界型を足す | 正写像だけでなく逆写像・動的表現・診断用 fold まで同じ表で監査したか | wave47 |
| type erasure | 値のビット列とその解釈（符号・幅・名前一貫性）を別情報として扱っているか | wave47 |
| identity | lexical file identity、canonical directory identity、physical output identity など用途ごとの identity を混ぜていないか | wave48 |
| canonicalization | 文字列置換の冪等性ではなく、入力言語の lexical boundary を考えた single pass になっているか | wave48 |
| host namespace | Gom 側で衝突しなくても、生成 Go の package alias/predeclared type と衝突しないか | wave48 |
| dependency source | 診断や codegen が compile 後に disk を読み直さず、compile-time snapshot/bytes を使っているか | wave56 |
| ownership/lifetime | candidate index、diagnostic bytes、cache の owner と lifetime を分けているか。renderer/global map に寿命を持たせていないか | wave57 |
| observer/runtime wrapper | observer 無効時に recover/rethrow semantics が実行されないか。no-op callback を呼ぶだけの設計にしていないか | wave58–59 |
| initialization hook | generated initialization hook が無関係な package-level dependency を作らないか | wave47 |
| write helper guard | 共用 write helper に入れた guardが、生成物以外の sentinel/test 経路まで壊さないか | wave45 |

## F. syntax / grammar / docs / tutorial

| trigger | 確認質問 | 主な出典 |
| --- | --- | --- |
| `.gom` 構文を変える | `tree-sitter-gom/grammar.js` と corpus も同期したか | wave40 |
| docs boundary 例 | 型があることと生成表現は別。record があるだけで JSON object として emit されると書いていないか | wave49 |
| docs/spec の禁止例 | negative space（表現を見ない操作は許可される等）まで書けているか | wave48 |
| 調査レポートの引用 | raw observation の根拠が stale ではないか。spec/decision と実 surface を二次確認したか | wave48 |
| visibility/namespace の議論 | package 境界、型 module、同一 package 内公開など論点を混ぜていないか | wave48 |
| tutorial/examples audit | 新機能列挙ではなく stale 検出から始めたか。実装済み機能を「not implemented yet」と教えていないか | wave60 |
| tool inventory | コマンド名だけでなく、同名 path 優先・module context・compiler-registered surface など解決条件まで書いたか | wave51 |

## lint/vet 風の利用草案

### 位置づけ

この checklist そのものは lint ではない。多くの項目は意味判断を必要とし、機械的な正誤判定ができない。したがって vet 風に使う場合は、最初から「違反を検出する linter」ではなく、**diff から該当 checklist を提示する router** にする。

### 想定コマンド

```console
$ go run ./internal/tool/pitfallvet -base origin/main
```

出力イメージ:

```text
testdata/spec/E0401_record/expected.json
  [fixture] machine-local absolute path がないか
  [fixture] negative notes/labels/fixes は explicit empty か

internal/check/unify.go
  [inference] speculative inference が外側 meta を汚染していないか
  [inference] recovery artifact を具体型へ bind していないか

internal/diag/emit_text.go
  [diagnostic] sanitization は renderer-wide か
  [diagnostic] structured payload と text rendering の責務を分けているか

rt/panic.go, internal/codegen/...
  [runtime] observer 無効時に recover/rethrow semantics が実行されないか
```

### trigger の初期案

| changed path / token | 出す checklist |
| --- | --- |
| `internal/check/**` | D. type inference / checker、C の recovery/provenance |
| `internal/diag/**`, `testdata/spec/**` | B. fixture / harness、C. 診断 UX |
| `internal/codegen/**`, `rt/**` | E. codegen / runtime / interop |
| `internal/syntax/**`, `tree-sitter-gom/**` | F の grammar sync、B の reachable fixture |
| `docs/**`, `skills/gom-agent-guide/**`, `tutorial/**`, `examples/**` | F. docs / tutorial |
| diff 中の `candidate`, `typo`, `provenance`, `recovery`, `snapshot`, `-update`, `recover` | 対応する B–E の項目 |

### 自動化してよい最初の少数ルール

| rule | 初期の扱い | 理由 |
| --- | --- | --- |
| `testdata/**/*.expected.json` の `span.file` / path-like field に `/home/`・`/tmp/` など machine-local absolute path を含めない | hard fail 候補 | grep/JSON scan で高精度。修正も明確 |
| syntax 側の変更があるのに `tree-sitter-gom` 側が無変更なら warning | report-only | 完全な正誤判定はできないが、見落とし防止になる |
| 生成 index だけが変わり生成元が無変更なら warning | report-only | false positive がありうる。既存 sync test と重複するなら不要 |

それ以外は、意味判断が必要なので hard fail にしない。特に inference/provenance/candidate/runtime observer は lint より test と review checklist が正しい。

### canary と導入手順

1. まず report-only の `pitfall-vet` を作り、過去の wave55–60 の差分へ replay して、当時の review finding に対応する checklist が出るか確認する
2. 故意に壊す fixture/canary を用意し、machine-local path など高精度ルールが必ず検出できることを確認する。`scripts/check-sumtype.sh` の canary 方式を真似る
3. false positive が少ないものだけ `make check` / CI に入れる。残りはレビュー補助の report-only に留める
4. 運用して「出しても意味がない」trigger は削る。checklist の項目数を増やすこと自体は目的にしない

## 退役ルールの草案

pitfall は次のどれかへ転写できたら active checklist から外す。

- test / golden / harness に固定された
- spec/design/decision に明文化された
- wave-process / AGENTS.md の運用ルールになった
- もう該当実装が存在しない、または対象領域が deprecated になった

round 側は歴史として残し、active checklist 側は「現在有効な確認質問」だけにする。こうしないと checklist が round の複写になり、再び読まれなくなる。
