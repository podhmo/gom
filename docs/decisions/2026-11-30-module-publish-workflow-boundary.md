# module publish workflow は Go module proxy 前提の versioned dependency にする

- 状態: 採用
- 日付: 2026-11-30

## 文脈

`examples/module-layout/` は publishable library の形を示すが、repository 内で完結させるため consumer は local `replace` を使う。実際に外部公開するときの version tag、module proxy、generated artifact、consumer update は未整理だった。wave66 lane F は実装せず、この境界を調査する。

## 決定

実 publish の正は Go module proxy が解決する **versioned module dependency** とする。

1. Gom toolchain release を先に作る。`github.com/podhmo/gom` に semver tag を打ち、`go install github.com/podhmo/gom/cmd/gom@vX.Y.Z` で入れた release binary を使う。`gom init` は build info の version を `require github.com/podhmo/gom vX.Y.Z` へ写す設計なので、少なくとも `rt` / `stdlib/result` を含む release artifact が必要である。
2. publish する Gom library module では、`.gom`、`.gomi`、committed generated `.go`、handwritten shim を同じ module version に含める。generated `.go` により Go-only consumer は compiler 不要、`.gomi` により Gom consumer は interface conformance を検査できる。
3. release 前に repository root から固定した相対 path spelling で `gom info` / `gom build` を実行し、generated artifact が fresh であることを確認する。`//line` path は invocation spelling に依存するため、 freshness check と同じ path 形を release runbook に固定する。
4. published library の `go.mod` は `github.com/podhmo/gom` を versioned require にし、開発用の local `replace` を残さない。dependency module 内の `replace` は consumer から無視されるため、公開手順の正にできない。
5. tag は Go module rule に従う。repository root module は `vX.Y.Z`、subdirectory module は `<subdir>/vX.Y.Z`。push 後は proxy 経由で `go list -m <module>@<version>` を確認してから consumer を更新する。
6. consumer 側は local `replace` を消し、`go get <module>@vX.Y.Z` または `go mod tidy` で versioned require に更新する。generated Gom consumer は `rt` / stdlib package を直接 import するため、`github.com/podhmo/gom` も direct requirement として解決されることを確認する。

`examples/module-layout/` の `example.com/...` path と local `replace` は repository-local harness のためのもので、実 publish workflow の手本ではない。実 module path は公開 repository URL に合わせる。

## 却下した形

- source-only publish（`.gom`/`.gomi` だけ）: Go consumer の link に generated `.go` が必要で、gom は module cache へ生成物を書かない
- consumer 側に恒久 local `replace`: clone path に依存し、module proxy / checksum / transitive dependency の通常経路を検証できない
- compiler repo 未 release のまま library だけ publish: library の runtime dependencyを versioned require にできず、`gom init` の standalone checksum 検証とも整合しない

## 影響

この lane は runbook 方針だけを決め、release automation・tag付け・example の go.mod 書き換えは行わない。最初の実 release を行うときは、検証済みの runbook として tutorial/guide/README のどこに置くかを D-3/D-4 の文書整理と一緒に決める。

調査記録: [wave66 lane F](../sketch/2026-11-30-wave66-lane-f-module-publish-verify.md)。
