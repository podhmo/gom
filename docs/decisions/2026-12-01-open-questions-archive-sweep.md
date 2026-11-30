# resolved open questions は archive へ移し live 台帳を未決だけにする

- 状態: 採用
- 日付: 2026-12-01

## 文脈

`docs/open-questions.md` は未決事項と future work の live 台帳だが、解決済みの `[x]` 項目が長く残り、未決の `[ ]` 項目が埋もれていた。`[x]` の中にも、decision は終わったが残問や後続 implementation への言及を含む項目があり、単純削除では残りの論点を落としうる。

implementation gap には既に `docs/implementation-gaps-archive.md` があるが、open question 側には archive がなかった。

## 決定

`docs/open-questions-archive.md` を置き、resolved open question はそこへ移す。

移す基準は次とする。

1. `[x]` は「その question 自体は decision / 不採用 / 調査完了で終わった」ことを意味し、archive 対象にする。後続 implementation や TODO が残っていても、それは open question ではなく作業台帳の問題なので parent question は archive してよい
2. 項目本文に独立した残問が埋め込まれている場合は、archive 前に残問だけを `[ ]` の live 項目へ分ける。parent の `[x]` 項目は原文のまま archive へ移し、live 側は残っている論点だけを短く書く
3. `[ ]` の項目と、Future work で checkbox を持たない項目は live に残す。Future work の checkbox-less 項目は「v1 では扱わないと決めたが再検討しうる余地」の記録であり、resolved question とは区別する
4. archive は規範ではなく履歴とする。項目本文は live 台帳から移し、元の section 見出しを写す。検索しやすさのために日付順へ並べ替えない
5. live 台帳で項目がなくなった category 見出しは残さない

今回の sweep では 65 件の `[x]` を archive へ移した。partial application lint の `any` 経由だけは parent に残問が埋め込まれていたため、`[ ]` の live 項目として分離した。

## 検証

[wave71 lane E open questions archive sweep verify](../sketch/2026-12-01-wave71-lane-e-openq-archive-verify.md)。
