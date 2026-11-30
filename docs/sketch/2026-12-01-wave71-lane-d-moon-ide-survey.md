# wave71 lane D moonbit `moon ide` 調査

- 日付: 2026-12-01
- 調査対象: moon 0.1.20261126 / moonc v1.0.0-rc1+3c0520448
- 方法: `moon ide --help`・各 subcommand helpを読み、probe module `/tmp/moonideprobe` で主要コマンドを実行した

## 結論

`moon ide` は Hoogle 的な検索コマンドではなく、compiler-aware な semantic navigation CLI群である。gom が真似る価値があるのは、まず **source position から hover / definition を JSONで返す最小 vertical slice** と考える。workspace全体の fuzzy search、registry込み API doc search、rename、reference index、codelens は現時点では過剰である。

## コマンド群

| command | 機能 | UX上の特徴 |
| --- | --- | --- |
| `peek-def` | symbolまたは source position から定義へ jump | queryだけでなく `--loc path[:line[:col]]` を受ける。human outputは定義前後の source context、 `--json` は path+rangeだけの配列 |
| `find-references` | symbolの参照を列挙 | definitionは既定で除外、`--include-definition`で追加。JSONは `is_test` を持ち、test参照と本参照を区別する |
| `rename` | semantic rename patchを計算 | 既定は patch表示の dry-run、`--apply` でファイル rewriting。まず編集内容を見せるUX |
| `hover` | source positionの型と docを表示 | line必須。`--loc` を繰り返して batch queryでき、entryごとに result/errorを返す。一部失敗で exit status 1 |
| `outline` | fileまたは package directoryの構造を表示 | declaration snippetと行番号だけの軽い出力 |
| `analyze` | public APIごとの dependent内 usage countを表示 | dead public APIや公開面の利用状況を見る逆向きのレポート |
| `doc` | exported APIと documentationを検索 | queryは package (`@json`)・`String::length`・wildcard (`*parse*`)。module, core, registry symbol indexをまたぐ |
| `workspace-symbols` | workspace top-level symbolを fuzzy検索 | LSP `workspace/symbol` と同じ matching。JSONは name/kind/location |
| `codelens` | declarationの参照 CodeLensを JSONで出す | editor UIのデータソース。local referenceと global referenceを分ける |
| `gen-symbols` | 現在packageの symbol tableを `symbols.jsonl` に書く | 対話利用ではなく tooling/test向け index artifact |

## probeで確認した出力例

probeでは root packageの `pub fn add` を executable packageの `helper` から呼んだ。

- `moon ide peek-def --loc cmd/main/main.mbt:4:8 --json`
  → `[{"path":"/tmp/moonideprobe/moonideprobe.mbt","range":"3:8-3:11"}]`
- `moon ide find-references --loc cmd/main/main.mbt:10:12 --json`
  → `[{"path":"/tmp/moonideprobe/cmd/main/main.mbt","range":"10:11-10:17","is_test":false}]`
- `moon ide hover --loc ... --json`
  → `{"range":"10:11-10:17","contents":["```moonbit\nfn helper(x : Int) -> Int\n```","\n Adds one to x."]}`
- `moon ide analyze`
  → `pub fn add(Int32, Int32) -> Int32  // usage: 1 (0 in test)`
- `moon ide rename helper plus_one --loc ...`
  → applyせず patch形式で definitionと use siteの両方を提示した
- `moon ide doc '@json'`
  → package内の exported symbolsを型 signature・impl・deprecated注記つきで列挙した
- `moon ide doc '*parse*'`
  → coreだけでなく `moonbitlang/x` registry packageまで横断検索した

semantic queryは `foo`・`@pkg.foo`・`Type::member`・`@pkg.Type::member`・`Trait::method for Type`。probeでは `@moonideprobe.add` は解決できたが、import aliasそのものの `@lib.add` は queryとしては解決できなかった。曖昧さ・shadowing・local variableがある場合は、queryより `--loc` で exact positionを渡す設計になっている。

## UXパターン

- 既定で compiler checkを走らせ、 `--no-check` で cached/既存状態に対する軽い照会へ切り替える
- human-readable outputと `--json` を両立させる。JSONは最少情報（path, range, contents, is_test）で agentが消費しやすい
- rangeは 1-based `line:col-line:col`、pathは absolute
- symbol queryだけに頼らず、exact source positionを第一級入力にする
- renameのように破壊的操作は patch previewを既定にし、 `--apply` を明示させる
- batch入力（複数 `--loc`）と per-entry errorを持ち、agentが部分失敗を処理できる
- test参照を `is_test` で区別する

## gom現状との差分

gomには `gom check` / `dump` / `fix` / `info` / `explain` はあるが、compiler-awareな definition/hover/reference CLIはない。`dump` は compiler開発者向けIRで、利用者や agentが source symbolを辿るUIではない。`info` は package interface inspectionであって、local definitionや use site navigationではない。

## 真似る価値のある最小 scope案

次候補に進めるなら、scopeは次に絞る。

1. `gom ide hover --loc FILE:LINE:COL --json`
   - exact positionの tokenを resolveし、型・doc comment・defined-at spanを返す
2. `gom ide peek-def --loc FILE:LINE:COL --json`
   - 同じ resolution infrastructureで definition spanだけを返す
3. human outputは最小限でよい。JSONを先に安定させる
4. 対象はまず同一package/unit内。Go imported symbolは definitionを Go sourceへ張れない場合でも型と imported symbol情報を返せばよい

この2 commandは resolver/checkerの型付きASTと spanを共有でき、reference indexや rewrite infrastructureなしに vertical sliceを作れる。agentが「この名前は何か」「どこで定義されているか」を compiler-awareに確認する最小の価値がある。

## 現時点では過剰な機能

- `doc` の registry横断検索・wildcard検索: Hoogle相当に近く、index配布・ranking・doc整形まで必要。今回の指摘どおりオーバーエンジニアリング
- `workspace-symbols`: fuzzy matchingと workspace indexが要る。exact-position navigationの後でよい
- `find-references` / `rename`: 価値は高いが、unitをまたぐ reference index、test区別、patch application、conflict policyが要る。最小 vertical sliceには入れない
- `codelens`: editor固有の表示データであり、CLI/agent基盤の最初ではない
- `analyze`: public API usage countは面白いが、reference indexができた後の派生レポート
- `gen-symbols`: 外部tooling用artifactとしては便利だが、公開formatを先に決めると保守対象が増える。内部実装から自然に出る段階まで持たない

## 次への申し送り

採用するなら「`gom ide hover/peek-def --loc --json` の single-unit vertical slice」だけを次 wave candidateにする。reference検索・rename・workspace symbol・registry doc searchは candidateから外す。

## checks

- `gofmt -l .`: 空
- `git diff --check`: pass
- `go vet ./...`: pass
- `go test ./...`: pass
- `sh scripts/check-sumtype.sh`: pass
- `sh scripts/check-staticcheck.sh`: pass
