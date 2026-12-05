# private memberを参照するpublic draftは出力せずwarningで明示修復させる

- 状態: 採用（wave95 lane G調査[検証](../sketch/2026-12-06-wave95-lane-g-private-support-verify.md)、wave96 lane A実装[検証](../sketch/2026-12-06-wave96-lane-a-private-reference-suppression-verify.md)）
- 日付: 2026-12-06
- 関連: [gom-info-default-scope-unchanged](2026-11-30-gom-info-default-scope-unchanged.md)、[gomi-durable-private-type-claim](2026-12-04-gomi-durable-private-type-claim.md)

## 決定

`gom info`のdraft生成で、新しく公開面へ出すtype declarationが同packageのprivate/未公開typeを参照し、そのままでは`.gomi`自体がtype checkできない場合は、そのpublic declarationをdraftへ出力しない。代わりにwarningを出し、authorが次のどちらかを明示するまで同じwarningを継続する。

1. 参照先をpublic/abstractなinterface memberとして公開する
2. 参照する側のtypeを`//gom:private type T`などで明示的に隠す

これはtypeのprivate defaultを変えない。draft可能な新規typeは従来どおり公開面へ出す。例外は「public outputがprivate memberを参照してinterface fileとして成立しない」場合だけで、auto-privateも依存closureの自動公開もしない。

## 根拠

gom-usecases PR #30では、private payloadを参照するinternal typeを先にdurable claimせず`gom info`を実行すると、public declaration blockが生成され、参照先typeはprivateのまま残るため生成`.gomi`自体がE0201になった。repairはpublic block除去→claim追加→再実行で、warningだけでは事故を防げていない。

warningだけではinvalid artifactが残り、auto-privateはauthor intentを推測しすぎる。依存closureの自動公開はAPI拡大をfail-openで加速させる。成立しないdraftだけを抑止し、visibility判断をauthorへ返すのが最小の安全境界である。

## 実装メモ

実装laneでは、rendered declarationではなくtyped surfaceから同package type参照を辿り、durable/exact private claimまたはprior interface未掲載によってgenerated Goでもprivateになるtypeへの参照を検出する。warning codeは新規に採番し、memberと参照先をstructured dataへ入れる。
