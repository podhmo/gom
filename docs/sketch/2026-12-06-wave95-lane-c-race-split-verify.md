# wave95 lane C 検証: race対象分割trial

- 目的: AST registryのtarget 5 packageだけへraceを絞る分割のbenefitを測り、採否を決める
- 検証日: 2026-12-06
- 決定: [race-target-split-rejected](../decisions/2026-12-06-race-target-split-rejected.md)

## Trial

targetはregistryどおり`./cmd/gom ./internal/build ./internal/fuzzutil ./internal/goimport ./rt`。残り39 packageはraceなしとした。測定は`GOMAXPROCS=4`、`GORACE=atexit_sleep_ms=0`、`-count=1 -vet=off`。coldはfresh `GOCACHE`、warmは同じcacheでの2回目。`go list`からtarget 5 pathをexact matchで除くtrial commandを使った。

## 計測

CPUは`user+sys`。split合計はrace/non-race両commandの合算である。

| case | wall sec | CPU sec | 備考 |
| --- | ---: | ---: | --- |
| full race cold | 81.86 | 516.23 | fresh cache |
| full race warm | 23.73 | 149.05 | warm cache |
| split cold non-race | 46.36 | 299.88 | 39 packages |
| split cold race | 48.08 | 236.76 | target 5 packages |
| split cold total | 94.44 | 536.64 | full coldよりwall +15%、CPU +4% |
| split warm non-race | 8.32 | 34.47 | 39 packages |
| split warm race | 17.94 | 111.40 | target 5 packages |
| split warm total | 26.26 | 145.87 | full warmよりwall +11%、CPU -2.1% |

parallel job化できればwarm wallはmax(8.32, 17.94)=17.94sに見えるが、現行CIは既にfull raceを2 shardへ分割している。target側にはweightの大きい`internal/build`と`cmd/gom`が両方入るため、単純な2 way splitでもtarget側がcritical pathになる。coldではinstrumented/non-instrumentedの重複compileが入り、総costは悪化した。

## Coverage評価

child processとしてbuild/runされるgenerated binaryは、現行full raceでも自動ではinstrumentされない。したがってchild-process coverageはsplitで変わらない。一方、examples/tutorial系のtestは同じprocess内で`internal/build`やimport loaderを使う。splitではこれらのnon-target test binaryがraceなしになるため、target packageのshared stateを非target経路で叩くin-process coverageは失われる。registryはsignalのあるpackageを網羅できるが、どのnon-target testがtarget codeを意味深く並行実行するかは示せない。

## 結論

benefitが小さく、cold costとin-process coverage uncertaintyが大きいためrace分割は不採用。AST registry gateは新規並行signalの完全性guardとして維持する。
