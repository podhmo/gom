# wave59 prompts

状態: 採択済み（lane A→B→C→D→E、2026-11-28）

## lane A: goroutine panic reporting policy の実装

TODO P5-4。`go {}` / `Task.spawn` root に observer-only report を入れ、report schema（payload/message/payload_type/stack/goroutine/spawn）、process-wide install/default no-op、bounded 1-line message、policy panic fallback、`Task.await` 二重報告抑制を実装する。未設定時は recover wrapper 自体を省略し、Go library 内部 goroutine / fatal runtime error は対象外。codegen・rt・`//line` 経由の source position、JSON Lines encoder 例、policy panic/deadlock contract の検証を含める。処理継続 recover / capture API / global fatal handler は対象外。

## lane B: constructor fallback typo candidate の実装

TODO E0201-3。`Option.Som` の module member miss fallback と `Shape.Circl` / `pkg.Shape.Circl` の direct type-qualified miss で、実際の owning type constructor table から OSA 距離 1 の候補を最大 3 件 note/data に出す。module table との合并 dedup（module table 上の同名が constructor candidate を隠す）、kind filter、text/JSON fixture、shadowing regression を含める。bare constructor shadowing metadata / safe fix は対象外。

## lane C: call argument provenance の実装

TODO DIAG-3。statically resolved な Gom `fn` / constructor の明示 monomorphic parameter annotation を対象に、flattened index `pi` から declaration span を引き、通常 application の mismatch へ `expected type declared here` label を付ける。curried/labeled/partial/spread、imported `.gomi`、positive/negative fixture、generic parameter exclusion を含める。Go callee / function value / `@method` call / deferred member replay は対象外。

## lane D: import 追加 safe fix の調査

wave58 lane A の follow-up。未 import stdlib module exact/typo candidate から `import "list"` などを safe fix として出せるかを調査する。import block の有無・sorting/formatting・alias衝突・複数 diagnostic 同時適用・`gom fix` の edit ownership を fixture で比較する。実装は lane に入れない。

## lane E: builtin constructor shadowing metadata の調査

local `type Option` などが builtin type を隠したとき、bare constructor typo candidate（`Som` → `Some`）をどう絞るか調査する。constructor ownership/shadowing metadata の最小表現、bare/qualified candidate の責任分界、wave59 lane B 実装との共有可否を fixture 例で比較する。実装は lane に入れない。

## 候補外

- generic record field provenance: 複合 provenance の設計が必要。wave59 では自動採用しない
- panic capture boundary adapter: lane A の observer-only policyとは別物。需要を再確認するまで戻さない
- message/details/note/fix title sanitization: source snippet とは別の attacker-controlled text 設計が必要
