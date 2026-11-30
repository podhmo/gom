# stack を持つ error 値生成は stdlib helper ではなく extern recipe を案内する

- 状態: 採用（prototype 検証済み）
- 日付: 2026-12-01

## 文脈

`github.com/pkg/errors.Errorf` のような stack を持つ error 値の生成は、selfish 移植では project-local `@extern` shimへ退避していた。一方で実際の制約は Go shim の有無ではなく、lone `error` result の default mappingが `Result Unit GoError` になり、常に non-nil の constructor が fallible operation に見える点にある。

`extern go` は lone `error` result に `GoError`（never-nil claim）を宣言できる。variadic parameter も imported shapeどおり宣言できれば、生成 call は変わらず `pkg/errors.Errorf(...)` を直接呼べる。

## 決定

stdlib helper は追加しない。`extern go` による signature re-view を公式 recipe として guide に書く。

なお `github.com/pkg/errors` は maintenance mode の third-party packageである。この recipe は新規 projectへ同 packageの採用を推すものではなく、既に使っている project、または stack-carrying error を明示的に選ぶ projectで handwritten Go shimを不要にするためのものとする。

- `github.com/pkg/errors.Errorf` は `fn Errorf (format: String) (args: List Go.Any) -> GoError` と宣言し、呼び出しは通常の variadic syntaxを使う
- handwritten Go shim が要るのは、signature re-viewを超えて挙動を adapt する場合だけにする
- compiler 側に `github.com/pkg/errors` 専用の standard binding も入れない
- gom runtime/stdlib 側で `%+v` 互換の stack formatter を再実装もしない

## 理由

recipe は依存 package を使う project にだけ必要で、extern blockだけで完結する。stdlib helper化しても `github.com/pkg/errors` の正確な frame format・`fmt.Formatter` 契約・wrapping semanticsを追随する必要があり、小さな declaration overrideより保守負担が大きい。third-party path専用の standard bindingは compiler を ecosystem の特定 packageへ結び付ける。

## 却下した案

- gom stdlib/runtime に stack-error constructorを足す: `%+v` 互換を外部 packageなしに再実装することになり、format driftを抱える
- compiler standard bindingに `github.com/pkg/errors` を追加する: 依存していない projectにも第三者 package名の特別扱いを持ち込む
- 現状どおり `@extern` Go shimを前提にする: 必要ない handwritten Goを projectへ強制し、 recipe の主眼である never-nil re-viewを隠す

## 検証

[wave71 lane C verification](../sketch/2026-12-01-wave71-lane-c-stack-error-verify.md)。extern overrideのみで `pkg/errors.Errorf` を呼び、`%+v` の stack frameが `.gom` ソース位置を指すことを probe moduleで確認した。
