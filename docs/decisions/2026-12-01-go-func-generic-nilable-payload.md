# generic `Go.FuncN` inference は interface payload の `Option` 落ちを拒否する

- 状態: 採用（prototype 検証済み）
- 日付: 2026-12-01

## 文脈

wave69 lane A で、generic Go callee の type argument は expected `Go.FuncN` parameter の中にあっても produced raw view から推論できるようにした。例えば `ProtectResult[T](func() (T, error)) (T, error)` に `Go.func0` adapter を渡すと、callback の raw result `(T', error)` から `T` を解く。

この規則には境界写像の情報落ちがある。`Result (Option GoError) GoError` の thunk は raw view では `func() (error, error)` なので、`T=GoError` に bind される。ところが generic signature の結果写像は `Result T GoError` のままで、instantiate 後に `(error, error)` の具象写像 `Result (Option GoError) GoError` へは変わらない。nil 成功値が `Ok None` ではなく nil interface を抱えた `Ok` に見えるため、spec §8.4/§8.8 の method-bearing-interface payload の契約を破る。

## 決定

raw view への写像で `Option` 情報が落ちる generic inference は reject する。

具体的には、expected `Go.FuncN` の `(T, error)` payload位置がまだ未解決の generic Go callee type argument meta で、produced callback の対応する raw payload が method-bearing interface（`error`、`net.Error`、`io.Reader`、ユーザー定義 interface など）なら、その meta を bind せず E0510 とする。利用者は interface payload を generic `(T, error)` helper へ直接推論させず、concrete な Go adapter（多くは project-local `@extern` shim）に分ける。

non-interface な payload への generic inference、Gom の generic pass-through（`fn id (f: Go.Func0 a GoError) -> Go.Func0 a GoError = f` など、generic Go callee の instantiated result を介さない値の受け渡し）、および最初から concrete な `Go.FuncN` boundary での `(error, error)` adapter は従来どおり許す。direct adapter では callback 側の declared view が分かるため、`Result (Option GoError) GoError` から `func() (error, error)` への round-trip は変更しない。

## 理由

generic type argument の instantiate は型の置換であって、payloadが interface かどうかで結果 constructor の形を変える仕組みではない。`T=GoError` のときだけ `Result T GoError` を `Result (Option T) GoError` に読み替えると、同じ generic function の型が instantiation の後処理で変わり、型推論・Core IR・lower が前提にする「instantiate 済み型は宣言の置換結果」という契約が崩れる。

reject は表現力を狭めるが、落ちる情報は nil かどうかという意味上の区別なので、wrong success value を黙って作るより安全である。必要な adapter は Go 側に 1 関数書けば concrete signature で表せる。

## 却下した案

- instantiate 後の結果写像を再適用する → `T` が interface のときだけ `Result T GoError` を `Result (Option T) GoError` へ変える必要がある。generic instantiation が単純な置換でなくなり、推論済みの型を後から書き換える経路が checker/lower の invariant を複雑にする
- 現行どおり bind を許す → `(nil, nil)` が `Ok` の裸 nil payload になり、method-bearing-interface payload を `Option` に包む境界契約と矛盾する
- generic `Go.FuncN` inference 全体を拒否する → `Int` など情報落ちのない型まで使えなくなり、wave69 lane A で直した通常ケースを不必要に退行させる

## 検証

[wave70 lane B verification](../sketch/2026-12-01-wave70-lane-b-go-func-generic-nilable-payload-verify.md)。builtin `error` と named method-bearing interface の 2 ケースが E0510 になり、non-interface payload の generic inference、Gom generic pass-through、direct concrete adapter は従来どおり通ることを spec fixture で確認した。
