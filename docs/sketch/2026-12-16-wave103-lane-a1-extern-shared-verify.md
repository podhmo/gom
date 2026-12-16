# wave103 lane A1 verification — `extern go` overrideをpackage unitで共有する

- 日付: 2026-12-16
- lane: [wave103 prompts](2026-12-16-wave103-prompts.md) A1
- 対象: `extern go`で宣言したGo function signature viewを同じdirectory/package unitのsibling `.gom`でも使えるようにする（EXTERN-GO-SHARED-1、[gom#680](https://github.com/podhmo/gom/issues/680)）

## red-first

実装前にmulti-file spec fixture `ok_extern_go_sibling_view`を追加し、次を確認した。

```sh
go test ./internal/build -run 'TestSpec/ok_extern_go_sibling_view' -count=1
```

失敗内容はissue #680と同じく、sibling fileではoverrideが効かずraw Go signature由来の型になるE0401だった。

```text
type mismatch: expected Option (Ptr flag.Flag), got Ptr flag.Flag
```

## lane内で固定した点

[decision](../decisions/2026-12-16-extern-go-package-unit-scope.md)のとおり、同じGo packageの同じfunctionに対する重複overrideは、同じ綴りでもE0202のduplicate definitionとした。extern signature内の非修飾名はfile-local scopeで解決されるため、構文上の同値をもって意味上の同値とみなせないためである。

import alias自体はfile-localのままとし、共有するのはsignature viewだけとした。overrideを宣言したfileがそのGo packageをimportしない構成も許す。

## 実装

- `resolve.Files`のunitへ`extern go` override tableを移し、sibling fileのimport member tableへも同じentryをoverlayするようにした
- `import go`のalias bindingとloader cacheはfile-localのまま維持した
- spec fixtureを追加した:
  - `ok_extern_go_sibling_view`: `a.gom`のextern宣言だけで、`b.gom`側の`flag.Lookup`が`Option (Ptr flag.Flag)`として型付く
  - `E0202_extern_go_sibling_duplicate`: sibling fileで同じGo functionをoverrideすると2件目がE0202になる
- spec §8.4、designのcompilation unit説明、agent guideのextern節、open questions live/archive、TODOを同期した

## 検証

```sh
go test ./internal/build -run 'TestSpec/(ok_extern_go_sibling_view|E0202_extern_go_sibling_duplicate)' -count=1
go test ./internal/resolve ./internal/check ./internal/build -count=1
go test ./skills -count=1
gofmt -l .
go vet ./...
sh scripts/check-sumtype.sh
go test ./... -count=1
```

`gofmt -l .`は空、`go vet ./...`、sumtype check、repo全体の`go test ./... -count=1`は通過した。

## 残件・scope外

- package unitを越えてdependency側のextern overrideをimporting packageへ適用する仕組みは入れていない。overrideはそのGo packageを直接使うpackage内のview調整である
- `_test.gom`のoverride共有は通常のtest-only visibility規則に従う。production fileから参照すればtest-only診断になる
- type/var/const/method overrideやgeneric callee overrideは従来どおり対象外
