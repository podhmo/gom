# wave95 lane A 検証: fuzz advisoryをmain push+週次scheduleへ絞る

- 目的: wave94 lane D decisionのworkflow反映を確認する
- 検証日: 2026-12-06
- 決定: [fuzz-advisory-frequency](../decisions/2026-12-05-fuzz-advisory-frequency.md)

## 変更

- `schedule` triggerを週次（Monday 03:00 UTC）で追加
- `test` / `lint` / `experiments`はschedule runをskipし、週次runはfuzz matrix専用にする
- `fuzz` jobを`push`と`schedule`だけへ限定し、`pull_request`では実行しない
- issue起票条件を`push`と`schedule`へ拡大
- local確認導線として`make check-fuzz`をdesign §7へ明記

## 確認

- `.github/workflows/ci.yml`はYAML parse済み
- `FUZZTIME=25s`はMakefileで変更していない
- `scripts/file-fuzz-issues.sh`自体は変更していない。pushとscheduleのfailureだけが従来どおりissue化される
- PRではfuzz jobがjob-level `if`でskipされる。scheduleでは非fuzz jobがskipされ、fuzz matrixだけが走る

main push/scheduleでの実挙動はmerge後に確認する。
