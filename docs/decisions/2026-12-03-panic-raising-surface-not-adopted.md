# formatted panic送出surfaceは需要不足のため採用しない

- 状態: 採用（panic送出surfaceは非採用）
- 日付: 2026-12-03

## Problem

go/ast scanner 移植では invariant violation を Go と同じく formatted panic で落とすため、`scanner_panic_size` という project-local extern shim が1箇所だけ使われた。Gomには panic を message付きで送出する surface がなく、`todo ()` は `gom: todo` 固定の穴用 panic、pattern match や境界操作の panicも compiler/runtime固有のものである。invariant violation や unreachable のために小さい panic送出 surface を compiler-owned operationとして持つべきかが未決だった。

## Decision

現時点では formatted panic送出surfaceを **採用しない**。compiler・stdlib・rtに `Panic.raise` / `Panic.fail` のようなAPIを追加しない。invariant violationが避けられない project では、goastの `scanner_panic_size` と同じく薄い `@extern` backingで `panic(fmt.Sprintf(...))` を書く。

理由は次の通り。

- goast全体で観測された需要は `file size (%d) does not match src len (%d)` の1箇所だけだった
- panic送出は正常なerror handlingではなく、Gomの失敗表現は引き続き `Result` / `try` が正である
- message付きpanicはデバッグ用の境界であり、整形規約やpayload型をcompiler-owned surfaceへ固定する利得が現時点では小さい
- project-local `@extern` は数行で書け、signature driftは既存のextern検査と generated Go compile が捕捉する
- [panic-capture-boundary-adapter](2026-11-30-panic-capture-boundary-adapter.md) と同じく、panicに関する infrastructure は domain/project境界へ置く方がcompiler surfaceを小さく保てる

## `Panic.install` との境界

`Panic.install` はuncaught panicを goroutine rootで観測するobserver-only reporting hookであり、panicを送出するAPIでも捕捉して処理を継続するAPIでもない。今回の非採用はこのreporting policyを変えない。`recover`を言語へ入れない既存方針も変えない。

`todo ()` はコンパイル可能な穴であり、到達時に `gom: todo` でpanicする。これはinvariant報告用の formatted message surfaceではないので、その扱いも変えない。

## 将来の再検討条件

複数の独立した project/domain で同種のextern shimが繰り返され、message規約を揃える具体的な利得が出たら再検討する。その場合の最小候補は variadic format APIではなく、string interpolationと組み合わせる `String -> a` 形状のraise primitiveである。ただし bottom typeがない現行型体系では generic return `a` の meaning、escape analysis、panic payloadの型、observer reportの表示を別途決める必要がある。

## Verification

wave77 lane C1として goast内のpanic shim、既存 `todo` builtin、`Panic.install`、panic capture boundary decisionを確認した。詳細は [検証レポート](../sketch/2026-12-03-wave77-lane-c1-panic-surface-verify.md)。
