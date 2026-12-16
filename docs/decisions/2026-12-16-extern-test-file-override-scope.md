# `_test.gom`のextern overrideはtest-only fileの参照にだけ適用する

- 状態: 採用（wave105 lane G実装、[検証](../sketch/2026-12-16-wave105-lane-g-extern-test-override-scope-verify.md)）
- 日付: 2026-12-16
- Supersedes: [extern-go-package-unit-scope](2026-12-16-extern-go-package-unit-scope.md) のうち `_test.gom`で宣言したoverrideの扱い
- 関連: [wave105 prompts](../sketch/2026-12-16-wave105-prompts.md)、[gom#702](https://github.com/podhmo/gom/issues/702)

## 文脈

wave103で`extern go` overrideのsignature viewはpackage unitで共有すると決めた。ところがoverrideを`_test.gom`へ置くと、extern entryのsymbolはfile-level test-only source由来なので`TestOnly`を持つ。そのsymbolがunit-wide tableからproduction fileのimport member tableへもoverlayされるため、production fileが同じGo functionを参照するとtest-only参照のE0802になり、raw Go signatureではなくoverride signatureとの型不一致も起きた（gom#702）。

externはtest helperそのものではなく、Go memberの見え方を調整する宣言である。`_test.gom`へ置いた調整がproduction fileの型付けを変えるのは、test buildとnon-test buildでproduction codeの見え方が分かれるので強すぎる。一方、test-only fileではGo APIをテスト向けの形へ読み替えたい場合がある。

## 決定

ordinary `.gom` fileに置いた`extern go` overrideは、従来どおりpackage unit全体に適用する。production fileと`_test.gom` fileのどちらから参照しても同じoverride viewを使う。

`_test.gom` fileに置いた`extern go` overrideは合法のままとするが、そのoverrideの適用範囲は`_test.gom` file内の参照へ限定する。production `.gom` fileは同じGo memberをraw Go signature viewのまま参照し、test-only externの存在だけではE0802にならない。

このscopeはfile-levelである。ordinary `.gom` file内の`test` declarationや`@test` definitionは、file自体がproduction fileなので`_test.gom`のoverrideを見ない。そのようなtest codeにoverrideが必要なら、参照するtest codeを`_test.gom`へ置くか、override自体をordinary `.gom`へ置いてpackage unit全体のviewにする。

同じGo packageの同じfunctionに対するextern overrideは、ordinary/test fileの組み合わせでもpackage unit内で1つだけとする。重複宣言は従来どおりE0202である。test用overrideとproduction用overrideを別々に重ねる優先順位は導入しない。

## 実装

resolverはextern override tableをpackage unitで共有したままにし、重複検出は従来どおりunit-wideに行う。import member tableへoverlayするときだけ、override symbolが`TestOnly`で参照側fileが`_test.gom`でない場合はそのentryを載せない。production fileのmember tableにはraw Go memberが残り、`_test.gom` fileのmember tableにはoverrideが載る。

extern signature自体の検査や生成規則は変えない。test-only declaration一般、E0802の意味、type/var/const/methodをoverrideできない制約も変えない。

## 境界

- package unitを越える公開面は変えない。dependency側のextern overrideがimporting packageのGo member viewへ漏れることはない
- ordinary `.gom`のoverrideはpackage unit全体に適用される。test-only fileだけに効かせたいときは、そのexternを`_test.gom`へ置く
- `_test.gom`のoverrideはfile-level test-only sourceの参照にだけ効く。ordinary `.gom`内のtest contextへは適用されない
- 重複overrideのE0202はfile種をまたいでも変わらない

## 却下した形

- **`_test.gom`でexternを禁止する**: 既存の問題は確かに消えるが、test-only fileでだけGo APIのnil/error形状を読み替える正当な逃げ道まで失う。externを構文エラーにするより、適用範囲をfile-level test-only sourceへ絞る方が小さい。
- **package unitへ適用しtest-only markerを外す**: `_test.gom`の有無でproduction fileの型付けが変わり、non-test buildとtest buildでproduction codeの見え方が分かれる。gom#702のE0802は消えても、より広いsemantic divergenceを残す。
- **test declarationや@test definition単位でoverrideを適用する**: test contextの内側だけに効かせる方が細かいが、overrideの見え方がfileではなく宣言contextに依存し、resolverのimport overlay時点では判断できない。今回の採択scopeは「test-only fileからの参照」なので、この一般化には入らない。
