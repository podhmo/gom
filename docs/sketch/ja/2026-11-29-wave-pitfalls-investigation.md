# wave round の pitfalls 再利用状況と lint/vet 化調査

- 日付: 2026-11-29
- 目的: 各 wave の round に蒸留されている pitfalls が実際に後続へ効いているかを確認し、レビュー用チェックリスト化・lint/vet 化の可否を切り分ける
- 関連: [wave-process](../../ja/wave-process.md)、[pitfall review checklist ドラフト](2026-11-29-pitfall-review-checklist-draft.md)、`docs/sketch/*wave*-round.md`
- 状態: 調査記録。規範ではない

## 結論

pitfalls は **後続の設計・decision・テストへ移ったものは効いている** が、round の文章のままでは **予防的なレビュー知識としては不安定** だった。効率よく効いているのは「wave-process や decision に昇格する」「fixture/test に落ちる」「次 lane の prompt へ明示的に写る」の 3 経路で、round 本文を読み返す運用自体は成立していない。

lint/vet 化は全面適用ではなく、2 層に分けるのがよい。

1. **高精度な機械検査だけを lint/vet にする**（例: fixture 内の machine-local path）
2. **文脈依存の設計落とし穴は diff trigger 付きチェックリストにする**（例: speculative inference、candidate ownership、provenance）

つまり最初に作るべき「vet」は bug detector ではなく、変更箇所から該当する pitfall チェックを出す **checklist router** と考えるのが筋。

## 調査範囲と方法

- round 記録 57 件（wave4–60）を対象に、`学び（pitfalls）` / `pitfall 一般化` セクションを抽出した
- 明示的な pitfall セクションがあるのは wave40–60 の 21 wave、101 bullet だった
- `docs/sketch/*wave*-prompts.md` 59 件と `docs/ja/wave-process.md` を grep し、pitfall という語の直接参照、round へのリンク、後続 prompts への概念的な引き継ぎを見た
- 現在の `internal/gomtest`、decisions、wave61 prompts、CI/check script と照合して、テスト化・規範化・decision 化されているかを確認した
- 101 件すべてを厳密分類するのではなく、再利用できた代表例・再発した代表例・機械検査へ寄せられる形を切り分けた

## 効いている証拠

| 証拠 | 経路 | 評価 |
| --- | --- | --- |
| wave50 の「scope 外は lane で台帳登録しないが具体的に残す」「implementation-gaps は closeout に送らない」「red-first」は、現在の [wave-process](../../ja/wave-process.md) の lane 実行・締め作業規範にほぼ同じ内容として残っている | round → 規範 | 最も強い再利用。毎回思い出す必要がなくなった |
| wave52 の「調査 lane は negative probe も残す」に対応して、[wave54 lane B](../2026-11-27-wave54-lane-b-dmmf-form-verify.md) には `negative probe` 節がある | round → 調査レポートの型 | 言語化が次回調査の出力形を変えた例 |
| wave55 の「negative fixture は absence ではなく explicit empty」「fixture の更新は wire を保つ」は、[internal/gomtest/spec.go](../../../internal/gomtest/spec.go) のコメントと [internal/gomtest/spec_test.go](../../../internal/gomtest/spec_test.go) に実装済み | round → harness/test | 再読しなくても壊れると test が落ちる。pitfall の最も良い着地 |
| wave56 の「security sanitization は renderer-wide」は wave60 lane D の調査、wave61 lane F（DIAG-4）実装へ進んでいる | round → 調査 lane → TODO/decision | 時間差はあるが、残件管理経由で生きている |
| wave58 の「path の portability と openability を分ける」は [dependency `.gomi` diagnostic path decision](../../decisions/2026-11-28-dependency-gomi-diagnostic-path.md) の中心線になった | round → decision | 単なる教訓ではなく設計判断へ変換された |
| wave60 の「structured report と process output は別物」は [wave61 prompts](../2026-11-29-wave61-prompts.md) lane D と TODO TUT-4 に「plaintext panic が混ざる」境界として写っている | round → prompts/TODO | 次 wave の教材化に直接効いた |

この表から、pitfalls は「読み物として蓄積」というより、**別 artifact へ転写されたときだけ確実に効く** と言える。

## 予防効果が弱かった証拠

