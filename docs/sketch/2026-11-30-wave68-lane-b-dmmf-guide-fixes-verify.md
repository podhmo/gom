# wave68 lane B: DMMF-1 guide/spec 修正の検証

- 日付: 2026-11-30
- lane: B（DMMF-1 で見つかった guide/spec の事実誤認と発見可能性を直す）
- prompts: [2026-11-30-wave68-prompts.md](2026-11-30-wave68-prompts.md)
- 入力: [DMMF-1 実験記録](2026-11-30-dmmf-1-ordertaking-experiment.md)、[implementation-gaps](../implementation-gaps.md)

## 実施

- `gom-agent-guide` の generated-Go 説明を修正し、top-level `fn` の saturated call は flat direct Go call、curried adapter は値使用点で materialize されることを明示
- 同じ guide の Newlines 節へ declaration 側の規則を追加: `fn` シグネチャは parameter group 間で改行不可、複数行 record type は closing `}` 前に trailing comma
- record literal の型名前置形（`ValidatedOrder { ... }`）をメイン guide の core facts に露出
- `interface-files.md` に、unlisted `fn`/value と違って unlisted type は現在 exported Go 名で出ること、`.gomi` privacy は Go-side type sealing ではないことを明記
- `language-fundamentals.md` に 1-field record の defined-type emit では JSON struct tag が効かないことを明記
- `go-interop.md` に `Go.funcN` の Result-thunk 制限、generic Go func parameter 内 type variable の非推論、domain error を跨ぐ adapter は薄い `@extern` backing に寄せること、`Unit` パラメータが Go の `struct{}` パラメータへ出ることを明記
- `@method` の記述に、interface underlying を持つ 1-field record receiver は `gom check` 通過後に `go build` で失敗し得る現行 drift を警告として追加
- `idiomatic-gom/references/go-boundary.md` に同じ `@method` 注意と、abstract `.gomi` type が Go-side sealing を完全には提供しない境界を反映

## 検証

```sh
go test ./skills
git diff --check
```

どちらも pass。compiler 実装、spec、生成コードの変更はなし。

## 残件

- `Go.funcN` thunk 適応・generic `Go.Func0 ?1` 非推論・panic capture adapter の言語/工具側対応は lane F の調査対象。lane B は現行制限と workaround の文書化に留めた
- interface underlying を持つ 1-field record receiver の `@method` drift は warning 追加のみ。check 段階で弾くかは未実装
- `.gomi` 未記載 type / abstract sum variant の Go-side sealing は spec/implementation gap として残る
- 型名前置 literal は guide に露出したが、`gom explain` / toolchain からの発見可能性自体は未実装
