# 仕様・実装・文書のずれ

このリポジトリで見つけた「こことここがずれている」を残す台帳。
セッションをまたいで使う。仕様と実装だけでなく、文書同士、評価器と
生成コード、説明とテストのずれも含む。この台帳自体は規範ではない。

## 使い方

- 見つけたら末尾に `- [ ] **短い説明**` と該当箇所へのリンクを足すだけでよい。
  原因・優先度・修正方針・担当・番号付けは登録の条件にしない。
  未確認なら「未確認」と書いて登録してよい。既存項目があれば追記する。
- 解消したら `[x]` にし、「何を合わせたか」と検証・変更へのリンクを1行足す。
  作業中という理由だけでは解消扱いにしない。`[x]` 項目は定期的に
  [implementation-gaps-archive.md](implementation-gaps-archive.md) へ移し、live 台帳には未解消だけを残す。
- ここで正しい側を決めない。規範の所在は [AGENTS.md](../AGENTS.md) に従う。
  決定が必要なら decisions の draft → prototype → 検証の手順を使う。
- 実装する作業は [TODO.md](../TODO.md)、詳しい懸念・検証は problems / sketch に置き、
  台帳からリンクする。同じ説明を長く複製しない。台帳だけのメモでもよい。
- 未解消だけを探すときは `rg '^- \[ \]' docs/implementation-gaps.md`。

追記例: `- [ ] **短い説明**: A にはこう書かれているが、B ではこうなっている。`
次の行に `[仕様](spec.md)`、`[実装](../internal/goimport/mapping.go)` などの参照を足す。

## 記録

以下は 2026-11-03 の実装・実行検証で発見、または関連資料から確認したもの。
未解消項目は網羅的な未実装機能一覧ではない。

- [x] **`gom ide -h` が top-level usage の案内とずれていた**: `gom <command> -h` で command-specific help を見られる案内に対し、`gom ide -h` は mode validation が先に走り exit 2 だった。lane R で `-h` / `--help` を mode validation より先に処理し、help regression test に `ide` / `info` / `explain` を追加した。[実装](../cmd/gom/ide.go)、[検証](sketch/2026-12-01-wave73-lane-r-release-readiness-verify.md)
- [x] **macOS dangling symlink bug の TODO entry が stale だった**: TODO は未解決 bug としていたが、[a3a6b98f](https://github.com/podhmo/gom/commit/a3a6b98f11da6cf9a4c96c77b6b0347fd0a2b329) で `outputKey` の dangling symlink canonicalization は修正済みで、commit message は macOS pass を報告していた。lane R で live TODO から削除した。[検証](sketch/2026-12-01-wave73-lane-r-release-readiness-verify.md)
- [ ] **design の codegen 中間表現と現行実装がずれている**: design は phase 7 を `Core IR → go/ast`、出力を `go/printer` と説明するが、現行 `internal/codegen/gen.go` は文構造・インデント・`//gomsrc` sentinel を `bytes.Buffer` へ直接書き、`go/ast`/`go/printer` を主に式と型の fragment rendering に使う hybrid emission になっている。[文書](design.md)、[実装](../internal/codegen/gen.go)（podhmo指摘、2026-12-01。解消方向は codegen を go/ast 全体へ戻すのではなく、design/spec 側を現行 hybrid emission に合わせる予定）
