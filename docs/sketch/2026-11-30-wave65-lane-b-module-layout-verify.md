# wave65 lane B: module-layout example 検証

- 日付: 2026-11-30
- lane scope: MODLIB-1。publishable Gom library、Gom consumer、handwritten Go consumer、最小 `@extern` shim、nested module harness、generated artifact freshness validation。third-party dependency と multi-package Gom application は入れない

## 実装

- `examples/module-layout/textkit/`: publishable library module。`textkit.gom`、公開契約 `textkit.gomi`、commit 済み generated `textkit.go`、最小 `@extern` backing `shim.go` を持つ
- `textkit.gomi`: `CaseStyle` は transparent、`Slug` は abstract、`normalize` は `//gom:private` claim。`@extern` backing は generated witness により Go build 時に signature drift を検出する
- `examples/module-layout/gom-app/`: Gom consumer。module path の末尾 `gom-textkit` が Gom identifier にならないため `import textkit "example.com/gom-textkit"` と明示 alias する
- `examples/module-layout/go-app/`: handwritten Go consumer。generated package の exported Go API (`MakeSlug`, `SlugText`, `CaseStyle_Lower`, `CaseStyle_Upper`) を直接使う
- 両 consumer は `replace example.com/gom-textkit => ../textkit`、library と consumer は `replace github.com/podhmo/gom => ../../..` で repository-local に閉じる

## harness と freshness の判断

nested module は root `go test ./...` の対象外なので、`examples/module-layout/integration_test.go` を root module 側の明示 harness にした。テストは compiler binary を temp に build し、次を行う。

1. `gom info -o - examples/module-layout/textkit` の stdout が committed `textkit.gomi` と一致する
2. `gom build -o <temp> examples/module-layout/textkit` の generated `textkit.go` が committed artifact と一致する
3. Gom consumer を `gom run main.gom` で実行し、`hello-gom-modules` を確認する
4. handwritten Go consumerで `go test ./...` を実行する
5. library module 自身で `go test ./...` を実行する

generated `//line` path は compiler へ渡した input path spelling を反映する。absolute path と relative path で同じ source から別テキストになりうるため、freshness 判定は README に書いた repository-root からの relative path command に固定した。これは module layout example の検証手順として明示する範囲とし、この lane では compiler 側の canonicalization を変更しない。

## 検証

- `gom fmt -check examples/module-layout/textkit/textkit.gom examples/module-layout/textkit/textkit.gomi examples/module-layout/gom-app/main.gom` pass
- `go test ./examples/module-layout` pass
- `(cd examples/module-layout/gom-app && gom run main.gom)` → `hello-gom-modules`
- `(cd examples/module-layout/go-app && go test ./...)` pass
- `(cd examples/module-layout/go-app && go run .)` → `hello-go-modules`
- `(cd examples/module-layout/textkit && go test ./...)` pass

## 残件

- Unicode 正規化や本格的な slug 規則は題材外。`normalize` は ASCII 中心の最小 shim
- 実際の公開手順（tag、module proxy、repo 外 publish）は example の説明に留め、検証しない
