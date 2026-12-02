# wave77 lane R1 cyclic function type 検証

- 日付: 2026-12-03
- lane: wave77 R1
- 対象: go/ast visitor の `Option Node -> Option Visitor` 相当、`Go.Any` 除去可能性、cyclic alias rejection

## 調査結果

### Go 側の表現

最小 Go module で確認した。

- `type Visitor func(Option[Node]) Option[Visitor]` は compile できる
- `type Visitor = func(Option[Node]) Option[Visitor]` は `invalid recursive type: Visitor refers to itself`

つまり Go emitted named func type で表現できるが、transparent alias の例外では表現できない。Gom alias も完全展開なので同じ制約を保つのが自然。

### Gom 側の既存表現

次の形を probe した。

```gom
type Node = | N

type Visitor = { visit: Option Node -> Option Visitor }

fn make_inspector (f: Option Node -> Bool) -> Visitor =
  { visit = fn node -> if f node { Some (make_inspector f) } else { None } }

fn next (v: Visitor) (node: Node) -> Option Visitor =
  v.visit (Some node)
```

`gom check` / `gom build` は成功し、generated Go は次の named func type を持つ。

```go
type visitor func(option.Option[node]) option.Option[visitor]
```

construction は `visitor(tmp3)`、field call は underlying func typeへ unwrapして呼ばれる。これは [record-single-field-defined-type](../decisions/2026-11-21-record-single-field-defined-type.md) と spec §3.2 の「関数型のフィールドを通る再帰は合法」を組み合わせた既存機能で、compiler変更なしに `Go.Any` を避けられる。

### 固定した fixture

- `testdata/spec/ok_recursive_fn_record.gom`: 型検査の正例
- `testdata/golden/recursive_fn_record.gom`: generated named func type と unwrap call
- `testdata/spec/E0401_recursive_fn_alias.gom`: `type alias VisitorFn = Option Node -> Option VisitorFn` が cyclic alias のまま拒否される負例

## Decision candidates

1. **採用: 1 フィールド関数 record を canonical spelling とし、compiler change なし**。今回採る
2. 不採用: cyclic type alias の例外。透明 alias の意味を変え、無限展開との境界を新設計する必要がある
3. 不採用（現時点）: 独立した nominal function type declaration / call syntax sugar。`v.visit` の一手間を減らすだけで、goast の需要だけでは言語構文を増やす理由にならない

決定は [recursive-function-type-via-onefield-record](../decisions/2026-12-03-recursive-function-type-via-onefield-record.md) に記録した。

## 残件

compiler には残件なし。goast 側の `VisitorFn` / `inspect` をこの spelling へ置き換える作業は compiler wave ではなく goast 移植側の適用作業。

## checks

- `go test ./internal/build -run 'TestSpec/ok_recursive_fn_record|TestSpec/E0401_recursive_fn_alias|TestGolden/recursive_fn_record' -count=1 -update`
- repo 全体: `gofmt -l .`、`go vet ./...`、`go test ./...`
