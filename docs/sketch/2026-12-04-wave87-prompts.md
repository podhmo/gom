# wave87 prompts

- 日付: 2026-12-04
- 状態: 採択済み（2026-12-04、podhmoインタビュー）
- 入力: [wave86 round](2026-12-04-wave86-round.md)、TODO、open-questions、implementation-gaps

実行順: A → B → C → D → E（podhmo確定）。wave86 lane PR #560/#561/#563とcloseoutが未mergeなら従来どおりchainする。

## lanes

- A. prior `.gomi` alias spelling carryの拡張採否（小〜中・調査中心、安全な限定scopeならprototype可）: wave86 lane A残件。parameterized alias、imported alias、`@method`/`@extern`付き宣言のどこまでを安全にcarryできるかを整理する。安全性が型やtestで示せる狭いscopeならprototypeまで行い、attribute spanやimport qualifier正規化が曖昧なら現状維持をdecision化する
- B. `fn` / `let` name-only durable private claimの採否（小〜中・調査中心、安全な限定scopeならprototype可）: wave86 lane B残件。`//gom:private type T`の運用効果を踏まえ、`fn`/`let`にも名前だけのclaimが要るか、directive専用syntaxを入れる価値があるかを決める。構文と意味が小さく定まる場合だけprototypeまで行い、需要が弱ければ見送りdecisionにする
- C. `gom fix`でも `.gomi` 適合検査を走らせるかの再評価（小・調査）: 既存open question。E0601/E0603/E0604にsafe fixがないため以前は保留。現状でも観測差がないなら、一定期間再評価しない形でcloseするかを決める
- D. generated GoとGom source位置の対応をdebugger/profilerへ活かすか（小〜中・調査）: wave86 lane C review由来。`//line`とinternal SourceMapは診断/panicに使っているが、delveやGo profilerで実用になるかをprobeし、足りないmappingやtool側案内を整理する
- E. compiler report formatのenv既定（小）: podhmo提案・採択。`GOM_REPORT_FORMAT=text`を採用し、`-format`を最優先、envは既定値、不正なenv値はwarningを出してjsonへfallbackする。対象はcompiler reportを持つcommandとし、formatは既存flag/spec用語でstyleより適切、artifactではなくcompiler reportなのでoutputよりreportが正確

## 明示的な見送り候補

- compiler coreへのalias provenance追加（wave86 lane Aで不採用）
- wildcard/grouped private claim（安全性が低くwave86でも対象外）
- auto-generated exact private claimの規則変更（wave86 lane Bで現行維持）
- `gom eval` / REPL公開（wave86 lane Cでv1非公開決定）
- `gom eval` / REPL公開を前提にしたREPL session/incremental front-end設計
- `gom explain` / compile errorから `gom inspect` を案内する発見性改善（2026-12-04インタビューでwave87不採用。open questionのまま次以降）

## 台帳同期メモ

採否が決まったら、採択laneに対応するopen questionを採択済みpromptsリンクへ更新し、実作業だけをTODOへ登録する。調査laneはopen question側の管理のままにする。
