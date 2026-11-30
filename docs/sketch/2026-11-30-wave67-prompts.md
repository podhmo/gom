# wave67 prompts

状態: 採択済み（2026-11-30。lane C のみ wave68 送り）

根拠: [wave66 round](2026-11-30-wave66-round.md)、main の TODO.md / open-questions.md / Bugs 台帳

推奨順: A → B → D → E → F → G → H

## lane A: generated match の payload extraction inline cost を調べる

wave66 lane A の後続計測。invalid variant fallback の lazy error 化で direct ratio は 1.04x まで下がったが、`scoref2p1` の inline cost は handwritten 23 に対し generated 54 が残る。payload extraction の一時変数・accessor shape・copy のどこが残り cost かを分離し、小さい修正なら benchmark before/after 付きで入れる。match lowering 全面や benchmark suite 拡張は入れない。

## lane B: unknown `//gom:` directive の診断方針を決める（実装しない）

wave66 lane D の残件。`//gom:` は comment なので未知 directive を無視すると綴りミスを取りこぼす一方、将来互換・machine-generated payload・vendor 跨ぎで strict にしすぎる危険がある。`.gom` / `.gomi`、file-scope / declaration-attached、compiler version 差を軸に調査し、診断を出すか decision まで行う。構文変更や lint 実装はしない。

## lane D: CLI help の positional args と discovery 記述を埋める

TODO Bugs。PR #402 で `gom -h` / `gom info -h` / `gom explain -h` は改善済みだが、`build` / `check` / `test` / `run` / `fmt` / `fix` / `list` / `schema` / `dump` / `init` の positional 記述は残る。usage 文言と help fixture/test を小さく整え、arm5 実験で見つかった discovery gap が help だけで解消するかを評価する。compiler-registered メンバ索引の実装は入れない。

## lane E: `gom info` の stdlib 表示パスからビルド機の絶対パスを除く

TODO Bugs。埋め込み stdlib `.gomi` の表示パスにビルドホストの絶対パスが出るのは、配布バイナリでは環境リーク相当。表示用 path の正を決め、再現 test を足して直す。`.gomi` の semantic path や module resolution 全般へは広げない。

## lane F: module 外 `gom run` / `gom init` が未公開ローカルビルドで失敗する問題を直す

TODO Bugs。scratch module は release binary では build info の version を `require github.com/podhmo/gom vX.Y.Z` へ写し、proxy 経由で `rt` / `stdlib` を解決する設計なので、release tag と proxy publish が済めば実験時のような `rt` / `stdlib` copy は不要になる。この lane が残るのは未 publish の local build・offline・明示的な source checkout 利用の bootstrap で、その解決方針を決めて offline/local smoke test を足す。公開済み release 版の versioned require 解決は変えない。

## lane G: 配布版 skill/docs の提供経路と組み込み面索引の境界を調査する（実装しない）

main の GUIDE-DIST-1 で `gom-agent-guide` と `gom-compiler-dev` の分離は済んだ。残る open questions は、dist skill を `gom init` の簡易 SKILL.md・バイナリ埋め込み dump・module 同梱・upstream link のどれで届けるか、および compiler-registered メンバ（`Go.Map` / `Go.Slice` / `Ptr` / `Go.conv` 等）の署名索引を配布 reference 増補と `gom info` / `gom explain` 拡張のどちらに置くか。両者は利用者の discovery 経路として一緒に比較し、decision まで行う。実装は lane に含めない。

## lane H: 初回 toolchain release の準備作業を決める

wave66 lane F の後続。実際の version 番号と tag 作成は maintainer 作業だが、release 前 checklist、artifact freshness gate、proxy/consumer smoke test、失敗時 rollback/retract 方針を文書化または workflow 化できるか調べる。proxy smoke test には、`go install github.com/podhmo/gom/cmd/gom@vX.Y.Z` で入れた binary が clean 環境の module 外で `rt` / `stdlib` copy や local `replace` なしに `gom run` / `gom init` できることを含める。実際の tag push は lane に含めない。docs 配置の最終判断は D-3/D-4 に残す。

## 候補外

- idiomatic-gom skill の実使用レビュー（元 lane C）: wave67 では見送り。再開時は「なぜ Gom を使うのか」（`docs/ja/why.md` 相当の導入動機）と「Gom 採用後に idiomatic なコードを書く方法」が混在している構成を先に分離する
- tutorial HTML の Markdown coverage / code presentation: bug 群と discovery 修正を優先し、次回採否では明示的に見送り候補
- `TestBuildRejectsDanglingSymlinkOutputCollision` の macOS 失敗: PR #403 の修正効果を macOS で確認してから。Linux 側で再現できなければ lane 化しない
- D-3/D-4 本体: 引き続きプロジェクト終盤まで延期
- generated-code performance suite の大規模化: lane A の次計測が出るまで保留
- compiler-registered メンバ索引の実装: lane G で配置方針を決めてから
- third-party dependency example / multi-package Gom application template: D-4 の module 配置判断が先
- tutorial HTML syntax highlighting: Markdown coverage 判断が先
- GitHub Pages custom domain/versioned archive: wave66 lane C で明示的に scope 外
