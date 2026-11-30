# wave72 lane G error wrapping ergonomics 検証

## 結論

汎用helperは追加しない。`fmt.Errorf`の `%w`、標準bindingの `errors`関数、`|?>`の `rt.StepError`、extern re-viewで十分と決めた。

## probe

```gom
package ex

import go "errors"
import go "fmt"
import go "strconv"

fn wrap (e: GoError) -> GoError = fmt.Errorf("context: %w", e)
fn roundtrip () -> Bool =
  errors.Is((wrap strconv.ErrSyntax), strconv.ErrSyntax)
```

一時fixtureの `gom check`は `ok:true` / errors 0 / warnings 0だった。Go-typed errorが `any` parameterへunboxedで渡るため、`%w`のprintf解析を壊さず compileできる。

## 既存手段の整理

- `%w` wrap: `fmt.Errorf("context: %w", e)`
- unwrap / join /判定: `errors.Unwrap` / `errors.Join` / `errors.Is` / `errors.As`（標準bindingで利用可能）
- 自動 frame: `|?>` が `rt.StepError`で `step: cause`を付け、`Unwrap`を保つ
- custom frame: `rt.StepErr`またはproject constructorをnever-nil `GoError` resultとして extern re-viewする
- stack-carrying constructor: wave71 lane Cの `pkg/errors.Errorf` recipe。汎用wrappingとは別問題

## false dependencyの確認

`%w`は表現問題ではなくGo error valueのcontractなので、`Result`表現へ依存しない。`Result.map_err`や`|?>`と独立に使える。project独自 frameは field・文言・stack方針が固有であり、汎用化しても結局adapterを書くため、extern re-viewより簡単にならない。

## 残件

なし。guide/specの現行記述で必要な利用経路は説明済み。新しいstdlib APIやspec変更はしない。

## checks

probeの一時fixtureは削除済み。`git diff --check` pass。文書のみの変更。
