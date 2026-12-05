# wave95 lane F 検証: `.gomi` private claim運用guide

- 目的: gom-usecases PR #30で再観測されたprivate claim管理負荷について、確定済みの運用知識をguideへ整理する
- 検証日: 2026-12-06

## 変更

`gom-agent-guide`のinterface referenceへ`Private claim operations`を追加した。durable `//gom:private type T`の事前記述、exact claimの使い分け、W0005 repair、W0006 repair、`gom info -o -`によるread-only確認を一つの手順としてまとめた。`SKILL.md`の警告説明からこのplaybookへリンクした。

## 確認

- `go test ./skills`: pass
- 記述はwave94 lane Fのrepair boundary decisionに合わせ、repair toolingやdry-run modeの存在を示唆していない
- durable claimはtypeだけ、exact claimは`fn` / `let`を含む従来形というspec/decisionの境界を維持した
