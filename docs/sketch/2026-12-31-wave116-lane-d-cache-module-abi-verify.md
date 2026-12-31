# wave116 lane D検証 — build cache ABI keyをmodule contextへ寄せる

- 日付: 2026-12-31
- lane: [wave116 prompts](2026-12-30-wave116-prompts.md) D
- 状態: 検証メモ（規範ではない）

## 問い

`gom build` の永続cache keyがrt/stdlib ABIとGo環境をinvocation cwdの1値として評価していた。compile側はmodule-awareに解決するため、cache keyもpackage dirのmodule contextへ寄せられるか。

## red 確認

実装前に `TestCacheKeyUsesModuleReplacementContext` を追加し、異なるgom replacementを持つ2つのtemp moduleで `cacheKey` が同値になることを確認した。

## 実装

- `buildCache` の environment key を invocation全体の1値から `(go.mod dir, go.work)` に対応するGo loader pool単位のmemoized keyへ変更した。
- `cacheKey(dir)` は `go list` / `go env` を対象package dirで実行する。invocation cwdが別moduleでも、対象moduleのreplace/workspace解決を使う。
- rt/stdlib resolution failureと`go env` failureを空入力として扱わず、keyへ明示的に畳み込む。`GOFLAGS=-mod=mod` 時のABI probeはgo.modを更新しないようreadonly解決へ切り替える。
- regression testは2つのtemp moduleが異なるgom replacementを持つことを固定し、failed resolutionのkeyが安定かつsuccessful resolutionと分かれることも確認する。
- designのcache key説明をmodule-context化へ合わせた。

## 検証

- `go test ./cmd/gom -run TestCacheKeyUsesModuleReplacementContext -count=1`
- `go test ./cmd/gom -run 'TestBuildCache|TestCacheKey|TestCanonHash' -count=1`
- `gofmt -l .`（出力なし）
- `go vet ./...`
- `go test ./...`

## 残件・scope外

- cache hit時のoutput trust、warning diagnostics replay、cache shard内並行干渉はscope外のまま。
- compile側loaderは`GOFLAGS=-mod=mod`指定下では従来どおり`go list`がgo.modを更新しうる。cache keyのprobeはreadonly化したが、compile時に起きたmutation自体の抑止はscope外。module file mutationはcompile-time observation / commit-time revalidationがmissまたはcommit拒否へ倒す。
- per-module key化で同じinvocation内のcache key計算回数は増えうるが、pool単位のmemoizeでloader共有単位と同じ粒度に抑える。
