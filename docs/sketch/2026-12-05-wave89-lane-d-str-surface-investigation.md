# wave89 lane D: stdlib `str` 操作面拡張の採否調査

- 日付: 2026-12-05
- 対象: 中間Listを作らない走査/fold系、panicしないslice/range操作
- 結論: **現時点では追加しない**（[decision](../decisions/2026-12-05-stdlib-str-surface-expansion-deferred.md)）。実装なし

## 調査範囲

- 現行公開面: `stdlib/str/str.gomi`の`length/get/slice/runes`
- repo内需要: `examples/`、`tutorial/`、`testdata/spec/`、docs内の`str.*`利用
- 既存設計との整合: [string-byte-surface](../decisions/2026-11-26-string-byte-surface.md)、[go-slice-ops](../decisions/2026-11-05-go-slice-ops.md)

## 現行面と意味

| member | signature | 意味 |
| --- | --- | --- |
| `str.length` | `String -> Int` | byte長 |
| `str.get` | `Int -> String -> Option Byte` | byte index。範囲外は`None` |
| `str.slice` | `Int -> Int -> String -> String` | byte range。invalid boundsはGoと同じくpanic |
| `str.runes` | `String -> List Char` | UTF-8 decode。不正byte列はU+FFFD |

`str`はbuiltin memberや専用構文ではなく普通のstdlib packageであり、byte indexを明示する設計である。Unicode一般処理は元decisionで対象外。

## 需要調査

repo内の実利用は次のとおりだった。

| 場所 | 観測 |
| --- | --- |
| `tutorial/24-strings/main.gom` | `length/get/slice/runes`を紹介する利用。固定indexの`slice 0 3`で、動的rangeの安全操作需要ではない |
| `testdata/spec/ok_import_stdlib_string.gom` | 公開面のcompile fixture。需要の証拠ではない |
| `examples/rgrep` | 行分割・regexp・Go stdlib `strings`/`unicode/utf8`中心。`str`未使用 |
| `examples/linkcheck` | URL抽出はregexp、入力検証は`unicode/utf8`。`str`未使用 |
| `examples/gist-cli` | JSON/HTTP/regexp中心。`str`未使用 |
| docs内の例 | `str.runes s |> List.length`のようなrune数計算はあるが、実行されるrepo内アプリケーションの需要ではない |

したがって、中間`List Char`を避けたい計測済みのhot path、byte offset付きで独自scanningする実装、動的`lo/hi`を多用する実装は現時点で見つからなかった。

## 走査/fold系の評価

追加候補としては`fold_runes`が最も自然だが、signatureを決めるだけでも未決の意味論がある。

- callbackが`b -> Char -> b`なら単純だが、scanner/parserが必要とするbyte offsetを渡せない
- `b -> Int -> Char -> b`や`(Int, Char)`を渡すならoffsetはあるが、既存`List.fold`の`b -> a -> b`と形がずれる
- 不正UTF-8を`runes`と同じU+FFFDへ潰すのか、widthやvalidityを渡すのかで別APIになる
- `fold_bytes`まで対称に足すと、Go stdlib `strings`/`unicode/utf8`で十分な処理までstdlib `str`へ重複する

現行でも`str.runes s |> List.fold f acc`で表現できる。O(n)の中間Listはあるが、それが問題になる利用箇所や計測はない。需要なしにbyte offsetやinvalid UTF-8の意味を固定するのは早いと判断した。

## panicしないslice/range操作の評価

`str.slice`のpanicは偶然ではなく、byte surface decisionで「範囲外はGoと同じくpanic」と明示された意味である。`Go.Slice.slice`でも`Option`返しを採らず、range readはGoの意味に従い、`length`による事前検査を境界にすると決まっている。

候補は2つあるが、どちらも採用しなかった。

- `slice_opt`のような`Option String`返し: range readごとにmiss表現を支払い、`str.slice`と`Go.Slice.slice`の設計を分断する
- clampするrange操作: 負indexや`lo > hi`のbugを空文字列や短い結果へ隠し、byte indexを明示する既存設計と合わない

`str.get`が`Option Byte`なのは1要素のmissable readであり、range readへそのまま波及させる根拠にはならない。動的rangeが必要な利用者は、現行でも`str.length`で`0 <= lo <= hi <= len`を確認してから`str.slice`を呼べる。

## 結論

- 走査/fold系: **追加しない**（再検討には計測とbyte offset/invalid UTF-8を必要とする具体例が必要）
- panicしないslice/range操作: **追加しない**（`str.slice`と`Go.Slice.slice`のpanic設計を維持）
- Unicode一般処理: 元decisionどおり対象外のまま

実装タスクはTODOへ登録しない。将来需要が集まった場合の最小候補は、byte index付きの`fold_runes`系1つに絞って再設計し、range操作は`Option`返しと事前検査のどちらが利用コードを明確にするかを実例で比較する。
