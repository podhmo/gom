# DMMF-1: OrderTaking bounded context のクリーン環境サブエージェント実験

- 日付: 2026-11-30
- 状態: 検証済み
- 対象: [experiments/dmmf-order-taking](../../experiments/dmmf-order-taking/)（TODO DMMF-1 の成果物）
- 基準: `devin/1796024281-wave67-closeout` HEAD。wave67 までの改善（型名前置 record literal・`List.traverse_result`・`Result.sequence`・E0301 text・短絡評価・`@extern`/`@method`）込み。**wave の lane ではなく、wave 範囲外の作業として実施**
- 関連: [fit レポート](ja/2026-11-26-dmmf-order-taking-fit.md)、[wave48 lane H 監査](2026-11-27-wave48-lane-h-dmmf-fit-audit.md)、[wave52 lane D](2026-11-27-wave52-lane-d-dmmf-fit-verify.md)、[wave54 lane B](2026-11-27-wave54-lane-b-dmmf-form-verify.md)、[issue #401](https://github.com/podhmo/gom/issues/401)、[PR #415](https://github.com/podhmo/gom/pull/415)
- 方法: issue #401 の GUIDE-DIST-1 実験系列に倣い、repo 外のクリーン環境に gom バイナリ + gomlib（`rt/` + `stdlib/` + `go.mod` を抜き出したローカルモジュールへの `replace`）だけを供給したサブエージェントを 3 アームで並行実行。タスク（`/tmp/gom-dmmf-exp/task.md`）は 9 摩擦を自然に踏むよう**機能要求として**書き、`.gomi` / `@extern` / `@method` / 型名前置 literal 等の機構名は伏せて各アームに発見させた。NOTES.md に診断・デッドエンド・起動回数をジャーナルさせた

## 目的と範囲

fit レポートは紙面 + 小さい probe で「書ける/代替/不足」を判定済みだが、OrderTaking 相当の bounded context を `.gomi` 非公開・modifier・JSON DTO・panic capture adapter まで含む**まとまった形**で書いた記録がなかった。本実験はそれを実作業で確かめ、9 点の摩擦がどこまで残るかを再採点する。compiler・言語機能の新規実装は行っていない。

## アーム構成と結果

| アーム | ドキュメント供給 | gom 起動 | 結果 |
| --- | --- | --- | --- |
| A | なし（バイナリ + gomlib 依存のみ） | ~38（build/check ~21、discovery ~10、misc ~7） | 全 7 要求達成、Go test 7 件 pass |
| B | gom-agent-guide | ~26 | 全 7 要求達成、本番コードの blocking diagnostic は 1 件のみ |
| C | gom-agent-guide + idiomatic-gom | 27（check 11・build 7・info 5・fmt 2 他） | 全 7 要求達成、`--strict`/`vet`/`fmt` クリーン |

3 アームとも `domain`/`workflow`/`api` の 3 gom パッケージ + 手書き Go adapter に収束し、`go test ./...` が緑。**arm-C の実装を `experiments/dmmf-order-taking/` として repo に移管**した（最も idiomatic: `@method` による `(T, error)` Go 入口、`@extern` panic adapter、`Failure` record の `error` 実装）。arm-A は無スキルながら sealed interface 巻きで scalar value type の Go 側気密化まで編み出した最も踏み込んだ成果。

### アーム別の発見経路

- **A（無スキル）**: `gom -h` → `gom list` → `gom explain` 全コード通読（「spec の表面」として機能）→ gomlib stdlib ソース 3 ファイル読破で構文・ADT 生成 shape・`@extern` impl.go パターンを習得。`.gomi` は E0601 → `gom info -o -` で発見
- **B（guide）**: SKILL.md tour + mistakes + `interface-files.md` + `go-interop.md` + `language-fundamentals.md` + `project-layout.md` を実使用。`gom explain`/`test`/`run`/`fix` 不使用
- **C（+idiomatic）**: 上記に加え `go-boundary.md` の tool ladder が panic adapter の `@extern` 選択を直接導いた（B の record-wrap workaround と別解）

## 9 摩擦の実作業後分類

| 元の摩擦 | 現状 | 分類 |
| --- | --- | --- |
| record literal 推論 | 型名前置 literal + expected-type 推論で B/C は E0407 ゼロ。A は前置構文を発見できず E0407 ×2、**distinct field name への設計変更で回避**（残るのは能力ではなく発見可能性 — 前置構文は `gom explain`/stdlib/`gom -h` のどこからも辿り着けない） | ほぼ解消 / 発見可能性が残 |
| 型名 module 相当 | 変更なし + **E0607 が追撃**: `fn string50` が `type String50` と emitted Go 名で衝突し、`new_*`/`make_*` 命名を全アームが強制された | 残（代替は命名規約のみ） |
| friend visibility | `.gomi` は **gom 層で気密**（A/B が負テスト package で E0201/E0401 を確認）。**Go 側 sealing は不可**: abstract 型の variant struct・`.gomi` 未記載型（`Protected[A]`）も exported emit。arm-A は手書き sealed interface 巻きで scalar を気密化（`type String50 = { s50: values.String50 }` → named type over sealed iface）、sum variant は残存 | gom 層は解消 / Go 層は残 |
| traverse helpers | 全アームが `List.traverse_result` を使用 | 解消 |
| panic capture | **最大の残摩擦（3/3 被弾）**: `Go.func0` の Result-remap が `func() Result[X, NonGoError]` thunk を全て塞ぎ E0510。generic `Protect[T]` 経由も `Go.Func0 ?1` が `Go.Func0 Int` と unify せず dead end。回避: record boxing（B）または `@extern` + `func(struct{})` backing（A・C） | 書けるが adapter が必須、経路は未文書化 |
| JSON tagged union | 手書き変換で 3 解成立（Go `json.Marshaler` / `Go.Map` map-of-tag→payload / `Ptr`+`omitempty` DTO）。共通の罠: 1-field record → defined type で json tag 喪失（spec 記載・guide 未記載） | 残（運用で回避、推奨形は文書化候補） |
| exact decimal | 3 アームが独立に int64 cents へ収束 | 残（代替が定石として機能） |
| constructor 名衝突 | `Validation` case を要求しても 1 箇所で衝突せず誘発せず。実害は E0607 の member-vs-type 衝突軸が主 | 残（今回は未顕在化） |
| zero value bypass | 実在確認: `.gomi` は gom 消費者のみの境界で、`Ptr.new`・`json.Unmarshal`・exported variant struct は検証を迂回。DTO 境界規約か sealed-iface 巻きで対処 | 残（運用で回避） |

## 新たに確認した残課題・発見

- **`Go.funcN` の Result-remap 壁（E0510）**: `func() Result[X, NonGoError]` thunk が適応不能 + `Go.Func0 ?1`（generic func パラメータ内の型変数）が具象 `Go.FuncN` と unify しない + gom lambda が `Go.FuncN` 引数に自動適応しない。panic-capture の定型経路として言語側対応か文書化が要る
- **1-field record → defined type の 2 罠**: (a) `json` tag 喪失（spec §struct-tag 節は記載済み、guide 未記載）(b) interface underlying 上で `@method` が `gom check` 通過 → `go build` 失敗（check-vs-build drift、`@method` 側の前段検査がない）
- **`Unit -> T` は `func(struct{}) T` に emit** — `@extern` backing の署名設計に必須の事実が guide 未記載
- **guide 文書のずれ**: "fn → curried `func(A) func(B) C`" は不正確（top-level fn は flat emit、curry adapter は値使用点でのみ materialize — B/C が独立に指摘）
- **declaration 側の改行規則が未文書化**: `fn` シグネチャは param group 間で改行不可（E0101、arm-C で 54 件。paren 内改行は可）、複数行 record *type* 宣言は `}` 単独行の前に trailing comma が必要（同 8 件）。SKILL.md の Newlines 節は expression のみ記述
- **cross-package variant 参照は `pkg.` 修飾が要る**（A が E0201 で発見）
- **`import go` が `.gomi` 内でも合法**（A が発見。qualified 型をシグネチャに使える）

## 検証

各アームの成果は journal（NOTES.md、~170-210 行）を精査したうえで手元でも再検証した:

```sh
# 各アーム（arm-{a,b,c} 同様）
cd /tmp/gom-dmmf-exp/arm-c/work && go test ./...   # pass
```

repo 移管分（arm-C 実装）:

```sh
go build -o /tmp/gom-dmmf-exp/bin/gom ./cmd/gom
cd experiments/dmmf-order-taking
/tmp/gom-dmmf-exp/bin/gom build domain workflow api   # 0 diagnostics
go test -race ./...                                    # api 4 tests pass
go vet ./... && gofmt -l .                             # clean
go run github.com/alecthomas/go-check-sumtype/cmd/go-check-sumtype@v0.5.0 \
  -default-signifies-exhaustive=false ./...            # clean
/tmp/gom-dmmf-exp/bin/gom fmt -l domain workflow api   # 差分なし
```

## 台帳反映

- TODO: DMMF-1 を `[x]` に更新。guide 記述のずれ修正タスクを追加（implementation-gaps の DMMF-1 節を参照とした）
- implementation-gaps: `Go.funcN` thunk 壁、generic `Go.Func0 ?1` 非推論、`@method` on 1-field record の check-vs-build drift、`.gomi` 未記載型の exported emit、"fn → curried" 記述、declaration 改行規則欠落、型名前置 literal の発見不能の 7 件を登録
- open-questions: 「panic capture の boundary adapter」既存項目へ実験 evidence を追記
- issue #401: セットアップ + 各アーム結果 + 総括スコアカードをコメント記録
- 成果物: `experiments/dmmf-order-taking/`（生成 `.go` 含む、PR #415）

## 次への入力

wave の lane として扱えるもの（需要があれば）:

1. **`Go.funcN` thunk 適応の言語側対応**: `func() Result[X, NonGoError]` をそのまま Result 値として `func() R` に写す逃げ道を `Go.funcN` に持たせるか、`func(struct{})` 前提の `@extern` 定型を toolchain が支援するか。panic-capture adapter の open question と同根
2. **guide/spec のずれ修正**（TODO 化済み、決まった作業）
3. **`@method` 前段検査**: interface underlying の defined type receiver を `gom check` 段で弾くか（E0420 系の拡張）。design 軽めの candidate
4. **emitted name の Go 側 sealing**: `.gomi` abstract 型の variant struct / 未記載型の unexported emit は spec の publish 面と ABI decision に関わるため設計重め。arm-A の sealed-iface 巻きが暫定の user-side workaround
5. **型名前置 literal の toolchain 発見可能性**: `gom explain` か init template で露出させる小さい改善

## 結論

DMMF OrderTaking は**実作業で end-to-end 書ける** — 無スキルを含む全アームが panic capture・Go-facing `(T, error)` API 込みの bounded context を完走させた。残る摩擦はドメインモデリング面ではなく **Go 側境界**（emitted name sealing、`Go.funcN` thunk 適応）に集中しており、fit レポートの「言語機能の根本的な穴ではなく面の不足」という評価を実作業でも裏付けた。スキル供給はコストを ~38 → ~26/27 起動に削り、idiomatic-gom は panic-adapter の設計分岐で実効があった。
