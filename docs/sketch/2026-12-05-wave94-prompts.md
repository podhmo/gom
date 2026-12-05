# wave94 prompts

- 日付: 2026-12-05
- 状態: 採択済み（2026-12-05、A-H全採用）
- 入力: [wave93 round](2026-12-05-wave93-round.md)、[CI cache/race境界](../decisions/2026-12-05-ci-test-cache-race-boundary.md)、TODO、open questions

採否: podhmoと対話のうえA-H全採用（2026-12-05）。

実行順（提案、具体実装→調査の順）: E → F → A → G → D → H → C → B

- E/Fはbugfixとwarning追加の確定実装がありfail fastしやすい
- AはCI cacheの確定実装、Gは計測+guide反映の確定作業
- D/Hは小さい調査、C/Bは中規模の調査・prototypeなので後半へ

## lanes

### A. PR CIでtest result cacheを有効化する（小・実装）

wave93 lane Bでchild process input trackingとmeta-testが入り、PR CIではouter `go test`の`-count=1`を外せると判断した。workflowをPRとmain pushで分け、PR側は`go test -race -vet=off`でtest result cacheを使い、main push側は`-count=1`を残す。stale化したworkflow commentも更新し、初回PRでcache hit/missの挙動を確認する。race対象分割やexperiments moduleのcache方針変更はこのlaneでは行わない。

### B. race対象のASTベース機械判定を作りrace分割可否を決める（中）

現行CIは全root module packageへ`-race`を掛ける。wave92 decisionの再検討条件どおり、Go ASTで`go` statement、channel send/receive、`sync` importを見る機械判定を作り、`testdata`やgenerated Go文字列をnoiseから除外する。まず`cmd/gom`、`internal/build`、`internal/fuzzutil`、`internal/goimport`、`rt`を保守的allowlistとし、新規並行コードを足したpackageが未登録ならCIがfailする境界をprototypeする。分割自体を採用するかは判定精度と保守コストを見てdecisionへ記録する。

### C. compile-only検査の`go/types`化を調査する（中・調査）

compileだけを確認するE2Eはchild process `go build`を起動しており、linkや実行が不要な検査ではprocess起動とfilesystem出力が重い。generated Goを`go/types`で直接検査できる範囲、export data/importer境界、`rt`/`stdlib`扱い、diagnostic fidelityを調査する。対象testを絞ったprototypeが有効ならdecision化し、無効なら不採用理由を記録する。test cache input trackingやCI cache化は別lane前提とし、このlaneではworkflowを変えない。

### D. fuzz advisoryの実行頻度を決める（小・調査）

1 target 1 runner化でwall timeは約25s + setupになったが、5 runner分のCPU時間はPRごとに消費する。advisoryでissue起票はmain pushだけなので、PRごと・main push・定期実行のどこで何を回すかを決める。最近のfailure/findings頻度、PRでの早期発見価値、runner costを確認し、現行維持または頻度削減をdecisionへ記録する。fuzz targetのbug修正は行わない。

### E. lambda返り値のscope escape panicを修正する（小〜中・bugfix）

wave93 closeout検証中のlocal fuzzで、`fn a()->A=(fn()->Scope.defer A)`形が`check.escape`の`escWalk` nil pointer panicを起こす新規bugを検出した。corpusとknownBugs/TODO登録は済み。compilerはinvalid inputでもpanicせずdiagnosticを返す必要があるため、red fixtureで再現を固定し、escape解析のnil扱いを修正する。修正後はknownBugs entryを外し、corpusをlive regression seedとして残す。

### F. `.gomi` private claim robustnessを整える（小〜中・実装+調査）

gom-usecasesの証拠: contradictory private claimがwarningなしで落ち、accidental public declarationの連鎖がdownstreamの破壊まで進む。exact claim driftはinternal refactorごとにmanual canonical updateを要求する。第一歩はTODOで確定: contradictory claim落下へのwarning（W0005 sibling）。第二歩は調査: W0005 structured dataへのcanonical replacement同梱、または`gom info` dry-run/reportモード — `fn`/`let` durable claim decisionを崩さず運用コストを下げる境界をdecisionへ書く。

### G. witness width/performance計測 + idiomatic guide同期（小〜中）

TODOに2件確定登録済み: (1) benchへのdeep binary chain + witness field数増加シナリオ、eager projectionがいつ破綻するかの計測; (2) goparserのwitness/tree/state-sumパターンのidiomatic-gom guide反映。1 laneにまとめ、先に計測してから結果をguideへ書く。goparser側は変更せず、gom repo側のみ。

### H. generated artifact review noise削減を調査する（小・調査）

`//line`シフトで小さな`.gom` diffが数千行のgenerated diffを生む。byte reproducibilityは解決済みだがreviewabilityは別軸。line-directive粒度/metadata block分離/reviewer toolingの選択肢を調べ、決定可能ならdecisionへ書く。安い勝ちがなければ証拠を集めて閉じる。

## 台帳同期メモ

- lane Aはwave93 lane B残件としてTODO登録済み。採択されても重複登録しない
- lane B/C/Dは調査または設計判断を含むため、採択時もTODOへは実装確定分だけを登録する
- lane Eのbugはwave93 closeoutでTODO登録済み。採択されても重複登録しない
- lane F/G/Hはgom-usecases観測由来。FとGの中核作業はTODO登録済み、Hはopen questionの調査のみ — 不採択でもledgerには残る
- lane Aを採択しない場合はTODOの残件をopen questionへ戻すか、明示的な見送りとして記録する

## 明示的な見送り候補

- concept catalog追加とsearch keyword補完 — wave93では不採用。catalog上限超過や具体missが再度観測されるまで優先しない
- complex `match` scrutinee formatter layout — wave93 lane Fで現行維持と決着。再検討条件はdecisionへ記録済み
- `gom install`実装 — v1では公開しない。source-only install需要が具体化してから再検討
- publish artifactの実publish tagging/release automation — wave93 lane Cはdocs/example整備まで。実release運用の需要が出てから扱う
