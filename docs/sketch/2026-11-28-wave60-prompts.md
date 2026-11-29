# wave60 prompts

状態: 採択済み（lane A は不採用、lane B→C→D→E→F を採用、2026-11-28 / lane F 追加は 2026-11-29）

## lane A: import 追加 safe fix の実装

TODO E0201-4。未 import stdlib module candidate に default short-name import の safe fix を付ける。canonical sort、import なしファイル、leading comment ownership、alias/重複 import 抑止、複数 diagnostic 同時適用の dedup/ordering、positive/negative fixture を含める。

## lane B: bare constructor typo candidate owner filter の実装

TODO E0201-5。constructor symbol に owner type symbol metadata を持たせ、bare candidate では owner type が visible な constructor だけを残す。builtin/local/imported constructor、shadowing positive/negative fixture、lane B helper 共有を含める。

## lane C: generic record field provenance の調査

generic record field が複合的な expected type の由来になる場合を fixture で比較し、provenance を宣言 field・type argument・use site のどこへ付けるべきか調査する。実装は lane に入れない。

## lane D: diagnostic text sanitization の調査

message/details/note/fix title に入る attacker-controlled text を source snippet sanitize と同じ方針で扱うか調査する。JSON/text/LSP 出力の責任分界を fixture で比較する。実装は lane に入れない。

## lane E: panic reporting運用の検証

wave59 lane A の observer policy を小さな example / tutorial 相当で使い、JSON Lines encoder 例・AWS 風ログ運用・Task 二重報告抑制の実用性を検証する。仕様変更や capture API は lane に入れない。

## lane F: tutorial/examples freshness audit

tutorial と examples の最終更新 wave を基準に、wave25–59 の user-visible delta を対応付けて棚卸しする。少なくとも stdlib traversal/filter 系、型名前置 record literal と record 文脈推論、`@method` 境界、整数幅、`str`、snapshot、診断 UX、panic observer を対象に、既存 step 更新・新規 step 追加・example 改修・見送りを分類する。複数ファイル/`.gomi`/`@extern`/tooling 系の教材責務も 2026-11-24 の gap 列挙から再評価する。成果物は audit/decision と wave61 実装案。tutorial/examples の更新実装は lane に入れない。

## 候補外

- import 追加 safe fix: decision 済みだが wave60 では採用せず。TODO E0201-4 として残す
- panic capture boundary adapter: observer-only policy と別物。recover 需要が再確認されるまで戻さない
- constructor の型スコープ化: owner metadata filterとは別の大きい言語仕様変更
