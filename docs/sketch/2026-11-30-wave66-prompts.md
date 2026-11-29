# wave66 prompts

状態: 採択済み（2026-11-30。wave65 closeout インタビューで lane A–F をすべて採用。採用順は推奨どおり A → B → C → D → E → F）

根拠: [wave65 round](2026-11-30-wave65-round.md)

推奨順: A → B → C → D → E → F

## lane A: invalid variant fallback の inline cost を下げる

wave65 lane C の次計測。generated `match` function が direct call でも inline されにくい原因として、default arm の `panic(rt.InvalidVariant(...))` が inline budget を押し上げている。cold helper / cheaper panic path / 生成形の局所簡略化を調べ、小さい codegen 修正と benchmark before/after を入れる。scope は invalid variant fallback に限定し、match lowering 全面や benchmark suite 拡張は入れない。

## lane B: idiomatic-gom skill の初版を作る

podhmo 指定候補。なぜ Gom で書くか、Gom を使うときの設計・意思決定の整理を skill 化する。根幹は sum types + exhaustive pattern matching の利点最大化、nil safety、Go interop boundaryの選び方。一方で generated-code performance の注意（benchmark で見える inline boundaryや allocation）にも触れる。対象読者は Gom 使用者/エージェントとし、compiler 内部 guide とは分ける。既存 `gom-agent-guide` からのリンクだけを張り、言語仕様は変えない。

## lane C: tutorial HTML を GitHub Pages で公開する

podhmo 指定候補。`scripts/tutorial-html.sh` の generated static site を GitHub Pages で公開する最小経路を実装する。generated HTML は commit せず、main branch への push 時に CI で生成して Pages artifact として deploy する案を第一候補にする。custom domain、versioned archive、external static site dependency、永久 CDN/Hosting dependency は入れない。公開 URL と更新契約を README/tutorial guide に短く書く。

## lane D: `@`-attribute と `//gom:` directive の選択基準を調査する（実装しない）

wave64 closeout で登録した open question。個別 catalog はあるが、新しい metadata を `@foo` にするか `//gom:foo` にするかの基準がない。宣言 semantics/codegen 本体、`.gomi` interface metadata、診断 suppression、file-scope/declaration-attached、machine-written/author-written の軸を整理する。`//gom:embed` の例外性も扱う。decision まで。構文変更はしない。

## lane E: `gom info` uppercase/type/multi-name `let` default を見直す

wave64 lane E 残件の open question。wave63 lane C は lowercase `fn` / 単一名 `let` だけを private default にし、型宣言と複数名 `let` は従来どおり公開面へ出す。uppercase/type/multi-name `let` も private default に寄せるべきか、現行の公開 default が実用上の期待かを調べ、小さい範囲で決める。採用時も `gom info` 再生成 default だけに限定し、visibility policy 自体は変えない。

## lane F: module publish workflow を調査する（実装しない）

wave65 lane B の module-layout example は local `replace` による repository-local consumer まで。real publish workflow（version tag、module proxy、local `replace` 除去、generated `.go` freshness の release 前確認、consumer version update）を調査し、D-4 で最終決定すべき項目と先に example/READMEへ書ける項目を分ける。third-party dependency example や multi-package application template は入れない。

## 候補外

- D-3/D-4 本体: 引き続きプロジェクト終盤まで延期
- third-party dependency example / multi-package Gom application template: D-4 の module 配置判断が先
- generated-code performance suite の大規模化: lane A の結果が出るまで保留
- tutorial HTML syntax highlighting / Markdown renderer coverage 拡張: lane C の公開経路と独立に後で検討
