# CI とテストのボトルネック調査（2026-12-05）

- 目的: CI（`.github/workflows/ci.yml` の `check` job）と `go test` を速くするため、どこに時間が掛かっているかを計測して記録する。規範ではない
- 関連: [problems/2026-11-05-slow-tests](../../problems/2026-11-05-slow-tests.md)（テスト本体の高速化の既存記録）、[decisions/2026-11-05-test-performance](../../decisions/2026-11-05-test-performance.md)
- 計測環境: ローカルは 4 vCPU の Linux コンテナ、Go 1.27.0。CI は GitHub-hosted `ubuntu-latest`（4 vCPU）、Go 1.27.4

既存の slow-tests problem は「テストのプロセス内で何が遅いか」を主に扱ってきた。本メモは CI のワークフロー全体と、race 検出器・ビルドキャッシュという **テストコードの外側** を中心に見る。

## 1. CI の内訳（main の run 47462630550、2026-12-05）

`check` job は全 step が直列で約 4 分 35 秒。

| step | 所要 |
| --- | --- |
| checkout / setup-go（cache 復元込み） | 約 7s |
| `go vet ./...` | 30s |
| `go test -race ./...` | **148s** |
| go-check-sumtype（ツールの `go run` ビルド込み） | 20s |
| staticcheck（ツールの `go run` ビルド込み） | 41s |
| experiments の vet + test | 24s |

fuzz (advisory) job は別 runner で並列に約 2 分 50 秒。

### 仮説 H1: setup-go のキャッシュが実質的に効いていない

setup-go の既定キャッシュは key が `go.sum` のハッシュだけで決まる。同じ key のキャッシュは上書きされないので、**`go.sum` が最後に変わった時点の GOCACHE が永遠に復元され続ける**。実際ログには `Cache hit ... Cache Size: ~46 MB` とあり、ローカルで `go test -race ./...` 一回分の GOCACHE が約 810MB になるのと比べてほぼ空。sumtype/staticcheck のツールも毎回 `go: downloading ...` からビルドしている（ツールの依存は go.sum に無いので module cache にも入らない）。

ローカルでの比較（`GORACE=atexit_sleep_ms=0`、`-count=1`）:

| GOCACHE | `go test -race -count=1 ./...` |
| --- | --- |
| 空 | 124.7s（user 6m39s） |
| 温まっている | 43.5s（user 2m12s） |

**差の約 80 秒はコンパイル（race 計装済みパッケージ・テストバイナリ）と、テストが子プロセスで行う生成 Go の `go build`/`go run` のキャッシュミス。** CI の 148s はほぼ「空」側に相当する。→ 有望度: 高。

### 仮説 H2: race 検出器の終了時スリープ

race 検出器（TSan）は既定で `atexit_sleep_ms=1000`、つまり **race 有効のプロセスは終了時に 1 秒眠る**。CI ログで、テストの無いパッケージまで軒並み `ok ... 1.0xs` になっているのはこれ。

| 計測（温まった GOCACHE） | 既定 | `GORACE=atexit_sleep_ms=0` |
| --- | --- | --- |
| `go test -race -count=1 -run '^$' ./...`（ビルド済み・テスト0件） | 13.1s | 3.8s |
| `go test -race -count=1 ./...` | 51.3s | 43.5s |

スリープは「他スレッドの race 報告を待つ」ためのもので、テストの終了は `go test` 側が待つので報告を取りこぼす心配は無い（終了コード 66 で失敗する挙動も変わらない）。→ 有望度: 高（ほぼ無リスク）。

### 仮説 H3: step が直列

vet / sumtype / staticcheck / experiments は test と独立なのに同じ job で直列に走っている。別 job に分ければ critical path は test 1 本になる（各 job に setup の数秒が乗るだけ）。→ 有望度: 高。

## 2. テストスイート本体

ローカル、温まった GOCACHE での 3 条件（単位 秒。パッケージ並列下の Elapsed なので CPU 競合を含む）。

