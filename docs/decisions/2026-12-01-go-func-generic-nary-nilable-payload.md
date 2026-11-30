# generic N-ary result payload も interface payload の `Option` 落ちを拒否する

- 状態: 採用（prototype 検証済み）
- 日付: 2026-12-01

## 文脈

wave70 lane B では、generic Go callee の `(T,error)` payload `T` が method-bearing interface へ bind される inference を拒否した（[go-func-generic-nilable-payload](2026-12-01-go-func-generic-nilable-payload.md)）。一方、Go の N-ary result `(T, U, ..., error)` は `Result (T, U, ...) GoError` に畳まれ、payload の各要素でも同じ `Option` 写像落ちが起きうる。

## 決定

同じ拒否を trailing-error result の全 payload 要素へ拡張する。expected `Go.FuncN` の末尾が `error` で、その前の payload 要素のいずれかが未解決の generic Go callee type argument metaであり、produced callback の対応する raw payload要素が method-bearing interfaceなら E0510 とする。

`error` だけを返す shape、末尾 `error` を持たない plain tuple、non-interface payload への inference、Gom generic pass-through、direct concrete adapter は従来どおり許す。

## 理由

payload要素の位置（先頭・中間・末尾直前）によって boundary の情報落ちは変わらない。generic signature は instantiate 後に具象 signature の `Option` 写像を再適用できないため、N-ary でも raw view inference を拒否するほうが wrong success value を黙って作るより安全である。

## 却下した案

- `(T,error)` のみ拒否し N-ary を放置する → `(Option NetError, Int)` や `(Int, Option NetError)` で同じ契約違反が残る
- N-ary の instantiated result を後から tuple 要素ごとに再写像する → generic instantiation が単純な置換でなくなり、wave70 lane B と同じ理由で invariant を崩す

## 検証

[wave71 lane A verification](../sketch/2026-12-01-wave71-lane-a-nary-payload-verify.md)。先頭と第2要素の method-bearing interface payloadが E0510 になり、non-interface payload inference、Gom generic pass-through、direct concrete adapter が通ることを spec fixtureで確認した。
