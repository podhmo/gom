# goast experiment

`go/ast` を Gom に移植する実験。第一段は Go 側のデータ構造と位置計算を
できるだけ忠実に写し、interface 型だけは Gom に直接ないため `Go.Any` で受ける。
後続の stacked PR で型表現を idiomatic な sum type へ分けてリファクタする。

現状は実験用モジュールであり、Go 標準ライブラリの drop-in replacement ではない。
