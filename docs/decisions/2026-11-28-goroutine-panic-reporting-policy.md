# goroutine panic reporting policy: observer-only で採用する

- 状態: 採用・実装済み（wave59 lane A）
- 日付: 2026-11-28

## 決定

gom が生成する goroutine root（`go { ... }` と `Task.spawn`）では、uncaught panic を observer hook に同期で報告し、その後必ず同じ panic で落ちる / 伝播する方針を採用する。`recover` による処理継続、capture API、Go 本体の global fatal handler は導入しない。

これは Go upstream が拒否した global fatal handler とは別物である。gom は `go { ... }` の codegen と `Task.spawn` の runtime を握っているため、gom が作った goroutine の root だけに wrapper を挿入できる。import した Go library が内部で直接作る goroutine には適用できず、この境界は spec に明記する。fatal runtime error は panic ではないので対象外とする。

## report schema

report は少なくとも次を持つ。

- `payload`: recover した値そのもの（Go 側 hook から見える opaque な値）
- `message`: payload を bounded / depth-limited に整形した 1 行文字列。改行・制御文字は escape し、cyclic な値を深追いせず、formatting 自身の panic も isolate する。`fmt.Sprint` の素の結果をそのまま使わない
- `payload_type`: `%T` 相当の型名。JSON encoder は raw payload ではなくこれを出す
- `stack`: observer が recover した時点の `debug.Stack()`。生成コードの `//line` により `.gom` 位置を含む
- `goroutine`: 判明する場合の label。v1 は spawn source position を使い、explicit label は後続課題とする
- `spawn`: goroutine を作った `.gom` 位置。best-effort であり、取れない場合は absent を許す

JSON Lines は組み込みの唯一形ではなく、report を受け取る policy の例とする。raw payload は cyclic / large / non-JSON value があり得るので、JSON Lines 例は `message` / `payload_type` / `stack` / `goroutine` / `spawn` を出す。

## policy install と default

policy は process 全体に 1 つ、プログラム初期化時に install する形を正とする。`go` / `Task.spawn` ごとの明示指定は v1 に入れない。default は no-op とし、policy 未設定の `go {}` では recover wrapper 自体を省略して従来の Go runtime panic 出力を変えない。policy を install した場合は report のため root で一度 recover する必要があり、rethrow 後の runtime 表示に `[recovered, repanicked]` が付きうる — これは observer を有効にしたときの許容差分とする。JSON Lines のような出力は利用者または runtime helper が install する。

hook は同期実行とし、report が panic 出力より先に書かれることを優先する。非同期化すると crash との競争で report を失う。policy は panic してはいけない・block してはいけないという契約だが、policy panic は runtime 側で隔離し、fallback を stderr に出したあと元 panic を rethrow する。policy の deadlock だけは in-process では防げないため、契約違反として spec に書く。

## rethrow・cleanup・Task

observer は goroutine body より先に登録される最外の defer とし、body 内の defer / `Scope` cleanup が先に走ってから報告する。cleanup 自身が panic した場合、observer が recover するのは後発の cleanup panic になり得るが、Go runtime の最終出力は元 panic を chain として残す。これを仕様上の順序とする。

`Task.spawn` は panic を capture して `Task.await` で rethrow する既存仕様を変えない。ただし capture 時に 1 回 report し、await 側で rethrow された propagated panic を別 goroutine root で二重報告しない。実装は internal な propagated-panic wrapper かそれに相当する marking を使う。Gom は `recover` を提供しないため payload identity は言語仕様に入らないが、Go interop から見える表現への影響は実装 lane で最小化する。

## 対象外

- 処理継続のための capture / recover / Result 化 API
- Go library 内部で直接作られる goroutine
- fatal runtime error（deadlock detection、memory corruption など panic ではない停止）
- per-spawn policy 構文、explicit goroutine label 構文
- stack frame の構造化 parse。v1 は runtime format の raw stack string とする

検証記録: [調査](../sketch/2026-11-28-wave58-lane-b-panic-reporting-verify.md)、[実装検証](../sketch/2026-11-28-wave59-lane-a-panic-reporting-verify.md)。
