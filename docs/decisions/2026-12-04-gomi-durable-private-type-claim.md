# `//gom:private type T` をdurable private-name claimとして扱う

- 状態: 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave86-lane-b-durable-private-type-verify.md)）
- 日付: 2026-12-04

## Problem

`.gomi` の `//gom:private <declaration>` は、implementation-only memberを公開面へ出さないためのregeneration seedである。しかしexact declaration比較なので、internal typeを隠すには `//gom:private type ParserState = { ... }` のような長い宣言を書く必要があり、本体shapeを変えるたびに公開面へ戻ってdiffとreview負荷が出ていた。

このdirectiveはcompile時visibilityではなく `gom info` regenerationのseedなので、記述形式の改善は `internal/iface` に局所化できる。wave85 lane Fでは、wildcard/grouped claimは安全性を下げる一方、authorが書いた短いtype名claimなら負荷を大きく減らせると整理した。

## Decision

`//gom:private type T` はauthor-writtenなdurable private-name claimとする。同名の実装型があれば、canonical declarationが変わっていなくても、本体shapeや型パラメータ数が変わっても、再生成draftの公開面へ出さずclaimを引き継ぐ。

従来のcanonical declarationを持つexact private claimは変更しない。新規lowercase `fn` / 単一名`let`へ `gom info` が自動生成するexact claimも変更しない。`fn` / `let` のname-only形はinterface declarationとして成立せずdirective専用parserが要るため、このdecisionでは導入しない。

explicit public declarationと同名のprivate claimが矛盾する場合は、従来どおり公開宣言を優先し、private claimは再生成で落とす。実装型そのものが消えた場合もcarry対象がないためclaimは残さない。durableなのは宣言shapeの変化に対してであり、削除後の永続化ではない。

## 採らなかった案

### wildcard/grouped private claim

不採用。行数は減るが、境界が曖昧になり意図せず公開API候補を飲み込む。wave86 promptsでも明示的に見送られた。

### private defaultを変えて全新規memberをclaimなしで隠す

不採用。初めて公開するmemberを `.gomi` へ足し忘れやすく、既存のAPI stability方針を弱める。

### abstract typeで代替する

不採用。`type T` の公開はtype名自体をpublic APIへ出す。implementation-only typeを隠す用途とは意味が違う。

### `fn` / `let` のname-only形も同時に導入する

不採用。interface declarationとして成立しないためdirective専用parserと命名規則が要る。まずtype claimの効果を見て別decisionへ分ける。

## 影響

internal typeを隠す `.gomi` 記述は `//gom:private type T` の1行で済む。実装型のrecord fieldやvariant、型パラメータ数を変えても公開面へ戻らないため、goast規模のregeneration diffで公開APIとhidden implementation seedが読み分けやすくなる。

compile時のvisibilityや `.gomi` conformanceの意味は変わらない。memberが公開されるかは従来どおり `.gomi` の公開宣言の有無が決める。

## Verification

wave86 lane Bとして、red fixture先行でexact比較により公開面へ戻ることを確認し、record→sum、record→parameterized recordのshape変化でもclaimが残ることを `cmd/gom` testsで確認した。詳細は [検証レポート](../sketch/2026-12-04-wave86-lane-b-durable-private-type-verify.md)。
