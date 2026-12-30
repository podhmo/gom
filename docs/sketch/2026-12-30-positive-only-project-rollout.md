# positive-only project rollout記録 — v0.2.0

## 状態

2026-12-30に`v0.2.0` releaseとfirst-party project migrationが完了した。wave115はこの記録を入力に改めて採否するまで未採択のままである。

## release

- tag: `v0.2.0`（release commit `cf1fb0188ae7c216a39997250f90c6239a756b74`）
- release: https://github.com/podhmo/gom/releases/tag/v0.2.0
- main CI、proxy resolution、clean install、module-less `gom run`、clean `gom init` smokeはすべて成功した
- smoke結果とknown limitationはrelease noteへ記録済み

## selfish migration

PR: https://github.com/podhmo/selfish/pull/53 （merge commit `6c03aa4`）

- toolchainを`gom v0.2.0`へ更新した
- `pkg/commithistory/history`（8件）→ `pkg/commithistory`（9件）→ `internal`（31件）の順で`gom info --drop-private-claims`を実行し、48件のlegacy private claimを削除した
- 各packageでmigration前`gom info`、migration後`gom info`が成功し、後者は無差分だった
- W0008は期待どおり1回ずつ出た。E0610 / E0611は出なかった
- `.gom` sourceの書き換えは不要だった
- generated Go差分は`io/fs.FileInfo`から`os.FileInfo`への綴り変更だけだった。`os.FileInfo`は`fs.FileInfo`のaliasなので公開API identityは変わらない
- `make verify-gom` pass。merge後main CIもpass

## gom-usecases migration

PR: https://github.com/podhmo/gom-usecases/pull/60 （merge commit `ec739cb`）

- `goparser`と`mygo`のruntime dependencyを`github.com/podhmo/gom v0.2.0`へ更新した
- embedded guideをv0.2.0へsyncし、`check-goparser-sync.sh`がupstream main先頭のrelease tagをcurrent versionとして認識するようにした
- `ast`（255件）→ `scanner`（44件）→ `parser`（387件）の順で`gom info --drop-private-claims`を実行し、686件のlegacy private claimを削除した
- 各packageでmigration前`gom info`、migration後`gom info`が成功し、後者は無差分だった
- W0008は期待どおり1回ずつ出た。E0610 / E0611は出なかった
- migrationによるgenerated `.go`差分はなかった
- `sh scripts/check-goparser-sync.sh`、`sh scripts/check-goparser.sh`（836 run / 0 failed / 1 skipped）、`sh scripts/check-mygo.sh`はpassした。merge後main CIもpass
- mygo todoの`ui.For` key callbackからworkaround annotationを外した。issue https://github.com/podhmo/gom/issues/767 はv0.2.0の`Go.funcN` union forward inferenceでfixedとしてclose済み

## wave115採否への入力

- migrationでprivate claim noiseはsource側から除去できた。review差分は主に`.gomi`圧縮、guide sync、go.mod/go.sum、selfishのalias綴り変更であり、`//gom:private`の更新差分を隠すための表示分離は不要そうに見える
- audit J（`.gomi`レビューノイズ分類）を採る場合は、上記2件のmigration PR差分を直接evidenceにできる。positive-only化前のlegacy noiseを前提にした設計は不要
- legacy private claim reader削除はfirst-party migrationが完了しただけでは開始しない。公開scan zeroと告知確認を別途そろえる
- `#767`のkey callback noiseはv0.2.0で解消済みなので、wave115の候補へ入れない
