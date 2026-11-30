# wave67 lane D: CLI help positional args / discovery 検証

- 日付: 2026-11-30
- lane: D

## 変更

`build` / `check` / `test` / `run` / `fmt` / `fix` / `list` / `schema` / `dump` / `init` の `-h` に positional argument と入出力の説明を追加した。`list` から `gom info <name>` への導線、`test` / `run` の `--` 以降の引数、`fmt -`、no-argument default（current directory）も help 内で明示した。

## arm5 discovery gap の評価

wave66 lane H arm5 では、無スキルエージェントが `gom -h` → `gom list` → `gom info` → `gom init` → `gom explain` を辿り、`gom info <短名>` を発見できた。主要 gap だった「メンバ一覧を出す術がない」は PR #402 の top-level discovery pointer と `gom info` positional help で解消済みと判断する。

この lane が埋めたのは周辺コマンドの positional args であり、同じ実験を再実行せずとも discovery の主経路を変えるものではない。残る discovery gap は compiler-registered メンバ（`Go.Map` / `Go.Slice` / `Ptr` / `Go.conv` 等）の署名索引で、help の positional 記述では解消しない。配置方針は lane G の調査対象のままにする。

## 検証

- `go test ./cmd/gom -run 'Test(SubcommandHelpExplainsPositionalArgs|Run|UsageListsAllSubcommands)'`
- review 指摘を受け、usage 例では flags を positional args の前に置く形へ統一した。`gom init` の既存 go.mod への additive な require/replace 追記と、`gom dump` が 1 source に展開される directory を受け付けることも help に明記した
