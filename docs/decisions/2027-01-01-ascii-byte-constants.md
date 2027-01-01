# ASCII/control byte constantsを`ascii` stdlib moduleへ置く

- 状態: 採用（wave120 lane C prototype、[検証](../sketch/2027-01-01-wave120-lane-c-ascii-byte-constants-verify.md)）
- 日付: 2027-01-01

## 文脈

raw terminal inputやbinary formatでは、Enter、Backspace、Ctrl-C、tabwriterのpadding byteのようなASCII/control byteを頻繁に扱う。現行の`Byte`仕様ではリテラル・ordering・arithmeticを持たないため、利用者は`str.get 0 "\r"`から`Option Byte`をunwrapするか、`Go.conv 13 : Byte`のような数値変換を書く必要がある。前者は定数として重く、後者はcontrol codeの意図が数値のまま残る。

wave120 lane Cのscopeは`Byte`意味論を変えないhelper追加だけである。byte literal、ordering、arithmetic、integer promotionは入れない。

## 決定

import可能なstdlib短名`ascii`を追加し、ASCII/control byte constantsを`Byte`型の`let`として提供する。

1. canonical package pathは`github.com/podhmo/gom/stdlib/ascii`とし、`import "ascii"`で参照できるようにする。
2. 収録範囲はC0 control codes（0–31）、`space`（32）、`delete`（127）とする。`space`以外のprintable ASCII文字の定数は持たない。
3. 名前はASCIIのcontrol nameをsnake_caseにしたcanonical名とする。例: `end_of_text`（ETX、Ctrl-Cでよく現れる）、`backspace`（BS）、`carriage_return`（CR）、`line_feed`（LF）、`escape`（ESC）、`delete`（DEL）。
4. terminal key名のaliasは持たない。Enterはterminal / protocolによって`carriage_return`または`line_feed`、Backspace keyは`backspace`または`delete`になり得るため、`enter`や`terminal_backspace`のような意味aliasで一意に決めない。
5. 実装内部では既存の`Go.conv <integer> : Byte`を使ってよいが、利用者へ公開するのは名前付き`Byte`値だけである。`Byte`のliteral、ordering、arithmetic、integer promotionは追加しない。

## 理由

ASCII control codeは有限な標準集合なので、full coverageを1つのmoduleへ置くと部分的な選択基準や後発の重複追加を避けられる。`ascii`という専用module名は、値が`String`ではなく`Byte`であることと、対象がASCII/control domainであることを同時に示す。

canonical ASCII名を使うのは、terminal keyの意味をcompilerが誤って固定しないためである。raw terminalでEnterがCRになることが多くても、protocolやmodeによってLFを使う。Backspace keyもASCII BSとDELの両方が広く使われる。`ascii.carriage_return`や`ascii.delete`は曖昧さを隠さず、doc commentが代表的なterminal用途を説明できる。

`space`だけはcontrol codeではないが、tabwriter padding byteという観測済み需要であり、ASCII whitespaceとして同じ小さい定数表に置く。他のprintable ASCII文字へ拡張するとbyte literalの代替surfaceになりやすいため入れない。

## 却下案

- **byte literalを追加する**: `Char`との境界、integer literalとの関係、binary dataの意味論を決める必要があり、lane Cのscope外
- **`Byte`のordering / arithmeticを追加する**: paddingやcontrol byte比較には便利だが、general integer化へ近づく。現行の`Byte` decisionを維持する
- **`str` moduleへ定数を追加する**: `str`はbyte-oriented string操作のmoduleで、ASCII byte constantsのownerではない。`str.carriage_return`は値が文字列に見える
- **`enter` / `terminal_backspace`のようなsemantic aliasを公開する**: EnterとBackspace keyのbyte写像は環境依存で一意ではない。canonical ASCII名だけにする
- **数値を受け取る`ascii.byte` conversion helperだけにする**: `Option` unwrapやpanic規則を決める必要があり、control codeの数値を読む問題を解消しない
- **compiler intrinsic / Go interop面にする**: これらはGo boundary固有の値ではなく、普通のGom stdlibデータで表現できる

## 影響

`import "ascii"`が新しいstdlib短名として使える。`gom list`は`ascii`を返し、`gom info ascii`は`.gomi`のread-only inspectionを表示する。生成Goでは`github.com/podhmo/gom/stdlib/ascii` packageのexported `Byte`値を参照する。既存の`Byte`型規則、`str` API、Go type mappingは変わらない。

## 検証観点

- `ascii.carriage_return` / `end_of_text` / `space` / `backspace` / `delete`が`Byte`としてtypecheckする
- `gom list`と`gom info ascii`が新moduleを認識する
- 生成Goの定数値がASCIIコードと一致する
- 外部moduleのconsumerが`import "ascii"`でcompileできる
- `Byte` literal、ordering、arithmeticは引き続き非対応である
