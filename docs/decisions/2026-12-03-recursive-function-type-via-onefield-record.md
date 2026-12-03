# cyclic function type は 1 フィールド関数 record で表し、alias 例外は入れない

- 状態: 採用（compiler change なし）
- 日付: 2026-12-03

## Problem

go/ast の visitor は `Option Node -> Option Visitor` 相当の自己参照的な関数型を必要とする。goast 移植では transparent alias が cyclic と拒否されるため `Go.Any` で受け、`next_visitor` / `inspect` の境界で型安全性を落としていた。compiler に cyclic type alias の例外を入れるべきか、Go emitted named func type で表現できるかが未決だった。

## Findings

Go では defined function type

```go
type Visitor func(Option[Node]) Option[Visitor]
```

は合法だが、transparent alias

```go
type Visitor = func(Option[Node]) Option[Visitor]
```

は `invalid recursive type` になる。Gom の `type alias` は Go alias と同じく完全展開の別名なので、関数 arrow で guarded でも自己参照を展開すると無限になる。cyclic alias rejection に例外を入れると、alias の透明性・型表示・`.gomi` round-trip の意味を変える必要がある。

一方、Gom の 1 フィールド record は既存 decision [record-single-field-defined-type](2026-11-21-record-single-field-defined-type.md) により Go defined type へ emit される。record の関数フィールド経由の再帰は spec §3.2 で合法なので、

```gom
type Visitor = { visit: Option Node -> Option Visitor }
```

は既に受け付けられ、generated Go は上記の named func type になる。construction は `{ visit = f }`、呼び出しは `v.visit x` の形になる。

## Decision

cyclic visitor/callback type は **1 フィールド関数 record を canonical spelling とする**。compiler には cyclic type alias rejection の例外を入れない。`Go.Any` workaround は goast 側でこの spelling へ置き換えればよく、compiler implementation は不要とする。

再帰的な型の扱いは現行規則を維持する: `type` 宣言は nominal constructor identity を持ち、関数型・sum variant・`List` / `Ref` / `Ptr` などの間接表現を通る再帰だけを許す。`type alias` はあくまで透明な略記なので、直接・間接を問わず cycle を許さない。これにより展開は常に有限で、型の identity と Go emission の owner が一致する。

直接 `v x` と呼べる独立した nominal function type declaration や、record field を隠す syntax sugar は採用しない。需要が複数箇所で出た場合は別 lane の ergonomics 論点とする。

## Verification

wave77 lane R1 の probe で `Visitor` の construction・再帰 closure・field call が type check / emit され、generated Go が `type visitor func(option.Option[node]) option.Option[visitor]` になることを確認した。固定 fixture は `testdata/spec/ok_recursive_fn_record.gom`、`testdata/golden/recursive_fn_record.gom`。transparent alias は引き続き E0401 / E0407 で拒否されることを `testdata/spec/E0401_recursive_fn_alias.gom` で固定した。詳細は [検証レポート](../sketch/2026-12-03-wave77-lane-r1-cyclic-fn-verify.md)。
