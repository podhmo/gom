# exact private claim repairはexplicit flag付きassistantで行う

- 状態: 採用（wave95 lane G調査[検証](../sketch/2026-12-06-wave95-lane-g-private-support-verify.md)、wave96 lane B実装[検証](../sketch/2026-12-06-wave96-lane-b-repair-private-verify.md)）
- 日付: 2026-12-06
- Supersedes: [gomi-private-claim-repair-boundary](2026-12-05-gomi-private-claim-repair-boundary.md)の「repair toolingは追加しない」部分

## 決定

`gom info`にexplicit opt-inのrepair assistantを追加する。仮称は`--repair-private`。このflag付きrunでは、prior `.gomi`に存在したexact `//gom:private <declaration>`がimplementation driftでstaleになったとき、memberをpublic draftへ戻さず、canonical replacementへ更新したexact claimを残す。

対象はprior exact claimがあるmemberだけに限定する。新規member、W0006のpublic/private矛盾、public宣言だけが存在するmember、typeのdurable claim判定には触れない。`fn` / `let`のname-only durable claimは引き続き導入しない。interactive promptは作らず、flag指定自体をそのrunへのconfirmとする。既定の`gom info`はfail-open挙動とW0005を維持する。

## 根拠

wave94 lane Fでは繰り返し需要が不確かなためstructured diagnosticと`gom info -o -`の境界に置いた。gom-usecases PR #30ではinternal type modernizationごとにsignature driftが繰り返され、type assertion 11件、parameter ellipsis 5件、その後も1〜2件のcanonical replacementとpublic block除去が続いた。いずれもprior exact claimというprivate intentがあるため、explicit opt-inならcompilerが公開/非公開の意思を新たに推測しない。

完全自動repairや対話UIは既定挙動を変え、review責任を曖昧にする。`gom fix`経路はW0005が`gom info`の再生成時にだけ現れ、再生成後にはstale claimが消えるため、そのままでは適用対象を観測できない。`gom info`の明示flagが最小のassistant境界である。

## 実装メモ

実装laneでは`iface.DraftWithPriorSurfaceDetailed`にrepair modeを足し、stale exact claimをcanonical declarationでcarryする。repairしたmemberはwarningまたはreportでvisibleにし、silent rewriteにしない。CLI surfaceとJSON/text outputをspecへ追加してから実装する。
