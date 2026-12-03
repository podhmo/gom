# builtin module の implementation jump は `.gom` implementation も toolchain binary に embed する

- 状態: 採用（prototype 検証済み、検証: [sketch](../sketch/2026-12-03-wave81-lane-b-builtin-jump-verify.md)）
- 日付: 2026-12-03

## Problem

`gom inspect` の implementation jump は dependency `.gomi` と同じ directory の `.gom` を disk から読む。一方、builtin module（`List` / `Option` / `Result`）の `.gomi` source identity は `stdlib/<pkg>/<pkg>.gomi` という logical path であり、host pathではない。このため同じ source positionでも repo root からは `.gom` へjumpし、tutorial directoryなど他の cwd からは `.gomi` fallbackしていた。released binaryでは compiler checkoutが存在しないこともある。

## Decision

builtin module の `.gom` implementation も `.gomi` と同じく toolchain binary に embed する。implementation jumpは `stdlib/<pkg>/<pkg>.gomi` を見たとき disk を探さず、embedded implementation を parseして `stdlib/<pkg>/<pkg>.gom` の declaration span へjumpする。通常の module dependency は従来どおり `.gomi` と同じ host directoryの sibling `.gom` を使う。

## Alternatives

- **compiler/toolchain rootから disk pathを引く**: 開発checkoutでは動くが、`GOM_TOOLCHAIN_ROOT` 未設定・trimmed binary・released binaryで再びcwd/environment依存になる。
- **builtin moduleをimplementation jump対象外にする**: 規則は単純だが、`List` / `Result` のような最も頻繁なbuiltin moduleでだけ機能が劣化し、specの「implementationがあればjumpする」という利用者モデルとずれる。

## Consequences

- implementation jumpはcwd非依存になり、offline/release binaryでも同じ logical source identityを返す
- embed対象は list/option/result の `.gom` 3件で、sync testが `packages` tableとの対応を検査する
- embedded implementationはinspect用の読み取り専用 sourceであり、compileの正は従来どおり embedded `.gomi` と generated stdlib artifact
