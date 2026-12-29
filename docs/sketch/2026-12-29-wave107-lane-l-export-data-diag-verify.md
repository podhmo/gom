# wave107 lane L verification — export data version mismatch diagnostic

- 日付: 2026-12-29
- lane: [wave107 prompts](2026-12-16-wave107-prompts.md) L
- 対象: Go export data version mismatchをpanicではなくE0203 diagnosticへ変換する

## red-first

実装前、patch済みexport dataを返すfixtureに対して`go test ./internal/goimport -run TestLoadExportDataVersionMismatchDiagnostic -count=1`は次のpanicで失敗した。

```text
panic: cannot decode "example.com/future", export data version 1073741824 is greater than maximum supported version 4 [recovered, repanicked]
        ...
        github.com/podhmo/gom/internal/goimport.(*Loader).load(...)
                internal/goimport/loader.go:321
```

これはmock panicではなく、実際のunified export artifactを`go/internal/gcimporter`へ読ませた結果である。

## fixture

実際の`strconv` export artifactを`go list -export`で取得し、`$$B\nu` marker直後のunified export data versionをlittle-endian uint32で`1<<30`へ書き換えた。fake `go` executableは`go list`へだけそのartifact pathを返し、`go env GOVERSION`には`go1.99.0`を返す。module fixtureは`example.com/app`、import pathは`example.com/future`である。

これにより、artifact bytes→`go/importer` decode→`Loader.Load`→`resolve.File`のE0203変換までを1つのtestで確認する。

## 採択した lane 内 decision

[export data version mismatchをE0203診断へ変換する](../decisions/2026-12-29-export-data-version-diagnostic.md)を採用した。

- exact version mismatch shapeだけをrecoverし、`export_data_version_mismatch` classのE0203へ変換する
- `next_action`はproducing toolchain以上でbuildされたgom binary、またはmoduleが許す場合の`GOTOOLCHAIN=<compiler Go version>`再実行を示す
- 対象外panicと形の崩れた類似messageは元のpanic値でrepanicする

## fixture / test evidence

- `internal/goimport/export_version_test.go`の`TestLoadExportDataVersionMismatchDiagnostic`: patched artifactでpanicしないこと、`ImportResolutionError.Class`、raw `underlying_error`、producer versionと`GOTOOLCHAIN`を含む`next_action`、E0203のmessage、structured `class`、structured `next_action`を固定
- 同じfileの`TestImportGoPackageConvertsDependencyVersionMismatch`: panic messageのpackageがroot importと違っても、exact dependency version mismatchなら診断へ変換することを固定
- 同じfileの`TestImportGoPackageOnlyRecoversVersionMismatch`: `errors.New("boom")`とversion数値を欠く類似messageが元のpanic値のままrepanicすることを固定

`testdata/spec/` fixtureは追加しない。この失敗は`.gom`言語規則ではなく外部Go export artifactのtoolchain versionに依存し、spec harnessではfake importer / patched binary artifactを表現できないため、`internal/goimport`のfocused fixtureで固定する。

## 検証

```sh
go test ./internal/goimport -run 'Test(LoadExportDataVersionMismatchDiagnostic|ImportGoPackageConvertsDependencyVersionMismatch|ImportGoPackageOnlyRecoversVersionMismatch)' -count=1
go generate ./internal/diag
go generate ./internal/tool/decisionsdoc
gofmt -l .
go vet ./...
go test ./...
```

いずれも通った。

## 同期した文書

- spec §8.1: E0203分類へ`export_data_version_mismatch`と`next_action`を追加
- E0203 explanationとgenerated `docs/error-codes.md`を同期
- [decision](../decisions/2026-12-29-export-data-version-diagnostic.md)を追加

## 残件・scope外

- `go list -export`失敗一般やmissing module/go.sum分類は変更しない
- `GOTOOLCHAIN`の自動切替はしない。利用者が診断を見て選ぶ
- corrupt export dataやversion mismatch以外のdecode失敗はrecoverしない
- compiler/decoder内部bugのpanicは引き続きpanicとして出す
- distributed guide / migration docsの利用者向け手順整理はwave107 closeoutのguide同期で扱う
