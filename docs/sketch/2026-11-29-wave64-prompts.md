# wave64 prompts

状態: 採択済み（2026-11-29。wave63 closeout インタビューで lane A–F をすべて採用。採用順は草案どおり A → B → C → D → E → F）

根拠: [wave63 round](2026-11-29-wave63-round.md)

採用順: A → B → C → D → E → F

## lane A: EXTERN-1 `@extern` backing type witness を実装する

wave63 lane D の follow-up TODO。non-embed の `@extern fn` / `@extern let` ごとに、宣言型の Go 表現で backing を参照する未使用 witness を generated `.go` へ emit し、unused backing の missing/signature drift も `go build` / `go test` で検出できるようにする。generic backing、Unit パラメータ、emit-name collision suffix、`//gom:embed` 除外、golden を確認する。`gom check` 自体に handwritten Go の parse/typecheck は入れない。

## lane B: compile fuzz の mutation-time `@extern` input を skip する

wave62 lane B review で確認された false positive の小さい bug fix。`FuzzCompile` の除外は初期 seed にだけ効くため、mutation が `@extern` declaration を作ると handwritten Go backing 欠落を generated-output typecheck failure と誤判定しうる。oracle 対象外入力として compile 前に skip し、回帰テストを付ける。

## lane C: BENCH-2 match constructor matrix benchmark を追加する

wave63 lane E の follow-up TODO。constructor 数（2/4/8 程度）、payload 数（0/1/2）、nested match の有無を変える generated/handwritten pair を `bench/` に追加し、match の 1.32x baseline が type switch 自体か payload lowering かを分離する。CI 実行や閾値 failure は入れない。

## lane D: D-5 tutorial static HTML generator を実装する

wave63 lane F の follow-up TODO。`tutorial/README.md` と numbered `.gom` fixture から small Go generator で static HTML を生成し、index/prev/next/current position/mobile/keyboard navigation を備える。tutorial prose と executable fixture の source of truth を fork せず、生成 HTML は commit しない。comment extraction 規則と navigation acceptance test を先に決める。外部 static site tool や永久 dependency は入れない。

## lane E: Go 式 case-based visibility を調査する

open question。Go 式の大文字 export / lowercase unexported を Gom の値名へ導入すると `.gomi` 所有モデルを簡略化できるか調査する。公開関数も lowercase が普通の現行表面、既存コード、`.gomi` の必須性、型・`let`・member の扱い、移行規則、`gom fmt` / `gom fix` 支援を比較する。実装はしない。

## lane F: library/module boundary example を調査する

open question。wave63 lane B の generated `.go` placement decision を前提に、external module から使う library example を examples/tutorial/testdata のどこへ置くか調査する。third-party dependency、`.gomi` public API、handwritten Go consumer、`@extern` backing layout、multi-package application のうち何を example に含めるべきかも整理する。実装はしない。

## 候補外

- D-3 README / D-4 module 配置最終整理: D-5 と module boundary example の後
- 大規模 generated-code performance suite: BENCH-2 結果が出るまで保留
- case-based visibility 実装: lane E の調査採択なしには入れない
