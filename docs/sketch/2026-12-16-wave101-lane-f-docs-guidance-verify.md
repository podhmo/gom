# wave101 lane F verification — selfish移行のdocs/skill導線同期

- 日付: 2026-12-16
- lane: [wave101 prompts](2026-12-15-wave101-prompts.md) F
- 対象: 実装判断を伴わない情報伝達改善5件

## red-first

docs-only laneのためcompiler red fixtureは追加しない。対象TODO 5件（DOC-SKILL-SHELL-1 / DOC-DIAG-WORKAROUND-1 / DOC-GO-BOUNDARY-1 / DOC-SKILL-NAV-1 / DOC-MIG-REPORT-1）に対し、変更前は該当箇所がなかったことを `rg` と該当ファイル読解で確認してから編集した。

## 実装

- `gom-agent-guide` に pipeline exit status / log preservation playbookを追加
  - `| head`がcompiler statusを隠すこと
  - `set -o pipefail` / `PIPESTATUS`
  - packageごとのlog保存とfailure tail
  - `gom fmt`のmessage streamと後続check/test outputを混ぜないこと
- E0420/E0803の回避patternを同期
  - `gom explain`元のexplanationにone-field interface underlying receiverのmulti-field wrapper workaround、`@test` helperのcanonical workaroundを追加
  - `references/language-fundamentals.md`にhelperは値/Bool/Resultを返しassertionはtest blockへ置くcompiling exampleを追加
- Go interop boundary referenceへ現行workaroundを追加
  - variadic optionのdefined function typeは`Go.conv`で明示する（implicit conversionはopen question）
  - nil sliceとempty non-nil sliceの意味差、dummy element + slice-back workaround / Go adapter
  - cross-packageから`@method`操作を使う場合の`.gomi` export / thin exported wrapper pattern
- `gom-agent-guide` / `idiomatic-gom` の両方に、activationが1つだけでもfile pathまたは`gom guide`経由で両方読む運用と使い分けを明記
- migration guideへ完了報告checkpoint語彙（忠実移植 / idiomatic化 / 広域リファクタ / oracle検証 / 残存リスク）を追加

## 検証

```sh
go test ./skills -count=1
go test ./internal/diag -run TestErrorCodesDocInSync -count=1
git diff --check
```

pass。完了前検証として `gofmt -l .`（空）、`go vet ./...`、`go test ./...` も実行する。

## 残件・scope外

- 言語仕様、依存解決、compiler diagnostic code/data構造は変えていない。E0420/E0803 explanationの本文変更はdocs surfaceの更新であって診断条件やemit behaviorの変更ではない
- variadic defined function type implicit conversion、empty non-nil `Go.Slice` constructor、`@method` cross-package call、`@test` helper assertion自体はopen questionのまま。lane Hのevidence matrix対象
- DOC-MIG-BOOT-1はlane Cで実装済みだが `[x]` 化漏れが残っている。feature laneのstackをrebaseせずcloseoutのledger syncで処理する
