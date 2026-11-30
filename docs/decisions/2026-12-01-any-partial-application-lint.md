# `any` 引数経由で Go へ渡る関数値の partial application lint

- 状態: 採用
- 日付: 2026-12-01

## 前提: なぜ必要か

wave40の partial application lintは、curried functionを途中適用のまま捨てる事故を止めるために入れた。一方 Go interopでは `fmt.Println` / `fmt.Printf` のような `...any` APIへ関数値を渡す形が普通に現れ、そこには「適用を忘れて渡した」のか「関数値そのものを観察・保持したい」のかの両方がありうる。lint対象を広げるかどうかを決めないままだと、安全側に倒した broad warningが正常なGo boundaryまで noise化するか、逆に `any` 経路だけ lint抜けとして暗黙の例外になる。ここで `any` boundaryの意味を decisionとして固定する必要があった。

## 決定

raw Go `any` 引数へ渡る関数値を一律 warningにはしない。wave40の W0901 は「捨てる面」に限定し、`any` 引数は値を受け渡す面として現行どおり警告しない。

## 理由

probeでは accidental partial applicationと deliberate type inspectionが同じ形で通る。

```gom
fmt.Println (add 1)       // 残り適用を忘れた可能性
fmt.Printf("%T\n", add)   // 型表示のため意図的
```

`any` は型消去された正常な境界であり、関数値も正当な値である。Go側はそれを印字、reflect、type switch、保持、再代入できる。Gom側からは消費方法が見えないため、「読めない形で消費される」と「意図的に関数値として扱う」を区別できない。一律lintは `fmt.Printf("%T")`、reflect/debug、type-erased callback containerを false positiveにする。

## 却下した案

- 全 `any` 引数への関数値流入を warningにする案: 区別不能な正常形を警告する
- `fmt.Println` 等の印字系callee名だけ警告する案: callee allowlistの保守が必要で、同じ事故は他の `...any` APIでも起きる。逆に `%T` のような正当な印字も拾う

## 代わりの境界

意図しない partial applicationを減らしたい場合は、呼び出し側で型を持つ wrapperや concrete adapterを使う。`ignore`、wildcard束縛、match `_`での破棄は既存 W0901が扱う。`any` boundaryそのものの lintは入れない。

## 検証

[wave72 lane C検証](../sketch/2026-12-01-wave72-lane-c-any-partial-lint-verify.md)
