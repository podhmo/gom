# wave61 lane D: panic observer tutorial step 検証

- 日付: 2026-11-29
- 状態: 検証記録（規範ではない）
- lane scope: advanced な新規 tutorial step。capture API は入れない

## 変更内容

- `tutorial/25-panic-observer` を追加
- `Panic.install` の tuple schema（payload/message/payload_type/stack/goroutine/spawn）を destructuring で示し、raw payload を serialize しない JSON Lines report を pure Gom callback で書いた
- direct `go { todo () }` panic が observer 後に rethrow されることを child process で確認
- `Task.spawn` panic + `Task.await` rethrow で report が 1 行だけになることを確認
- plaintext Go panic が JSON report と同じ stream に混ざることを deterministic な summary として教材化
- tutorial README に step 25 を追加

## 検証

- `gom check tutorial/25-panic-observer/main.gom` — pass
- `go test ./tutorial -run 'TestTutorial/25-panic-observer' -count=1` — pass
- 実出力は `direct: json-lines 1, plaintext-panic true` / `task: json-lines 1, plaintext-panic true`

## 観測

- observer は rethrow するため、通常の成功する tutorial process 内では panic 自体を直接実行できない。step では subprocess isolation を demo harness に使い、Gom の capture API ではないことを明示した
- `os.Executable` で self-exec し、`os/exec` の `Cmd.Stdout` / `Cmd.Stderr` field write と `bytes.Buffer` で mixed stream を観察できた

## 残件

- JSON encoder helper `rt.PanicReportJSONL` は Go runtime package helper で `Panic` module member ではない。lane scopeどおり仕様変更はしていない
- capstone step は lane E
