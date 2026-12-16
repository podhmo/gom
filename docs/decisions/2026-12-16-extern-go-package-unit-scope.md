# `extern go` overrideのscopeはpackage unit

- 状態: 採用（wave103 lane A1実装、[検証](../sketch/2026-12-16-wave103-lane-a1-extern-shared-verify.md)）
- 日付: 2026-12-16
- 関連: [extern-override-binding](2026-11-03-extern-override-binding.md)、[package-compilation-unit](2026-11-05-package-compilation-unit.md)、[gom#680](https://github.com/podhmo/gom/issues/680)

## 文脈

`extern go "pkg" { fn F ... }` は Go functionのraw signatureをGom-facing viewへ上書きする宣言だが、scopeがspec/guideに書かれていなかった。実装上はfile-localで、同じpackage directoryのsibling `.gom`で同じ関数を使うには同じextern blockを複写する必要があった。selfishの`pkg/errors.Errorf`のように lone `error` constructorを`GoError`へre-bindする用途では、複写driftが実害として観測された。

一方、package compilation unit decisionはtop-level declarationをpackage-wideに、import aliasをfile-localにすると決めている。extern overrideはimport aliasそのものではなく、Go function signatureのviewなので、どちらのscopeへ置くかを固定する必要があった。

## 決定

`extern go` overrideのsignature viewはpackage unitで共有する。あるsibling fileで宣言したoverrideは、同じdirectory/package unitの別fileが同じGo packageをimportしたときにも適用される。利用するfileではimportが必要なことは変わらない — `import go`のaliasはGoと同じくfile-localのままとし、共有するのはsignature viewだけである。

同じGo packageの同じfunctionに対するextern overrideはpackage unit内で1つだけとする。sibling fileでの重複宣言は、たとえ同じ綴りでもE0202のduplicate definitionとする。extern signature内の非修飾名はfile-local scopeで解決されるため、同じ綴りが同じ型を意味するとは限らず、同一内容の判定を構文比較で行うとfile-local importやtype shadowingの意味差を見落とす。重複を常に診断にする方が、driftした複写を残さずcanonicalな宣言位置へ集約できる。

## 実装

`resolve.Files`のunitが`extern go` override tableを持ち、各fileのimport member tableへoverlayする。extern entryのsymbolは宣言fileのsyntax nodeへ結び付くが、table自体はunit-wideなので、sibling file側のmember lookupも同じsymbolへ解決する。`check.Files`は従来どおりunitを1環境で検査するため、宣言fileのextern entryがbindしたsignatureとGo-side factsをsibling fileのcall siteがそのまま使う。

file-local import namespaceは変えない。overrideを宣言したfile自体がGo packageをimportしない構成も許し、その場合でもextern block内の型名解決とGo member照合だけは行う。宣言とimportの責務は別である。

## 境界

- package unitを越える公開面は変えない。外部packageから見えるのは生成されたGom APIであり、dependency側のextern overrideがimporting packageのGo member viewへ漏れることはない
- overrideできるのは従来どおりexported function memberだけで、type/var/const/methodは対象外
- `_test.gom`で宣言したoverrideはtest-only symbolとして扱う。production fileから参照すれば従来のtest-only診断になる
- 同一unit内のfile順序はsorted input orderなので、重複時に`first_defined_at`が指す側はその順序で決まる

## 却下した形

- **file-localを仕様化し複写をcanonical workaroundにする（wave103 A2）**: 実装差分は小さいが、issue #680で観測されたboilerplateとdriftが残る。overrideはimport aliasではなくsignature viewなので、package unitで一致している方が読み手のモデルに合う
- **同じ綴りの重複だけを許す**: 同じ文字列でもfile-local importやtype shadowingで意味が変わり得る。型検査後のsemantic equalityまで持ち込むとresolver/checkerの責務が複雑になる
- **package-wideな専用置き場所を新設する**: override 1件のための新しいファイル種や宣言形は言語表面を広げすぎる。既存のpackage unitへ載せる方が小さい

## Correction（wave105 lane G）

`_test.gom`で宣言したoverrideをproduction fileへもtest-only symbolとしてoverlayする境界は、[test extern override visibility](2026-12-16-test-extern-override-visibility.md)で置き換えた。package unit共有そのものは維持し、test-only file内のextern overrideだけtest-only fileからの参照へ限定する。
