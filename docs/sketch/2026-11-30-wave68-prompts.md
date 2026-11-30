# wave68 prompts draft

状態: draft（2026-11-30 closeout 時点。採否インタビュー未実施。採用 lane・順序・scope はここでは確定していない）

根拠: [wave67 round](2026-11-30-wave67-round.md)、[PR #415 DMMF-1 experiment](https://github.com/podhmo/gom/pull/415)、[DMMF-1 実験記録](2026-11-30-dmmf-1-ordertaking-experiment.md)、main 予定の TODO.md / open-questions.md / implementation-gaps

前提: PR #415 は wave67 closeout の上に stack へ追加済み。DMMF-1 の成果物・台帳登録は #415 merge 後に main へ入る。

推奨順のたたき台: A → B → C → D → E → F

## lane A: idiomatic-gom の why/idiomatic 分離を決めて反映する

wave67 から持ち越した元 lane C を先頭候補にする。DMMF-1 の 3 アーム実験で idiomatic-gom が panic adapter の設計分岐に実効を持つことは確認済みなので、同じ実使用レビューはやり直さない。`skills/idiomatic-gom` の「なぜ Gom を使うのか」（導入動機・適合/不適合）と「Gom 採用後に idiomatic なコードを書く方法」（domain representation、error/nil boundary、interop ownership、mutation/concurrency、measurement）の責務分離を decision し、採用した分離形へ skill/docs を反映する。`docs/ja/why.md` 相当の独立導入文書を作るか、skill 内 section に留めるか、README/tutorial 側へ寄せるかは lane 冒頭で決めるが、候補と判断基準は prompts 時点で絞る。言語仕様は変えない。

## lane B: DMMF-1 で見つかった guide/spec の事実誤認と発見可能性を直す

PR #415 で TODO 化された決定済み作業。`Go.funcN` Result-thunk 制限と `@extern`/`func(struct{})` workaround、"fn → curried" の不正確さ、`.gomi` 未記載型の exported emit、declaration 側の改行規則（param-group 間改行不可・record type trailing comma）、型名前置 literal の発見可能性を gom-agent-guide / idiomatic-gom / spec の適切な層へ反映する。lane A の分離方針に従って配置し、compiler 実装は変えない。

## lane C: unknown `//gom:` directive warning を実装する

wave67 lane B で決定済みの TODO。main module の `.gom` / `.gomi` で未知 directive を warning、external module dependency の `.gomi` では無視とする。diagnostic code、`gom explain` / error-codes catalog、spec fixture、`gom info` seed regeneration の未知 directive verbatim 保持を含める。

## lane D: `gom guide` と embedded dist guide resource を実装する

wave67 lane G で決定済みの TODO。`gom-agent-guide` / `idiomatic-gom` の SKILL.md と references を binary に embed し、一覧・個別 file 出力・directory copy と `gom -h` からの discovery を実装する。spec §12、CLI help、guide の tool-inventory 記述を同期する。`gom init` の生成物は変えない。

## lane E: `gom info` に compiler-registered member inspection を実装する

wave67 lane G で決定済みの TODO。`Chan` / `Task` / `Panic` / `Ptr` / `Ref` / `Array` / `View` / `Scope` / `Go.Map` / `Go.Slice` と compiler-registered conversion/forwarding member の read-only synthetic rendering を出す。valid `.gomi` seed ではないことを help/output に明示し、spec §12 と CLI test を同期する。`Go.conv` の許容変換関係は reference/semantics 側の説明に残し、member table へ無理に載せない。

## lane F: panic capture boundary adapter / `Go.funcN` thunk 適応を調査する（実装しない）

DMMF-1 の最大残摩擦。`Go.func0` の Result-remap が `func() Result[X, NonGoError]` thunk を塞ぐ E0510、generic `Protect[T]` 経路の `Go.Func0 ?1` 非推論、gom lambda の `Go.FuncN` 引数自動適応の欠如を調べ、言語側対応・`func(struct{})` 前提の `@extern` 定型支援・文書化だけで済ませる境界を decision まで行う。open question「panic capture の boundary adapter」と同根。実装は lane に含めない。

## 候補外 / 採否確認点

- `@method` on 1-field record の前段検査: interface underlying の defined type receiver を `gom check` 段で弾くか。小さいが diagnostic design が要る
- `.gomi` abstract 型 / 未記載型の Go 側 sealing: emitted name と ABI decision に関わる設計重め。arm-A の sealed-iface 巻きは user-side workaround
- invalid variant fallback 由来の残 inline cost: wave67 lane A で payload extraction 由来は削れ、残差は fallback 側と分かった。さらに削る場合は lazy error 化済みの範囲を超えるため、採否時に benchmark 目的と許容する生成形を決める
- generated-code performance suite の大規模化 / CI benchmark threshold: 引き続き採否が要る。少なくとも CI regression threshold は別判断
- 初回 toolchain release の実行: runbook は wave67 lane H で準備済みだが、version 採番と tag push は maintainer 作業なので通常 lane にしない。必要なら wave 前に podhmo が実施し、結果だけ round 入力へ入れる
- D-3 README 最終化 / D-4 module 配置整理: プロジェクト終盤まで延期の方針を継続するか再確認
- tutorial HTML Markdown coverage / syntax highlighting: 引き続き優先度確認
- `TestBuildRejectsDanglingSymlinkOutputCollision` の macOS 失敗: macOS での再現確認が先
