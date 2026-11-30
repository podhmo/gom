# wave70 lane A: `.gomi` type export visibility の検証

- 日付: 2026-11-30
- lane: A（`.gomi` 未記載型を generated Go でも package-private に emit する）
- prompts: [2026-11-30-wave70-prompts.md](2026-11-30-wave70-prompts.md)
- decision: [gomi type export visibility](../decisions/2026-11-30-gomi-type-export-visibility.md)

## 実施

- type declaration に `.gomi` 由来の `Exported` / `Abstract` bit を持たせ、lower から Core IR、package unit scope、codegen まで通した。`UnitScope.Decls` は type symbol も運び、`UnitScope.Sums` は variant name ではなく constructor symbol を運ぶ
- `.gomi` に書かれた型は従来どおり exported spelling、未記載型は exported spelling の先頭を lowercase にした package-private spellingで emit する。`package main` は interface surface を持たないので型は private emission になる
- transparent public sum の variant struct は exported、abstract public sum と unlisted sum の variant struct は package-privateにした。variant の基本形は最終的な owner type emission を prefix にする
- 公開型・公開 transparent variant は従来どおり verbatim で衝突すれば E0608。非公開型・非公開 variant は private declaration と同じ suffix 規則に乗せ、追い出しを W0602 で報告する。型は参照名を安定させるため値より先に確定する
- type reference は `types.Con` に symbol がないため、unit 内の Gom type name → 最終 emitted Go name の写像を codegen が持ち、宣言・型注釈・conversion・type switch・show/eq 生成で同じ名前を使う。constructor node は symbol を持つので variant symbol → 最終 emitted Go name を使う
- `.gomi` の abstract type 判定 hook (`AbstractTypes`) を build options、CLI、spec/golden harness、stdlib freshness test、fuzz harnessへ配線した。fixture harnessは suite-relative input path と実 filesystem 上の `.gomi` の位置を対応づける
- iface conformance の emitted-name collision model を更新し、unlisted type が exported interface member の名前を奪う扱いにならないようにした
- private type が Go の単一 namespace で binder と衝突しうるため、生成 equality comparator の固定仮引数 `a, b` が `type a` / `type b` を隠す問題を seed fuzz 出力から修正した。comparator operand は package-scope の型名を避ける
- golden fixture `type_visibility` を追加し、public record、unlisted record、transparent public sum、abstract public sum、unlisted sum、 sibling file からの private variant reference を固定した
- spec fixtureを整理した。public type/variant collision は `.gomi` を持つ directory caseで E0608、package main の implementation-only collisionは W0602。同名 value と private type の衝突で警告が増える既存 case も期待更新した
- `gom info` round-trip を CLI testで確認した。初回 draft が型を公開面へ出す場合は exported emission が保たれ、`//gom:private type` は private emission、`//gom:abstract` sum は type本体 exported / variant private emission になる
- `gom-agent-guide` の `.gomi` visibility 記述を実装済み contract に更新し、spec §5/§7 と design §4.10 の collision rule を更新した
- `experiments/dmmf-order-taking` の committed generated artifact を regenerate し、abstract sum variant が private emission になったことを反映した

## 検証

```sh
go test ./internal/build -run 'TestGolden/type_visibility' -count=1
go test ./internal/build -run 'TestSpec/(E0608_type_name_dup|E0608_variant_struct_dup|W0602_private_type_name_collision|W0602_private_variant_collision|ok_go_conv_defined_type|ok_type_alias)$' -count=1
go test ./cmd/gom -run 'TestInfo(DraftWritesGomi|CarriesAbstractDirective|CarriesPrivateClaims)$' -count=1
go test ./internal/stdlib -count=1
go test ./...
gofmt -l .
go vet ./...
sh scripts/check-sumtype.sh
sh scripts/check-staticcheck.sh
```

すべて pass（`gofmt -l .` は空）。`experiments/` 以下の nested module でも `go test ./...` を確認した。

## 残件

- package main の型は interface surface がないためすべて private emission になる。これは決定の帰結だが、golden diff が大きいため review では visibility fixture と既存 golden の mechanical rename を分けて読むのがよい
- private type/variant collision の victim は公開型と違って error ではなく suffix + W0602 になる。型を値より先に確定する順序は既存の「type names claim first」規則を維持した implementation choice として spec/design に記録した
- abstract record / one-field defined type の underlying representation は Go type declaration 上は見える。今回の scope は type/variant identifier visibility であり、representation hiding の deeper enforce は対象外
