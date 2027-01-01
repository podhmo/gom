# 非先頭引数はlabel化し、pipeline dataは末尾positionalに残す

- 状態: 採用（idiomatic-gom規範。stdlib signature migrationは[2027-01-01 stdlib surface labels](2027-01-01-stdlib-surface-labels.md)で実施）
- 日付: 2026-12-31

## 文脈

Moonbitのリファクタリング規則には「free functionでは先頭引数だけをpositionalにし、非先頭引数をlabel化する」というものがある。メソッド化・constructor命名の話もあるが、Gomにはself method構文がなく、ここではメソッド化しない部分だけを移したい。

そのまま適用すると、Gomの既存stdlib規範であるdata-last pipelineと衝突する。たとえば`xs |> List.map f`は、`List.map`の最後のdata引数`xs`がpositionalだから埋められる。非先頭引数をすべてlabel化して`xs`までlabelにすると、pipelineの左辺はlabeled parameterを埋められない。

## 決定

新しく設計するfree functionとvariant constructorでは、次の形を既定とする。

1. 先頭引数はpositionalのままにする。ただし引数が同格で自然な先頭がない場合は、positionalを無理に作らず全部をlabel化する。
2. 2番目以降の、principal dataではない引数はlabel化する。
3. principal dataを取るpipeline向けAPIでは、そのdata引数を末尾positionalに残す。典型shapeは`fn f (first: A) (~option: Opt) (data: Data)`で、呼び出しは`data |> f first ~option: v`にする。
4. pipeline向けでない関数にはdata-last例外を適用しない。典型形は`fn f (first: A) (~second: B)`である。
5. variant constructorはfree functionと同じく、最初のpayloadだけpositionalにし、後続payloadはlabel化する。payload同士が同格で自然な先頭がない場合は、全部をlabel化する。同格の値が増える場合は、無理にpayloadを並べずrecord型も検討する。
6. 既存公開APIを機械的には変更しない。labelは関数型の一部なので、公開済みsignatureへの適用は個別のmigration decisionとconsumer影響を必要とする。

`str.slice lo hi s`を例にすると、規範形は`str.slice lo ~hi s`であり、`s |> str.slice 0 ~hi: 3`と書ける。`lo`は先頭引数なのでpositional、`hi`は非先頭かつdataではないのでlabel、dataの`s`は末尾positionalである。

## 理由

- 同じ型の引数が並ぶときの取り違えは、型検査だけでは防げない。labelは`lo` / `hi`、`from` / `to`、`acc` / `state`のような役目をcall siteへ出す。
- 先頭引数までlabel化すると、短い初期化や高階関数への適合が読みにくい。先頭だけをpositionalに残すと、関数の主題や大きな構造は短く保てる。
- data引数を末尾positionalに残すのは、Gomのpipeline中心の読み味を壊さないため。`|>`は`x |> f y`を`f y x`へ糖衣展開するだけなので、末尾parameterがlabelだと左辺をpositionalに埋められない。全部label化したAPIはpipelineに乗らないことを明示的に受け入れる。`Go.Map` / `Go.Slice`のようなcompiler-owned Go member surfaceやbuiltin member surfaceには、個別に決められたcontainer-first/member規約があるので対象外とする。
- label省略はerrorではなくpartial applicationになる。したがってlabel化は無料の記法ではなく、公開APIではmigration costと診断の分かりやすさを一緒に考える必要がある。

## 影響

- `skills/idiomatic-gom`へこの規範を追加する。
- 現行stdlibのauditは[stdlib signature label audit](../sketch/2026-12-31-stdlib-signature-label-audit.md)に記録した。強い適用候補は`str.slice`、`List.range`、`List.fold`、`cmp.member`、辞書合成関数群である。
- `List.append` / `rev_append`は両方のlist引数が同じ型で、どちらをprincipal dataと見るかが一意でない。同格引数なら両方label化する方向が候補だが、label名やpublic APIとして残すかの判断が必要なので、ここでは決めない。
- stdlib `.gomi`に残っているhelperらしき公開関数はlabel規範とは独立に見直す。
