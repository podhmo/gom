> 転記元: [PR #667](https://github.com/podhmo/gom/pull/667) の `sandbox/ideas.md`（sandbox 探索 run 3）

# sandbox run 3 ideas

gom のことはいったん忘れて、Go で普段作るカジュアルなツールのアイデア。

- `envsub` — stdin/ファイル中の `$NAME` / `${NAME}` を環境変数で置換する envsubst 風ツール
- `urlx` — URL の parse、encode/decode、query 追加・削除を行う小さい CLI
- `pathx` — filepath の abs/rel/base/dir/ext/clean を調べる CLI
- `diffstat` — unified diff を読んでファイルごとの追加/削除行数を集計する
- `dedupe` — 行の重複を順序を保って除去する
- `semverx` — semver 文字列を parse して sort/max/compare する
- `fwatch` — ファイル mtime をポーリングして変更時にコマンドを実行する
- `alog` — access log 風テキストを集計してパス別件数・status 別件数を出す
- `inif` — 単純な INI ファイルの section/key 読み取りと書き込み
- `percol` — stdin の候補をインタラクティブに絞り込む fuzzy selector（難しそうなら危険領域の probe）
