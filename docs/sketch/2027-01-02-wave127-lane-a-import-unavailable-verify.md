# wave127 lane A import-unavailable inference suppression検証

- 日付: 2027-01-02
- 対象: `IMPORT-CASCADE-SUPPRESSION-1`
- 決定: [import-unavailable inference suppression](../decisions/2027-01-02-import-unavailable-inference-suppression.md)

## red-first

実装前に`cmd/gom`のmissing-package regression testを追加し、初版controlled fixtureで次を確認した。初版にはmethod chain、inline lambda conversion、独立errorを含めた。non-inline conversion、arity境界、hole / spread、package-unit mergeはprototype中のgap probeまたはdecision固定に伴い後から同じregression test群へ追加した。

- E0203 ×1
- 独立E0401 ×1
- E0407 ×4（deferred call result ×2、inline lambda return / parameter）
- E0510 ×1（`Go.func1` parameter未確定）

したがって、method chainと`Go.funcN` conversionを含む現在のcascadeをredとして再現できた。red時点の追加test自体は`dependent_inference`欠如とE0407 / E0510残存で失敗した。

## prototype後のcontrolled fixture

同じshapeをmissing packageとexport data version mismatchの両方で検証した。fixtureは次を含む。

1. `(lib.NewItem title).Title`のmember chain
2. `((lib.NewBuilder ()).Name "x").Child (Go.func0 ...)`のmethod chain
3. `lib.Titles ... (Go.func1 (fn it -> ...))`のconversion / inline lambda
4. inline lambda本体内の独立した`Int = String` E0401
5. file内の独立した`Int = String` E0401
6. 型が確定している`Go.func1` conversion違反（Unit parameterの非表現型）
7. 既にNより長いcurried shapeの`Go.func1` conversion違反
8. import由来値を使うnon-inline `Go.func1` conversion（抑制対象）
9. unavailable callでだけ制約される外部local `let`のlambda（抑制対象）
10. signature / member kindがなければ決まらないhole `_`とvariadic spread `..e`（抑制対象）
11. 独立したundefined name E0201

### missing package

`example.com/cascade/missing`をimportしたfixtureでは、prototype後の出力は次だった。

- E0203 ×1: `dependent_inference="unavailable"`とnote付き
- E0401 ×2: file内とinline lambda内の独立errorが残る
- E0510 ×2: 型が確定しているconversion違反（非表現型と、既に長すぎるcurried arity）だけが残る
- E0201 ×1: 独立したundefined nameが残る
- E0407 ×0
- import-unavailable由来の追加E0510 ×0
- import未確定なhole / spreadのE0504 / E0505 ×0

`testdata/spec/E0203_import_unavailable_cascade`はmissing Gom packageで同じsuppressionをspec fixtureとして固定し、既存`E0203_import_missing`期待値にも`dependent_inference`とnoteを反映した。

### export data version mismatch

Go 1.27.1でbuildしたprototype binaryを、Go 1.27.3のexport dataを生成するmoduleへ向けて実行した。同じ拡張controlled fixtureに対し、旧Go 1.27.1 binaryではE0203 ×1、E0401 ×2、E0407 ×7、E0510 ×5、E0504 ×1、E0505 ×1、E0201 ×1だった。prototype後はE0203 ×1、独立E0401 ×2、独立E0201 ×1、確定済みconversionのE0510 ×2だけになり、E0407、signature依存E0510、import未確定なE0504 / E0505は消えた。

この確認ではexport data自体が`version 5 > maximum supported version 4`のmismatchであり、`dependent_inference="unavailable"`と人間向けnoteがE0203へ付いた。

## lane内decision

- import cycle E0606はmember tableを順序付けてloadできない失敗なので、同じunavailable provenanceへ含める
- unavailable calleeの引数subtree内で残る未解決metaはstaged diagnosticとし、その場のE0407は抑制する。引数useの型を通して外部local `let`へ残る未解決metaも同様にstagedとする。inline lambda本体の具象的なE0401 / E0201は抑制しない
- `Go.funcN` conversionは、arity、label、確定した非表現型などsignatureなしでも決まるE0510だけを出す。未確定のparameter / resultだけに依存するE0510は出さない。open tailがNより短い場合だけarityは未確定とし、既にNより長いcurried shapeは確定違反として残す
- hole `_` / spread `..e`の可否はcalleeのkindやvariadic shapeへ依存するので、E0504 / E0505を出さずtyped ASTのmarkerとして残す
- summary schemaとcountは変更しない。file-wide suppressionとrenderer postfilterも入れない

## 自動検証

- `go test ./cmd/gom -run 'TestCheckImportUnavailable' -count=1`
- `go test ./internal/resolve -run TestFailedImportMemberSelectsAreSuppressed -count=1`
- `go test ./internal/build -run 'TestSpec/E0203_import_(missing|unavailable_cascade)' -count=1`
- `go test ./internal/gomimport -run TestImplImportCycleStagesDependentInference -count=1`
- `go test ./internal/goimport -run TestLoadExportDataVersionMismatchDiagnostic -count=1`

`TestCheckImportUnavailableMergesPackageUnit`は複数file入力で`check.Files` merge後も`UnavailableModules`が効くことを固定する。`TestImplImportCycleStagesDependentInference`はE0606の`dependent_inference` / noteとdownstream E0407 suppressionを固定する。

## repo-wide確認

- `gofmt -l .`: 出力なし
- `git diff --check`: pass
- `go vet ./...`: pass
- `go test ./...`: pass
- `sh scripts/check-sumtype.sh`: pass（canaryのmissing-variant detection確認を含む）
- `sh scripts/check-staticcheck.sh`: pass
