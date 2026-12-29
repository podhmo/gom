# W0501へcallee側slice non-mutating contractを入れる

- 状態: 採用（wave108 lane D prototype、[検証](../sketch/2026-12-29-wave108-lane-d-w0501-contract-verify.md)）
- 日付: 2026-12-29

## 文脈

W0501は、`Unit` resultのGo呼び出しへcopied `List`が渡るとき、「calleeがsliceをin-place mutationするつもりならGom側へ効果が戻らない」ことを警告するheuristicである。signatureだけではmutation契約を判別できないため、sliceを保存するだけのsetterではfalse positiveになる。gom#743のmygo bridgeでも`ItemListSignal.Set(items []*Item)`がこの形で、callerごとの`//gom:allow W0501`で抑えていた。

## 決定

Go関数・methodのdoc commentに付けるcallee側directiveを導入する。

```go
// Set stores items without mutating the backing array.
//
//gom:slice-nonmutating items
func (s *Store) Set(items []int64)
```

- `//gom:slice-nonmutating <param>...`は、指定したparameterをcalleeがin-place mutationしないことを表明する。効果が出るのはcopied sliceが渡るparameter位置だけであり、読むことやbacking arrayをそのまま保持することはmutationではない
- parameterはGo source上の名前で指定する。receiverは数えない。複数parameterを空白区切りで並べられる。parameter renameは名前解決できなくなるだけでfail-closedに警告へ戻る。index指定は採用しない：parameter順の編集で別parameterへ契約が静かに移るのを避けるためである
- W0501はcopied slice argumentがそのparameter位置へ渡るときだけ警告を出さない。他のparameter、copyされない`Go.Slice`、warning以外の型検査、生成コード、boundary copyそのものには影響しない
- unknown parameter、malformed directive、無名parameter、declarationへ付着していないcommentは無視する。誤記で警告が消える方向にはせず、従来どおりW0501が残る
- directiveはcallee作者による未検証の契約であり、compilerは実装を解析して証明しない。誤った宣言はそのcalleeの警告を隠し得るが、W0501はもともとheuristicなので、opt-in contractをheuristic precisionの入力として扱う
- third-party packageを編集できない場合、calleeが実際にcopyをmutateすることが意図である場合、contractを置けない場合は、従来どおりcaller側`//gom:allow W0501`を使う

`.gomi`側directiveは今回入れない。直接`import go`するGo packageには`.gomi`がなく、`.gomi`だけの契約では今回観測されたGo bridge calleeを解決できない。Gom extern interface側にも同じ契約を置く設計はあり得るが、metadataの伝播と`gom info`再生成ルールが増えるため、consumer evidenceがない現時点ではscope外とする。

## 実装メモ

export dataはdoc commentを保持しないため、`go list -export`が返すpackage source dirからdirective付きfileだけをparseする。選択済みbuild fileだけを対象とし、functionは`Func`、methodは`Recv.Method`をkeyにして、loaded signatureのparameter列へindexを写像する。checkerはalignedなcontractを`resolve.Symbol`から読むだけで、Go ASTやsource位置へ依存しない。

## 却下案

- **現行caller抑制を正とする**: 小さい利用では足りるが、calleeが持つ契約知識をcallerごとへ複写する。同じsetterを使うcallerが増えるほどfalse positiveと抑制コメントが増える
- **callee全体をnon-mutatingと宣言する**: slice以外のmutationやreceiverの状態更新まで意味が広がり、W0501 precisionのscopeを超える
- **indexで指定する**: `.gomi`既存directiveとの類似はあるが、Go sourceではparameter名が使える。indexは順序編集で誤ったparameterへ契約が移るためunsafeである
- **ownership transferを一般契約化する**: copy後の所有権は非mutating保存だけでなく「copyをmutateしてよい」場合も含む。後者はW0501が指摘する状況をcallerが意図しているだけで、calleeがmutationしない契約とは別なので今回分けない

## 適用範囲

W0501 precisionだけに適用する。boundary mutation contract一般、escape/taint解析、slice copy最適化、`.gomi` directive、third-party API向けのcaller側宣言には適用しない。interface method宣言へのcontract継承も入れない：dynamic dispatch先の実装が契約を守るかはsignatureだけでは分からず、interface契約と実装契約の優先順位は別設計が必要である。
