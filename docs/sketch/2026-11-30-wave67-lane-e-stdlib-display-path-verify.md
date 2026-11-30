# wave67 lane E: stdlib display path 検証

- 日付: 2026-11-30
- lane: E

`gom info <stdlib 短名>` は read-only inspection なので、summary の表示 path はホスト上の解決場所ではなく toolchain artifact の canonical path `stdlib/<name>/<name>.gomi` にする。実体の解決（source checkout / module cache / vendor）や semantic import path は変えない。

検証: `go test ./cmd/gom -run TestInfoStdlibShortNameInspection`。`list` / `cmp` で summary.files が canonical path になり、`/repos/`・`/pkg/mod/` を含まないことを regression test で固定した。
