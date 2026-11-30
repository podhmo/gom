# wave67 lane G: dist guide / compiler-registered index 境界調査

- 日付: 2026-11-30
- lane: G（調査・decision のみ。実装なし）

## 入力

- [guide-dist 実験](2026-11-30-guide-dist-experiment.md): dist 環境では repo docs への link が死に、`gom list` / `gom info` / `gom explain` が discovery の主経路になった。compiler-registered メンバは probe 依存の最大 gap だった
- [guide-dist-split decision](../decisions/2026-11-30-guide-dist-split.md): 配布 skill と repo-dev skill の分離基準
- [agent-skill-tool-inventory](../decisions/2026-11-27-agent-skill-tool-inventory.md): stdlib inventory は guide へ転写せず toolchain query に寄せる既決定
- `internal/stdlib/builtin.go`: compiler-owned member table は `Go.Map` / `Go.Slice` / `Ptr` だけでなく `Chan` / `Task` / `Panic` / `Ref` / `Array` / `View` / `Scope`、および `.gomi` module に追加される conversion/forwarding member を持つ
- `skills/gom-agent-guide` + `skills/idiomatic-gom`: 合計約 188KB。binary embedded resource として許容できるサイズ

## 観測

1. module zip には `skills/` が入るが、module cache path は利用者向け interface ではない。`go install` / prebuilt binary の利用者が安定して参照できる経路ではない
2. upstream link は version drift と offline 不可用がある。pinned link にすると release 運用を lane H と強く結合させる必要があり、docs 配布の正としては脆い
3. `gom init` の簡易 SKILL.md は発見には効くが、agent ごとの配置規約が違う。pointer だけでは offline knowledge を解決せず、全文コピーは古い guide が project に残る。`gom run` だけの利用者にも届かない
4. `gom info` は既に `.gomi` stdlib の read-only inspection を持つ。compiler-registered 面もここに載せると、agent-skill-tool-inventory の「inventory はツールへ寄せる」を一貫させられる
5. ただし compiler-registered 面の output は valid `.gomi` にできない事実を含む（`Go.Map` の `comparable`、channel direction conversion）。したがって inspection rendering であり、interface seed artifact ではない
6. `Go.conv` は member table の関数ではなく conversion operator/special form で、普通の member 索引には載らない。許容変換や `os.Args` の写像は inventory ではなく semantics/reference の責務

## 結論

[decision](../decisions/2026-11-30-dist-guide-and-builtin-index.md) を採用した。

- dist guide の正: binary embedded resource + `gom guide`
- compiler-registered member index: `gom info` の read-only inspection 拡張
- reference の責務: semantics/pitfalls に限定し、exhaustive signature inventory を持たない
- `gom init` による SKILL.md 生成は採用しない

## 実装 TODO へ移したもの

- `gom guide` と embedded dist guide resource を実装する
- `gom info` に compiler-registered member inspection を実装する

この lane は docs-only で、compiler behavior は変えていない。
