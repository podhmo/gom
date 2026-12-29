# Gom toolchain release runbook

maintainer 向けの初回 toolchain release 手順。決定根拠は [toolchain-release-preparation](../decisions/2026-11-30-toolchain-release-preparation.md)。この文書は運用の正であり、利用者向けの project template / module layout 方針は README と [v0.1.0 project template decision](../decisions/2026-12-02-v010-project-template-and-module-layout.md) に確定済みである。

例では `v0.1.0` を使うが、実際の version 採番は maintainer が決める。以下の `vX.Y.Z` をすべて同じ version に置き換える。

## 1. release commit を固定する

対象は main の commit。作業 tree が clean で、その commit の GitHub CI `check` が success であることを確認する。必要ならローカルでも次を実行する。

```sh
make check
```

artifact freshness は CI/test gate を正とする。個別に再確認するときは repository root から次を実行する。

```sh
go test ./internal/stdlib -run TestStdlibGeneratedFilesAreFresh -count=1
go test ./examples/module-layout -run TestModuleLayout -count=1
```

前者は `stdlib/<pkg>` の committed generated `.go` / `__internal_test.go`、後者は publishable library/CLI example の `.gomi` / generated `.go` freshness と local `go install` smoke を検査する。generated `//line` path は generated file 基準の relative path で、同じ output layout なら cwd に依存しないので、artifact regenerate は repository root 以外の cwd から行ってもよい（[decision](../decisions/2026-12-16-output-relative-line-path.md)）。失敗した場合は release commit を進めず、artifact を regenerate した修正 commit を main へ入れてからやり直す。

## 2. tag を作って push する

```sh
git tag -a vX.Y.Z -m "gom vX.Y.Z" <release-commit>
git push origin vX.Y.Z
```

tag push 前なら、間違えた local tag は削除してよい。remote push 後は、この runbook の rollback 方針に従う。

## 3. proxy 反映を待つ

clean な一時環境を作り、direct VCS fallback ではなく module proxy から見えることを確認する。

```sh
tmp=$(mktemp -d)
export GOPATH="$tmp/gopath"
export GOMODCACHE="$tmp/gopath/pkg/mod"
export GOBIN="$tmp/bin"
export GOPROXY="https://proxy.golang.org"
export GOSUMDB="sum.golang.org"
export GOWORK=off

mkdir -p "$GOBIN"
go list -m github.com/podhmo/gom@vX.Y.Z
```

proxy 反映には時間差がありうる。`go list` が見つからない間は待って再試行する。見えたら install する。

```sh
go install github.com/podhmo/gom/cmd/gom@vX.Y.Z
```

## 4. module 外 `gom run` smoke

repository checkout や local replace のない clean directory で実行する。

```sh
work="$tmp/outside-run"
mkdir -p "$work"
cat >"$work/main.gom" <<'EOF'
package main

import go "fmt"

fn main () -> Unit = {
  ignore (fmt.Println "proxy-ok")
  ()
}
EOF

cd "$work"
"$GOBIN/gom" run main.gom
```

期待出力:

```text
proxy-ok
```

終了後に `$work/go.mod` が残っていないことも確認する（`gom run` の scratch module は invocation-scoped）。

## 5. `gom init` consumer smoke

```sh
proj="$tmp/init-project"
"$GOBIN/gom" init -dir "$proj" example.com/release-smoke
```

`$proj/go.mod` が exact version を要求し、local replace を持たないことを確認する。

```sh
grep -F "github.com/podhmo/gom vX.Y.Z" "$proj/go.mod"
if grep -q '^replace ' "$proj/go.mod"; then
  echo "unexpected replace in consumer go.mod" >&2
  exit 1
fi
```

生成 project が standalone に build/run できることを確認する。

```sh
cd "$proj"
"$GOBIN/gom" run main.gom
```

期待出力は init template 依存（現行では greeting 1 行）。少なくとも exit status 0 で、toolchain package resolution error がないこと。`go.sum` に `github.com/podhmo/gom` の checksum が残ることも確認する。

```sh
grep -F "github.com/podhmo/gom vX.Y.Z" "$proj/go.sum"
```

## 6. smoke 失敗時の扱い

tag push 後に smoke が失敗した場合、同じ `vX.Y.Z` を force update / delete+recreate しない。proxy が既に旧 artifact を観測したかどうかを外部から確実には否定できないためである。

- 軽微な docs-only の不備で module artifact に影響しない: 次回 patch release で直す。release note や issue で既知事項にするかは maintainer 判断
- compiler/runtime/stdlib artifact の不備、または consumer が正しく動かない: corrective patch version（例: `vX.Y.(Z+1)`）を release する
- 重大な不具合・セキュリティ問題で `vX.Y.Z` を新規解決させたくない: 修正版 release の `go.mod` に retract を入れる

retract 例:

```go
retract vX.Y.Z // reason: broken toolchain bootstrap
```

連続範囲なら `[vA.B.C, vD.E.F]` も使える。retract は proxy 上の artifact を消さない。解決対象から外すための指示なので、修正版と一緒に publish する。

## 7. positive-only / private claim migration rollout

positive-only regeneration と `gom info --drop-private-claims` を含む release では、採番した `vX.Y.Z` を release commit へ入れる前に toolchain floor の docs を具体 version へ更新する。少なくとも W0008 explanation、guide、必要なら README の「positive-only regeneration を含む最初の release」という表現を確認する。v0.1.1 はこの機能を含まない。

release smoke 完了後、利用 project へは次の順で rollout する。migration 自体は公開 API を変えないが、project 側の toolchain を先に `vX.Y.Z` へ上げ、bare `gom info` が positive-only default の状態で無差分または review 済みであることを確認してから実行する。

1. selfish（`pkg/commithistory/history`、`pkg/commithistory`、`internal`）
2. gom-usecases/goparser（`ast` / `scanner` を先に、`parser` を最後に）
3. gom-usecases 内の残りの `.gomi` 保有 package（該当が出た場合）

gom repository 内の dogfood artifact（`bench`、`examples/module-layout/textkit`、`tutorial/26-packages-tooling/fraction`）は source build に追従するため、positive-only default 実装 lane で先行移行済みとする。ここでは外部 project の rollout を扱う。

各 project の手順:

```sh
gom info <pkg>                         # 公開 API 更新があれば先に review/commit
gom info --drop-private-claims <pkg>   # claim 削除だけを検証付きで実行
gom info <pkg>                         # 冪等（無差分）を確認
```

migration は compiled before/after interface の公開 API 同一性を検査する。E0611 が出た場合は公開 signature や importer metadata の drift を先に bare `gom info` で review し、E0610 が出た場合は implementation または `.gomi` の契約を直してから再実行する。成功時の W0008 は警告であり失敗ではない。migration 後に generated `.go` が変わる場合は公開面同一性の前提を外れているので、commit せず原因を調べる。

legacy private claim の読み込み自体はこの release では終えない。selfish と gom-usecases/goparser の migration が merge され、first-party project で `//gom:private` が残っていないことを確認した後の別 wave で削除を判断する。

## 8. release 完了条件

- tag が remote にある
- module proxy が `github.com/podhmo/gom@vX.Y.Z` を返す
- clean module 外 smoke が `proxy-ok` を出力する
- clean `gom init` project が exact version require / no replace / checksum を持ち、`gom run` が exit status 0
- smoke 結果と既知の制限が maintainer の記録（issue / release note / wave round 等）に残る

GitHub Release asset は現時点では必須ではない。配布物を増やす場合は release automation を再評価する。
