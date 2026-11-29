# `@extern` backing validation boundary

- 状態: 採用
- 日付: 2026-11-29

## 文脈

`@extern fn` / `@extern let` は、同じ Go package に手書き backing がある前提の signature-only declaration である。Gom は呼び出し側の型検査と `.gomi` 適合を行うが、handwritten Go の存在・emitted name・Go signature は inspect しない。現行の検査は生成 package を Go compiler に渡した時にだけ起きる。

調査で 2 点を確認した。参照される backing の名前が違う場合、`gom check` は成功し、`gom test` は `undefined: hashString` を `.gom` 位置へ写した Go 診断として報告する。一方、どこからも呼ばれない `@extern` は generated caller がなく、backing がなくても `gom test` まで成功する。公開 API として downstream から使われる library では、この穴は backing 検査を consumer の compile へ遅らせる。

## 決定

backing の意味論的な検査境界は **Go compiler のまま維持**する。`gom check` は handwritten Go を parse/typecheck しない。

ただし、この境界が全 `@extern` declaration をカバーするように、compiler は将来 generated `.go` へ **type witness** を emit する方向を採用する。witness は non-embed の `@extern fn` / `@extern let` ごとに、宣言された Gom 型を Go 表現へ写した型で backing を参照する未使用の generated declaration である。wave63 lane D は調査専用なので実装しない。

- witness は backing が unused でも missing backing と signature drift を Go compile error にする
- backing validation を `go build` / `go test` より早い `gom check` へは移さない。generated package の正確な validation は Go compiler が行う
- `//gom:embed` を持つ `@extern let` は compiler 自身が backing を emit するため witness の対象外にする
- witness の Go 表現は通常の generated caller と同じ lowering/type rendering を使う。generic backing、Unit パラメータ、emit-name collision suffix を独立実装で推測しない

## 却下した案

- existence-only warning: missing backing と name drift は早く見つかるが、signature drift は見えない。build tags、test-only backing、generated-name collision suffix を再実装すると false positive/negative を持ち、Go compiler と別の近似境界を増やす
- 隣接 `.go` の optional `go/types` check: generated `.go` と handwritten `.go` を混ぜた package typecheck、import resolution、build tags、module/workspace 解決を gom 内へ複製する。`golang.org/x/tools` 級の依存と保守負荷が大きく、plain `go test` がすでに正確な oracle である利点を薄める
- 現行 boundary をそのまま維持: referenced backing は検査できるが、unused backing は package 自身の compile を通り抜ける。library API の backing 欠落を downstream へ漏らすため不十分

## 検証

調査記録: [wave63 lane D extern backing validation verify](../sketch/2026-11-29-wave63-lane-d-extern-validation-verify.md)。
