# wave71 lane E open questions archive sweep 検証

- 日付: 2026-12-01
- 対象 lane: resolved open questions archive sweep

## 目的

`[x]` open question を live 台帳から archive へ移す基準と形式を決め、採用できるなら sweep まで行う。

## 実施内容

- `docs/decisions/2026-12-01-open-questions-archive-sweep.md` に基準と archive 形式を記録した
- `docs/open-questions-archive.md` を新設した
- `docs/open-questions.md` の `[x]` 65 件を原文のまま archive へ移した
- live 台帳には `[x]` が残っていない
- live 台帳の冒頭に archive への導線を追加した
- 項目のない category 見出し（型システム、examples / 教材）を live 台帳から除いた

## 残問の分離

`[x]` の partial application lint 項目には「`any` 引数経由で Go へ渡る関数値は対象外」という独立した残問が埋め込まれていた。parent は archive へ移しつつ、live 台帳には次の `[ ]` を新設した。

- `any` 引数経由で Go へ渡る関数値にも partial application lint を広げるか

これ以外の `[x]` 内の「実装は後続」「対象外」「別 decision」は、question 自体の終了条件または TODO/別項目への参照であり、今回は live へ分離しなかった。

## 機械確認

- 旧 live 台帳（branch base）の `[x]` 行数: 65
- 新 archive の `[x]` 行数: 65
- 新 live 台帳の `[x]` 行数: 0
- 新 live 台帳の `[ ]` 行数: 19（旧 18 + 分離した残問 1）
- 旧 live 台帳の `[x]` 行集合と新 archive の `[x]` 行集合は一致する

## checks

- `gofmt -l .`: 空
- `git diff --check`: pass
- `go vet ./...`: pass
- `go test ./...`: pass
- `sh scripts/check-sumtype.sh`: pass
- `sh scripts/check-staticcheck.sh`: pass