| 症状 | 例 | 解釈 |
| --- | --- | --- |
| prompts からの直接参照がない | 59 件の prompts で `pitfall` という語は 0 件。round へのリンクも wave によりばらつく | pitfall は入力として使われていても、確認対象としては見えない。適用は執筆者の記憶依存 |
| 同じ教訓が連続 wave で再記述される | wave58「observer を default で無効にするなら観測機構自体を省略」→ wave59「observer 無効化は no-op callback ではなく機構省略」 | wave59 prompts と decision には要件が書かれていたのに、round が同じ論点を再度一般化している。少なくとも要件文だけでは実装上の注意点として十分ではなかった |
| 近い論点が段階的に繰り返し出る | typo candidate の closed source（wave55）→ usability filter（wave56）→ exact resolution 優先（wave58）→ filter 後 cap（wave59）→ 参照位置 visibility（wave60） | これは単純な怠慢ではなく機能拡張の段階性もある。ただ、同じ subsystem を触るたびに review が同族の問題を見つけているので、trigger checklist 向き |
| provenance も連続して補強される | wave58「type に埋めず owner から引く」→ wave59「expansion 前に保存」→ wave60「single label に押し込まない」 | 設計が前進している証拠でもあるが、provenance 実装時に毎回問うべき invariant として定着していない |
| bullet が増えすぎて再読不能 | wave40–60 で 101 件。1 件あたりは短いが、索引・ID・退役ルールがない | 全部読む運用は破綻する。適用範囲で filter する必要がある |

再記述には 2 種類ある。recovery artifact（wave54→55）のように「調査で決めたことを次 wave で実装した」前向きな反復と、observer wrapper のように「要件済みなのに実装上の落とし穴へ再び踏んだ」後ろ向きな反復である。後者を減らすのがチェックリスト化の価値。

## 内容の性質分類

| 種別 | 例 | 正しい置き場所 |
| --- | --- | --- |
| wave 運用ルール | red-first、scope 外残件、implementation-gaps の即時登録 | wave-process / AGENTS.md。round に残すだけにしない |
| 設計 invariant | speculative inference は外側を汚染しない、provenance は owner metadata、候補 filter は cap より先 | レビュー用チェックリスト。必要なら design へ昇格 |
| 回帰防止事実 | explicit empty fixture、observer wrapper、quiet recovery、byte-stable update | test / golden / harness。lint より test が正 |
| 機械的な repo hygiene | fixture の machine-local path、生成索引と生成元、tree-sitter grammar 同期 | lint/vet 候補 |
| 一回限りの実装事実 | case 0 type switch、eval に float32 値はない、特定の内部 helper の挙動 | round または該当 test の近く。横断 checklist へは持ち込まない |

重要なのは、101 件すべてを checklist に入れないこと。active checklist は「別領域へ触ったときでも再発しうる」ものだけに絞り、狭い事実は test へ昇格させて active 側から外す。

## lint/vet 化の可否

| 候補 | 検出方法 | 判定 |
| --- | --- | --- |
| fixture 内の machine-local absolute path | `testdata/**/*.expected.json` の `span.file` / path-like field を scan し `/home/`・`/tmp/`・ユーザー固有 path を拒否 | **lint 化できる**。高精度。最初の実装候補 |
| 構文変更時の tree-sitter 同期 | diff に `internal/syntax` / spec 構文変更があり、`tree-sitter-gom` 側の変更がない場合に警告 | **warning 向き**。意味変更の有無は静的には曖昧。false positive を許容するなら |
| 生成索引の直接編集 | `docs/error-codes.md` や decisions index のみが変わった場合に警告 | **既存 sync test/generate で十分なことが多い**。新規 lint より現行生成系を使う |
| diagnostic fixture が目的の診断へ到達する | fixture compile 時の expected/actual code を照合 | **既に harness/test の領域**。lint ではなく red-first + fixture test |
| observer wrapper の有無 | generated golden / runtime test | **test が正**。Go AST lint でも書けるが対象が狭く費用対効果は低い |
| recovery artifact を `Unit` へ bind しない | `internal/check` の unification semantic を解析 | **lint 不適**。局所的な regression test と checklist |
| speculative inference の汚染・rollback | meta binding の意味解析が必要 | **lint 不適**。設計 checklist |
| candidate filter の順序・visibility | resolver candidate pipeline の意味が必要 | **lint 不適**。trigger checklist + negative fixture |
| provenance owner metadata | type system/checker metadata の設計判断 | **lint 不適**。design/checklist |
| structured report と process output の分離 | runtime output の end-to-end observation | **lint 不適**。e2e test・教材 |
| tutorial freshness | 内容の stale 判定 | **lint 不適**。audit 手順。ただし「not implemented yet」のような marker scan は補助になる |

