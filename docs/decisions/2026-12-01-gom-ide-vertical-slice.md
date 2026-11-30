# `gom ide hover/peek-def` exact-position vertical slice

- 状態: 採用
- 日付: 2026-12-01

## 前提: なぜ必要か

Gomでは editor supportや semantic toolingが未整備で、agentは source位置から型や定義を得るために compiler outputやdumpを人手で解釈する必要がある。一方で、最初からLSP・workspace index・renameまで作るのは基盤が大きく、wave71 lane Dの調査でも現時点では過剰と判断した。compilerが既に持つ型付きASTとdefinition情報を、exact position入力の小さいCLIとして公開する境界を決めなければ、「何もない」状態と「大きすぎて作れない」状態の間で tooling改善が止まる。ここで最小のmachine-readable contractを定義する必要があった。

## 決定

`gom ide` の最小公開面は `gom ide hover --loc FILE:LINE:COL --json` と `gom ide peek-def --loc FILE:LINE:COL --json` とする。line/columnは1-basedで、columnは UTF-8 text上の Unicode code point位置として解釈する。FILEを含む directory の直接 sibling `.gom` を1つの package unitとして compileし、exact positionを含む最小の typed expressionまたは binderを選ぶ。

出力は diagnostic message streamではなく単一JSON objectである。`hover` / `peek-def`とも `found`、`compile_ok`、hitしたnodeの `type`/`span`、解決済みsymbolの `name`/`kind`/`definition`、definitionに付いた doc commentを返す。unit外 definitionは spanを持たないため `definition` を省略する。`peek-def` は hitに definitionがない場合 exit 1、hitなしは両commandで exit 1、usage/input errorは exit 2とする。

reference index、rename、workspace fuzzy search、registry doc search、cross-package definition jumpはこの sliceに入れない。

## 理由

compiler-aware inspectionの最小の価値は、agentやeditor driverが exact source positionから型と定義位置を機械的に取れることにある。同一directory compileは既存の package-unit semanticsと同じであり、indexやworkspace searchを持たなくても single-unit toolingとして意味が通る。JSONを必須にすると、初期公開面を曖昧なtext renderingへ広げず、agentからの消費形式を固定できる。

compilerは errorがあっても typed ASTを best-effortで返すことがあるため、`compile_ok` を返して利用者が鮮度を判断できるようにする。diagnostics本体の再送はせず、必要なら呼び出し側が `gom check` を別途実行する。

## 実施

`cmd/gom` に `ide` subcommandを追加する。hit探索は型付きAST walkで行い、expressionだけでなく function/parameter/let/pattern binderも対象にする。definition spanは同じpackage unit内の sourceだけ位置変換し、fn宣言では宣言全体ではなく関数名の spanを返す。doc commentは `fn` / `let` / `type` declarationから取る。

## 却下した案

- 最初から references / rename / workspace searchを入れる案: index永続化やproject境界の設計が必要で、vertical sliceの範囲を超える
- target fileだけを compileする案: sibling `.gom`の定義へJumpできず、Gomのpackage-unit semanticsとずれる
- human text outputを最初から足す案: schema未定の表示形式が増え、agent向け最小面の検証がぼやける

## 検証

[wave72 lane B検証](../sketch/2026-12-01-wave72-lane-b-gom-ide-verify.md)
