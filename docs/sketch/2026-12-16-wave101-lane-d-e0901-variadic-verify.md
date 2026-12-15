# wave101 lane D verification — variadic defined function typeのE0901/E0516

- 日付: 2026-12-16
- lane: [wave101 prompts](2026-12-15-wave101-prompts.md) D
- 対象: variadic defined function type変換失敗のE0901を利用者向けE0516へ改善する

## red-first

[gom#668](https://github.com/podhmo/gom/issues/668) と同じ形を `testdata/goiface` の小さいAPIへ写した。

- `WithHTTPClient` は raw func type `func(*Client)` を返す
- `NewClient` は variadic parameter `opts ...ClientOptionsFunc` を取る
- Gom側は `let opt = WithHTTPClient client` のあと `NewClient opt` を呼ぶ

`testdata/spec/E0516_variadic_defined_func.gom` を先に追加し、実装前は次のcore validator由来の診断を確認した。

```json
{"code":"E0901","message":"core invariant violation: invalid conversion kind 0","data":{"node":"Conv"}}
```

## 実装

- `convGoArg` が raw `Go.FuncN` → defined function type handle の zero-kind conversionを作る前に検出し、Core validatorへ落とさず利用者向けE0516を出す。E0901はcompiler-internal invariantとして残す（fuzz harnessも利用者向けE0901を禁止している）
- message は actual/expected typeと `Go.conv <value> : <defined function type>` のworkaroundを示す
- structured data は `actual_type` / `expected_type` だけに限定する
- Go typeはimport pathではなく、そのfileのimport名でrenderする（例: `goiface.ClientOptionsFunc`）。type identity自体は変えない
- `ok_go_variadic_defined_func_conv.gom` で `Go.conv` workaroundが通ることをpinした
- E0516 explanationに known contract gap、workaround、implicit conversionがopen questionであること、`actual_type`/`expected_type` dataを追加した

## 検証

```sh
go test ./internal/build -run 'TestSpec/E0516_variadic_defined_func' -count=1
go test ./internal/build -run 'TestSpec/ok_go_variadic_defined_func_conv' -count=1
go test ./internal/diag -run TestErrorCodesDocInSync -count=1
```

改善後のmessage:

```text
implicit use of Go.Func1 (Ptr goiface.Client) as defined function type goiface.ClientOptionsFunc is not supported yet; use `Go.conv <value> : goiface.ClientOptionsFunc`
```

CLI manual verification（scratch module + local replace）:

- `gom check main.gom`: exit 0、summary ok
- 未変換の `gom build main.gom`: exit 1、E0516 inline diagnosticにactual/expected typeとworkaroundが出る
- `Go.conv` workaround後の `gom build main.gom`: exit 0
- 生成された `main.go` に `goiface.ClientOptionsFunc(tmp1)` が出て、`go build ./...` も通る

## 残件・scope外

- variadic parameterでのimplicit conversion自体はopen questionのまま。このlaneでは受理せず、現行の失敗を分かりやすくしただけ
- `Go.conv` workaroundを案内する恒久的なGo boundary docsは当初lane F側の対象としたが、lane H/reviewを受けて修正候補の暫定docs化は見送り、実装後に残る制約だけをdocs化する方針へ変わった
- expected typeをimportしていないfileでは full import path表示にfallbackし得る。利用者がconversionを書くにはそのpackageをimportする必要がある
