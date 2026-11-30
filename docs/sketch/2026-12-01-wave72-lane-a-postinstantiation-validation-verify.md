# wave72 lane A post-instantiation nilable payload validation 検証

## 結論

post-instantiationでも同じ `Option` 情報落ちを再現できた。ただし instantiation後の型だけを見る一律validationは intentional bare payloadを false positiveにするため採用しない。conversion boundaryで `Option` payload provenanceと generic type parameterの結果露出を組み合わせて拒否する設計を採用した。実装は follow-up TODO。

## probe

`testdata/goiface/funcops.go` に型引数を先に束縛できる helperを追加した。

```go
func ProtectAfter[T any](x T, fn func() (T, error)) (T, error) { return fn() }
```

次の probeでは第一引数 `errors.New "x"` が先に `T=GoError` を束縛し、その後の callbackだけが `Option GoError` payloadを持つ。

```gom
package ex

import go "errors"
import go "github.com/podhmo/gom/testdata/goiface"

fn cb_opt () -> Result (Option GoError) GoError = Ok None

fn after () -> Result GoError GoError =
  goiface.ProtectAfter ((errors.New "x"), (Go.func0 cb_opt))
```

一時fixtureとして `gom check`した結果、現行実装は diagnosticsなく `ok:true` だった。`T` は既に束縛済みなので wave71 lane Aの unbound-meta条件に合わず、E0510が出ない。これが対象の false negativeである。

比較として、2つのcallbackを同じ未束縛type argumentへ同時に流す `ProtectPair` probeでは、両方のconversionが既存E0510を出した。したがって残っている穴は「同じtype argumentがまだ未束縛」ではなく「先に束縛済み」の経路に限定される。

## false positive分析

instantiate後の `T=GoError`だけを見ると、次の intentional caseまで拒否する。

```gom
fn cb_plain () -> Result GoError GoError = Ok (errors.New "x")
```

このcallbackは `Option` payloadを持たず、bare `GoError`のnil不可契約をboundary checkへ委ねている。情報落ちはない。したがって post-instantiation typeだけを根拠にはできない。

一方、callbackが `Option GoError`を持つかどうかは conversion元の Gom-facing resultだけが知っている。raw化後の `Go.FuncN`では両方とも `error`へ潰れるため、provenanceは `checkGoFuncCall`で記録する必要がある。

## 採用設計の境界

- reject: `Option` payloadが generic Go callee type argumentの raw payload位置へ入り、そのtype parameterがcallee結果へ露出する
- allow: intentional bare payload（`Result GoError GoError`）
- allow: concrete `Go.FuncN` conversion。同じconcrete型へ戻せば `Option`写像を復元できる
- allow: Gom generic pass-through。generic Go callee instantiation boundaryを越えない
- allow: type parameterをGo側でconsumeするだけで結果へ戻さない callee。Gom-facing結果で `Option`を期待する経路がない

## 残件

設計の実装は未着手。`checkGoFuncCall`へ `Option` payload位置の provenance記録と、callee signature結果露出の判定を追加するTODOを登録する。type parameterが `T`単体やnested shapeで結果へ露出する場合の一般化は、まずdirect `T` / trailing-error `Result` payloadを対象にした実装後に再評価する。

## checks

probe再現のための一時fixtureは削除済み。repoに残る変更は `ProtectAfter` helperと文書のみ。`gofmt -l .` は空、`git diff --check` はpass。
