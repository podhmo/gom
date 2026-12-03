# wave79 lane D ADT metadata残り制限の再評価

- 日付: 2026-12-03
- lane: wave79 D（調査）
- 対象: open question「ADT constructor metadata overlayの残り制限をどこまで解消するか」

## 再評価の問い

wave78 lane M1の残件3件 — (1) imported type-only generic ADTのoverlay不可、(2) 同一concrete instantiationの複数file重複emit、(3) metadata行のgenerated-code readability — について、goast側適用（M2の続き）で実害が観測されたか。

## 観測

adapter本体へのprototype適用はgoast側責務として未着手のまま（[M2検証](2026-12-03-wave78-lane-m2-goast-metadata-verify.md) 残件）。scratch prototypeではmetadata要素が足り、compiler追加修正なしでreverse variant table 55件を導出できたが、実運用のadapterコードで運ばれた実害の観測はない。

## 結論: 3件とも見送り（需要未観測）

- (1) imported type-only generic ADT overlay: schemaはdefining packageのregistrationから見えるため実害は限定的。type declaration fieldにだけ現れるADTは現状のgoast adapterでも観測されていない
- (2) 複数file重複emit: correctnessの問題ではなくgenerated outputの重複。実害観測なし
- (3) metadata行readability: generated codeの「読める」性質には触れるが、debuggingの実害報告はない

いずれも「adapter適用が進んで実害が観測されたら対応を決める」という条件を満たさない。open questionは条件付きのまま残し、goast側適用後に再評価する。