lint/vet に向くのは、**正が一意で、誤検出が少なく、修正が機械的**なものだけ。gom の pitfalls の大部分は設計判断なので、lint 化を進めすぎると false positive が増え、かえって無視される。

## 推奨する形

### 1. 決定的に済ませられるものは tool/environment へ寄せる

podhmo の方針確認を受け、checklist を主軸にはしない。効果が高く、正が一意で、機械的に判定できるものはまずツール・test・CI・harness 側へ移す。今回の調査では次のように台帳へ分けた。

- **TODO へ登録**: `testdata/**/*.expected.json` の `span.file` / path-like field に machine-local absolute path が混入していないかを JSON scan で拒否する repo check。高精度で、修正も明確
- **open question へ登録**: tree-sitter 同期 warning、生成 index の direct edit warning、diff から該当レビュー観点を出す `pitfall-vet` router をどこまで repo tooling へ寄せるか。false positive、waiver、CI へ入れるか report-only にするかが未決
- **追加の tool 化は不要**: explicit empty fixture、byte-stable update、observer wrapper、quiet recovery など既に harness/test/golden 側へ落ちたもの。checklist に重複して残さない

### 2. checklist は判断依存の残件に限定する

[ドラフト](2026-11-29-pitfall-review-checklist-draft.md) は、全 101 件のうち横断的に効くものを trigger 付きの 43 項目へ再構成したものだが、これは恒久運用の主軸ではなく **自動化できない設計判断の退避先** と考える。レビュー時に全部読むのではなく、触った領域の 3–7 件だけを確認する。ツール化・test 化できた項目は checklist から退役させる。

### 3. pitfall にライフサイクルを持たせる

1. round に raw な発見を書く
2. closeout で「今後も効く」ものだけ一般化する
3. 次のどれかへ転写する: wave-process / decision / spec/design / test / harness / repo check
4. 転写済みになった pitfall は active checklist から外すか、出典リンクだけ残す

転写先の優先順は test / harness / repo check が先で、checklist は最後である。これをしないと、codified 済みの内容と未適用の内容が混ざり、checklist が無限に太る。

### 4. `pitfall-vet` は hard rule と router を分ける

実装するとしたら、少なくとも 2 層に分ける。

- hard rule: machine-local path scan のような高精度な判定。canary 付きで `make check` / CI に入れられる
- router: diff path/token から該当するレビュー観点を report-only で出す。bug detector ではない

router 出力の例:

```console
$ go run ./internal/tool/pitfallvet -base origin/main
internal/check/unify.go changed:
  - speculative inference が外側 meta を汚染していないか
  - provenance を alias expansion 前の owner metadata から引いているか
testdata/spec/**/*.expected.json changed:
  - 目的の診断へ到達する fixture か
  - machine-local path を含まないか
rt/panic*.go / internal/codegen changed:
  - dependency bytes/cache の owner と lifetime は明確か
```

canary については既存の [check-sumtype.sh](../../../scripts/check-sumtype.sh) のように、「必ず失敗する fixture」で検出能力自体を test するのがよい。最初から全部の警告で CI を止めず、false positive がないものだけを `make check` や CI に入れる。既存 CI は既に重いので、安い grep/AST scan に限定する。

## 残る論点

- 判断依存の残件をどこへ置くか。`docs/sketch` は規範ではないので、継続利用するなら wave-process か別の maintained doc から参照する必要がある
- warning の suppress/waiver をどう書くか。PR body、commit message、source comment のどれが wave 運用に合うか
- Devin Review がこの文書を自動で読むか。読まないなら、lane PR の作成時に該当項目を prompt/PR body へ写す運用が要る
- round の pitfall に ID を振るか。振ると tracing しやすいが、wave 運用のコストは増える
