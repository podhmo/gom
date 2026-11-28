# wave58 lane D: constructor fallback candidate 調査

- 日付: 2026-11-28

## probe

現行コンパイラで次の 2 件は候補なしだった。

```gom
ignore (Option.Som 1)
ignore (Shape.Circl { r = 1.0 })
```

実出力は `Option` has no member `Som`（`namespace: "member"`）と `Shape` has no constructor `Circl`（`namespace: "constructor"`）。どちらも正解は距離 1 の `Some` / `Circle` だが `data.candidates` は付かない。

## resolver 構造

- `Option.Some` は builtin `Option` module member table に `Some` がなくても、same-named builtin `Option` type の constructor table へ fallback して解決される
- `Option.Som` は fallback exact lookup にも失敗し、`undefinedMember` へ進む。現行の候補 source は module member table だけなので constructor typo が見えない
- `Shape.Circl` は module を介さず `selectTypeCtor` に進み、miss は `noSuchCtor` になる。こちらには候補機構がない
- `Go.Map` / `Go.Slice` の operation table miss は constructor fallback という名前で出るが、diagnostic 上は通常の member table であり既に候補対象。今回の論点は真の variant constructor table

## 利用頻度と false positive

`Option` / `Result` は module/type 同名で、qualified constructor は日常構文である。ユーザー定義 sum でも `Shape.Circle` は同じ。typo 事例は頻出すると判断できる。

一方、candidate source を全 type や全 constructor に広げると所有関係が曖昧になる。採用案は実際の resolution path が使う owning type table に限定するため、候補は `T.` の文脈で使える名前だけになる。module table と ctor table の合并でノイズが増える可能性はあるが、上限 3 件と kind filter で抑えられる。ただし同名衝突では module member が constructor fallback を隠す。module memberが参照位置で使えない kind の場合でも、同じ spelling の constructor candidate は出せない — exact resolution が constructor へ進まないためである。

## ownership / shadowing

qualified fallback は resolver が既に `sc.lookupType(mod.Name)` で shadowing 後の type を選び、その `ctorTable(tsym)` で exact lookup している。candidate も同じ tsym/table を使えば、builtin `Option` が local type で隠れているかを別途 ownership metadata で推論する必要はない。

したがって lane D の採用範囲では constructor ownership/shadowing metadata は不要。bare constructor candidate（`Som` → `Some`）は qualifier による文脈がなく、別問題として残す。

## 結論

constructor fallback candidate を採用する。実装は module member miss fallback と direct type-qualified constructor miss の 2 経路に限定し、candidate source を実際の owning type constructor table に一致させる。

詳細は [decision](../decisions/2026-11-28-e0201-ctor-fallback-candidates.md)。
