# W0501 contract伝播をdirect implementation scopeに固定する

- 状態: 採用（wave112 lane C、[検証](../sketch/2026-12-30-wave112-lane-c-w0501-propagation-verify.md)）
- 日付: 2026-12-30

## 文脈

wave108 lane Dでは、direct Go関数・method implementationのdoc commentにある`//gom:slice-nonmutating <param>...`だけをW0501 precisionへ使うことにした。wave110 lane Bでは、その読み取り対象をcompileで選択されたGo fileへ限定した。残っていた問いは、同じ契約を`.gomi`やGo interface method宣言へ広げるかである。

## 決定

W0501 contractの適用範囲をdirect Go implementationへ固定する。

1. `.gomi`へ`slice-nonmutating` directiveを追加しない
2. Go interface method宣言のdoc commentにあるdirectiveをW0501 suppressionへ使わない
3. implementation contractとinterface contractの優先順位は設けない。W0501が見るのは静的に選ばれたconcrete Go関数・method implementationのcontractだけである
4. `gom info` regenerationのcarry、migration metadata比較、`.gomi` canonical formは導入しない。Go source上のparameter名指定だけがcanonical formであり続ける

### `.gomi`へ置かない理由

現在のW0501は`extern go`または`import go`経由で直接見えるGo calleeへ限定されている。普通のGom memberや`@extern fn` backed memberの呼び出しは、このlintのwarning対象ではない。したがって`.gomi`へnon-mutating contractを置いても、抑制すべきwarningが存在せず、directiveはdead surfaceになる。

このdirectiveを意味あるものにするには、先にW0501をGom ABIの呼び出し全体または`@extern fn` backed memberへ広げる必要がある。しかしそれはwarning coverageの再設計であり、imported `.gomi`からはimplementation本体が見えないため、broadなfalse positiveかmutation/escape解析を必要とする。W0501 precisionへ閉じたlane Cのscopeを超える。`@extern fn` backed setterについてのconsumer evidenceもまだない。

将来この需要が観測された場合は、先に「どのGom calleeをW0501対象にするか」をdecisionし、そのうえでpositional indexを使うcanonical form、signature不変時のcarry、migration比較を設計する。

### interface method宣言へ置かない理由

interface method宣言のcontractは、実装が満たすべき要件ではあっても、dynamic dispatchで選ばれる実装がin-place mutationしない証拠ではない。interface型を経由する呼び出しでは、compilerは選択されるimplementationを知らない。したがってinterface contractだけでwarningを消すと、contractを持たない実装のwarningまで消える。

implementation側contractも未検証の申告だが、少なくとも実際のcallee所有者がそのimplementationについて書いた申告である。interface contractは要件の宣言で、implementation側の事実申告ではない。この差をW0501では区別する。

そのためinterface経由呼び出しは、interface method宣言へdirectiveがあっても従来どおりwarningを出す。concrete receiverが静的に見えるdirect method callでは、従来どおりそのimplementationのcontractを使う。interface経由でもcallerが非mutationを知っている場合は、caller側`//gom:allow W0501`を使う。

## 却下案

- **interface contractを信頼する**: interface作者の要件は強いが、dynamic dispatch先の実装事実ではない。W0501はfalse positiveを減らす一方、mutation漏れを隠す方向へは進めない
- **interfaceとimplementationの両方を要求する**: interface経由呼び出しではimplementationを静的に一意決定できず、Go由来の値や外部実装まで検査できない。部分 enforcementは所有権境界の見通しを悪くする
- **`.gomi` directiveだけ先に置く**: 現行W0501対象外のmemberへ効かないdead metadataになる。warning coverage拡張と分離できない
- **全Gom calleeへW0501を広げる**: 普通のGom関数へ大きなfalse positiveを出すか、scope外のmutation/escape解析を要求する

## 影響

既存のGo implementation directiveの意味は変えない。`//gom:slice-nonmutating`は`.go`のconcrete function/method implementation doc commentにだけ置く。spec fixtureではinterface method宣言のdirectiveがwarningを消さないことを固定する。
