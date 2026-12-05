# wave92 prompts

- 日付: 2026-12-05
- 状態: 草案（採否未決。2026-12-05時点ではpodhmoは「まだ次のwave用のpromptsを決めない」と回答）
- 入力: [wave91 round](2026-12-05-wave91-round.md)、TODO、open-questions、implementation-gaps、problems棚卸し

## lanes

### A. concept catalogの実利用dogfoodと入替基準を作る（小・調査）

wave91 lane Dでcatalogは20件上限まで埋まった。実際のagent/ユーザー導線で`--search`のhit精度と不足語を観察し、どのentryを残し・入替えるかの基準を作る。新規entry追加は結果次第でよい。自動提示はlane Cのdecisionどおり前提にしない。

wave91 closeout後の予備集計では、go/ast書き換えsession（PR #465/#565/#584系）でE0401/E0301/E0101/W0501が観測された。既存`match-patterns`/`curried-application`/`go-conv`とlane D追加の`go-slice-ownership`は需要実証があるが、E0101の改行・block/match arm区切りに対応するconceptは未収録だった。`record-spread-arguments`と`concurrency-primitives`はこのworkloadでは利用・error evidenceがなかった。再検討時は`newline-and-block-separation`系conceptの追加と20件上限内の入替を検討しつつ、go/astがconcurrencyを使わないbatch処理である偏りを明示する。

### B. CI test cache/race対象の計測lane（中・調査）

open questionsにあるCI高速化のうち、`go test` cacheとrace対象分割のどちらが安全に効くかを現行CIログとローカル計測で比較する。cacheを使う場合の入力追跡漏れ検出、race対象packageの機械的判定方法だけを設計し、CI変更は採用時のみ最小実施する。

### C. `gom install`の設計調査を行う（中・調査）

wave91では見送った項目。外部module/install先/cache/Go module version解決の境界を調べ、v1に入れるかどうかの判断材料を作る。`go install`互換の程度、Gom package artifactとgenerated `.go`の扱い、stdlib/toolchain version一致性を論点に含める。実装しない。

### D. concept explanation導線の受け入れ事例を集める（小・調査）

lane Cではconcept自動提示を不採用としたが、判断は説明文の静的監査中心だった。実際の compile error セッションでcurated explanationが不足する例を集め、不足があれば`gom explain CODE`限定のprimary concept表示を再評価する。採用でもdiagnostic streamとJSON schema拡張は対象外。

## 明示的な見送り候補

- labeled run reorder/E0401 wording — wave90 closeoutで現行spec/fixture済みと確認
- Unicode一般処理 — string byte surface decisionで対象外のまま
- `gom inspect` reference index/rename/workspace fuzzy search — 現行forward navigation scope維持
- stdlib `str`の追加操作 — 需要の具体例がない限り見送り
- test performanceの広い継続改善 — Bの採否判断材料に限定し、包括programにはしない

## 採否状況

採否未決。podhmoが次waveの開始や採否確認を求めるまではインタビューしない。A/B/C/Dはいずれも未採用であり、再検討時はこの草案を入力として使う。
