# `.gomi` 未記載の型は generated Go でも package-private にする

- 状態: 採用（方針決定。実装は後続 lane）
- 日付: 2026-11-30

## 文脈

`.gomi` は Gom consumer から見える公開 API を ownership するが、現行の generated Go では `.gomi` に書かれていない型も exported な PascalCase で出る。DMMF-1 では私的な `type Protected a` が Go 側に `Protected[A]` として見え、smart constructor を迂回できた。関数と値は `.gomi` 未記載なら lowercase private に出るので、型だけ visibility ownership がずれている。

## 決定

型の Go 側 visibility も `.gomi` を正とする。

- `.gomi` に宣言された型は、従来どおり exported な Go 型名に emit する
- `.gomi` にない実装型は、generated Go では package-private な型名に emit する。基本形は exported spelling の先頭を lowercase にしたもの（`Protected` → `protected`、`PlaceOrderError` → `placeOrderError`）で、package 内の他の private declaration と同じ衝突規則で必要なら決定的に suffix を付ける
- 型を exported 名へ戻したいときは、その型を `.gomi` の公開面へ書く。abstract にしたいだけなら bare `type T` でよい。visibility を変える編集は `.gomi` の interface hash を変えるので、依存 package は従来どおり再コンパイルされる
- `.gomi` 未記載の sum type の variant struct も package-private にする。公開された透明 sum の variant は constructor が公開面なので exported のまま、abstract sum の variant struct は package-private にする。abstract sum の variant sealing は同じ visibility ownership の帰結だが、実装は unlisted type 本体とは別段階でよい
- `gom info` の private default の範囲は変えない。型は初回 draft / 再生成で従来どおり公開面に出る。型を隠す author は明示的な `//gom:private <declaration>` を書く。公開へ戻すときは宣言を公開面へ書く

## 理由

`.gomi` は visibility list だけでなく transparent/abstract type の選択と implementation conformance を持つ公開面の正である。Go 側だけ全型を公開すると、Gom consumer には見えない内部表現を mixed Go code から構築でき、abstract type や smart constructor の契約が破られる。generated Go を人が使う成果物にする方針ほど、Go 側の公開面も同じ owner に寄せる必要がある。

移行 cost は限定的と判断する。`gom info` は型を今も公開面へ出す default なので、visibility を意識していない既存 package の emitted Go API は変わらない。名前が変わるのは author が `.gomi` から型を落とすか explicit private claim を書いた packageで、それは Go 側にも隠したい意図と解釈できる。Go consumer が現行の exported 内部型に依存している場合の移行は、その型を `.gomi` に追加するだけでよい。

## emit 方針と migration cost

実装 lane では次の順で進める。

1. lower/core/codegen が type declaration の `.gomi` export bit を保持し、unlisted type の宣言と参照を private spelling にする
2. sum variant の exported/private を parent type と transparent/abstract 状態から決める
3. private type name を package-scope の collision detection / emit 台帳に載せ、値との衝突を既存の決定的ルールで処理する
4. golden / spec fixture で `.gomi` 未記載型、abstract sum、transparent sum、同名 value との衝突を固定する

想定する breakage は Go consumer 側の compile error で、内部型を参照するコードが `Protected` を解決できなくなるものである。修復は公開意図のある型を `.gomi` に書くこと。Gom consumer の型解決は従来どおり `.gomi` だけを見るため、public `.gomi` が未記載型を signature に書けない現行の構造では、exported member 経由で hidden type が未知のまま漏れる問題は起きない。

## 却下した案

- 現行維持（unlisted type も exported）を spec に明記する → 実装は最小だが、`.gomi` ownership が Go 側で破れ、DMMF-1 が必要とした implementation hiding を言語で提供できない。sealed adapter を user が手書きする負担が残る
- 公開 signature から到達できる型だけ exported にする → 見える名前が `.gomi` ではなく implementation の使用関係で変わり、interface review で API 変化を追えない
- type の private default まで変える → wave66 lane E で型の private default は見送り済み。今回決めるのは author が `.gomi` から外した型の emit であって、draft の default ではない

## 検証

decision 整理の記録: [wave69 lane C verification](../sketch/2026-11-30-wave69-lane-c-gomi-type-export-decision-verify.md)。実装はこの lane に含めない。
