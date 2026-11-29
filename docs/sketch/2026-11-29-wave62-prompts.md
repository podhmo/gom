# wave62 prompts

状態: 採択済み（2026-11-29。lane A–F を採用し、lane G tutorial HTML 化調査は見送り。採用順は草案どおり A → B → C → D → E → F）

根拠: [wave61 round](2026-11-29-wave61-round.md)、[wave60 round](2026-11-29-wave60-round.md)、TODO/open-questions/implementation-gaps

採用順: A → B → C → D → E → F

## lane A: E0201-4 import 追加 safe fix を実装する

TODO E0201-4。未 import stdlib module candidate に default short-name import の safe fix を付ける。canonical sort、import なしファイル、leading comment ownership、alias/重複 import 抑止、複数 diagnostic 同時適用の dedup/ordering、positive/negative fixture を含める。wave61 では教材 lane を優先するため不採用だったが、decision と調査は済んでいる。

## lane B: compile fuzz oracle の multi-package / `@extern` 境界を調査する

wave61 lane E で multi-package tutorial capstone と `@extern` shim tutorial は compile fuzz seed から除外した。FuzzCompile を package-unit driver 相当へ拡張するか、handwritten backing を synthetic shim で表すか、single-file oracle として明示的に seed policy を保つかを調査・決定する。実装はしない。生成依存 emit、clean checkout、`.gomi` だけで typecheck できる範囲、mutation が nested input / extern boundary を壊す意味を整理する。

## lane C: LSP 前提の spec/design/diag comment を現行出力モデルへ揃える

implementation gap の既存項目。spec §12、design §2.3、`internal/diag` comment に残る LSP 前提を、wave23 の LSP 撤回と現行 JSON/text renderer に合わせて整理する。仕様変更ではなく文書・comment の修正。DIAG-4 で追加した free text sanitization 記述と矛盾しないようにする。

## lane D: 値表示を rt の単一実装へ寄せる

既存 TODO。wave47 lane A の runtime renderer 共通化を前提に、表示・整数幅・float32 丸め・structural equality を一括で rt 公開関数へ寄せ、eval 側は評価順・pattern 振分け・部分適用の oracle に絞る。

## lane E: 生成コード benchmark 基盤を作る

既存 TODO。`bench/` に代表的な gom/手書き Go のペアを置き、`go test -bench` の比率を記録する。CI 実行や閾値 failure は入れず、ローカル実行専用の benchmark と結果の記録方法だけを導入する。まず小さい dispatch/allocation/match 系に限定する。

## lane F: tutorial/examples の残 freshness を調査する

wave61 で tutorial step 1–27 の主要 gap は埋まった。`examples/gist-cli` と実験的 fixture だけを対象に、教材化すべき残差分と examples 側で維持すべき realistic pattern を監査する。実装はしない。`linkcheck` await modernize の扱いと D-4 最終整理へ入れる時期を決める材料にする。

## 見送り候補: lane G tutorial HTML 化の方式を調査する（wave62 では不採用）

podhmo 指定候補だった調査 lane。wave62 では見送りだが、要件と比較軸は再利用できるように残す。[peitho](https://github.com/mizzy/peitho) を第一候補に、tutorial を HTML として読み進められる形を調査する。実装はしない。重要な制約は次の 2 点:

1. **依存を膨らませない**: repo の build/runtime dependency、CI tool install、生成物の reproducibility を候補ごとに比較する。Node/VitePress 系や theme submodule を増やす案は重さを明示し、軽い single binary / small generator / existing Go toolchain の案と比較する
2. **次へ/前へで最後まで読み終えられる**: index、step 間の prev/next、現在位置、最終 step 到達、mobile/keyboard navigation を acceptance criteria にする。tutorial 本文と executable fixture の source of truth を fork しない方式に限定する

比較候補:

- **peitho**: Markdown source of truth、HTML/CSS layout/theme、single binary、built-in publish/preview、type-checked layout slot。presentation fixed canvas が linear tutorial reading に合うか、`dist/` shell の navigation が要件を満たすかを確認する
- **mdBook**: book/linear documentation としては最も自然な prev/next を持つ。single binary だが Gom syntax highlighting と theme customization を調べる
- **Hugo + hugo-book / Zola + book theme**: single binary 系だが theme 依存と更新責務を重さとして測る
- **small Go generator**: 既存 Go toolchain と少量の repo 内 generator で step README/comment/code から static HTML を作る案。markdown parser 1 つだけを足す場合と stdlib only の場合を分けて評価する
- **VitePress / MkDocs Material**: 機能は合うが dependency footprint が大きい可能性が高いので、採用ではなく比較基準として見る

theme 候補は lane 内で実物 screenshot 付きに絞る。初期候補は peitho built-in light（紙面調 + Inter/JetBrains Mono、長文向け）、peitho scaffold dark（dark base 要件の有無を確認）、`examples/code-walkthrough` の dark mono（code-first だが長文で疲れないか要検証）、`examples/keynote` の warm serif（読み物向けだが code density が低い）とする。mdBook 側は default light/dark/navy を baseline にする。最終判断は「presentation 風」ではなく「最後まで読む教材」に合う contrast、code block density、日本語/英語混在、fonts asset サイズで行う。

成果物は候補比較表、依存 footprint、navigation walkthrough、theme screenshot、採用/不採用 decision 草案。repo へ恒久 dependency は入れず、prototype は調査用に留める。

## 候補外

- `README.md` D-3: プロジェクト終盤まで延期の既存方針。wave62 で採るかは lane F の監査結果を見て再判断
- panic capture boundary adapter: observer-only policy と別物。外部 service boundary の需要が具体化するまで戻さない
- generic record field provenance: 複合 provenance model がないため実装しない
- constructor の型スコープ化: owner filter とは別の大きい言語仕様変更
- examples 全面改修: lane F の調査結果がない限り実装 lane にしない
