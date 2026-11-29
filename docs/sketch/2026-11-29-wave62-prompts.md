# wave62 prompts

状態: 草案（2026-11-29。採否インタビュー前）

根拠: [wave61 round](2026-11-29-wave61-round.md)、[wave60 round](2026-11-29-wave60-round.md)、TODO/open-questions/implementation-gaps

## lane A: E0201-4 import 追加 safe fix を実装する

TODO E0201-4。未 import stdlib module candidate に default short-name import の safe fix を付ける。canonical sort、import なしファイル、leading comment ownership、alias/重複 import 抑止、複数 diagnostic 同時適用の dedup/ordering、positive/negative fixture を含める。wave61 では教材 lane を優先するため不採用だったが、decision と調査は済んでいる。

## lane B: compile fuzz oracle の multi-package 境界を調査する

wave61 lane E で tutorial capstone は compile fuzz seed から除外した。FuzzCompile を multi-package driver 相当へ拡張するか、single-file oracle として明示的に seed policy を保つかを調査・決定する。実装はしない。生成依存 emit、clean checkout、`.gomi` だけで typecheck できる範囲、mutation が nested input を壊す意味を整理する。

## lane C: LSP 前提の spec/design/diag comment を現行出力モデルへ揃える

implementation gap の既存項目。spec §12、design §2.3、`internal/diag` comment に残る LSP 前提を、wave23 の LSP 撤回と現行 JSON/text renderer に合わせて整理する。仕様変更ではなく文書・comment の修正。DIAG-4 で追加した free text sanitization 記述と矛盾しないようにする。

## lane D: 値表示を rt の単一実装へ寄せる

既存 TODO。eval 独自の表示・整数幅・float32 丸め・structural equality を rt 公開関数へ寄せ、eval 側は評価順・pattern 振分け・部分適用の oracle に絞る。wave47 lane A の runtime renderer 共通化を前提に、現状差分を測って小さい実装単位へ分ける。

## lane E: 生成コード benchmark 基盤を作る

既存 TODO。`bench/` に代表的な gom/手書き Go のペアを置き、`go test -bench` の比率を記録する。回帰警告の閾値や CI 実行は導入時に決める。まず小さい dispatch/allocation/match 系に限定する。

## lane F: tutorial/examples の残 freshness を調査する

wave61 で tutorial step 1–26 の主要 gap は埋まった。`examples/gist-cli` と実験的 fixture だけを対象に、教材化すべき残差分と examples 側で維持すべき realistic pattern を監査する。実装はしない。`linkcheck` await modernize の扱いと D-4 最終整理へ入れる時期を決める材料にする。

## 候補外

- `README.md` D-3: プロジェクト終盤まで延期の既存方針。wave62 で採るかは lane F の監査結果を見て再判断
- panic capture boundary adapter: observer-only policy と別物。外部 service boundary の需要が具体化するまで戻さない
- generic record field provenance: 複合 provenance model がないため実装しない
- constructor の型スコープ化: owner filter とは別の大きい言語仕様変更
- examples 全面改修: lane F の調査結果がない限り実装 lane にしない
