# W0503をmethod value / alias経由callへ広げる

- 状態: 採用（wave118 lane C prototype、[検証](../sketch/2027-01-01-wave118-lane-c-w0503-indirect-verify.md)）
- 日付: 2027-01-01
- Supersedes: [temp-receiver-pointer-method](2027-01-01-temp-receiver-pointer-method.md) のうち「method value化やaliasingを経た間接callはこのlintの対象外」というcoverage制限

## Context

W0503は、Unit-resultのpointer receiver methodを`Ptr`でないtemporary receiverへ呼ぶ形を警告する。direct callではfactory callやtemporary root経由fieldを検出できるが、`let inc = counter.New ().Inc; inc ()`ではreceiverがmethod valueへcaptureされ、呼び出し側は普通の変数`inc`に見える。従来のlintは`Apply.Fn`がmethod selection自身であるdirect callだけを見ていたため、この間接callを警告しなかった。

Goのmethod valueはselection時にreceiverをcaptureする。temporary receiverから作られたmethod valueでは、後で何度callしても外から観測できるreceiverへmutationは届かない。つまり問題の本体はcallの構文形ではなく、temporary receiver captureとUnit-result pointer methodの組合せである。W0501系のlintには`let mk = Chan.make`のようなwhole-symbol alias追跡が既にあり、同じ水準の静的追跡でcoverできる。

一方で、method valueがparameterやcallback、data structureを経由すると追跡は急速に不可能になる。signatureだけでは実際にreceiver mutationを行うかも分からず、Unit resultでも外部副作用だけを目的にしたmethodはある。coverageを広げすぎるとheuristic lintのfalse positive / false negativeの説明が難しくなる。

## Decision

W0503を、temporary receiverから作られたmethod valueのwhole-symbol alias経由callへ広げる。

- direct call `temporary.M(args)`は従来どおり警告する
- `let inc = temporary.M`で作られたmethod valueを、`let again = inc`のようなwhole-symbol alias chain経由でcallし、そのapplicationの結果が`Unit`なら警告する。alias追跡はW0501系と同じく、単純な変数束縛だけを対象とする
- method valueのreceiverはselection時にcaptureされるため、warning位置はcallではなく元のreceiver expressionとする。同一method valueへの繰り返しcallは同じcaptureの問題なので、lintは1回だけ報告する
- receiverがbound variable、package-level value member、またはそれらをrootとするfield chainなら従来どおり警告しない。`Ptr T` receiverと非`Unit` resultも対象外のままとする
- method valueをparameter、callback、record / tuple / closure captureなどへ渡した先でのcallは追跡しない。whole-symbol alias chainだけをcoverする
- method valueを作っただけでcallしない形は警告しない。W0503はcaptureの存在ではなく、Unit-result methodの実行によってreceiver mutationが捨てられる疑いを報告するlintとする

## 却下した案

- **direct call限定を維持する**: 利用者がmethod valueへ分けただけで同じ危険形が警告を抜ける。method value化は複雑なcontrol flowではなく、Go interopでは普通の refactoring なので、direct限定のままだとlintの信頼性が低い。
- **method value formationで警告する**: `let inc = temporary.Inc`を作っただけでcallしない場合にも警告が出る。callbackやparameter経由を含めてすべてcoverできる一方、実行されない値へのfalse positiveが増え、W0503の「callでmutationが捨てられる」という意味が薄れる。
- **method valueのデータフローを一般に追跡する**: parameter、callback、aggregate、closure captureをまたぐ解析が必要で、lintのcostとfalse positive説明が大きくなる。W0501系のwhole-symbol alias追跡と同じ境界が、現行lint群と整合する。

## Consequences

- `let inc = counter.New ().Inc; inc ()`とそのalias chainはW0503になる。同じ`inc`を複数回呼んでも警告は1件である
- `let c = counter.New (); let inc = c.Inc; inc ()`は警告しない。receiverは`c`を通じて観測できる
- `counter.New ().IncResult`のような非`Unit` method valueは警告しない
- callbackやparameter経由でmethod valueを渡す形は依然として検出できない。これはlintのknown limitationであり、direct callへ戻す必要はない
- signatureから実際のreceiver mutationは分からないため、外部副作用だけを目的にしたUnit-result methodでは従来どおりfalse positiveになりうる。warningなのでcompileは妨げない
