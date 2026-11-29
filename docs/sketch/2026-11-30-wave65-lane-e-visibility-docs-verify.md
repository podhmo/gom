# wave65 lane E: case-based visibility 不採用 close の説明補強 検証

- 日付: 2026-11-30
- lane scope: 言語変更なし。wave64 closeout で open question は close 済みなので、残件だった spec/guide の説明補強だけを行う

## 実装

- `docs/spec.md` §5 に、visibility は Gom 名の大文字・小文字では決まらず、lowercase `fn` / `let` も `.gomi` に書けば公開されることを明記した。case-based visibility 不採用 decision へのリンクを付けた
- `docs/spec.md` §7 の導入に、`.gomi` が visibility list だけでなく transparent/abstract type、公開シグネチャ、`//gom:` metadata、conformance boundary、interface hash を持つことを明記した
- `skills/gom-agent-guide/references/interface-files.md` の Visibility section に同じ境界を追加した

## 確認

- `docs/open-questions.md` の Go 式 case-based visibility 項目は wave64 closeout どおり `[x]` close のまま
- `.gom` / `.gomi` の構文・visibility rule・コンパイラ実装は変更していない
- 補強後の説明は既存 decision `2026-11-30-case-based-visibility-not-adopted` の理由と一致する

## 残件

- `gom info` の uppercase/type/multi-name `let` default 見直しは別 open question として残る。今回の visibility policy 説明とは独立
