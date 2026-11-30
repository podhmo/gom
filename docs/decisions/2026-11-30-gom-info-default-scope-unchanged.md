# `gom info` の新規 member private default は lowercase 単一名 value に限定したままにする

- 状態: 採用
- 日付: 2026-11-30

## 文脈

wave63 で、prior `.gomi` の公開宣言にも `//gom:private` claim にもない新規 lowercase `fn` / 単一名 `let` を再生成時に private 側へ置く default を採用した。当時は型宣言と複数名 `let` を対象外とし、uppercase value を含めた再検討は wave66 lane E に残った。

この挙動はすでに利用者向けの正へ書かれている。`docs/spec.md` §7 の `gom info` 項は新規 `fn` / 単一名 `let` の private default と、型宣言・複数名 `let` が対象外であることを明示し、付録 A の `//gom:private` 行も同じ再生成規則を説明する。`docs/design.md` §3 の `internal/iface/` 項は compiler 内部の責務として新規 lowercase value private default を持つ。`gom-agent-guide` の Agent Workflow も、再生成時に新規 lowercase `fn` / single-name `let` が private claim になることを案内している。この decision は新規規則の追加ではなく、既存規則の対象範囲を再確認した記録である。

## 調査結果

- repository 内の top-level `let` を粗く走査すると、uppercase 単名の `let` は 0 件だった。Gom では uppercase は constructor/type 側の語彙であり、uppercase value helper は通常の書き方ではない
- 複数名 `let` も稀有で、見つかった 8 件は golden/test fixture 中心だった。通常コードの主な事故経路ではない
- 型宣言を新規 private default にすると、同時に追加した公開関数の signature がその型を参照する場合に、公開 signature が private 型を見せる interface を生成しうる。安全に隠すには型参照の closure を解析し、場合によっては関数側も隠す判断が必要になる
- 複数名 `let` は現在 `.gomi` 上で member ごとの `let` 行として再構成される。片方だけ既存 public、もう片方だけ新規というケースがあり、 declaration 単位の private claim を canonical 比較する現行機構へそのまま乗らない

## 決定

現行 default を維持する。

- private default の対象は、公開宣言にも private claim にもない新規 lowercase `fn` / 単一名 `let` のままにする
- uppercase value、型宣言、複数名 `let` は従来どおり公開面へ出す
- これは visibility policy の変更ではなく、`gom info` regeneration の draft default の範囲確認である

## 理由

uppercase value は実質的な事故経路として確認できず、型と複数名 `let` を安全に扱うには regeneration semantics の拡張が必要になる。得られる誤公開防止効果に対して、interface 生成規則が複雑になる。現行の explicit `.gomi` 所有モデルでは、これらは author が diff で visibility を確認する対象として残す方が単純である。

## 影響

実装と spec は変更しない。将来、型を implementation detail として扱う需要が実例で増えた場合は、公開 signature から参照される型の扱いを含めて別途 design する。

調査記録: [wave66 lane E](../sketch/2026-11-30-wave66-lane-e-info-defaults-verify.md)。
