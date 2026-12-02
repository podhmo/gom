# goast mutation/control/runtime論点は個別化し、record field mutationは採用しない

- 状態: 採用
- 日付: 2026-12-03

## 前提

wave76 lane G1の go/ast/scanner 実コード監査では、mutation/control/runtime の摩擦が一つの「mutable不足」ではなく、immutable rebuild、in-place rewrite互換、paired state復帰、cyclic function type、ADT runtime metadata、panic送出/回復の別問題として現れた。wave76 lane G4は採用実装ではなく、次wave以降の decision candidate と非採用候補を確定する。

## 決定

### 採用する境界

1. **generalな record field mutation は導入しない**。parser/scannerの局所状態は `Ref`、filtering/mergeは immutable rebuild、Go exact mutation APIは adapter で十分だった。recordを直接 mutable にするとimmutable recordの意味・shared value lint・generated codeの読みやすさを広く変える割に、goast監査では必要性が証明されなかった。
2. **Goの in-place rewrite/node identity互換は adapter 層の責務とする**。`SortImports`のようにstdlibで書き換えた木をround-tripしてGom側`File`へcopyする実装は、interior node identityを保存しない代わりにidiomatic coreを保つ。exact identityが必要なAPIはGom coreへ入れずhandwritten adapterで扱う。
3. **panic/recoverを一体の機能として扱わない**。recover相当は `Result`/`try`/`Scope` と意味が衝突し、goast parserも explicit stateで bailoutを写せたため、今回も非採用候補に留める。panic送出はrecoverと分けて個別論点にする。

### 次wave以降の decision candidate

- **cyclic function type**: visitorの `Visitor = Option Node -> Option Visitor` のような自己参照的な関数型を許すか。`Go.Any` workaroundは `next_visitor` と `inspect` で型安全性を落としている。Go generated typeはnamed func typeで表現できる可能性があり、型alias cyclic rejectionの例外設計として調査する。
- **ADT variant metadata / adapter generation**: reverse adapterの全件variant tableと `Option Expr` / `Option Stmt` instantiation special caseを減らすため、compiler-generated metadata、typed adapter generation、またはruntime reflection supportをどの層に置くか。`reflect`本格対応そのものではなく、generated adapterの保守性の問題として扱う。
- **panic送出surface**: invariant violationや unreachable を formatted panicで落とす最小surfaceを持つか。goastでは `scanner_panic_size` 1箇所だけなので優先度は低いが、recoverとは分けて判断する。

### 非採用候補 / 今回closeするもの

- record field mutation一般、mutable builder専用構文、in-place rewriteをcoreへ入れる案
- Go `scanner.Scanner` / `scanner.ErrorList` / object resolution / `NewPackage` の exact mutable APIをGom coreへ入れる案
- backtracking専用control構文や general monadic backtracking。goast parserはgrammar分解・中間表現・explicit stateで写せた
- paired state復帰の新しいbracket構文。`nest_enter`/`nest_dec`の対応は規約で残るが、recoverがない明示control flowでは現行`Scope`/helperで足り、監査から新構文の強い根拠は出なかった
- panic/recover相当を言語本体へ入れる案。recoverは既存方針どおり提供しない

## 影響

immutable/mutationとruntime metadataを束ねた2件の broad open questionはcloseし、残る unresolved は cyclic function type、ADT metadata/adapter generation、panic送出の3件へ分ける。いずれもv0.1の実装対象ではない。

## 検証

[wave76 lane G4検証](../sketch/2026-12-03-wave76-lane-g4-runtime-issues-verify.md)
