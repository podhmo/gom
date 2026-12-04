# wave89 lane C: FuzzCompilePackageContext 検証

- 日付: 2026-12-05
- 対象: [compile fuzzにimmutable package-context targetを追加する](../decisions/2026-12-04-compile-fuzz-package-context-target.md)

## 実装内容

`FuzzCompile`は変更せず、`internal/build`へ別target `FuzzCompilePackageContext`を追加した。入力はdecisionどおり`input[0]`のcontext mode（mod 3）と`input[1:]`のmutable caller sourceである。context fixtureはmodeごとにimmutableで、mutation対象はcallerだけである。

- mode 0: immutable sibling `.gom`とmutable callerを`CompileFiles`の1 package unitへ入れる
- mode 1: temp module内にfixed import path `example.com/fuzzctx/dep`のimmutable dependencyを一度だけ用意し、mutable callerをfixed import経由でcompileする
- mode 2: immutable `@extern` declarationとimmutable handwritten Go backingを用意し、mutable callerをfixed extern APIとともにcompileする

generated-output oracleは既存`FuzzCompile`と同じparse/typecheck/vet-equivalentへ寄せ、mode 2ではgenerated filesだけをvetし、handwritten backingはtypecheck inputにだけ含める。mutable callerに`@extern`を含む入力はcompile前にskipする。

`make check-fuzz`へtargetを追加し、`scripts/file-fuzz-issues.sh`のregistry対応へ`knownPackageContextBugs`を追加した。

## 検証

- `go test ./internal/build -run TestPackageContextHarnessSeeds -count=1 -v`: PASS
  - 3 modeのseedがcompiler diagnosticsなしでgenerated Goを作り、generated-output oracleを通る
- `go test ./internal/build -run '^FuzzCompilePackageContext$' -count=1 -v`: PASS
  - seed corpus replayがPASS
- `GOMEMLIMIT=2GiB go test ./internal/build -run='^$' -fuzz='^FuzzCompilePackageContext$' -fuzztime=3s -parallel=2`: PASS
  - 3秒のbounded smokeで17307 exec、failureなし

## 境界

依存package implementation、file framing、extern signature/backingはmutationしない。`FuzzCompilePackageContext`はpackage-unit結合部のfuzz coverageを追加するが、deterministic `CompileFiles` tests、driver/tutorial integration、`go build`/`go test`によるextern backing検証を置き換えない。
