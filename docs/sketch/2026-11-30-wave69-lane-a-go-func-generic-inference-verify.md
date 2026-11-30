# wave69 lane A: generic `Go.FuncN` parameter inference の検証

- 日付: 2026-11-30
- lane: A（generic `Go.FuncN` parameter 内 type argument inference を直す）
- prompts: [2026-11-30-wave69-prompts.md](2026-11-30-wave69-prompts.md)
- 入力: [wave68 lane F verification](2026-11-30-wave68-lane-f-panic-adapter-verify.md)、[panic capture boundary adapter decision](../decisions/2026-11-30-panic-capture-boundary-adapter.md)

## 実施

- fixture を先に追加し、`ProtectResult[T](func() (T, error)) (T, error)` へ `Go.func0` の `Result Int GoError` thunkを渡す positive case が現行どおり `type mismatch: Go.func0 produces Go.Func0 Int GoError, expected Go.Func0 ?1 GoError` で落ちることを確認した（red）
- `Go.funcN` の produced-vs-expected raw-view 判定を純粋な一致判定から unification に変え、expected `Go.FuncN` 内の未解決 meta を produced raw view へ bind するようにした
- raw-view 互換規則（`int`/`int64`、`uint`/`uint64`、`List`/`Go.Slice`）はコールバック自身のパラメータ・結果位置に限って適用し、型 constructor 内側は invariant に比較する。不一致時の E0401 形状も維持した
- spec §8.8 に expected 側の generic type argument meta が produced raw view から bind されることを明記
- `gom-agent-guide` の go-interop 参照から「type variables inside a `Go.FuncN` parameter are not inferred」という現行制限の記述を更新し、shape-matched `Result _ GoError` adapter は推論されるが arbitrary `Result` thunk の適応は広がらないことを明示
- positive fixture `ok_go_func_generic_inference`、negative fixture `E0401_go_func_generic_conflict` を追加。negative は 1 つ目の callback が bind した type argument と 2 つ目の produced raw view が食い違うことを確認する
- review finding に対応し、negative fixture `E0401_go_func_generic_nested_width` を追加。`func(int64,...)` と `func(int,...)` のようにネストした func 型内部の幅違いを raw-view 互換と誤認し、`gom check` 後の lowering が E0901 で止まる入力が check 段階の E0401 になることを確認した
- あわせて positive fixture `ok_go_func_nested_width64` を追加。`Int`/`Int64`・`Uint`/`Uint64` は幅変換ではなく同じ emitted type の別綴りなので、container 内側の invariant 比較でも一致することを確認した。lowering の List/slice copy 判定も同じ representation equality を見るようにし、片側だけ `Int64` と綴る入力が E0901 にならないことを確認した。file-local `type Int` / `type Uint` が builtin を shadow している場合は nominal type なので representation equality から外し、negative fixture `E0401_go_func_shadowed_width64` で E0401 を確認した。lowering 側の比較は constructor argument へ再帰し、`List (Ptr Int)` と `Go.Slice (Ptr Int64)` のようにネストした幅綴り差でも copy conversion を選ぶことを positive fixture で確認した
- golden `go_generics` に generated-code witness を追加し、`goiface.ProtectResult[int64]` が emit されることを確認

## 検証

```sh
go test ./internal/build -run 'TestSpec/(ok_go_func_generic_inference|E0401_go_func_generic_conflict|E0401_go_func_generic_nested_width|ok_go_func_nested_width64|E0401_go_func_shadowed_width64)$' -count=1
go test ./internal/check ./internal/build -count=1
go test ./internal/build -run 'Test(Spec|Golden)' -count=1
gofmt -l .
go vet ./...
go test ./...
sh scripts/check-sumtype.sh
```

すべて pass（`gofmt -l .` は空）。

## 残件

- lane F decision どおり、`Result X DomainError` を raw Go func signature に直接通す arbitrary thunk adaptation は開かない。domain error の写像は project-local adapter に残る
- 今回の修正は `Go.funcN` conversion の produced type と expected `Go.FuncN` が比較できる shape に限る。`Go.funcN` 自体が raw view を作れない Gom-only type は従来どおり E0510
- generic `(T, error)` の `T` が interface に instantiate されると `(I,error)` payload の `Option` 写像が失われる論点は lane A review で発見し、設計判断を要するため未解消のまま implementation-gaps へ登録した
