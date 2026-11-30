# wave72 lane B `gom ide` exact-position inspection 検証

## 結論

`gom ide hover/peek-def --loc FILE:LINE:COL --json` の vertical sliceを実装した。同一directoryの直接 sibling `.gom` を1 package unitとして compileし、exact positionの型・doc・hit span・unit内 definition spanを単一JSON objectで返す。

## probe

`main.gom` から sibling `helper.gom` の `add` を呼ぶ形で検証した。`main.gom` 内の use position `3:30` に対する `hover` は次を返す。

```json
{"command":"hover","found":true,"compile_ok":true,"type":"Int -> Int -> Int","doc":"Add two numbers.","symbol":{"name":"add","kind":"func","definition":{"file":".../helper.gom","start":{"line":4,"col":4},"end":{"line":4,"col":7}}}}
```

実際のJSONでは各位置に `offset` も入り、`span` には use位置の最小node spanが入る。`peek-def` も同じobject形で、unit内 definitionを持つため exit 0になる。helper file自身の関数名位置でも同じtype/doc/self-definitionが返る。file外位置は `position ... is outside the file` で exit 2、hitなしは JSON出力後 exit 1である。

## 実施内容

- `cmd/gom/ide.go` を追加し、`hover` / `peek-def` dispatchを `main`へ接続
- `--json`必須、`--loc FILE:LINE:COL`必須。余分なpositional argumentは usage error
- FILEの directoryにある直接 sibling `.gom` を読み、target fileを先頭にした同一package unitとして compile
- expression hitに加え、top-level fn名、parameter、let/pattern binderを対象化
- definitionが sibling fileにある場合も各fileの `LineIndex`で正確にline/col/offsetへ変換
- JSON encoderのHTML escapingを切り、arrow型表記を読みやすく出力
- compile error下のbest-effort hitを区別する `compile_ok` を追加

## 検証した境界

- sibling file定義: 返る
- definition位置そのもの: 返る
- external package / unit外 definition: scope外のため `definition`省略
- references、rename、workspace fuzzy search、registry doc search: 実装しない
- compile errorがあるunit: best-effortで返る場合があるが `compile_ok:false` で区別される

## checks

- `go test ./cmd/gom -run TestIDE -v`: pass
  - use位置の hover / peek-def
  - sibling helper定義位置の hover
  - file外位置の error

最終確認: `gofmt -l .` は空、`go vet ./...` / `go test ./...` / `sh scripts/check-sumtype.sh` / `sh scripts/check-staticcheck.sh` / `git diff --check` はpass。
