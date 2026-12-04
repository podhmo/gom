# wave88 prompts

- 日付: 2026-12-04
- 状態: 採択済み（2026-12-04、podhmoインタビュー）
- 入力: [wave87 round](2026-12-04-wave87-round.md)、TODO、open-questions、implementation-gaps

実行順: A → B → C → D → E（podhmo確定）。wave87 closeoutが未mergeなら従来どおりchainする。lane Aは監査後にprototype実装可否をpodhmoへ追加相談し、合意前は実装しない。lane B〜Eは採否/設計までで実装しない。

## lanes

- A. `gom inspect` の発見性をどこへ案内として載せるか（小〜中・監査）: wave87で明示的に見送ったopen question。`gom inspect hover --loc FILE:LINE:COL --json` の存在が `gom explain` / compile errorから見えない。全errorへ画一的に出すのではなく、型確認が次の行動として有効なerror codeと説明箇所を監査し、案内を載せる候補と載せない候補を分ける。prototype実装の可否は監査結果を見てpodhmoへ追加相談する
- B. `gom explain` のconcept catalog / concept searchの採否（中・調査）: error code catalogではなく構文conceptを引く面がない。LLM/agentが構文概念を正確に引く機械可読な導線を優先利用者として、concept entryの分類、error code catalogとの関係、`gom guide` / `gom explain` / inspect案内との境界を整理し、需要に対して設計が小さく定まるかを見る
- C. match narrowingの次の精度化対象を選ぶか（中〜大・調査）: guard条件解析、literal/field path narrowing、複数partial payload alternativeの合成、interproceduralな絞り込み、alias解釈のうち、実害例と実装費用が釣り合うものを1つに絞れるかを調べる。特定候補へ先入観を置かず証拠優先とする。絞れなければ再評価条件をdecision化する
- D. stdlib `str` の操作面を広げるか（小〜中・調査）: byte length/index/rangeと`runes`はあるが、中間Listを作らない走査/fold系、panicしないslice/range操作、Unicode一般処理はない。現実のGo文字列API利用例から必要な最小追加面を採否する。需要確認では走査/fold系とpanicしないslice/range操作を優先する
- E. compile fuzzのstructured package-context targetを追加するか（中・調査）: wave62ではsingle-file oracle維持と決めたが、multi-file同一package、dependency emit/import関係、extern backing/Go interopのmutation coverageが必要かを再評価する。必要ならdeterministic integration/spec/testとの責務境界を保つ小さいtarget設計まで行う

## 明示的な見送り候補

- OptionをResultへ畳むtraverse系helperの追加（需要と命名が弱いまま。具体需要がない限り再評価しない）
- `-o`向けdebugger/profiler source path正規化、column付き`//line`、Gom-aware debugger adapter（wave87 lane Dで有用性は確認したが追加実装は実利用の不足が具体化してから）
- interface診断へのsafe fixが入らない前提での`gom fix` `.gomi`適合検査（wave87 lane Cでtrigger-onlyへclose）
- imported alias spelling carry、`fn`/`let` name-only durable private claim（wave87 lane A/Bで見送り）

## 台帳同期メモ

採否が決まったら、採択laneに対応するopen questionを採択済みpromptsリンクへ更新し、実作業だけをTODOへ登録する。調査laneはopen question側の管理のままにする。
