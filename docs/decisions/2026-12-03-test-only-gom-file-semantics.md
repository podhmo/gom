# `_test.gom` は file-level test-only source とし、compiler-internal test half は `__internal_test.go` とする

- 状態: 採用・実装済み（wave80 lane A review 修正、検証: [sketch](../sketch/2026-12-03-wave80-lane-a-test-gom-verify.md)）
- 日付: 2026-12-03
- Supersedes: [test-only-gom-file-names](2026-12-03-test-only-gom-file-names.md)

## Problem

`_test.gom` を拒否すると、Go の test file に対応する自然な書き場所を失う。production file に `test` declaration と `@test` helper を集約させる制限は、Go の `_test.go` に慣れた利用者の書き味を悪くする。一方で compiler が ordinary `.gom` の test half を `<base>_test.go` に書く限り、user-owned `<base>_test.gom` の自然な出力先と衝突する。

## Decision

base name が `_test` で終わる `.gom` file は **test-only source** とする。file 内のすべての型・constructor・`fn`・`let` は test-only scope に属し、production codeから参照するとE0802とする。file 内の宣言本体とsignatureは `@test` declaration と同じtest contextでresolveするため、同じ `_test.gom` や別の `_test.gom` のtest-only declaration、`@test` helperを参照できる。

`gom build` では `_test.gom` もpackage unitの一部として型検査とパターン検査を行うが、production outputは書かない。`gom test` では file 内のすべての宣言をtest outputへlowerし、自然な `<base>_test.go` に書く。

ordinary file `<base>.gom` 由来のcompiler-internal test halfは `<base>__internal_test.go` に書く。これにより `<base>_test.gom` が自然な `<base>_test.go` を所有できる。base nameが `__internal_test` で終わる `.gom` はcompiler-owned outputと衝突するため、引き続きE0005で拒否する。`.gomi` surfaceとdraftには `_test.gom` の宣言を含めない。

## Alternatives

- **`_test.gom` を拒否する**（superseded decision）: compiler modelは小さいが、Goと同じtest-only sourceの書き場所を狭め、file name conditionalを使いたい需要をdeclarative attributeへ押し込む。
- **compiler-internal test halfも `_test.go` のままにする**: user-owned `x_test.gom` と出力所有が衝突する。
- **`internally` をinfixにする**: 意味は通るが、Go/compiler内部 artifact のinfixとしては `internal` の方が自然である。

## Consequences

- `Symbol.TestOnly` / resolverの `inTest` をfile-level test-only sourceへ再利用する
- `gom test` のordinary-file test output名が `<base>_test.go` から `<base>__internal_test.go` へ変わる
- legacy generated `<base>_test.go` は、対応する `<base>_test.gom` が存在しない場合に限り、generated marker付きなら削除する
- E0005の意味は「`_test.gom` 拒否」から「`__internal_test` output namespaceの予約」へ変わる
