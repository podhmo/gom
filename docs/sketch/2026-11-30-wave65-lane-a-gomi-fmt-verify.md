# wave65 lane A 検証: `gom info` / `gom fmt` serialization mismatch

## 結果

`gom info` の `.gomi` draft は最終テキストを `gom fmt` と同じ formatter に通す。`gom fmt` 側は連続する行頭 `//gom:` directive の run を分割しないように修正した。これで private claim 間の空行と `let x : T` の colon spacing の両方について、`gom info` 出力がそのまま `gom fmt --check` を通る。

## 正とした serialization

- canonical serialization は `gom fmt` の出力
- 連続する `//gom:` directive は compact な run のまま
- directive の直後に空行があった入力では、その空行だけを保持して宣言との分離を保つ
- `//gom:private <declaration>` の declaration 文言は comment payload なので formatter は書き換えない

decision: [2026-11-30-gom-info-canonical-formatting](../decisions/2026-11-30-gom-info-canonical-formatting.md)

## red/green

実装前に追加した `TestInfoOutputPassesFmtCheck` は次の 2 点で失敗した。

- 連続する private claim の間へ formatter が空行を入れる
- `gom info` が `let answer : Int` を出し、formatter は `let answer: Int` を返す

実装後は同じ test が pass する。test は複数の private claim、public `let` の colon spacing、`gom fmt --check`、再生成 stability を固定する。

## 追加 fixture

`testdata/fmt/interface_directives.{in,out}.gomi` に連続する `//gom:private` 行を追加し、run の内側に空行を入れず、run の後の空行は保持することを固定した。既存の detached/attached directive fixture は変更していない。

## 実施した確認

- `go test ./cmd/gom -run TestInfoOutputPassesFmtCheck -count=1`
- `go test ./cmd/gom -run 'TestInfo' -count=1`
- `go test ./internal/format -run 'TestFormat|TestRepoFiles' -count=1`
- `go run ./cmd/gom info -o - bench` の出力と `bench/bench.gomi` の差分が colon spacing だけだったことを確認し、`bench/bench.gomi` を canonical form へ更新
- `go run ./cmd/gom fmt --check bench/bench.gomi`

## 残件

なし。visibility policy、type export default、複数名 `let` default は変えていない。`gom info` の uppercase/type/multi-name `let` default 見直しは別 open question のまま。
