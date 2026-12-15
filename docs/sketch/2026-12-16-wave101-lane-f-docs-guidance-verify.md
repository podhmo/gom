# wave101 lane F verification — selfish移行のdocs/skill導線同期

- 日付: 2026-12-16
- lane: [wave101 prompts](2026-12-15-wave101-prompts.md) F
- 対象: 実装判断を伴わない情報伝達改善5件（lane H / PR reviewを受けて部分完了へ再scope）

## red-first

docs-only laneのためcompiler red fixtureは追加しない。対象TODO 5件（DOC-SKILL-SHELL-1 / DOC-DIAG-WORKAROUND-1 / DOC-GO-BOUNDARY-1 / DOC-SKILL-NAV-1 / DOC-MIG-REPORT-1）に対し、変更前は該当箇所がなかったことを `rg` と該当ファイル読解で確認してから編集した。

## 実装（最終状態）

- `gom-agent-guide` に pipeline exit status / log preservation playbookを追加
  - `| head`がcompiler statusを隠すこと
  - `set -o pipefail` / `PIPESTATUS`
  - packageごとのlog保存とfailure tail
  - `gom fmt`のmessage streamと後続check/test outputを混ぜないこと
- E0420のexplanationにone-field interface underlying receiverのmulti-field wrapper workaroundを追加
- Go interop referenceへcross-package `@method`の現行call patternを追加
  - `.gomi`にordinary signatureを公開すれば`pkg.file_path c name`で呼べる
  - thin exported wrapperは公開名/signatureを変えたい場合かmethod本体を隠したい場合に限定する
- `gom-agent-guide` / `idiomatic-gom` の両方に、activationが1つだけでもfile pathまたは`gom guide`経由で両方読む運用と使い分けを明記
- migration guideへ完了報告checkpoint語彙（忠実移植 / idiomatic化 / 広域リファクタ / oracle検証 / 残存リスク）を追加

## lane H / reviewによる再考

初版ではE0803のcanonical workaround、variadic defined function typeへの`Go.conv` workaround、empty non-nil sliceのdummy-element workaroundもdocs化していた。しかしlane Hのevidence matrixでは、これらは独立decisionまたは比較的小さい実装候補になりうると分かり、PR reviewでも「後で直すものへの詳細なドキュメンテーションは嬉しくない」「lane Fをlane Hより先にやった順序が問題だった可能性」が指摘された。

このフィードバックに従い、次の方針へ修正した。

- 次のpromptsに実装/decision候補として入りそうなものは暫定workaround docsを書かない
- 実装後にも残る制約だけを、必要なら後でdocs化する
- lane Fは全件完了ではなく部分完了とする

そのため最終diffではE0803 workaround、variadic defined function type workaround、empty non-nil slice workaroundを削除した。これらはgom#671/#668/#670のopen questionおよびwave102 prompts側へ残る。

## 検証

```sh
go test ./skills -count=1
go test ./internal/diag -run TestErrorCodesDocInSync -count=1
git diff --check
```

pass。完了前検証として `gofmt -l .`（空）、`go vet ./...`、`go test ./...` も実行する。

## 残件・scope外

- 言語仕様、依存解決、compiler diagnostic code/data構造は変えていない。E0420 explanationの本文変更はdocs surfaceの更新であって診断条件やemit behaviorの変更ではない
- DOC-DIAG-WORKAROUND-1とDOC-GO-BOUNDARY-1は部分完了。残りはdocsを増やすことではなく、gom#671/#668/#670の実装/decision自体。実装後に残る制約だけを必要に応じてdocs化する
- variadic defined function type implicit conversion、empty non-nil `Go.Slice` constructor、`@test` helper assertion自体はopen questionのまま。wave102 promptsの採否対象
- `@method` cross-package callのmethod syntax/automatic exportはopen questionのまま。現行のordinary function export patternは恒久運用になり得るためdocsへ残す
- DOC-MIG-BOOT-1はlane Cで実装済みだが `[x]` 化漏れが残っている。feature laneのstackをrebaseせずcloseoutのledger syncで処理する
