# unknown `//gom:` directive の診断方針

- 状態: 採用
- 日付: 2026-11-30

## 文脈

`//gom:` directive は comment なので、現在は未知の directive を compiler が単に読み飛ばす。`//gom:privte` のような綴りミスを取りこぼす一方、`.gomi` は `gom info` が再生成する interface artifact であり、将来の toolchain が新しい directive を書いたものを古い toolchain が読む可能性がある。dependency module や vendor 経由では、consumer が未知 directive を直せないことも多い。

wave66 lane D は metadata notation の選択基準だけを決めた（[decision](2026-11-30-metadata-attribute-directive-boundary.md)）。ここでは未知 directive を診断する範囲を決める。構文変更や lint 実装はこの decision には含めない。

## 軸

### `.gom` と `.gomi`

`.gom` の directive は author-facing で、compile している toolchain が解釈できないものに意味はない。未知 directive が必要な newer language feature なら、そもそも現在の toolchainでは正しく compile できない。typo を warning にする価値が高い。

`.gomi` は package interface artifact で、machine-generated payload を持つ。local package のものは maintainer が直せるが、dependency module のものは consumer が直せない。forward compatibility を優先しなければ、新しい toolchain が書いた metadata のせいで古い toolchain が dependency を読めなくなる。

### file-scope と declaration-attached

未知 directive では、compiler がその directive の付着規則を知らない。`//gom:private` のような file-scope 例外もあるため、見た目の位置だけでは「 declaration に付着するはずのもの」を確実に分類できない。したがって file-scope / declaration-attached で厳しさを変えるのは不適切である。

### compiler version 差

未知 directive は typo だけでなく newer toolchain の artifact でもありうる。consumer 側で修正できない dependency artifact を警告で汚染すると、forward compatibility のための comment directive という設計が壊れる。一方、main module 内では version skew 自体が maintainer の actionable な問題なので、警告にする意味がある。

## 決定

未知の `//gom:` directive は **warning で報告するが、main module の source artifact に限る**。

1. `.gom` implementation input に現れた未知 directive は、file-scope / declaration-attached を区別せず warning にする。unknown な時点で付着規則を知らないため、位置による扱い分けはしない。
2. main module 内の `.gomi` を implementation conformance や `gom info` の seed として読むときも warning にする。local artifact の typo と toolchain version skew は maintainer が対処できる。
3. external module dependency（module cache・vendor・`replace` 先を含む、main module 外）の `.gomi` に現れた未知 directiveは、forward compatibility のため黙って読み飛ばす。既知 directive は従来どおり解釈し、未知 directive には意味を推測させない。
4. severity は error ではなく warning とする。`-strict` では通常どおり warning を error 扱いにできる。既知 directive の malformed payload や不適切な付着は、専用診断のあるものは未知 directive とは分けてその診断にする。専用診断のない既知 directive の誤用（例: 引数数の不正な `//gom:mutable`）を新たに診断するかはこの decision の対象外で、現行どおり個別の既知 directive 実装に委ねる。
5. `gom info` が既存 `.gomi` を seed に再生成するとき、未知 directive は解釈せず、可能な範囲で verbatim に保持する方針とする。保持は forward compatibility のためで、semantic validity を認める意味ではない。保持できない位置や重複の扱いは実装 decision で詰める。
6. 診断 message は directive head（`//gom:` に続く最初の語）を示し、近い既知 directive があるときだけ候補を出す。compiler version skew の可能性も文面に含める。

## 却下した方針

- **すべて error**: dependency の newer artifact を古い toolchainで読めず、forward compatibility を壊す。
- **すべて warning**: consumer が直せない dependency artifact に対して unactionable な警告を出す。
- **すべて無視（現状維持）**: local source の typo を検出できない。特に `//gom:private` / `//gom:mutable` / escape metadata は公開面や lint に効くため、静かに落ちる害が大きい。
- **file-scope は緩く、declaration-attached は厳しくする**: unknown directive の付着規則は compiler が知らないので、安定した分類ができない。
- **experimental namespace や version payload を先に決める**: 今回の問題は typo と unknown metadata の扱いであり、directive versioning 全体の設計ではない。必要になれば別 decision にする。

## 影響

実装するときは、diagnostic code を新規に割り当て、spec 付録 A と `gom explain` / error-codes catalog を同期する。`.gom` scanner、local `.gomi` loader、dependency `.gomi` loader で ownership boundary が同じ判定になるよう、module loader の情報を使う。warning の strict 昇格以外の semantics は変えない。

調査記録: [wave67 lane B](../sketch/2026-11-30-wave67-lane-b-unknown-directive-verify.md)。
