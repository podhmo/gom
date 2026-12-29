# export data version mismatchをE0203診断へ変換する

- 状態: 採用（wave107 lane L実装、[検証](../sketch/2026-12-29-wave107-lane-l-export-data-diag-verify.md)）
- 日付: 2026-12-29

## 文脈

`import go` は Go toolchainのexport dataを`go/importer`経由で読む。依存のexport dataを生成したGo toolchainが、gom binary自体をbuildしたGo toolchainより新しい場合、`internal/pkgbits`は`cannot decode "<package>", export data version N is greater than maximum supported version M`というerror値でpanicする。gom#743のmygo consumerでは、このpanicがcompiler内部bugのように見え、必要なtoolchain更新や`GOTOOLCHAIN`指定という次の行動が利用者へ伝わらなかった。

この失敗はconsumer側のtoolchain組合せの問題であり、`go list`失敗一般やcorrupt export dataとは違う。一方、`go/importer`のpanicを広くrecoverすると、decoderやcompiler内部bugまで通常のimport失敗に見せてしまう。

## 決定

`internal/goimport`の`types.Importer`呼び出し境界で、export data version mismatchだけを`resolve.ImportResolutionError`へ変換する。分類は既存のE0203 import resolution failureのclassとして`export_data_version_mismatch`を使い、新しいerror codeは増やさない。

recover対象は、quoted package名と2つの数値versionを持つ次のexact shapeだけである。

```text
cannot decode "<package>", export data version N is greater than maximum supported version M
```

`next_action`には、まずimport側moduleで`go env GOVERSION`を読んで得たproducing toolchain以上でbuildされたgom binaryを使うことを示す。compilerのGo versionがrelease形で分かる場合は、moduleがそのtoolchainを許すなら`GOTOOLCHAIN=<compiler Go version>`を指定して再実行する代替も示す。`underlying_error`には元のdecoder panic textを残し、module contextは既存のimport failureと同じ規則で埋める。

対象外のpanic、数字やquoted package名を欠く類似message、export data version mismatch以外のdecode失敗はrecoverせず、元のpanic値でrepanicする。root importではなく依存package名がpanic messageに入っていても、exact version mismatch shapeであれば同じ診断へ変換する。

## 理由

export data version mismatchはcompiler内部bugではなく、利用者がtoolchainを選び直せる環境問題である。E0203は既に`import go`のmodule/package解決失敗をclass付きで返す場所なので、利用者は同じ診断面から`class`と`next_action`を読める。exact shapeだけへ限定すれば、gcimporter内部の未知bugをrecoverで隠す範囲を最小に保てる。

`GOTOOLCHAIN`の自動切替はcompilerがmodule build方針を黙って変えるため行わない。`go env GOVERSION`は診断の説明だけに使い、失敗してもfallback文面へ下げる。

## 適用範囲

このdecisionはexport data version mismatchだけに適用する。`go list -export`の非ゼロ終了一般、missing module/go.sum、corrupt export data、Go toolchainの自動切替、compiler内部bugのpanic処理は変更しない。

## 却下した形

- **新しいerror codeを割り当てる**: import解決失敗の種別であって独立した言語診断ではない。既存E0203の`class`と`data`で十分であり、codeを増やすとconsumer側の分岐だけが増える。
- **`cannot decode`をprefixだけでrecoverする**: corrupt export dataやdecoder内部bugまでuser actionableなversion mismatchに見せる可能性がある。
- **importer panicをすべてrecoverする**: compiler/decoder bugを通常のimport失敗として隠す。
- **`GOTOOLCHAIN`をcompiler側で自動設定する**: moduleが要求するtoolchainと衝突する場合があり、build環境の黙った変更になる。診断へ選択肢として示すに留める。
