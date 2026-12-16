# `_test.gom`のextern overrideはtest-only参照へ限定する

- 状態: 採用（wave105 lane G実装、[検証](../sketch/2026-12-16-wave105-lane-g-test-extern-visibility-verify.md)）
- 日付: 2026-12-16
- 関連: [extern-go-package-unit-scope](2026-12-16-extern-go-package-unit-scope.md)、[test-only-gom-file-semantics](2026-12-03-test-only-gom-file-semantics.md)、[gom#702](https://github.com/podhmo/gom/issues/702)
- Supersedes: [extern-go-package-unit-scope](2026-12-16-extern-go-package-unit-scope.md) のうち `_test.gom` boundary

## 文脈

wave103 lane A1で`extern go` overrideをpackage unitで共有すると決めたとき、`_test.gom`内のoverrideもtest-only symbolとしてmember tableへoverlayする形にした。しかしextern overrideはbacking implementationを持つ宣言ではなく、Go function signatureのview調整である。`_test.gom`に置いたoverrideがproduction fileのraw Go memberを隠すと、production fileはそのmemberを直接参照しているだけなのにE0802になり、さらにtest-only overrideの型でtype mismatchも出る（gom#702）。

## 決定

`_test.gom`内の`extern go` overrideは、test-only file内の参照へだけ適用する。production fileが同じGo packageをimportしたときは、raw Go member signatureをそのまま見る。production fileはoverrideを参照したとはみなさず、この理由だけではE0802を出さない。適用単位はtest contextではなくfile種別なので、ordinary `.gom`内の`test` declarationや`@test` helperからも、`_test.gom`由来のoverrideは見えない。

ordinary `.gom`内のextern overrideは従来どおりpackage unit全体へ適用し、test-only fileからの参照も同じviewを使う。visibilityはoverride宣言のあるfile種別だけで決め、参照ごとの個別指定は入れない。

同じGo packageの同じfunctionに対するextern overrideは、ordinary/test-onlyの区別があってもpackage unit内で1つだけとする。production用とtest用に別signatureを並べると、同じmember参照がfile種別で意味を変える境界が読みにくく、override driftも隠れるためである。

## 実装

resolverはimport member tableへextern overlayを適用するとき、override symbolがtest-onlyで参照側fileがtest-onlyでなければ、そのentryをoverlayしない。production fileはloader由来のraw memberを見る。test-only fileでは従来どおりoverride memberへ解決する。

## 却下した形

- **`_test.gom`内のexternを禁止する**: package unit全体のviewを一箇所へ集められるが、testだけで使うGo functionのsignature調整までproduction fileへ置く必要がある。externはbacking implementationではないため、test-only visibilityへ乗せる方がfile-level test-only sourceの用途に合う。
- **package unit全体へ適用しtest-only markerを外す**: production fileの型付きが`gom build`と`gom test`で変わる。test fileの有無でproduction codeのsignature viewが変わるのは、test-only declarationのvisibilityモデルと矛盾する。
- **production/testで重複overrideを許す**: 同じGo functionへ2つのviewを並置でき、呼び出し側file種別まで見ないと意味を追えない。現行のpackage unit内1件規則を維持する。
- **ordinary `.gom`内の`test` blockや`@test` helperへも広げる**: 同じfile内で`pkg.F`の型がproduction/test contextによって変わる。import member tableとtest-only visibilityはfile/declaration単位で解決する現行modelより複雑になり、signature viewの読み味も悪いため、file種別で固定する。

## 影響

- production fileの見え方は`gom build`と`gom test`で変わらない
- `_test.gom`だけで使うGo functionのextern overrideをtest fileへ置ける
- test-only fileとproduction fileでは同じGo memberのsignature viewが違いうる。これはtest-only scopeに置いた明示的なview調整としてspecへ書く
