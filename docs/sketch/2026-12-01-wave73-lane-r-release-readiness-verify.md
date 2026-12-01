# wave73 lane R: v0.1.0 release readiness sweep 検証

- 日付: 2026-12-01
- lane scope: 新機能拡張ではなく、v0.1.0 前の壊れているもの・連携していないものを潰す。tag/publish、拡張機能、大きな設計変更は入れない

## 対象と前提

初回 toolchain release では、tag 後に同じ version をやり直せない。したがって pre-release 時点では、利用者が最初に触れる README・`gom run` / `gom init` の consumer 導線、生成 artifact freshness、CLI help/discovery、既知 bug/gap の台帳が「公開後に直す」では済まない程度を先に分類する必要がある。

監査の正は [release runbook](../ja/release-runbook.md) の pre-release 観点とした。ただし local source build の `gom` は開発用 local `replace` を書くため、release binary の exact version 動作は tag なしには end-to-end 実行できない。この lane では local smoke と fake module proxy を使う unit test で確認し、proxy 経由の最終 smoke は maintainer の post-tag gate として残す。

## release blocker / non-blocker 分類

| 項目 | 分類 | 対応・根拠 |
| --- | --- | --- |
| README に release install 経路と zero-config/project quick start がなかった | **release blocker（lane Rで解消）** | v0.1.0 向け最小版を仮置き。`go install github.com/podhmo/gom/cmd/gom@v0.1.0`、`gom run`、`gom init`、source build時の local `replace` 違いを記載 |
| `gom ide -h` が exit 2 だった | **release blocker（lane Rで解消）** | top-level usage は `gom <command> -h` を約束するため。help を mode validation より先に処理し、help regression test を `ide` / `info` / `explain` へ拡張 |
| W72-A post-instantiation nilable payload validation | **release blocker（lane Aへ継続）** | 型安全性の穴であり wave73 lane A として採択済み。lane R では実装しない |
| proxy 経由 `go install` + clean `gom run` / `gom init` smoke | **release gate（post-tag）** | tag 前には再現できない。fake proxy unit test は pass。最終確認は runbookどおり maintainer が行う |
| `gom-app/main.go` の freshness が未検査だった | non-blocker（ただし lane Rで修正） | publishable artifact ではない consumer exampleだが、committed generated artifact の stale を許す状態だった。module-layout integration testへ freshness checkを追加 |
| TODO の macOS dangling symlink bug entry | non-blocker（stale ledger） | [a3a6b98f](https://github.com/podhmo/gom/commit/a3a6b98f11da6cf9a4c96c77b6b0347fd0a2b329) で修正済みと commit message に明記済み。live TODO から削除 |
| bench generated artifact freshness が CI/test gate にない | non-blocker | `bench/` は local専用 benchmark で consumer artifactではない。手動 diffでは現状 fresh。恒久 gate化は performance suite拡張と一緒に扱う余地がある |
| D-4 module配置の最終整理 | non-blocker（v0.1.0では仮置き） | tutorial/examples/module-layout の現行役割は下記に仮置き。generated `.go` commit/ignore policy、copy template性、external dependency、multi-package/workspace は最終D-4へ残す |
| open issue #401（GUIDE-DIST-1実験）が open のまま | non-blocker（repo hygiene） | 作業自体は archive済み。issue close は lane Rの code/doc修正ではなく maintainer判断に残す |
| `gom ide` 拡張、docs-only CI、goimport cold cost、match benchmark | non-blocker | v0.1.0 readinessとは別に wave73 lane B/Eまたは後続waveで扱う採択済み/見送り済みの範囲 |

## lane内で直したもの

- `gom ide -h` / `gom ide --help` が exit 0 で usage を出すようにした
- CLI help regression test を拡張し、全 subcommand の `-h` と root usage の command一覧を stronger に検査するようにした
- README を v0.1.0 向け最小版へ仮置きした
  - release install command
  - zero-config `gom run` と `gom init` quick start
  - release binary と source checkout binary の toolchain dependency の違い
  - `gom guide` / `gom ide`、linkcheck/rgrep examples への導線
- `examples/module-layout` integration test が `gom-app/main.go` の byte freshness も検査するようにした
- stale な macOS symlink bug entry を TODO から削除した
- 見つかったずれ2件を `docs/implementation-gaps.md` に解消済み entry として記録した

## clean / consumer 導線の確認

local source build `/tmp/gom` で確認した範囲:

- module 外 `gom run main.gom` → `proxy-ok`。scratch moduleの `go.mod` / `go.sum` は残らない。`main.go` が残るのは spec 12の `gom run` contractどおり
- `gom init -dir <dir> example.com/release-smoke` → `go.mod` / `main.gom` を作成し、生成projectで `gom run main.gom` が `hello` を出力
- local source buildなので `go.mod` は `require github.com/podhmo/gom v0.0.0` + local `replace` になる。これは開発 binary の意図動作であり、release exact version確認ではない
- READMEに書いた zero-config / init quick startをそのまま実行し、どちらも `hello` を出力

release binary が依存する挙動は fake module proxy を使う既存 testで確認した:

- `TestModuleProxyToolchainBuildIdentity`
- `TestDownloadToolchainStandaloneReleaseModuleWritesSum`
- `TestDownloadToolchainStandaloneDoesNotUpgradePinnedRelease`
- `TestInitNewModuleValidationFailureRollsBackCreatedFiles`

いずれも pass。proxy publish後の実 smoke は tagがないと検査できないため、v0.1.0 release gateとして残る。

## artifact freshness

- `go test ./internal/stdlib -run TestStdlibGeneratedFilesAreFresh -count=1` pass
- `go test ./examples/module-layout -run TestModuleLayout -count=1` pass。今回の変更で `textkit.gomi` / `textkit.go` に加え `gom-app/main.go` も検査する
- `bench/bench.go` は rootから `gom build -o <tmp> bench` した出力と byte一致。bench は local専用なので release gateには追加しなかった
- tutorial generated `.go` は gitignoredな実行生成物であり、commit artifactではない

## CLI help / discovery

- 修正前: `gom ide -h` が exit 2。ほかの commandは `-h` が exit 0
- 修正後: `go test ./cmd/gom -run 'TestUsageListsAllSubcommands|TestSubcommandHelpExplainsPositionalArgs' -count=1` pass
- `gom list` は `cmp/list/option/result/str` を出力
- `gom explain --format text` は error code index、`gom explain --format text E0301` は説明とexampleを出力
- `gom schema` は JSONとして parse可能
- `gom guide` は embedded guide file一覧を出力

## D-3 README 仮置き

v0.1.0向け最小版として、READMEは次を持つ状態にした。

- 言語の目的・現状と生成Goの位置づけ
- release install、zero-config `gom run`、`gom init` project quick start
- release binary / source checkout binary の dependency 解決の違い
- 主要commandと diagnostics入口
- tutorial、agent guide、spec/design/decisions、examplesへの link map

D-3の最終化ではなく仮置きなので、文章の最終 copyedit、公開後の version更新方針、D-4決定に伴う link map調整は残る。

## D-4 module配置の仮置き判断と blocker

現行配置は次の役割分担として読むのが自然だった。

- `tutorial/`: repository内で実行できる言語tour。generated `.go` は commitしない
- `examples/gist-cli` / `linkcheck` / `rgrep`: repository内 use-case fixture。生成物は temp outputで使う
- `examples/module-layout/`: module/publish boundaryを示す template的example。`textkit` は publishable library artifactとして `.gomi` と generated `.go` を commitし、consumerはその利用を示す

この仮置きに対し、v0.1.0前に潰すべきだったのは artifact freshnessの穴だけと判断した。`gom-app/main.go` は commit済みなら staleを許さない必要があるため、最終policyを決めずに freshness gateだけ追加した。

最終D-4へ残す blocker:

- generated `.go` commit/ignore policyが tutorial・CLI examples・library・consumer appでまだ説明しきれていない。現状は「publishable library artifactはcommit」「tutorial生成物はignore」「consumer app exampleもcommit済み」という混合状態
- `examples/module-layout` は repository self-containedのため local `replace` を持つ。copy templateとして主役にするなら、release versionへの書き換え方と `replace`除去をどこで教えるかが未決
- external dependencyを持つ example、実publish/versioning、multi-package application、workspace siblingは未着手
- `gom init` の advanced semantics（既存moduleへのadditive edit、checksum、workspace）をREADMEへどこまで出すかは、module配置の主役が決まってからでないと重複する

これらは v0.1.0 toolchain releaseを止める blockerではないが、公開後の利用者導線を厚くする前に決める必要がある。

## 検証

- `gofmt -l .` — clean
- `git diff --check` — clean
- `go vet ./...` — pass
- `go test ./...` — pass
- `sh scripts/check-sumtype.sh` — pass（testdata canaryの missing-variant detectionも確認）
- `sh scripts/check-staticcheck.sh` — pass
- `go test ./internal/stdlib -run TestStdlibGeneratedFilesAreFresh -count=1` — pass
- `go test ./examples/module-layout -run TestModuleLayout -count=1` — pass
- `go test ./tutorial -count=1` — pass
- README quick start smoke — zero-config / init projectとも `hello`
- module外 `gom run` smoke — `proxy-ok`、scratch `go.mod` cleanup確認

## 残件

- W72-Aは lane Aで実装する。nested result shapeの扱いは lane A後に再評価
- tag/publish後の proxy smokeは podhmoが runbookで行う
- D-3/D-4は最終化ではなく仮置き。D-4 blockerは上記のとおり
- issue #401の close判断、issue #1の最終README判定はこのlaneでは行わない
