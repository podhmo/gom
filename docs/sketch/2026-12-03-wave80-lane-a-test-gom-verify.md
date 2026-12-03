# wave80 lane A `_test.gom` semantics 検証

- 日付: 2026-12-03
- lane: wave80 A
- decision: [`_test.gom` は file-level test-only source とし、compiler-internal test half は `__internal_test.go` とする](../decisions/2026-12-03-test-only-gom-file-semantics.md)

## 調査対象

implementation gap「`x_test.gom` は test-only の `x_test.go` を生成する filename conditional」の分類。当初は `_test.gom` を拒否する実装を入れたが、reviewで「テストを書く場所を絞って使い勝手を悪くする理由が薄い」と差し戻され、file-level test-only sourceとして受け入れる方向へ修正した。

## Probeで確認した元問題

変更前のcompilerでは `x_test.gom` を通常のproduction memberとしてcompileしながら、生成名はGoのtest-only fileである `x_test.go` になっていた。sibling `y.gom` から `x_test.gom` の `f` を参照するとGom側compileは通るが、生成Goではproduction fileからtest-only fileの定義が見えず、`go build` が `undefined: f` になる。`x_test.gom` に `test` declarationを置いた場合もproduction halfとtest halfの両方がGo file selectionとずれていた。

## 実装

- parserが `.gom` のbase nameが `_test` で終わる fileを `syntax.File.TestOnly` として印す（`.gomi` は対象外）
- resolverが `_test.gom` の全type/constructor/fn/let/extern symbolを `TestOnly` にし、file内のsignature/bodyをtest contextでresolveする
- production codeからの参照は既存のE0802 test-only visibilityで拒否する
- `gom build` では `_test.gom` もtype/pattern checkするが、production outputを書かない
- `gom test` では `_test.gom` の全宣言をtest halfへlowerし、自然な `<base>_test.go` へ書く
- ordinary `<base>.gom` のcompiler-internal test halfは `<base>__internal_test.go` へ変更する
- `__internal_test` suffixの `.gom` はcompiler-owned output namespaceと衝突するためE0005で拒否する
- `.gomi` surface/draftは `_test.gom` 全体とtest-only type declarationを除外する
- legacy generated `<base>_test.go` は、対応する `<base>_test.gom` がない場合だけ、generated marker付きなら削除する

## 検証

### production参照は拒否される

`helper_test.gom` の `helper` を `main.gom` のproduction codeから参照すると、compile時にE0802になる。

```text
error[E0802]: `helper` is test-only and cannot be referenced from non-test code
  --> main.gom:4:11
```

### cross-file test参照は使える

`main.gom` の `test` blockから `helper_test.gom` の `helper` を参照するprobeでは、compileが進み、次の出力を確認した。

- `main.go`
- `main__internal_test.go` — ordinary fileのtest declaration
- `helper_test.go` — `_test.gom` 内のhelperとtest-only type/registration

`helper_test.go` は自然なGo test file名になり、ordinary file側は `main__internal_test.go` になった。

### gom buildではtest-only production outputを書かない

`main.gom` と `helper_test.gom` を対象に `gom build` したprobeではexit 0で `main.go` だけがoutputsに出た。`helper_test.go` は書かれず、summaryでもproduction outputとして報告されない。

### interface boundary

`_test.gom` 内のtest-only type/helperが `.gomi` に書かれていないことを確認するspec fixture `ok_testfile_gomi_empty` を追加した。test-only fileの宣言は公開面に入らず、`.gomi` はproduction fileの宣言だけをcontractにする。

### automated fixtures

- `testdata/spec/E0802_testfile_production_ref`: production codeから `_test.gom` symbolを参照するとE0802
- `testdata/spec/ok_testfile_scope`: ordinary fileのtest blockから `_test.gom` symbolを参照できる
- `testdata/spec/ok_testfile_gomi_empty`: `_test.gom` の宣言が `.gomi` surfaceへ漏れない
- `testdata/spec/E0005_reserved__internal_test`: `__internal_test` suffixの `.gom` をE0005で拒否
- command/golden/tutorialの出力名を `<base>__internal_test.go` へ更新

### repo gates

最終実行:

- `gofmt -l .`: empty
- `go vet ./...`: pass
- `go test ./...`: pass

## 残件

- `gom test` のpre-run failure（`go test failed before running tests`）が `--format text` でraw outputを見せない問題は本laneのscope外。wave81 lane Eとして採択済み。
