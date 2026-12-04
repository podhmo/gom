# compile fuzzにimmutable package-context targetを追加する

- 状態: 採用（実装済み — [検証](../sketch/2026-12-05-wave89-lane-c-fuzz-package-context-verify.md)）
- 日付: 2026-12-04
- 関連: [compile-fuzz-oracle-boundary](2026-11-29-compile-fuzz-oracle-boundary.md)

## Context

`FuzzCompile`はsingle-file compile canaryであり、multi-file package unit、module-local dependency emit、`@extern` backing driftはoracle外と決まっている。一方でpackage-unit結合部にはinit cycle、cross-file tail recursion、emit name collisionなど広いdeterministic testがあり、bug-proneな面である。wave88 lane Dでは、wave62が残した「immutable package contextを持つ別target」という将来余地を具体化した。

## Decision

`FuzzCompile`は変更せず、別target `FuzzCompilePackageContext`を追加する方向を採用する。実装は次wave以降とし、wave88では行わない。

input modelは複雑なframingを避け、先頭byteのcontext modeと残りのmutable caller sourceに限定する。context fixtureはimmutableとし、mutation対象はcaller fileだけにする。

- sibling same-package mode: immutable sibling `.gom`とmutable callerを`CompileFiles`の1 package unitへ入れる
- dependency import mode: immutable dependency packageをsandbox起動時に一度だけcompile/emitし、mutable callerをfixed import path経由でtypecheckする
- extern backing mode: immutable extern declarationと、そのsignatureに合うimmutable handwritten Go backingを固定し、mutable callerはfixed extern APIを使う

oracleは`FuzzCompile`と同じく、panic/internal error/hangがなく、compile成功時のgenerated Goがparse/typecheck/vet-equivalentを通ることとする。mutable callerが新たに`@extern`を宣言した入力はskipする。

## 境界

このtargetはdeterministic coverageを置き換えない。file framing/package clause/diagnostic ownershipは`CompileFiles` test、module-local dependency emit schedulingとclean checkout integrationはdriver/tutorial harness、`@extern` backing driftは`go build`/`go test`の境界に残す。dependency implementationそのものもmutation対象にしない。

## 理由

immutable contextにすると、wave62で不採用にした可変file framing、dependency export-data materializationの再実装、extern signature/backing driftのfalse positiveを避けられる。そのうえで、sibling scope、fixed dependency import、fixed extern APIを使うcaller emissionへmutation coverageを足せる。compiler semanticsではなくfuzz harnessの追加なので、実装も局所的である。

## 採らなかった案

### `FuzzCompile`をmulti-file inputへ拡張する

不採用。可変framingをbyte mutationが壊し、accepted inputへの到達率が低い。

### dependency implementationやextern signature/backingもmutableにする

不採用。dependency emit schedulingをharnessへ再実装し、extern driftはcompiler bugではないためoracleがfalse positiveを持つ。

### signatureからsynthetic backingを生成する

不採用。callerとbackingが同じsignatureから作られる自己確認になり、実backing driftは検出できない。

## 影響

現行挙動は変わらない。実装laneではsibling modeを先に立て、dependency/extern modeを分割追加してよい。`docs/design.md`のcompile fuzz oracle節とfuzz harnessの説明は実装時に更新する。

## Verification

wave88 lane Dとして、wave62 decision/調査、現行`FuzzCompile` oracle、`CompileFiles` deterministic coverage、fixed dependency/extern境界を調査した。詳細は[調査レポート](../sketch/2026-12-04-wave88-lane-d-fuzz-package-context-investigation.md)。wave89 lane Cで3 modeとも実装し、seed・不変条件・bounded fuzz smokeを確認した。詳細は[検証](../sketch/2026-12-05-wave89-lane-c-fuzz-package-context-verify.md)。
