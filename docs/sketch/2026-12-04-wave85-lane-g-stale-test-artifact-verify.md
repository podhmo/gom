# wave85 lane G: `_test.gom` stale artifact cleanup検証

- 日付: 2026-12-04
- 対象: wave85 lane G
- 結論: gom-generated marker付きの旧layout artifactは `gom test` が削除する

## 実害の再現

`basic_test.gom` と、旧layoutを模した `basic_test_test.go` を置いた。旧fileにはgom generated markerと `TestKeeps` を持たせた。現行compilerは `basic_test.go` を生成するため、両方に同じ `TestKeeps` が出る。

実装前の `gom test` は次のGo errorで失敗した。

```text
TestKeeps redeclared in this block
./basic_test.gom:3[.../basic_test.go:12:6]: other declaration of TestKeeps
```

この出力は `.gom` 位置へ戻るものの、原因が旧compilerの `<base>_test_test.go` であることは読み取りにくい。

## 実装と確認

`gom test` が `_test.gom` sourceを処理するとき、自然な `<base>_test.go` に対応する旧layout path `<base>_test_test.go` を調べ、gom generated markerがある場合だけ削除するようにした。

`TestTestRemovesLegacyTestGomOutput` で次を確認した。

- 旧layout `basic_test_test.go` が削除される
- 現行layout `basic_test.go` が書かれる
- `gom test` がexit 0になる

既存の `TestTestStaleTestFileRemoved` も通し、markerのない手書きtest fileを消さない従来境界が変わっていないことを確認した。

## 判断

warningやcleanup候補の提示ではなく自動削除でよい。対象はcompiler-generated markerを持つ旧layout artifactだけで、保持する意味のあるユーザー内容ではない。markerのないfileには触れない。
