# wave88 prompts

- 日付: 2026-12-04
- 状態: 採択済み（2026-12-04、podhmo再インタビュー）
- 入力: [wave87 round](2026-12-04-wave87-round.md)、TODO、open-questions、implementation-gaps

実行順: A → B → C → D（podhmo確定）。wave87 closeoutが未mergeなら従来どおりchainする。

2026-12-04の最初の採択は、lane Aへ「監査後にpodhmoへ追加相談」という実行時判断を残し、[wave-process](../ja/wave-process.md)の「実施時点は完全自動運転」と矛盾したため無効化した。closed PR #572の監査内容は事前調査入力として参照できるが、wave88 lane成果としては扱わない。lane Aでその内容を使う場合は、lane Aの検証レポートへ根拠とprobe結果を再構成して記録する。

## lanes

- A. `gom inspect` の発見性を `gom explain` entryへ載せる（小〜中・監査+固定prototype）: wave87で明示的に見送ったopen question。`gom inspect hover --loc FILE:LINE:COL --json` の存在が `gom explain` / compile errorから見えない。全errorへ画一的に出すのではなく、型確認が次の行動として有効なerror codeと説明箇所を監査し、案内を載せる候補と載せない候補を分ける。実装scopeは、候補error codeの`gom explain` entryへ、codeごとにinspectすべき位置を説明するcurated案内を足すことだけに固定する。compile error textへの直接案内、primary spanからexact `--loc` commandを自動生成する仕組み、JSON diagnostic schema/dataの拡張は行わない
- B. `gom explain` のconcept catalog / concept searchの採否（中・調査）: error code catalogではなく構文conceptを引く面がない。LLM/agentが構文概念を正確に引く機械可読な導線を優先利用者として、concept entryの分類、error code catalogとの関係、`gom guide` / `gom explain` / inspect案内との境界を整理する。完了物は採否decisionと、採用ならentry分類・検索面・既存toolとの責務境界の最小設計。実装しない
- C. match narrowingの次の精度化対象を選ぶか（中〜大・調査）: guard条件解析、literal/field path narrowing、複数partial payload alternativeの合成、interproceduralな絞り込み、alias解釈のうち、実害例と実装費用が釣り合うものを1つに絞れるかを調べる。特定候補へ先入観を置かず証拠優先とする。完了物は候補ごとの実害例/実装費用の比較と、対象を1つ選ぶか選ばないかのdecision。実装しない
- D. compile fuzzのstructured package-context targetを追加するか（中・調査）: wave62ではsingle-file oracle維持と決めたが、multi-file同一package、dependency emit/import関係、extern backing/Go interopのmutation coverageが必要かを再評価する。完了物は採否decisionと、採用ならinput model・oracle・deterministic integration/spec/testとの責務境界を持つ小さいtarget設計。実装しない

## 明示的な見送り候補

- stdlib `str` の操作面拡張（wave88不採用。中間Listを作らない走査/fold系とpanicしないslice/range操作は有力な需要候補だが、今回は調査しない）
- OptionをResultへ畳むtraverse系helperの追加（需要と命名が弱いまま。具体需要がない限り再評価しない）
- `-o`向けdebugger/profiler source path正規化、column付き`//line`、Gom-aware debugger adapter（wave87 lane Dで有用性は確認したが追加実装は実利用の不足が具体化してから）
- interface診断へのsafe fixが入らない前提での`gom fix` `.gomi`適合検査（wave87 lane Cでtrigger-onlyへclose）
- imported alias spelling carry、`fn`/`let` name-only durable private claim（wave87 lane A/Bで見送り）

## 台帳同期メモ

採択laneに対応するopen questionへ採択済みpromptsリンクと固定scopeを記録する。調査laneはopen question側の管理のままにし、実作業だけをTODOへ登録する。lane Aのprototypeが採用決着した場合は、通常どおりdecision/spec/guideの同期をlane PRで行う。
