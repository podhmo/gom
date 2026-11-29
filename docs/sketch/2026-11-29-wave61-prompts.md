# wave61 prompts

状態: 草案（採否インタビュー前）

根拠: [wave60 lane F audit](../decisions/2026-11-29-tutorial-examples-freshness.md)、[wave60 round](2026-11-29-wave60-round.md)

## lane A: 既存 tutorial step の freshness 修正

step 5 の stale な「List.map ... is not implemented yet」を直し、step 14 に `filter_map`/`find_map`/`traverse_result`/`Result.sequence`、step 19 に integer width/range の最小例、step 20 に `@method(GoName)`・`Result` 返り・raw width 境界、step 10 に診断 UX の読み方を小さく追加する。expected output と `go test ./tutorial` を更新する。

## lane B: record literal / contextual inference の教材化

step 5 または独立短文 step で、型名前置 record literal、same-shaped record の E0407 回避、静的 expected type による bare literal、constructor application が優先される境界を教える。lane A と重なる場合は独立 PR に分け、tutorial harness で compile/run を固定する。

## lane C: stdlib `str` の短文 step 追加

byte length/get/slice/runes の最小面を教え、byte index 前提、invalid UTF-8 が U+FFFD、Go `strings` との使い分けを示す。prototype して教材価値が薄ければ不採用へ倒せるよう、small probe を先に作る。

## lane D: panic observer の advanced step/example

wave59 の `Panic.install` と wave60 lane E の運用境界を教材化する。JSON Lines report、rethrow、Task 二重報告抑制、plaintext panic が混ざるため stderr 全体は JSON-only ではない点を必ず示す。capture API は入れない。

## lane E: multi-file / `.gomi` / `@extern` / tooling capstone

小さい library package + `.gomi` + main package で、multi-file compile、abstract record invariant、`gom info` による interface 管理、必要な場合だけの `@extern` shim、依存 emit を通す capstone step/example を作る。D-4 の最終整理そのものではなく、利用者が構造を学ぶ教材として扱う。

## lane F: DIAG-4 diagnostic free text sanitization

TODO DIAG-4。message/details/notes/fix title/label message を text renderer で sanitize する。newline 規則と tab 展開を red-first fixture で決め、E0603 struct tag 経路の end-to-end fixture を含める。JSON payload/data は変えない。

## lane G: E0201-4 import 追加 safe fix

TODO E0201-4。未 import stdlib module candidate に default short-name import の safe fix を付ける。canonical sort、import なしファイル、leading comment ownership、alias/重複 import 抑止、複数 diagnostic 同時適用の dedup/ordering、positive/negative fixture を含める。

## 候補外

- panic capture boundary adapter: observer-only policy と別物。外部 service boundary の需要が具体化するまで戻さない
- generic record field provenance: 複合 provenance model がないため実装しない
- examples 全面改修: lane F audit どおり見送る。`linkcheck` await modernize は lane A/B の一部で小さく試す程度に留める
- constructor の型スコープ化: owner filter とは別の大きい言語仕様変更
