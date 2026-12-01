# docs-only PR では generated docs sync だけの軽量 CI を走らせる

- 状態: 採用
- 日付: 2026-12-01

## 文脈

この repository では wave 進行上、round 記録・decision・verification report・README/TODO だけを変更する PR が頻繁に出る。現行 CI には path による分岐がなく、そのような PR でも `check` と advisory `fuzz` が毎回走る。wave73 lane R の実測では `check` が約4分15秒、`fuzz` が約1分46秒だった。

一方、docs-only でも無検査にはできない。`docs/error-codes.md` は `internal/diag` の code table から、`docs/decisions/README.md` は decision frontmatter から生成されており、それぞれ sync test が正を持つ。手で編集された generated docs や index 漏れを見逃すと、後続の code PR で無関係な差分として表面化する。

GitHub Actions の trigger-level `paths` / `paths-ignore` は、workflow が skip されたとき required check が Pending に残りうる。branch protection の有無に依存する設計を避けるため、workflow自体は従来どおり起動し、job内で変更pathを判定する必要がある。

## 比較

### full test省略

docs-only PRを最も速くする。ただし generated docs sync を検査できず、docs/error-codes と decisions index の退行を見逃す。採用しない。

### docs-syncだけの軽量job

docs-only PRでは generated docs sync testだけを実行し、compiler test・staticcheck・experiments・fuzzを省く。sync testは local計測で `internal/diag` 約1.3秒、`decisionsdoc` 約0.2秒で、数分のfull checkより十分小さい。job自体は起動するため、trigger-level path filteringの Pending 問題を避けられる。

課題は「docs-only」の判定を誤ると必要な検査を落とすこと。したがって allowlist は conservative に限定し、少しでも不明な path・非PR event・diff失敗があれば full checkへ倒す。

### 現状維持

実装が不要で最も安全。ただし wave process は docs-only PRを頻繁に作るため、feedback時間と CI 時間の浪費が継続する。公開docs整備を進めると、この種のPRはさらに増える見込み。

## 決定

docs-only PRでは **generated docs syncだけの軽量 CI** にする。workflow triggerは変えず、job内で pull request base との diffを判定する。

1. docs-only の保守的な対象は `docs/**`、`README.md`、`TODO.md`、`TODO-archive.md`、`AGENTS.md`、`CLAUDE.md` に限る。`skills/**` は `gom guide` へ embed され、`tutorial/**` / `examples/**` は executable fixtureやPages生成へ効くため対象外
2. pull request以外（main pushを含む）では常に full check / fuzz を実行する
3. pull requestでは `scripts/ci-docs-only.sh` が base SHAとHEADの差分を分類する。diffを取れない、変更ファイルが空、1件でも allowlist外なら full checkへ倒す
4. docs-only の `check` job では `TestErrorCodesDocInSync` と `TestDecisionsReadmeInSync` だけを実行する。docs-only の advisory `fuzz` jobでは fuzzを実行しない
5. mixed PRでは従来どおり full check / fuzz を実行する。docs sync testは full `go test -race ./...` に含まれるため、mixed PRで個別stepを重複実行しない

## 影響

docs-only PRの feedbackは数分規模から、checkout/setup-goと2件のsync testに短縮される。full checkを通さないのはあくまで conservative allowlistに完全に収まるPRだけであり、main pushでは常に従来どおり全量が走る。

検証: [wave73 lane B verification](../sketch/2026-12-01-wave73-lane-b-docs-only-ci-verify.md)
