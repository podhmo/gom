# wave103 lane B1 verification — ordinary code assertion禁止を確定する

- 日付: 2026-12-16
- lane: [wave103 prompts](2026-12-16-wave103-prompts.md) B1
- 対象: ordinary codeの`assert` / `assert_eq`をE0803で禁止する現行を意図した仕様として確定する（ASSERT-TESTONLY-DECISION-1）

## red-first

このlaneは実装変更なしのdecision+docs laneなので、新しいred fixtureは追加していない。既存fixture `testdata/spec/E0803_assert_outside_testblock.gom` がordinary codeのassertionを拒否する回帰 fixtureとして残っていることを確認し、decision/docsだけを変更した。

## 決定

[decision](../decisions/2026-12-16-ordinary-assertions-test-only.md)のとおり、`assert` / `assert_eq`はtest oracle専用とする。

- ordinary codeでのcall/value referenceはE0803のまま
- 入力や状態のvalidationは`Result`を返す
- 未実装の穴は`todo`
- representation contractやGo boundaryのcontract failureはpanicのまま

panic semanticsでordinary assertionを実装するB2は、test assertionとruntime assertionの意味を混ぜるため不採用とした。

## 同期した文書

- spec §11: assertionのtest oracleとしての位置づけと、ordinary validation/error handlingの語彙を明記
- design: checkerがordinary codeのcall/value referenceをE0803で拒否する方針を明記
- E0803 explanation: `Result` / `todo` / contract panicへの振り分けを案内
- guide `language-fundamentals`: ordinary codeでassertionを使わない書き方を同期
- problem `assert-outside-test`: 解消へ更新
- TODO/open questions live/archiveを同期

## 検証

```sh
go generate ./internal/diag
go generate ./internal/tool/decisionsdoc
go test ./internal/diag ./cmd/gom ./skills -count=1
go test ./internal/build -run 'TestSpec/E0803' -count=1
gofmt -l .
```

加えてrepo全体で `go vet ./...`、`sh scripts/check-sumtype.sh`、`go test ./... -count=1` が通った。`gofmt -l .`は空だった。

## 残件・scope外

- debug用途のruntime assertion需要は今回は採用しない。具体的な需要が観測されても、test assertionと同じ構文へpanic semanticsを足すのではなく、contract failureの表現として別途設計する
- `snapshot`をtest-only helperへ広げる話は別問題のまま
