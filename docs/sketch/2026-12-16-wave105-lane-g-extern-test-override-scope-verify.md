# wave105 lane G verification — `_test.gom` extern override scope

- 日付: 2026-12-16
- lane: [wave105 prompts](2026-12-16-wave105-prompts.md) G
- 対象: `_test.gom`のextern overrideがproduction fileの同名Go member参照までtest-only扱いにする問題（gom#702、EXTERN-TEST-OVERRIDE-SCOPE-1）

## red-first

実装前に`ok_extern_go_test_only_override_scope`を追加し、production fileでは`flag.Lookup`のraw Go signature（`Ptr flag.Flag`）、`_test.gom`ではoverride signature（`Option (Ptr flag.Flag)`）が見えることを要求した。実装前は意図どおり失敗した。

```text
diagnostic count: expected 0, got 2
actual: E0401 type mismatch: expected Ptr flag.Flag, got Option (Ptr flag.Flag)
actual: E0802 `Lookup` is test-only and cannot be referenced from non-test code
```

実装後は同じfixtureが通る。

## 決定した境界

[decision](../decisions/2026-12-16-extern-test-file-override-scope.md)のとおり、promptsの「override適用をtest-only fileからの参照へ限定する」を採用した。

- ordinary `.gom` fileの`extern go` overrideは従来どおりpackage unit全体に適用する
- `_test.gom` fileの`extern go` overrideは`_test.gom` file内の参照へだけ適用する
- production `.gom` fileはraw Go member viewを保ち、test-only externの存在だけではE0802にならない
- scopeはfile-levelであり、ordinary `.gom`内の`test` declarationや`@test` definitionも`_test.gom`のoverrideを見ない
- ordinary/test fileの組み合わせでも、同じGo packageの同じfunctionへの重複overrideは従来どおりE0202にする。production用/test用の2層overrideや優先順位は導入しない
- test-only declaration一般、E0802の意味、extern signature照合には入らない

## 実装

resolverのextern override tableはpackage unit共有のままにし、重複検出も従来どおりunit-wideに行う。import member tableへoverlayするときだけ、override symbolが`TestOnly`で参照側fileが`_test.gom`でない場合はそのentryを落とす。production fileのmember tableにはraw Go memberが残り、test-only fileのmember tableにはoverrideが載る。

## fixture / output evidence

- `testdata/spec/ok_extern_go_test_only_override_scope/`: production fileの通常関数とordinary `.gom`内の`test` declarationがraw Go signatureを見、`_test.gom`がoverride signatureを見ることを`diagnostics: []`で固定
- `testdata/spec/ok_extern_go_production_override_in_test/`: ordinary `.gom`のoverrideが`_test.gom`にも適用されることを`diagnostics: []`で固定
- `testdata/spec/E0202_extern_go_test_file_duplicate/`: ordinary `.gom`と`_test.gom`の重複overrideがE0202になることを固定
- 既存の`ok_extern_go_sibling_view`、`E0202_extern_go_sibling_duplicate`、`E0802_testfile_production_ref`も通ることを確認した

## 検証

```sh
go test ./internal/build -run 'TestSpec/ok_extern_go_test_only_override_scope' -count=1
go test ./internal/build -run 'TestSpec/(ok_extern_go_sibling_view|E0202_extern_go_sibling_duplicate|E0802_testfile_production_ref)$' -count=1
go test ./internal/build -run 'TestSpec/(ok_extern_go_test_only_override_scope|ok_extern_go_production_override_in_test|E0202_extern_go_test_file_duplicate)$' -count=1
go test ./internal/resolve -count=1
go generate ./internal/diag
go generate ./internal/tool/decisionsdoc
gofmt -l .
go vet ./...
sh scripts/check-sumtype.sh
go test ./... -count=1
```

最終状態では`gofmt`は空、`go vet`、`check-sumtype`、`go test ./... -count=1`はすべてpass。`check-sumtype`の`missing cases for Shape_Rect`は意図したcanaryで、直後のdetection confirmedが成功条件である。

## 同期した文書

- spec §8.4: ordinary `.gom`と`_test.gom`のoverride scope、file-level boundary、重複overrideのE0202を明記
- design §2: compilation unitでのextern overlay規則を同期
- decision追加: `_test.gom`のextern overrideはtest-only fileの参照にだけ適用する（wave103 decisionの`_test.gom`部分をSupersede）
- guide `references/go-interop.md`: extern overrideのfile-level scopeと、ordinary `.gom`内test codeが`_test.gom` overrideを見ないことを同期
- `gom explain E0802`と生成物`docs/error-codes.md`: `_test.gom` externがproduction fileへoverlayされない例外を明記
- implementation-gaps: gom#702のずれを解消済みへ更新

## 残件・scope外

- `_test.gom`用overrideとproduction用overrideを同じpackage unit内で併存させる2層構造は持たない。重複はE0202のまま
- ordinary `.gom`内の`test` declarationや`@test` definition単位でoverrideを見せる設計には入らない。必要なら参照を`_test.gom`へ置く
- test-only declaration一般やE0802の再設計は対象外
- externでtype/var/const/methodをoverrideできない制約は変えない
