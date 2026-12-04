# wave89 lane B: root-level `as` alias narrowing 実装検証

- 日付: 2026-12-05
- lane: B（match narrowingへroot-level `as` aliasを載せる）
- prompts: [2026-12-04-wave89-prompts.md](2026-12-04-wave89-prompts.md)
- 状態: 実装検証記録（規範ではない）

## 実施内容

wave88 lane Cの[decision](../decisions/2026-12-04-match-narrowing-next-target-root-as-alias.md)に従い、same-scrutinee root constructor narrowingへroot-level `as` aliasを載せた。

- root patternが`pat as name`なら、`name`をscrutinee全体のaliasとしてnarrowing domainへ登録する
- inner patternがroot plain variableの`x as y`では、`x`と`y`の両方をaliasとして扱う
- `Add x | Remove x as both`のようにparser上`as`がor全体へ付く形では、`both`だけをroot aliasにする
- or-pattern alternative内の`x`やconstructor payload内の変数はroot aliasにしない
- 適用先は従来どおりE0301のroot columnだけで、E0302・payload narrowing・guard semanticsへは広げない

## red-first

実装前に`testdata/spec/ok_nested_match_root_as_alias.gom`と`testdata/spec/E0301_nested_match_as_payload_boundary.gom`を追加し、期待を空診断に置いて`go test ./internal/build -run 'TestSpec/.*(root_as_alias|as_payload_boundary)' -count=1`を実行した。

- positive fixtureでは`rest as x`、`x as y`相当のinner variable、`Add n | Remove n as both`の3件で従来どおりE0301が出てredを確認した
- boundary fixtureはpayload binderをaliasにしない規則なので、実装後もE0301が残るのが期待である。実装後の実出力が`Add _` / `Remove _`不足だけを示すことを確認し、その内容を期待値へ固定した

## 検証

- `go test ./internal/pattern ./internal/build -count=1`: pass
- `go generate ./internal/tool/decisionsdoc`: pass（decision状態変更に伴うREADME再生成）

wave全体の完了前確認（`gofmt` / `go vet` / `go test ./...` / sumtype / staticcheck）は最終closeout前に再実行する。

## 残件・対象外

- guard条件解析、literal/field path narrowing、複数partial payload合成、interprocedural narrowingはwave88 lane C decisionどおり対象外
- contextual E0302への移行は引き続き別decisionである
