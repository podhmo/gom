# wave71 lane C stack error ergonomics 検証

## 結論

stdlib helper は足さず、project-local の handwritten Go shimも必須ではない。`extern go` の never-nil re-viewで十分なので、guide recipeへ留める。

## probe

外部 probe module（`/tmp/pkgerrors-probe`）で `github.com/pkg/errors v0.9.1` を requireし、次の declarationだけを置いた。

```gom
extern go "github.com/pkg/errors" {
  fn Errorf (format: String) (args: List Go.Any) -> GoError
}
```

`errors.Errorf("missing %s: %d", "gist", 42)` を呼ぶと compileでき、生成 Go は direct callと never-nil boundary checkを出力した。

```go
v := errors.Errorf("missing %s: %d", tmp1, tmp3)
if v == nil {
    panic("gom: errors.Errorf returned nil error — its binding declares a never-nil GoError result")
}
```

実行すると `%+v` 出力の先頭 frameが `main.main` + `/tmp/pkgerrors-probe/main.gom:11` だった。`//line` pragma経由で `.gom` 位置へ向く。handwritten Go shimは使っていない。

## 採用した recipe

guideに次を追加した。

- lone `error` constructorは defaultでは `Result Unit GoError` に見える
- 常にnon-nilなら `extern go` で `-> GoError` に re-viewする
- variadic declarationは `args: List Go.Any`、call側は普通の variadic syntax
- `@extern` shimは signature re-viewを超える adaptationのときだけ

## spec fixtureを追加しなかった理由

compiler ruleや診断は変更していない。externの lone-error admissionと variadic callは既存 spec fixtureがカバーする。新規 scopeは guide recipeと decisionだけなので、検証は実依存を使う probeで行った。

## 残件

genericな error wrapping ergonomics（`%w` や project独自 frameの第一級 helper）は今回の scope外。必要なら stack traceとは独立した課題として扱う。

## checks

- `gofmt -l .`: 空
- `git diff --check`: pass
- `go vet ./...`: pass
- `go test ./...`: pass
- `sh scripts/check-sumtype.sh`: pass
- `sh scripts/check-staticcheck.sh`: pass