| パッケージ | race | race + GORACE | race なし |
| --- | --- | --- | --- |
| internal/build | 53.3 | 38.3 | 26.9 |
| cmd/gom | 30.0 | 29.7 | 27.1 |
| internal/fuzzutil | 21.3 | 22.4 | 2.7 |
| internal/format | 17.9 | 21.5 | 3.4 |
| internal/goimport | 11.2 | 5.4 | 6.0 |

全体: race 51s / race+GORACE 43.5s / race なし 38s。`-short` は 5s。

user 時間 2m12s を 4 コアで割ると約 33s で、温まった状態のスイートは **CPU で頭打ち** になっている。

### 仮説 H4: race 計装で数倍遅くなる「純粋 CPU」テスト

race の有無で 5 倍以上違うテスト:

| テスト | race | race なし | 中身 |
| --- | --- | --- | --- |
| fuzzutil TestVetUnusedResult | 22.3 | 2.7 | スニペットごとに `importer.ForCompiler(fset, "source", nil)` を新規作成し、fmt 等の標準ライブラリを **ソースから毎回型検査** |
| format TestRepoFiles | 15.4 | 2.3 | リポジトリ中の全 `.gom` を format |
| build TestSpec | 8.7 | 1.7 | spec fixture をインプロセスでコンパイル |
| build TestDiffEvalRecursion | 6.2 | 1.1 | |
| build TestGolden / GoldenSourceMap | 3.7 / 3.8 | 0.7 / 1.0 | |

TestVetUnusedResult は importer の共有で race の有無に関わらず大半が消えるはず（同じ標準ライブラリを何度も型検査している）。→ 有望度: 高。

### 仮説 H5: 子プロセス主体の E2E

cmd/gom の TestEndToEnd_GoCallsGom（約 12–18s）と TestEndToEnd_RealWorldPrograms（約 11–16s）は race の有無でほとんど変わらない = 子プロセスの `go build` 待ち。既存の slow-tests problem で bundled runner 化した手法が使えるか要確認。→ 有望度: 中。

## 3. 方針（この順で潰す）

1. H2: CI と Makefile に `GORACE=atexit_sleep_ms=0`
2. H1: GOCACHE を `actions/cache` の rolling key（`restore-keys` で前回分を拾い、毎回新しい key で保存）で永続化。ツール（sumtype/staticcheck）のビルドも含めて温める
3. H3: check job を test / lint 系の並列 job に分割
4. H4: TestVetUnusedResult の importer 共有、その他 race で重い純粋 CPU テストの見直し
5. H5: E2E の子プロセス削減

結果は以下に追記する。

## 4. 実施結果（2026-12-05 追記）

| # | 変更 | 効果（計測） |
| --- | --- | --- |
| H2 | CI・`make test` に `GORACE=atexit_sleep_ms=0` | ローカル warm 51.3s → 43.5s |
| H1 | `.github/actions/setup-go-cached`: job 種別ごとの rolling key で GOCACHE / GOMODCACHE / staticcheck cache を復元、main push（と何も復元できなかった run）で保存 | CI の test step 148s → 75s、vet 30s → 1s（同一コード、warm 復元） |
| H3 | check job を test / lint / experiments / fuzz の並列 job に分割 | CI 全体 4m35s → 1m24s（warm） |
| H4 | fuzzutil の vet テストで source importer を共有 | TestVetUnusedResult 22s → パッケージ全体 2.5s（race） |
| 新 H6 | TestEvalCompiledDiff: 非停止 seed 1 件の native 実行が 4s timeout × 2 回 = 8s を占めていた。timeout した run は繰り返さず、eval 側が既に fuel 切れなら 1s 上限 | 11.1s → 4.7s（race、単独） |
| 新 H7 | cmd/gom・tutorial・examples の子 `go build/test/run` に `-trimpath`。毎回新しい TempDir に fixture をコピーするため、パスが action ID に入り **コンパイル・リンク・vet・test 結果・`go run` 実行ファイルが run をまたいで一切再利用されていなかった**。realworld は 9 回の `go build -o` を 1 回の `go build -o bin/ ./...` に | RealWorldPrograms 8.5s → 3s、GoCallsGom 8.7s → 5.9s、tutorial 6.8s → 4.7s、examples 各 ~6s → 3.3–4.1s（warm） |
| 新 H8 | fuzz target の seed corpus 再生（`go test` 時は通常テストとして seed を流す）が直列で、しかも fuzz target はパッケージの全テストの後に走るので純粋な末尾時間だった。`fuzzutil.SandboxPool` で最大 4 子プロセスに分け、seed 入力で `t.Parallel()`（fuzzing 中は 1 子・no-op） | internal/build 単独 25.7s → 17.1s |
| 新 H9 | sumtype / staticcheck スクリプトが module ごとに `go run tool@ver`（約 23 回）。ツールを一度 `go install` して module 群を並列解析 | warm: sumtype 15s → 9s、staticcheck 3s → 2s |
| 新 H10 | test job を 2 runner に shard（`scripts/test-shard.sh`、重み付き greedy で全パッケージを必ずどこか 1 つに割当） | ローカル warm: 23.8s / 22.8s（非 shard 約 40s） |
| 新 H11 | fuzz (advisory) job が 5 target × 25s を直列に回し約 2.5 分で workflow 全体の律速だった。target ごとの matrix job に | 1 job ≈ 35–40s |
| 新 H12 | `go test -vet=off`（lint job の `go vet ./...` が上位互換）、TestEvalMatchesCompiled を parallel 化（private loader）、TestGeneratedInfer の 2 mode を parallel subtest 化 | internal/build 単独 16.9s → 15.1s |

