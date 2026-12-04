# wave88 lane D: compile fuzz structured package-context target調査

- 日付: 2026-12-04
- lane: D（compile fuzzのstructured package-context targetを追加するか）
- prompts: [2026-12-04-wave88-prompts.md](2026-12-04-wave88-prompts.md)
- 状態: 調査記録（規範ではない）。実装なし

## 結論

別target `FuzzCompilePackageContext`を追加する方向を採用する。wave88では実装しない。`FuzzCompile`はsingle-file oracleのまま変えず、package contextはimmutable fixtureとして固定し、mutationするのはcaller fileだけに限定する。

## 現状と証拠

wave62で、可変multi-file framing、module-local dependency emit、`@extern` backing driftを`FuzzCompile`へ入れないことは決まっている。理由は今も有効である。

- 可変file framingをbyte mutationすると、source本体より先にfile role/path/separatorが壊れ、accepted inputへの到達率が低い
- `.gomi`はGom側typecheckには足りるが、generated Go typecheckに必要なGo export dataではない
- `@extern` backingはcompiler outputではなくuser-supplied Goなので、mutationでsignature driftを作ってもcompiler bugではない

一方で、multi-file semanticsは`internal/build/files_test.go`にinit cycle、cross-file tail recursion、emit name collision、interface input、test-only siblingなど広いdeterministic testがある。つまりpackage-context結合部はbug-proneな面として既に認識されている。fixed dependency importも`testdata/spec/foreignpkg`でgenerated callerのtypecheckが可能である。immutable contextなら、wave62が問題にした可変framingとdriftを避けつつ、この結合部へmutation coverageを足せる。

## 採用するinput model

native fuzz inputは1つの`[]byte`のままにし、複雑なframingを入れない。

```text
input[0] = context mode (mod 3)
input[1:] = mutable caller .gom source
```

modeは次の3つ。

1. **sibling same-package**: immutable `context.gom`がtype/value/functionを定義し、mutable `fuzz.gom`と同じpackage unitとして`CompileFiles`へ入る
2. **dependency import**: immutable dependency packageをsandbox起動時に一度だけcompile/emitし、mutable callerがfixed import path経由で使う
3. **extern backing**: immutable extern declaration `.gom`と、そのsignatureに合うimmutable handwritten Go backingを固定し、mutable callerはそのextern APIを使う

context fixtureはtest binaryへ埋め込み、sandbox起動時に一度だけprepareする。fuzz inputごとにdependency implementationやbackingを再compileしない。callerだけが毎回変わる。

## oracle

`FuzzCompile`と同じcanary規則にする。

- compile pipelineがpanic/internal error/hangしない
- compiler diagnosticでrejectされる入力はvalidな応答でありfailureではない
- compileが成功したら、生成Goがparse/typecheck/vet-equivalentを通る
- dependency modeではprepared dependencyのexport dataへ接続する
- extern modeではfixed backing Goをtypecheck packageへ含める

mutable callerが新たに`@extern`を宣言した場合は、fixed backingが対応しないためskipする。これは現行`compileOracleOutOfScope`と同じ理由である。extern modeでcoverage対象にするのは、fixed extern APIを使うcaller側のemissionであり、arbitrary extern signatureの自動backing合成ではない。

## deterministic integration/spec/testとの境界

このtargetは次を置き換えない。

- file framing/package clause/multi-file diagnostic ownership: deterministic `CompileFiles` test
- module-local dependency emit schedulingとclean checkout integration: driver/tutorial harness
- extern backing existence/signature drift: specどおり`go build`/`go test`、およびoptional checkの別論点
- dependency implementationそのもののcompile correctness: immutable fixtureを一度compileするだけで、mutation対象にしない

あくまで「validそうなcaller mutationをpackage contextへ置いたとき、compilerがcrashせず、成功時のgenerated Goが外部境界と整合するか」を見るtargetである。

## 比較

| 案 | 判定 | 理由 |
| --- | --- | --- |
| `FuzzCompile`をmulti-file inputへ拡張 | 不採用 | wave62どおり可変framingが壊れ、accepted input率が低い |
| 別target + immutable context + mutable caller | 採用方向 | framing問題とextern driftを避け、package結合部へ限定的なmutation coverageを足せる |
| dependency implementationもmutableにする | 不採用 | dependency emit scheduling/export materializationをharnessへ再実装し、oracleが大きくなる |
| extern signatureとbackingを両方mutableにする | 不採用 | mismatchはcompiler bugではなくuser-level driftなのでfalse positiveになる |
| synthetic backing生成 | 不採用 | caller/backingが同じsignatureから作られる自己確認で、drift検出価値がない |

## 実装費用

compiler semanticsには触れない。必要なのはcontext fixture、sandbox準備cache、mode decoding、3種類のseed、mutable inputのout-of-scope gate、regression testである。主なriskはmutationがfixed import/API呼び出しを壊してdeep coverageへ進みにくいことだが、modeごとのvalid seedを複数置き、byte mutationでもprefixや宣言構造が残る小さいseedにすれば緩和できる。

## 残件

- 実装laneでは3 modeを一度に完成させる必要はない。sibling modeを先にred/greenし、dependency/externを追加する分割がよい
- deterministic testが既に強いinit cycle/name collisionを、このtargetで再発見できるかは実装後に実測する
- `@extern` backing driftをtoolchainがoptional checkするかは引き続き別論点

## 完了前確認

docs/decisionのみのlaneだが、lane branch上で実施済み:

- `gofmt -l .`: 出力なし
- `go vet ./...`: pass
- `go test ./...`: pass
- `sh scripts/check-sumtype.sh`: pass
- `sh scripts/check-staticcheck.sh`: pass
