# `gom info` の `.gomi` 出力は `gom fmt` の canonical form に合わせる

- 状態: 採用
- 日付: 2026-11-30

## 文脈

`gom info` の生成する `.gomi` は private claim 間の空行や `let x : T` の colon spacing が `gom fmt` の出力と違い、`gom info` による再生成と `gom fmt -w` の間でテキストが往復していた。interface hash はコメントと書式を除くため意味差はないが、freshness check を持つ生成経路では noise になった。

## 決定

`.gomi` の canonical serialization は `gom fmt` の出力とする。`gom info` は draft を組み立てたあと、最終テキストを同じ formatter に通して書き出す。

連続する行頭 `//gom:` directive は 1 つの comment run として扱い、run の内側へ空行を挿入しない。directive の直後に空行があった入力ではその空行を保持し、宣言との分離が失われないようにする。`//gom:private <declaration>` の declaration 文言自体は directive comment の payload なので、formatter は書き換えない。

## 理由

- canonical form は 1 つだけにする。`gom fmt` が canonical formatter なので、`gom info` 独自の layout を第二の正にしない
- private claim が増える interface で、claim ごとの空行は宣言本体がない metadata run として読みにくい
- 位置依存の directive では空行の有無が付着意味を変えるため、formatter は連続 run を勝手に分割しない

## 影響

- `gom info` の出力はそのまま `gom fmt --check` を通る
- 既存 `.gomi` を再生成したときの差分は書式だけで、interface hash と公開 API は変わらない
- `gom fmt` は連続する `//gom:` directive 行を compact に保つ

検証: [wave65 lane A](../sketch/2026-11-30-wave65-lane-a-gomi-fmt-verify.md)。
