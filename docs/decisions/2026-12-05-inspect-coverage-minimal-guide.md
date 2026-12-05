# gom inspect紹介はconcept/guideの最小補強で足りる

- 状態: 採用
- 日付: 2026-12-05

## 決定

`gom inspect` の役割紹介は、wave88のerror entry案内とwave89の`exact-position-inspection` conceptを土台に、次の2点だけ補強する。

1. concept summaryで`hover`（型/docを見る）と`peek-def`（definitionへjumpする）の使い分け、`compile_ok:false`のbest-effort caveatを明示する
2. `gom-agent-guide/references/diagnostics.md`へexact-position inspection節を追加し、座標系・inspect対象の選び方・parse error/ failed compileの境界を説明する

compile error textへの直接案内、exact `--loc`自動生成、diagnostic schema拡張は導入しない。

## 根拠

dogfoodではroot help、guide command table、`gom explain`のcurated entry、concept searchのいずれにも`gom inspect`への到達路があった。不足していたのは概念カードとguide長文の接続先で、subcommandの使い分けと`compile_ok`の読み方が一箇所に説明されていない点だけだった。conceptの`Guide`参照先は既に`references/diagnostics.md`なので、そこへ小さい節を足す方が新しい仕組みより重複が少ない。

## 再検討条件

利用者が`gom explain` entryを開かずcompile textだけで停滞する evidence が出た場合に限り、ごく少数の高signal codeへのgenericな1行案内を再検討する。exact `--loc`自動生成は、primary spanとinspectすべき位置が一致しない既知の理由により前提を変える観測がない限り再検討しない。
