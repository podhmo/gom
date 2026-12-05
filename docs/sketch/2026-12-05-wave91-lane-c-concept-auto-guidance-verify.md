# wave91 lane C: concept auto guidance 調査

## 方法

- `gom explain -format text E0407` / `E0401` を実行し、error explanation が既に direct escape hatch や inspect 案内を持つことを確認した
- `internal/diag/concept.go` の seed catalogと `related_codes` を確認し、error code から reverse lookup できるが coverage が catalog seed依存で疎であることを確認した
- `internal/diag/emit_text.go` で compile diagnostic text が既に `gom explain CODE` を出していることを確認した

## 判断

compiler diagnostic text / JSON diagnostic / `gom explain CODE` への concept 自動提示は現時点では採用しない。

- E0407 では concept が direct fix だが、E0401 のような broad diagnostic では `pipe-operators` や `result-type` の自動提示が誤誘導になる
- E0407 explanation は既に type-prefixed literal の escape hatch を説明し、E0401 explanation には curated な inspect 案内がある
- diagnostic textに追加すると `gom explain CODE` trailerと重なり、multiple diagnosticsで同じ concept 行を繰り返す
- JSON diagnosticへ入れても consumer は error code と concept catalogから reverse lookupできるため、schema/fixture拡張に見合わない

詳細と将来採用時の最小契約は [decision](../decisions/2026-12-05-diagnostic-concept-auto-guidance.md) に記録した。

## 結果

実装変更なし。diagnostic schema expansion と universal display は lane scope どおり行わなかった。

## 残件

curated explanationでは不足する具体例が出た場合に、`gom explain CODE` 限定・1 code 最大1件の primary concept 表示を再検討する。
