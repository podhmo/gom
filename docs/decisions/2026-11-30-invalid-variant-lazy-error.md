# invalid variant panic は遅延 format の error 値にする

- 状態: 採用
- 日付: 2026-11-30

## 文脈

generated `match` の `default` 腕は Go 側から不正値が入ったときの契約違反として `panic(rt.InvalidVariant(...))` を出す。wave65 lane C の inline boundary benchmark では、この cold path が generated `match` function の inline cost を押し上げ、小さい flat match でも direct call で inline されにくいことが分かった。

従来の `rt.InvalidVariant` は `fmt.Errorf` ですぐにメッセージ文字列を作っていた。Go の inline cost 計算では panic payload の構築と error への変換が caller 側の cost に残り、hot path では実行されない fallback が direct call boundary を決めていた。

## 決定

`rt.InvalidVariant` の生成する panic payload は、型名と値だけを保持し、`Error()` が呼ばれた時点でメッセージを format する専用 error 値にする。generated code の `panic(rt.InvalidVariant(...))` という形は変えない。

## 理由

- invalid variant は Go 境界からの契約違反だけで到達する cold path なので、format コストを hot path の inline budget へ載せない
- panic メッセージの文言は変えず、spec 8.6 のユーザー可視な契約（型名を含む panic）を維持する
- generated code の形を変えずに runtime support の実装だけで効くため、golden 差分や ADT lowering 全面へ波及しない

## 影響

- `scoref2p0` / `scoref2p1` / `scoref2p2` / `Area` は Go 1.27.1 の inline budget に収まる
- `BenchmarkInlineBoundary/direct` の generated/handwritten ratio は wave65 lane C の 1.74x、今回 before の 1.69x から 1.04x へ下がった
- `rt.InvalidVariant` が返す error の concrete type は unexported な専用型になる。公開 signature と panic メッセージは変わらない

検証: [wave66 lane A](../sketch/2026-11-30-wave66-lane-a-invalid-inline-verify.md)。
