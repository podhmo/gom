# wave61 prompts

状態: 採択済み（2026-11-29。lane A–E と lane F DIAG-4 を採用。E0201-4 は不採用。merge 前 feedback により lane E の `@extern` は独立 step 27 へ分離）

根拠: [wave60 lane F audit](../decisions/2026-11-29-tutorial-examples-freshness.md)、[wave60 round](2026-11-29-wave60-round.md)

採用順: A → B → C → D → E → F

## lane A: 既存 tutorial step の freshness 修正

step 5 の stale な「List.map ... is not implemented yet」を直す。あわせて step 14 に `filter_map`/`find_map`/`traverse_result`/`Result.sequence`、step 19 に integer width/range の最小例、step 20 に `@method(GoName)`・`Result` 返り・raw width 境界、step 10 に診断 UX の読み方を小さく追加する。record literal/context inference の教材化は lane B に分離し、lane A の step 5 修正は stale 解消に限定する。expected output と `go test ./tutorial` を更新する。

## lane B: record literal / contextual inference を step 5 へ追加する

step 5 に、型名前置 record literal、same-shaped record の E0407 回避、静的 expected type による bare literal、constructor application が優先される境界を小さく追加する。独立 step は作らない。tutorial harness で compile/run を固定する。

## lane C: stdlib `str` の短文 step を追加する

`24-strings`（仮名）として短文の新規 tutorial step を追加し、stdlib `str` の byte length/get/slice/runes の最小面を教える。byte index 前提、invalid UTF-8 が U+FFFD、Go `strings` との使い分けを示す。step 14 や step 2 に混ぜない。

## lane D: panic observer の advanced tutorial step を追加する

`25-panic-observer`（仮名）として advanced な新規 tutorial step を追加する。wave59 の `Panic.install` と wave60 lane E の運用境界を教材化し、JSON Lines report、rethrow、Task 二重報告抑制、plaintext panic が混ざるため stderr 全体は JSON-only ではない点を必ず示す。step 18 や examples へは入れない。capture API は入れない。

## lane E: multi-file / `.gomi` / tooling の capstone tutorial step を追加する

`26-packages-tooling`（仮名）として新規 tutorial step を追加する。小さい library package + `.gomi` + main package で、multi-file compile、abstract record invariant、`gom info` による interface 管理、依存 emit を通す。`@extern` は最小 shim を 1 つだけ含める。examples や既存 gist-cli の拡張にはしない。D-4 の最終整理そのものではなく、利用者が構造を学ぶ教材として扱う。

## lane F: DIAG-4 diagnostic free text sanitization を実装する

TODO DIAG-4。message/details/notes/fix title/label message を text renderer で sanitize する。newline 規則と tab 展開を red-first fixture で決め、E0603 struct tag 経路の end-to-end fixture を含める。JSON payload/data は変えない。実装は tutorial lane と独立させ、最後に積む。

## 候補外

- E0201-4 import 追加 safe fix: decision 済みだが wave61 では採用しない。TODO として残す
- panic capture boundary adapter: observer-only policy と別物。外部 service boundary の需要が具体化するまで戻さない
- generic record field provenance: 複合 provenance model がないため実装しない
- examples 全面改修: wave60 lane F audit どおり見送る。`linkcheck` await modernize は wave61 の採用 scope に入れない
- constructor の型スコープ化: owner filter とは別の大きい言語仕様変更

## merge 前 feedback による修正

podhmo review により、step 26 で package/tooling と `@extern` を同時に教えると混乱しやすいと判断された。lane E PR 内で step 26 から `@extern` を外し、`tutorial/27-extern-shim` を独立 step として追加した。lane 分割は変えず、教材 step の責務だけを分離した。