### CI 全体の推移（PR #595 の run、warm）

| 時点 | workflow 全体 | test step |
| --- | --- | --- |
| main（変更前） | 4m35s | 148s |
| 永続キャッシュ + job 分割 + GORACE | 1m24s | 75s |
| + diff timeout / -trimpath / seed 並列 | 1m14s | 52s |
| + 2 shard + fuzz matrix + 残り | **45s** | 31s / 23s（shard 0 / 1） |

### 検討して見送ったもの

- gom バイナリのビルドを `go run -exec cp` の実行ファイルキャッシュに乗せる: `go build -o` が 0.45s で効果が小さい。しかも `-trimpath` は gom の `compileTimeSourceRoot`（`runtime.Caller` でソースルートを探す）を壊すので gom 自体には使えない
- internal/build の残り: 非 race のインプロセス CPU は 8.2s 中 3.3s しかなく、残りは子プロセス（sandbox の race バイナリ・`go build`）。race 下ではインプロセス部分が数倍になる。これ以上は race の掛け方（open-questions）か、`goimport` の export data decode / `srcStat` の loader 間共有（problem の P1）が必要
- sandbox 子プロセスの起動コスト: 約 30ms で無視できる

### 注意点

- PR の run は main のキャッシュを読むだけで保存しない（容量を PR で食わないため）。キャッシュ名を変えた直後の run だけは何も復元できないので、その run は自分で保存して以後の run が温まる
- `-count=1` を CI でも明示した。永続キャッシュで test 結果キャッシュが効くようになると、子プロセス経由の入力を追跡しない E2E が古い成功を再生しうるため。外すかどうかは open-questions に記録
- staticcheck の解析キャッシュは実行ファイルのハッシュで salt されるので、`go run` から `go install` に変えた直後は一度ミスする

### 追記: `-count=1` の経緯と子プロセスの `go test`

`-count=1` には経緯がある。コンパイラのテストは、test cache から見て入力が変わっていなくても結果が変わりうる（子プロセスや生成 Go が読む runtime/stdlib は追跡されない。TODO-archive の tutorial stdlib 追跡 bug、wave81 round の「codegen 変更後は `-count=1`」）。変更前の CI は `-count=1` 無しでも、キャッシュが実質空だったので毎回実行されていた。永続キャッシュを入れた以上、トップレベルの `-count=1` は必須。

さらに H7 の `-trimpath` で、テストが子プロセスとして回す `go test`（cmd/gom の GoCallsGom / multifile、goimport、examples）も run をまたいで `(cached)` を返せるようになっていたため、それらにも `-count=1` を付けた。再利用するのはコンパイル・リンク・`go run` 実行ファイルのビルド成果物だけで、テストの判定は再生しない。速度はほぼ変わらない（効いていたのはビルドの再利用）。
