# wave101 lane H verification — Go interop open questions evidence matrix

- 日付: 2026-12-16
- lane: [wave101 prompts](2026-12-15-wave101-prompts.md) H
- 成果物: [evidence matrix](2026-12-16-wave101-lane-h-go-interop-evidence-matrix.md)

## 実施範囲

audit-onlyとして、[gom#668](https://github.com/podhmo/gom/issues/668)〜[gom#673](https://github.com/podhmo/gom/issues/673)の6件について、再現、現行workaround、workaround cost、言語変更の複雑性、docsで済む範囲をmatrix化した。言語機能、spec、diagnostic behaviorは変えていない。

## probe

repo外 `/tmp/gom-wave101h-probes` のmoduleでcurrent branch build（`gom version v0.1.1-0.20261215182005-301ddef235cd`）を使い、依存解決を変えないよう `-mod=readonly` で確認した。

- #668: repo内E0516 fixtureのbuildがexpected type/actual typeと`Go.conv` workaround付きで失敗することを再確認
- #669: interface underlyingな1-field receiverがE0420、dummy field追加でcheck成功
- #670: `gom info Go.Slice`に`make`/`empty`なし。nil sliceはJSON `null`、dummy element + slice-back workaroundは`[]`
- #671: `@test` helper内`assert_eq`がE0803
- #672: generated Goが`GistId`/`Raw`、`Ping(struct{}) result.Result[struct{}, error]`になることを確認
- #673: `.gomi`未公開ではconsumerが`no member`、ordinary signature公開でcross-package callが通ること、generated Goがplain function+methodの両方を出すことを確認

probeの詳細と解釈はmatrix本文へ記録した。scratchはrepo外で、fixtureやspec変更は追加していない。

## 追加で分かったこと

#673は「cross-packageから呼べない」ではなく、ordinary signatureを `.gomi` へ明示すれば `pkg.file_path c name` で呼べる。open questionはmethod receiver syntaxや自動exportが要るかへ絞れる。この事実はlane Fのdocs修正対象だったため、stacking ruleに従い下位のlane F PRへ `wave101 F: cross-package method exportの回避策を正確化する` として反映した。lane H自体はaudit-onlyのまま。

## docs/index同期

- `docs/open-questions.md` の#668〜#673項目へevidence matrixリンクを追加
- matrixに独立decisionへ分ける順序の材料と、docsで済む残りを記録

## 検証

```sh
go test ./skills -count=1
git diff --check
```

pass。完了前検証として `gofmt -l .`（空）、`go vet ./...`、`go test ./...` も実行する。

## 残件・scope外

- matrixは採否そのものではない。#668/#670/#672分割などの独立decisionはcloseout後のnext-wave採否で決める
- probeはscratch検証であり、selfish実リポジトリ全体の頻度計測ではない
- #672は代表性のあるnaming/zero-arg/Result surfaceのみprobeし、Go interface宣言やvariadic constructorの全形は再実行していない（issue本文とspec上の非対応を根拠にmatrix化）
