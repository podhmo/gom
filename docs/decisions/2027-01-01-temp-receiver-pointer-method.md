# temporary receiverのpointer method callをW0503で警告する

- 状態: 採用（wave117 lane C prototype、[検証](../sketch/2027-01-01-wave117-lane-c-temp-receiver-verify.md)）
- 日付: 2027-01-01

## Context

Goでは`counter.New().Inc()`のようなnon-addressable receiverへのpointer method callはcompile errorである。Gomではloweringがreceiverをaddressable temporaryへ置くため、生成Goはcompileでき、`Inc`はそのtemporaryだけをmutateする。`Unit`を返すmutatorでは結果もreceiverも残らず、呼び出しが事実上no-opになりうる。

従来の`internal/goimport/method.go` commentはこの形がgenerated Go compile errorになるknown gapだと説明していたが、実際にはtemporary化によって静かに通る。値意味論を持つ言語から見ると踏みやすい一方、Go interopのmethod callは副作用を持ちうるため、signatureだけではreceiver mutationを意図した呼び出しか、logging等の別副作用を目的にした呼び出しかを判定できない。

## Decision

現行のtemporary receiver semanticsを維持しつつ、危険形を新しいlint W0503で警告する。

- Go methodのdeclared receiverが`*T`で、receiverのGom型が`Ptr T`ではないこと
- method callの結果型が`Unit`であること
- receiver expressionがtemporaryであること

この3つが揃った直接method callを警告する。temporaryの判定はsource expression上の所有形で行う。直接のvariable、package-level value member、およびそれらをrootとするfield chainはcall後も観測できるreceiverとみなす。factory call、conversion、control-flow expressionの結果、およびtemporary root経由のfieldはtemporaryとみなす。plain type ascriptionは内側へ透過する。

警告文は「methodがreceiverをmutateするならmutationは捨てられる」というconditional形にする。signatureから実際のmutation有無は分からず、`Unit` resultでもI/Oやloggingのようなreceiver外副作用はありうるためerrorにはしない。

`Ptr T` receiverは共有pointeeを既に表すので対象外とする。非`Unit` resultも対象外とする。resultがmutation後の状態を使って計算されうるからである。これはW0501と同じく、copy mutationの疑いを狭い形へ寄せるheuristic lintである。

## 却下した案

- **Goと同じくrejectする**: Goのaddressability規則をGomのexpression languageへそのまま移す必要があり、`if`/`match`/conversion/pipelineの結果をどこまでaddressableとみなすかに新しい意味論が増える。またreceiver外副作用だけを目的にしたmethodまで排除する。interop警告として既に成立しているW0501型のheuristicのほうが小さい。
- **temporary copy semanticsを仕様化するだけ**: 生成意味は正確に書けるが、`counter.New ().Inc ()`は依然として正しく見える。利用者が踏むのは仕様を知らない形なので、文書だけでは足りない。
- **全てのpointer method temporary callを警告する**: 非`Unit` resultはmutation後のreceiverを観測して計算されうる。`Ptr T`はpointee共有を明示している。どちらもnoiseが大きいので対象外とする。

## Consequences

- `counter.New ().Inc ()`はcompileできるがW0503になる。意図したmutationなら`let c = counter.New (); c.Inc ()`と書く
- bound variable、package variable、およびそれらをrootとするfield chainは警告しない
- `counter.New ().IncResult ()`のような非`Unit` resultは警告しない
- method value化やaliasingを経た間接callはこのlintの対象外である
- このdecisionはtemporary receiverに限る。bound valueに対するpointer method mutation全体のvalue semantics、1-field record representation、cross-package method surfaceには適用しない
