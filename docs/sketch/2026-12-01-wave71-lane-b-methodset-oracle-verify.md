# wave71 lane B instantiated named Go method-set oracle 検証

## 結論

現在の公開面で到達可能な type-test false negative は 0 件。generic named type および instantiated generic type は `goimport` の public type mapping で hidden になるため、valid なユーザープログラムは `types.Go.Args` を持つ型名を import できない。

ただし `types.Go.Args` は内部表現として存在し、将来 generic named type を admitted した時点で同じ false negative が顕在化する。そのため oracle には `go/types` instantiation を実装した。

## 残量の測り方

- `internal/goimport/mapping.go` の `namedType` は `TypeParams` / `TypeArgs` を持つ named typeを hidden reason付きで拒否する
- extern override は関数メンバーだけで型名を admitted にできない
- したがって type-test targetに instantiated named Go typeを書く公開経路はなく、`testdata/spec` の red fixture は作れない

このため検証は spec fixture ではなく loader/checker unit testで行った。公開 admission を広げる laneがあれば、その時点で spec fixture を必須にする。

## 実装

- generic named typeの `Named.Origin()` を named tableへ登録（公開写像は拒否したまま）
- `boundaryType` で type argumentsを全て reconstructできた instantiated named typeを `types.Instantiate` する
- `GoInterfaceAssignable` tri-state oracleを追加し、unmappable/invalid instantiationを反証と区別する
- type-test は opaque targetのみ tri-state verdictを使い、undecidedは従来どおり possibleに残す
- instantiationには loader-localな `types.Context` を使い、go/typesが dedupeできる同一instanceの再利用を許す

## 性能確認

lane Bは `go/types` への依存を新規追加しない。`import go` loaderは既に `go list -export` + `go/importer` + `go/types` を使っている。`types.Instantiate` は decoded type object上の in-memory操作であり、`go list` / package compile / source typecheckingを追加で起動しない。cold build cache時の dependency compile costは既存の import loading経路にあり、この laneでは変わらない。

## 検証ケース

`internal/goimport/boundary_test.go`:

- `GenericBox[T]` が `Width() int64` を持ち、`GenericBox[Int]` が `Widther` を implementする decided positive
- methodを持たない `GenericPlain[Int]` が decided negative
- Go boundaryに写像できない tuple type argumentが undecided

`internal/check/check_go_test.go`:

- decided non-assignable は impossible
- decided assignable は possible
- undecided は possible

## checks

- `gofmt -l .`: 空
- `git diff --check`: pass
- `go vet ./...`: pass
- `go test ./...`: pass
- `sh scripts/check-sumtype.sh`: pass
- `sh scripts/check-staticcheck.sh`: pass
