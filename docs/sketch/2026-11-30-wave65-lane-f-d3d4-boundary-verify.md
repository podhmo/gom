# wave65 lane F: D-3/D-4 分割境界 調査

- 日付: 2026-11-30
- lane scope: 調査のみ。README/quick start/`gom init`/tutorial/examples/module publish のどこを D-3 に入れ、どこを D-4 に残すかを決める。全面 rewrite はしない

## 材料

- `TODO.md` D-3/D-4 は両方とも終盤作業で、D-4 は quick start・`gom init`・外部依存と一緒に確認するとある
- `docs/decisions/2026-11-29-examples-remaining-freshness.md` は、generated `.go` placement と quick start 方針が未決だから D-4 を始めないとしていた
- generated placement は `2026-11-29-generated-go-placement-boundary` で決着し、application/tutorial は ignore してよいが external consumer library は `.gomi` + generated `.go` publish となった
- wave65 lane B で `examples/module-layout/` が具体化し、publishable library・Gom/Go consumers・freshness harness ができた
- `gom init` / scratch module は `2026-11-27-module-external-run-init` と standalone checksum / failure atomicity decisions で実装済み

## 結論

decision: [D-3/D-4 split boundary](../decisions/2026-11-30-d3-d4-split-boundary.md)。

要点は、D-3 を「first-read README」に限定し、module/publish story の正を README に置かないこと。README には最短 `gom run` / `gom init` quick start と link map を入れる。tutorial/examples の役割、generated artifact の commit/ignore 説明、external dependency、実 publish/versioning、multi-package/workspace の扱いは D-4 に残す。

## 判断メモ

- `gom init` はユーザーが新規 project を始める入口なので、最小例は D-3 に入れる。workspace/checksum/既存 module への additive edit などの advanced semantics は D-4 が最終整理するまで README に詳述しない
- `examples/module-layout/` は README の link map に載せる価値があるが、copy template にするか repository 内教材に留めるかは D-4 の主題
- tutorial HTML は lane D で local 閲覧導線ができた。README からリンクしてよいが、hosting/publish は別候補であり D-3/D-4 の前提にしない
- examples に third-party dependency がない現状では、external dependency quick start を README 完成形に入れられない。これは D-4 残件のままにする

## 残件

- D-3/D-4 本体は未着手。ユーザー指定どおり終盤まで遅らせる
- GitHub Pages で tutorial HTML を公開する案は lane D scope 外で、wave66 候補として扱う
