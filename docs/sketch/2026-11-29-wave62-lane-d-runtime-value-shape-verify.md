# wave62 lane D: runtime value shape 検証

- 日付: 2026-11-29
- 状態: 検証記録（規範ではない）
- lane scope: 値表示・整数幅・float32 丸め・structural equality を rt の公開実装へ寄せる。表示/equality の意味変更なし

## 変更

- `rt/shape.go` を追加
  - representation-independent な `rt.Shape` / `rt.ShapeKind` / `rt.ShapeField`
  - `rt.ShowShape` / `rt.DisplayShape` / `rt.WriteShapeOperand` に comparison display、root splice、operand 括弧の layout を集約
  - `rt.EqualShape` に structural equality を集約
  - `rt.FormatBool` / `rt.FormatInt` / `rt.FormatFloat` / `rt.WrapInt` / `rt.RoundFloat32` / `rt.RoundFloat` を公開
- compiled runtime renderer
  - `rt.ShowRuntime` は reflection 値を `rt.Shape` へ変換し、描画は `rt.ShowShape` に委譲
  - show metadata、tuple/list/builtin Option/Result、defined representation、opaque Go value の discovery だけを rt/show.go に残し、delimiter や括弧の実装を削除
  - slice-backed defined record は metadata lookup を bypass して representation を list shape へ変換する
- evaluator oracle
  - `eval.Value.String` と root `display` は eval.Value を `rt.Shape` へ変換して rt renderer を使う
  - `eval.Equal` は `rt.EqualShape` を使う
  - integer narrowing / float32 rounding / unsigned 表示は rt helper へ委譲
  - typed display は static type の substitution と括弧判定だけを eval に残し、record/tuple/list/variant の delimiter 出力は `rt.Shape` 経由に変更

## 確認

- `go test ./rt` — pass
- `go test ./internal/eval` — pass
- `go test ./internal/build` — pass。compiled/eval compare harness、splice runtime renderer、width oracle、equality oracle の既存回帰を通過
- `go test ./cmd/gom` — pass
- `rt/shape_test.go` で record/variant/list の operand layout、root/nested scalar、constructor identity、width metadata、int wrap、float32 rounding/formatting を固定

## 意味論の境界

- ユーザーから見える表示・equality の意味は変えていない。generated equality の `EqNative` / `EqError` / `EqRuntime` / per-type `gomEq` plan 境界も変更していない
- `rt.Equal` は generated-code fallback recipe のまま。`rt.EqualShape` は evaluator oracle と representation-independent structural view の共通実装で、`rt.Equal` の DeepEqual 近似を置き換えるものではない
- typed display の static type instantiation/substitution は rt の runtime representation だけでは復元できないため eval に残る。lane で rt へ寄せたのは display layout、scalar format、width rounding、structural equality 本体である
- eval の host opaque equality は従来どおり reflect.DeepEqual の best-effort。nominal type identity は `OpaqueTypeKey` で保持する

## review follow-up

- nested list の depth counting を wave62 前の renderer と揃えた。slice 自身と要素 recursion の両方で depth を進めるため、空 list を 32 回包むと末端へ届き、33 回で `<cycle>` guard へ到達する regression test を追加
- `Shape.FuncIdentity` は pointer-like comparable token 前提だが、`EqualShape` は non-comparable token や interface field 経由で comparison panic になる token を渡されても false へ落とす
- `go test ./rt ./internal/eval -count=1` と `go test ./...` — pass

## lazy rendering follow-up

- reflection list/array は lazy sequence view へ変更し、`Shape.ElemCount` / `Shape.Elem` 経由で renderer が順に要素を要求する。composite child だけを必要時に変換し、scalar child は parent sequence の borrowed scratch slot を使う
- `ShowShape` / `WriteShapeOperand` は 1 つの `strings.Builder` へ直接書く。区切りと括弧の共通 layout は rt renderer に残る
- generic type-erased display で 1024 件の integer list を描画する `BenchmarkShowRuntimeIntList` を追加。`go test ./rt -run '^$' -bench BenchmarkShowRuntimeIntList -benchmem -count=1` で lazy は `33550 ns/op`, `18560 B/op`, `17 allocs/op`、eager view は `117257 ns/op`, `322586 B/op`, `1039 allocs/op`。変更前の production renderer は同条件で `259055 ns/op`, `342018 B/op`, `4013 allocs/op` だった
- `go test ./rt ./internal/eval -count=1` — pass

## 残件

- lazy element は borrow view であり、同じ parent の次の `Elem` call 前に consume する必要がある。rt の runtime display/equality はこの契約で使い、長期保持用の snapshot API は別途必要になったときに設計する
- runtime reflection は type erasure 後の Char を復元しない。従来どおり runtime fallback 内では rune/Int32 の数値表示
- deep nesting の `<cycle>` は深度制限の防御表示で、ユーザーレベルの表示仕様にはしない
- typed display の括弧判定は静的型依存なので eval が決める。rt は `Shape.OperandParen` override を受けて layout だけを統一する
