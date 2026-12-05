# wave95 lane A 検証: fuzz advisory頻度のworkflow反映

- 目的: fuzz advisoryをmain push + 週次scheduleへ絞り、PR既定実行をやめる
- 検証日: 2026-12-06
- 決定: [fuzz-advisory-frequency](../decisions/2026-12-05-fuzz-advisory-frequency.md)

## 変更

- `schedule` triggerを追加（毎週月曜 03:00 UTC）
- fuzz matrixに`github.event_name == 'push' || github.event_name == 'schedule'`を追加し、PRではjob自体をskip
- test/lint/experimentsはscheduleではskipし、週次runをfuzz専用にする
- issue起票条件をpush/scheduleへ拡大
- `FUZZTIME=25s`と`make check-fuzz`のtarget構成は変更なし
- design §7へ高risk PRではlocal `make check-fuzz`を使う導線を追記

## 検証

- `python3`のYAML parserで`.github/workflows/ci.yml`をparse: pass
- `git diff --check`: pass

## 観測できないもの

`pull_request` workflowはbase branch側の定義を使うため、このPR自身のCIではPR skipを確認できない。merge後の次PRでfuzz jobが出ないこと、次main pushと週次scheduleでfuzz matrixだけが走ることを確認する必要がある。
