# anonymous record type は名前的型システムと合わないため拒否する

- 状態: 採用（現行実装の決定を文書化）
- 日付: 2026-12-31

## Context

Gom の型は nominal である。record literal は文脈推論または型名前置によって named record typeへ帰属し、フィールド集合だけの structural record typeは持たない。

一方 grammar は型位置の `{ x: Int }` を構文上は受理し、`docs/problems/2026-11-01-record-type-syntax.md` も inline record type の可否を未解決としていた。実装はすでに `fn f (p: { x: Int }) -> Int` を `anonymous record types are not supported: declare a named record type` として拒否していたが、その決定が spec と decisions に反映されていなかった。

## Decision

anonymous / inline record type は言語に入れない。型位置の `{ x: T, ... }` は構文上は専用診断のために受理するが、check は E0401 で拒否する。record typeは `type Point = { x: Int }` のように `type` declarationで名前を付ける。

## Consequences

- record literalの型付け規則は変わらない。literal が structural typeを作るわけではなく、named record typeへの帰属だけが意味を持つ。
- 型注釈、関数パラメータ、戻り値、alias bodyなど、あらゆる型位置でanonymous record typeは拒否される。
- 将来 structural record typeを入れる場合は、このdecisionを明示的にsupersedeする。
