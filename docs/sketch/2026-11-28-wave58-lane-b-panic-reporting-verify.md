# wave58 lane B: goroutine panic reporting policy 調査

- 日付: 2026-11-28

## probe facts

- Go recover+rethrow in goroutine root: debug.Stack inside defer contains original panic frames because unwinding is still active; runtime output says `panic: boom [recovered, repanicked]` and also retains original frames below the re-panic frame.
- Outermost root defer runs after inner cleanup defers. Probe with body panic + cleanup panic: cleanups run first; root recover observed latest `cleanup-boom`; final runtime output chains `panic: body-boom` then `panic: cleanup-boom [recovered, repanicked]` and includes both stack regions.
- Policy panic can be isolated by a nested defer/recover around the policy call: fallback runs, then `panic(original)` preserves original as fatal. Deadlock cannot be prevented synchronously; contract/nonblocking or async/buffered reporting tradeoff must be decided/documented.
- codegen `core.Spawn` emits direct `go func() { body }()` in internal/codegen/emit.go:906. rt/task.go SpawnTask has its own goroutine and recovers panic into taskBox; Await repanics.
- Scope cleanup: rt.Scope.Close runs cleanups LIFO using defer; body panic runs cleanups, a cleanup panic can supersede what root observer recovers, while runtime chain retains original.
- design.md says //line and diag.SourceMap already support panic/goroutine stack frame mapping; spec section 12 `gom test` rewrites panic/goroutine dump frames to .gom positions, preserving raw trace.

## 設計判断

- observer-only / report 後 rethrow を採用する。recover による処理継続は仕様に入れない
- `go {}` は codegen が root wrapper を追加できる。`Task.spawn` は capture 経路に報告を統合しないと、既存の recover が root observer より先に panic を消す
- `Task.await` rethrow は marking で二重報告を抑える。未 await の task panic も capture 時には報告されるべき
- policy install は process-wide / initialization-time / default no-op が現実的。未設定時は recover wrapper 自体を省略しないと `[recovered, repanicked]` で従来出力が変わる。policy 有効時の同表示差分は observer のコストとして許容する。JSON Lines は configurable policy の例にすぎない
- message は `fmt.Sprint` 素通しにせず、改行/制御文字 escape・depth/size limit・cyclic value 回避・formatting panic isolation を持つ bounded 1-line 整形にする
- synchronous report は crash 前の順序を保つ。policy panic は nested recover で隔離できるが、deadlock は in-process では防げず契約で禁止する
- raw Go library goroutine と fatal runtime error は到達不能な境界として spec に書く

詳細は [decision](../decisions/2026-11-28-goroutine-panic-reporting-policy.md)。
