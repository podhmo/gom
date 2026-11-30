# wave67 lane B: unknown `//gom:` directive の診断方針

- 日付: 2026-11-30
- lane: B
- 対応 decision: [unknown `//gom:` directive の診断方針](../decisions/2026-11-30-unknown-gom-directive-diagnostics.md)

## 調査した論点

- `.gom` の directive は author-facing で、compile に使う toolchain が未知のものに意味を与えられない。typo を黙って落とす害が大きい
- `.gomi` は interface artifact で、machine-written directive を持つ。newer toolchain の artifactを older toolchainが読む forward compatibility を壊すと、comment directiveにした意味が薄れる
- unknown directive は付着規則自体が未知なので、file-scope / declaration-attached を見た目で確実に分類できない
- dependency module の `.gomi` に警告を出しても consumer は直せず、vendor 跨ぎで unactionable な noise になる

## 決定の要点

- main module の `.gom` / `.gomi` では未知 directiveを warning にする
- external module dependency の `.gomi` では未知 directiveを黙って読み飛ばす
- severity は error ではなく warning。`-strict` で昇格できる
- 専用診断のない既知 directive の malformed payload まで今回の方針で扱わないことを decision に明記した
- `gom info` の seed regeneration では未知 directiveを解釈せず、可能な範囲で verbatim に保持する方針
- file-scope / declaration-attached で厳しさを分けない

## 実装しない理由と次の作業

この lane の scope は方針決定までなので、scanner/loader の変更、diagnostic code 追加、`gom explain` / error-codes catalog 同期、spec fixture は実施していない。実装時は decision の「影響」に従い、module ownership boundary を loader 側の情報で判定する必要がある。

## 検証

- 現行コードでは `.gom` 側の認識は `//gom:allow`（`internal/diag/allow.go`）と `//gom:embed`（`internal/syntax/parser.go`）に限られ、未知 directive は comment として落ちる
- `.gomi` 側の既知 directive は `internal/iface/noescape.go` / `notaint.go` / `mutable.go` / `private.go` が個別 prefix scan で読むため、未知 directive は観測されない
- 決定そのものの検証は docs review と既存実装経路の確認に留まる。compiler behavior は未変更
