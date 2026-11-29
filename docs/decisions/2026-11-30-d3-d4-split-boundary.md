# D-3 README 最終化と D-4 module 配置整理の分割境界

- 状態: 採用
- 日付: 2026-11-30

## 文脈

D-3（README 最終化）と D-4（tutorial/examples module 配置の最終整理）は、どちらも quick start・`gom init`・examples の見え方に触れるため長く未分割だった。wave65 lane B で `examples/module-layout/` ができ、publishable library / consumers / generated artifact freshness の具体例がそろった。D-3/D-4 を始める前に、どこを README の user-facing story に入れ、どこを module 配置の最終整理へ残すかを決める。実装作業はこの lane では行わない。

## 決定

### D-3 に入れるもの

D-3 は first-read の user-facing README を作る lane とする。次を README 本体に入れる。

- 言語の目的と現状: sum types、exhaustive `match`、type inference、Go interop、generated Go を読む開発対象であること、active development の注意
- 実行に必要な環境と compiler の入手/ビルド方法
- 最短 quick start。zero-config の `gom run` と、project を作る `gom init` + `gom run` の小さい例を含める
- 主要 command（`build` / `check` / `test` / `fmt` / `info` / `run` / `init`）と diagnostics 形式の入口
- tutorial、agent guide、spec/design/decisions、examples への link map
- tutorial HTML と `examples/module-layout/` への短い導線。詳細な手順や module 方針は link 先に任せる

### D-4 に残すもの

D-4 は repository 内教材と module/publish story の整合を決める lane とする。次は README 最終化へ吸収せず、D-4 で最終判断する。

- tutorial/examples が「repository 内で読む教材」「copy して使う project template」「publish 可能な module example」のどれを主役にするか
- examples の module 配置と命名。`module-layout` を copy template にするか、root 内教材として扱うか
- generated `.go` の commit/ignore 方針を tutorial、CLI examples、library example、test fixture 間でどう説明し検証するか
- external dependency を持つ example を作るか、作るなら `gom init`・checksum・`replace` なし publish をどう教えるか
- multi-package application、workspace sibling、実 publish/versioning まで扱うか。これらは MODLIB-1 では scope 外だった
- `gom init` の advanced semantics（workspace、checksum、既存 module への additive edit）を README にどこまで出すか。README の quick start は最小例に留め、詳細な最終配置は D-4 の結論待ちにする

## 運用

D-3 と D-4 は引き続き同じ wave か連続する lane で扱う。D-3 を先に書き、D-4 で module 配置の結論が変わった場合は README の link map と quick start だけを小さく追従する。README に tutorial/examples/module publish の詳細な正を置かないことが、分割後の重複を避ける条件である。

調査記録: [wave65 lane F](../sketch/2026-11-30-wave65-lane-f-d3d4-boundary-verify.md)。
