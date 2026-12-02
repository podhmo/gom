# wave74 lane B codegen emission 文書同期検証

## 対象と前提

`docs/implementation-gaps.md` に登録されていたずれは、`docs/design.md` が phase 7 を `Core IR → go/ast`、phase 8 を `go/printer` 出力のように説明している一方、現行実装は hybrid emission であるというものだった。現行 `internal/codegen` では、文構造・インデント・`//gomsrc` sentinel を `gen.buf`（`bytes.Buffer`）へ直接書き、`go/ast` / `go/printer` は式・型 fragment の rendering に使う。`render` は完成したテキストを `format.Source` で整形し、`spliceLines` が sentinel を `//line` へ置き換える。

## 変更

- `docs/design.md` の中間表現一覧、phase 7/8 の表、Core IR 不変条件、実装言語、ディレクトリ構成を現行 hybrid emission の説明へ合わせた
- `docs/spec.md` は利用者向け仕様であり、`Core IR → go/ast` / 全体を `go/printer` 出力と読める記述を持たないことを確認したので変更しなかった
- codegen 実装は変更していない
- `docs/implementation-gaps.md` の対応 entry を解消済みにした

## 検証

- `gofmt -l .`: 出力なし
- `go vet ./...`: pass
- `go test ./...`: pass
- `sh scripts/check-sumtype.sh`: pass（canary の missing-variant 検出を確認）
- `sh scripts/check-staticcheck.sh`: pass
- `git diff --check`: pass

## 残件

なし。
