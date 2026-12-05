# wave95 lane G 検証: `.gomi` private化支援とrepair assistant

- 目的: gom-usecases PR #30の再観測をevidenceに、draft-time private化支援とexact private claim repair assistantの採否を決める
- 検証日: 2026-12-06

## 観測

gom-usecases PR #30系の記録では、durable `//gom:private type T`自体は有効だった一方、2種類の負荷が繰り返された。

1. durable claimを先に入れなかったinternal typeがpublic draftへ出る。特にprivate payloadを参照するtypeでは、生成`.gomi`自体がE0201になり、public block除去→claim追加→再実行が必要だった（`goparser-root-witnesses`）。
2. internal typeへの移行でhelper signatureが変わるたびにexact private claimがstaleになり、canonical replacementの写しとpublic block除去が必要だった。type assertionでは11件、parameter ellipsisでは5件、その後のmodernizationでも1〜2件ずつ観測された（`goparser-type-assertion-modernization`、`goparser-param-ellipsis`など）。

一方で、durable type claimはshape変更やconstructor追加を安定して隠し、`fn` / `let`のdriftだけが残る構造も確認できた（`goparser-import-spec-modernization`など）。

## 採否

- **public draftがprivate memberを参照する場合**: warningだけ、auto-private、依存closure自動公開は不採用。invalidなpublic declarationをdraftへ出さず、warningでauthorに公開/privateの明示を要求する方針を採用（[decision](../decisions/2026-12-06-gomi-private-reference-draft-suppression.md)）。typeのprivate default自体は変えない。
- **exact private claim repair assistant**: 採用。ただしprior exact claimがあるmemberだけを対象にし、explicit flag付きrunでのみcanonical replacementへ更新する。既定のfail-open、W0006、durable claim判定、interactive prompt、name-only value claimには触れない（[decision](../decisions/2026-12-06-gomi-private-claim-repair-assistant.md)）。

## 実装見通し

private reference suppressionはtyped surfaceから同package type参照を辿る必要があり、rendered textの文字列判定では不足する。repair assistantはdraft生成内部でstale claimをcanonical declarationへ差し替えるだけなので小さいが、CLI/report/spec surfaceが必要になる。両方ともwave95 lane Gでは実装せず、次の実装lane候補としてTODOへ残す。
