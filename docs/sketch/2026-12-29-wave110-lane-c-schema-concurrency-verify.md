# wave110 lane C: schema concept category enum検証

- 日付: 2026-12-29
- lane: wave110 lane C（`gom schema` concept category enumの`concurrency`欠落）

## 採用案

`gom schema`が出力するconcept objectの`category` enumへ`concurrency`を追加する。spec 12.3のcontrolled vocabularyと実際のconcept catalogはすでに`concurrency`を含むため、schema側だけを合わせる。schema additive changeであり、message schema versionは変えない。

## red-first

`TestSchemaConceptCategoryEnum`を先に追加し、catalogが実際にemitする全categoryをschema enumが受理することを固定した。implementation前は次のとおりredだった。

```console
schema category enum does not admit "concurrency" emitted by concept concurrency-primitives
```

implementation後は同じtestがgreenになった。

## 検証

```console
go test ./internal/diag -run 'TestSchemaConceptCategoryEnum|TestSchema' -count=1
```

結果: pass。最終確認は`gofmt -l .`出力なし、`go vet ./...`、`go test ./...` pass。
