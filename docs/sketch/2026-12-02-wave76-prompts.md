# wave76 prompts

- 日付: 2026-12-02
- 状態: 採択候補（podhmoコメントで概ね承認。v0.1.0は初リリースなので後方互換維持を前提としない）
- 入力: [wave75 round](2026-12-02-wave75-round.md)、[open-questions](../open-questions.md)、[TODO](../../TODO.md)、[PR #465](https://github.com/podhmo/gom/pull/465)、[go/ast / scanner 移植レポート](https://github.com/podhmo/gom/blob/c06dd943b1ae45cb59acf37cc4e7c5ca80cde4c6/docs/sketch/ja/2026-12-01-goast-port-gom-fit.md)

## D. `gom ide` の発見導線とCLI命名を決める（小）

bare binaryで `gom -h` と embedded skillだけが使える状態を前提に、dependency definition/type inspection が必要な利用者・agentが到達できるかを決める。`gom ide` のまま help/skill cross-referenceを強めるか、`gom inspect` などへrenameするか、entrypointの形自体を変えるかを決める。v0.1.0は初リリースなので後方互換維持やaliasを前提にしない。採用内容が小さければhelp/skill/specと必要なCLI変更まで行う。

## G1. go/ast/scanner移植PRとレポートを全量監査する（中〜大・調査）

TODO GOAST-1。PR #465の実際の移植コード、workaround、adapter、レポートを併読し、粗い不足列挙を (a) 既存decisionで済むもの、(b) open question化するもの、(c) 明確なbug/TODOへ落とすもの、(d) v0.1後roadmap候補へ留めるもの、へ分類する。後続G2/G3/G4の入力を確定させる。

## G2. Go primitive surfaceの担当層を決める（中・調査/decision）

G1の結果を使い、slice/map/string/unicode/strconvで繰り返されたextern shimと、`Go.conv` のcontainer/nested変換制約をinventory化する。stdlib API、compiler-owned conversion、extern shim、adapter層のどこで引き受けるかを決める。実装は明確に小さい修正だけに限定する。

## G3. Go互換宣言面の設計を決める（中〜大・調査/decision）

G1の結果を使い、Go interface declaration、unexported marker method、uppercase exported const/function、exact 1-field struct representationを `.gom` から直接作る面が必要か決める。case-based visibility不採用 decisionを単純に覆すのではなく、Go-facing API向けの限定的な宣言面・emit option・adapter層のどれで扱うかを整理する。実装は基本scope外。

## G4. mutation/control/runtime論点を個別化する（中・調査/decision）

G1の結果を使い、immutable rebuild vs mutable builder、Goのin-place rewrite、backtracking/error recoveryで必要なbracket/cleanup、cyclic function type、ADT variant metadata runtime discovery、panic/recover相当を個別の論点へ分ける。採用実装ではなく、次wave以降のdecision candidateと非採用候補を確定する。

## 実行上の注意

順序は `D → G1 → G2 → G3 → G4`。1 lane = 1 branch = 1 PR。前lane未mergeならchainして積み、GitHub stacked PRsの規範に従う。mergeはpodhmo。G2/G3/G4はG1の監査結果で範囲を確定し、不足が大きい場合は実装ではなくdecisionとledger整理で閉じる。E3 benchmark再測定、I2 ide dogfood、T build-tag境界、U UTF-16 dead APIは今回のwave76対象から外し、後続waveで再評価する。
