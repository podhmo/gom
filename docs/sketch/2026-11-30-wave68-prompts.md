# wave68 prompts draft

状態: draft（2026-11-30 closeout 時点。採否インタビュー未実施。採用 lane・順序・scope はここでは確定していない）

根拠: [wave67 round](2026-11-30-wave67-round.md)、main 予定の TODO.md / open-questions.md / implementation-gaps

推奨順のたたき台: A → B → C → D

## lane A: idiomatic-gom の実使用レビューと why/idiomatic 分離

wave67 から持ち越した元 lane C を先頭候補にする。実使用レビューへ入る前に、`skills/idiomatic-gom` の冒頭にある「なぜ Gom を使うのか」（導入動機・適合/不適合）と「Gom 採用後に idiomatic なコードを書く方法」（domain representation、error/nil boundary、interop ownership、mutation/concurrency、measurement）の責務分離を先に決める。`docs/ja/why.md` 相当の独立導入文書を作るか、skill 内 section に留めるか、README/tutorial 側へ寄せるかを decision し、その後で実使用レビュー（小さい design/review 課題を skill だけでやらせる）を行う。言語仕様は変えない。

## lane B: unknown `//gom:` directive warning を実装する

wave67 lane B で決定済みの TODO。main module の `.gom` / `.gomi` で未知 directive を warning、external module dependency の `.gomi` では無視とする。diagnostic code、`gom explain` / error-codes catalog、spec fixture、`gom info` seed regeneration の未知 directive verbatim 保持を含める。

## lane C: `gom guide` と embedded dist guide resource を実装する

wave67 lane G で決定済みの TODO。`gom-agent-guide` / `idiomatic-gom` の SKILL.md と references を binary に embed し、一覧・個別 file 出力・directory copy と `gom -h` からの discovery を実装する。spec §12、CLI help、guide の tool-inventory 記述を同期する。`gom init` の生成物は変えない。

## lane D: `gom info` に compiler-registered member inspection を実装する

wave67 lane G で決定済みの TODO。`Chan` / `Task` / `Panic` / `Ptr` / `Ref` / `Array` / `View` / `Scope` / `Go.Map` / `Go.Slice` と compiler-registered conversion/forwarding member の read-only synthetic rendering を出す。valid `.gomi` seed ではないことを help/output に明示し、spec §12 と CLI test を同期する。`Go.conv` の許容変換関係は reference/semantics 側の説明に残し、member table へ無理に載せない。

## 候補外 / 採否確認点

- invalid variant fallback 由来の残 inline cost: wave67 lane A で payload extraction 由来は削れ、残差は fallback 側と分かった。さらに削る場合は lazy error 化済みの範囲を超えるため、採否時に benchmark 目的と許容する生成形を決める
- generated-code performance suite の大規模化 / CI benchmark threshold: 引き続き採否が要る。少なくとも CI regression threshold は別判断
- 初回 toolchain release の実行: runbook は wave67 lane H で準備済みだが、version 採番と tag push は maintainer 作業なので通常 lane にしない。必要なら wave 前に podhmo が実施し、結果だけ round 入力へ入れる
- D-3 README 最終化 / D-4 module 配置整理: プロジェクト終盤まで延期の方針を継続するか再確認
- tutorial HTML Markdown coverage / syntax highlighting: 引き続き優先度確認
- `TestBuildRejectsDanglingSymlinkOutputCollision` の macOS 失敗: macOS での再現確認が先
