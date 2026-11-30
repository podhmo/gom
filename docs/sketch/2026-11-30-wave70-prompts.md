# wave70 prompts

- 日付: 2026-11-30
- 状態: lane A–D 採択済み（2026-12-01、実行順 A → B → C → D）。lane E は追加候補で採否保留
- 入力: [wave69 round](2026-11-30-wave69-round.md)

wave69 は DMMF-1 由来の compiler correctness と `.gomi` visibility contract を閉じた。wave70 は決定済み contract の実装を先に行い、review で残った 2 つの型表現 gap を処理する。

## A. `.gomi` 未記載型を generated Go でも package-private に emit する（中〜大）

decision: [gomi type export visibility](../decisions/2026-11-30-gomi-type-export-visibility.md)。type declaration の `.gomi` export bit を lower/core/codegen へ通し、unlisted type と abstract/unlisted sum variant を private spelling にする。collision detection、golden/spec fixture、`gom info`  round-trip を確認する。

## B. generic `(T, error)` の interface payload で `Option` 情報が落ちる問題を直す（中）

`Result (Option GoError) GoError` thunk を `ProtectResult[T]` へ渡すと、raw view では `T=GoError` に bind されて payload が nilable interface のまま見える。instantiate 後の結果写像を再適用するか、raw化で情報が落ちる推論を拒否するかを decision し、実装まで行う。

## C. declared Gom type target の type-test implementability を判定する（中）

declared Gom concrete type の `@method` conformance を boundary spelling まで exact に評価できる oracle を設計し、false negative を減らす。builtin `Result` / `Option` / user sum / record / pointer の method-set 表現を一か所に寄せる。

## D. wave69 lane merge 後の CI/review follow-up を処理する（小）

lane merge 後に出た実装 bug や CI failure は closeout に混ぜず、小さい follow-up PR として処理する。wave69 lane merge 後の main CI は success で現時点の対象はないが、lane merge/review で追加 finding が出た場合はここで処理する。

## E. resolved open questions の archive sweep を設計する（小・採否保留）

spec/decision へ落ちた `[x]` open question を live 台帳から archive へ移す sweep の対象基準と archive 形式を決める。今回の closeout では実施しない（podhmo 提案、2026-12-01）。
