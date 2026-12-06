# wave97 lane A 検証: goparser実運用でのprivate assistant群

- 目的: main `15957dda` のcompilerで、goparser実規模moduleに対して`--repair-private`とW0007 suppressionを確認する
- 検証日: 2026-12-06
- 対象copy: `gom-usecases/goparser`（scanner/parser package、generated artifactを持つ実規模module）
- compiler: gom main `15957dda`からbuildした`/tmp/gom-wave97`

## baseline

`gom info -o - scanner`はexit 0、warnings 0でdraft出力できた。現状のgoparser `.gomi`はlatest mainでそのまま再生成できる状態だった。

## `--repair-private`

`scanner.byte_is`のparameter名`i`を`index`へ変えたcopyで確認した。

- 通常の`gom info scanner`はexit 0、W0005 1件を出し、stale exact claimをdropした`fn byte_is`をpublic draftへ出した
- 同じ変更へ`gom info --repair-private scanner`を実行するとexit 0、repairをreportするW0005 1件を出した
- 生成`scanner.gomi`は`//gom:private fn byte_is (s: String) (index: Int) (want: Int) -> Bool`へ更新され、`fn byte_is`のpublic draftは残らなかった

実運用上必要な操作順は「sourceを変える → `gom info`でW0005を確認する → private継続意図なら`gom info --repair-private`を明示実行する」で、guideの既存説明と一致した。

## W0007 suppression

parser copyにprivate `Bailout`を参照する一時public typeを追加して確認した。

```gom
type TmpPrivateReference =
  | TmpPrivateReferenceBailout Bailout
```

- `gom info parser`はexit 0、W0007 1件を出した
- 生成`parser.gomi`に`TmpPrivateReference`のinvalid public draftは残らなかった
- private `Bailout`のclaim運用を壊さず、参照するtypeだけを抑止した

## 判断

今回の実運用検証ではcompiler修正やguide補足は不要だった。known caveatであるexact private claimの手動repairは`--repair-private`で明示修復でき、invalid artifactの公開はW0007 suppressionで防げた。
