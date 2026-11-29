# wave64 lane A 検証: `@extern` backing type witness

## 結果

non-embed の `@extern fn` / `@extern let` に対して、宣言型の Go 表現で backing を参照する未使用 witness を generated `.go` の main half へ emit するようにした。これにより、どこからも参照されない backing でも missing backing と signature drift が `go build` / `go test` の compile error になる。

- monomorphic declaration: package-level の blank variable witness
- polymorphic declaration: generated generic function 内の blank variable witness
- `//gom:embed` を持つ `@extern let`: compiler が backing 自体を生成するため witness を出さない
- `gom check` は handwritten Go を parse/typecheck しない。意味論的な検査境界は引き続き Go compiler

## 確認した case

| case | 確認 |
| --- | --- |
| unused backing missing | `TestExternBackingWitness/missing unused backing` — `undefined: unused` / `undefined: version` が `.gom` 位置に mapping されて `gom test` が失敗 |
| correct backing | `TestExternBackingWitness/correct backing` — monomorphic backing と polymorphic backing `choose[A]` で pass |
| signature drift | `TestExternBackingWitness/signature drift` — parameter/result ではなく backing 側の型ずれが `cannot use ...` として `.gom` 位置に mapping される |
| generic backing | `choose` の CLI 検証に加え、stdlib の `Map` / `Filter` / `TraverseResult` / `SortBy` などを generated witness つきで再生成して compile/test |
| Unit パラメータ | `testdata/golden/extern_fn/a.golden.go` — `no_args` は `func(struct{}) int64` の witness |
| arity split / ≥2-arrow parameter | `testdata/golden/extern_witness.golden.go` — `fast_map` / `pick` の function parameter は flat repr で witness される |
| emit-name collision suffix | 同上 — Gom 側の `fastMap` 生成関数と衝突した backing は `fastMap1` を witness する |
| `//gom:embed` 除外 | `testdata/golden/extern_embed.golden.go` — embed の `hello` には witness を出さず、non-embed の `token` には出す |

## 実装上の注意

- lower は `@extern fn` でも canonical signature・declared arity・type parameters を Core へ残し、body だけを持たない。`core.Validate` は extern signature-only declaration を別 shape で検査する
- body を前提に走る lowering pass（`scopeDefer`、init-cycle dependency walker）は signature-only extern の nil body を skip する
- extern fn parameter は generated body の binder ではないので、implementation file の命名予約には入れない
- witness の backing 参照は emit-name collision suffix を含む `symName` を使う
- generated output が変わるため `genVersion` を 5 へ上げ、build cache を invalidation する

## 検証

- `go test ./internal/build -run 'TestGolden/extern_witness' -count=1` — 実装前は witness 欠落で red、実装後 pass
- `go test ./cmd/gom -run TestExternBackingWitness -count=1` — pass
- `go run ./cmd/gom test stdlib/list/list.gom` — pass（generated witness つき `list.go` / `list_test.go` を再生成）
- `go run ./cmd/gom test stdlib/cmp/cmp.gom` — pass
- `go run ./cmd/gom build stdlib/str/str.gom` — pass
- `go test ./...` — pass

残件なし。
