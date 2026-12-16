# wave105 lane G verification — `_test.gom` extern override visibility

- 日付: 2026-12-16
- lane: [wave105 prompts](2026-12-16-wave105-prompts.md) G
- 対象: `_test.gom`のextern overrideがproduction fileのGo member参照をtest-only扱いにする問題（EXTERN-TEST-OVERRIDE-SCOPE-1、[gom#702](https://github.com/podhmo/gom/issues/702)）

## red-first

実装前にmulti-file spec fixture `ok_extern_go_test_file_scope`を追加し、production fileがraw Go signatureで型付き、test-only fileがoverride signatureで型付くことを期待した。実装前はissue #702どおり、production file側へtest-only overrideが流れて失敗した。

```text
type mismatch: expected Ptr flag.Flag, got Option (Ptr flag.Flag)
`Lookup` is test-only and cannot be referenced from non-test code
```

実装後は同じfixtureがdiagnosticなしで通る。

## decision

[decision](../decisions/2026-12-16-test-extern-override-visibility.md)のとおり、`_test.gom`内のextern overrideはtest-only file内の参照へだけ適用する形を選んだ。

- production fileはraw Go member signatureを見る。test-only extern overlayを参照したとはみなさず、この理由だけではE0802を出さない
- `_test.gom`ではoverride signatureを使える
- ordinary `.gom`内のextern overrideは従来どおりpackage unit全体へ適用し、test-only fileからも見える
- 適用単位はtest contextではなくfile種別とする。ordinary `.gom`内の`test` declarationや`@test` helperにも、`_test.gom`由来のoverrideは適用しない
- ordinary/test-only fileの区別があっても、同じGo packageの同じfunctionへのoverrideはpackage unit内1件だけ

production codeがoverride signatureを必要とする場合は、extern declarationをordinary `.gom`へ置く必要がある。`_test.gom`内externを禁止する形や、test build時だけproduction fileの見え方を変える形は採用しなかった。

## fixture / end-to-end evidence

- `ok_extern_go_test_file_scope`: production fileは`flag.Lookup`をrawな`Ptr flag.Flag`として型付けし、ordinary file内の`test` blockも同じraw viewを使う。`override_test.gom`はoverrideした`Option (Ptr flag.Flag)`として型付く
- `ok_extern_go_production_view_in_test`: ordinary fileのextern overrideは`_test.gom`からも見える
- `E0202_extern_go_test_duplicate`: ordinary/test-only fileをまたぐ重複overrideは従来どおりE0202

issue #702の再現projectを`gom test .`で確認した。production fileがraw tupleを受け取る正しい形（`(Ptr Int, Bool)`）ならtest成功になる。issue本文どおりproduction fileが`Option (Ptr Int)`を要求する場合は、E0802ではなくraw signatureに基づくE0401になる。

```text
type mismatch: expected Option (Ptr Int), got (Ptr Int, Bool)
```

これはproduction用のoverrideならordinary `.gom`へ置くべき状態を示す意図した診断である。

## 検証

lane固有のテスト:

```sh
go test ./internal/build -run 'TestSpec/(ok_extern_go_test_file_scope|ok_extern_go_production_view_in_test|E0202_extern_go_test_duplicate|ok_extern_go_sibling_view|E0202_extern_go_sibling_duplicate)' -count=1
go test ./internal/resolve ./internal/diag ./cmd/gom ./skills -count=1
```

repo全体では次をすべて通した。

```sh
gofmt -l .   # 出力なし
go vet ./...
sh scripts/check-sumtype.sh
go test ./... -count=1
```

## 同期した文書

- decision追加: `_test.gom`のextern overrideはtest-only参照へ限定する
- wave103 lane A1 decisionへCorrectionを追記
- spec §5/§8.4: file-level test-only sourceとextern overlay visibilityの関係を明記
- design: resolverがtest-only extern overlayをproduction fileのimport member tableへ適用しないことを明記
- `gom explain E0802`（`internal/diag/codes.go`）と生成物`docs/error-codes.md`を同期
- `skills/gom-agent-guide/references/go-interop.md`: file-based visibilityとproduction用overrideの置き場所を明記

## 残件・scope外

- ordinary `.gom`内の`test` blockへ`_test.gom`由来overrideを適用するcontext-sensitiveなmember lookupは入れない。適用単位はfile種別で固定する
- production用とtest用の重複overrideを許す仕組みは入れない
- test-only declaration一般やE0802の再設計は入れない
