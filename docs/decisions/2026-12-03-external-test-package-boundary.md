# Goのexternal test package相当は採用せずblack-box testは別directory packageで書く

- 状態: 採用（調査済み、検証: [sketch](../sketch/2026-12-03-wave82-lane-c-external-test-verify.md)）
- 日付: 2026-12-03
- 関連: [test-only-gom-file-semantics](2026-12-03-test-only-gom-file-semantics.md)

## Problem

Goでは同じdirectoryに `package foo_test` を置き、public APIだけを使うblack-box testを書ける。Gomでも `_test.gom` をfile-level test-only sourceとして受け入れたあと、同様のexternal test package相当を許すべきかが未決だった。

## Decision

Goのexternal test package相当は採用しない。Gomのpackage groupingは「1 directory = 1 Gom package」のままとし、同じdirectory内で `package foo` と `package foo_test` を混在させない。black-box testが必要な場合は、consumer用の別directory packageを作り、通常の `import` と `.gomi` surface経由で書く。

## 採らなかった案

### `package foo_test` を同じdirectoryへ許す

現行のpackage unit、`.gomi`、generated Go所有、dependency/import解決を同時に変える必要がある。

- **package grouping**: `compileInputs` とresolveはdirectory内 `.gom` を1 unitとしてcompileし、package clause conflictをE0605にする。external testだけ別unitにすると、同じdirectoryにtest-onlyの第2packageという例外状態が入る
- **`.gomi`**: `foo_test` はlibraryではないのでinterfaceを持たせたくないが、現行のpackage contractは非main packageへ `<package>.gomi` を要求する。同じdirectoryには既に `foo.gomi` があるため、1 directory 1 interfaceの規則とも衝突する
- **generated Go所有**: `foo_test.gom` が自然な `foo_test.go` を所有する構造はwave80で解決済みだが、package clauseだけをGo側で変えると、codegenが同じpackage前提で出すunqualified参照やtest helper共有と矛盾する
- **dependency/import解決**: black-boxにするには `foo_test` から `foo` を普通のdependencyとしてimportする必要がある。しかし同じdirectoryのsourceを2 unitへ分けると、implementation import cycle検査、build cache、`.gomi` loaderのdirectory modelへ特例が広がる
- **test-only visibility**: `@test` helperや同じ `_test.gom` の宣言をどこまで共有するかが曖昧になる。共有すればblack-box性が弱まり、共有しなければ既存 `_test.gom` の便利さを損なう

これらのcostに対し、black-box test自体は別directoryのconsumer packageで既に書ける。別directory方式はcompilerに特例を増やさず、import解決・`.gomi` visibility・generated Go ownershipを通常規則のまま検証できる。

## 影響

- spec/designの現行規則「テストは外部テストパッケージではなく同じGo packageに入る」を維持する
- 同じdirectoryで `package foo_test` を書くと従来どおりE0605
- public API検証は examples / integration test / 別directory consumer packageで行う。`_test.gom` は同package internal testの書き場所として使う

## Verification

最小fixtureで `lib.gom`（`package lib`）と `lib_test.gom`（`package lib_test`）を同じdirectoryへ置くと、現行compilerはE0605 `package clause "lib_test" conflicts with earlier "lib"` を返すことを確認した。詳細は [検証レポート](../sketch/2026-12-03-wave82-lane-c-external-test-verify.md)。
