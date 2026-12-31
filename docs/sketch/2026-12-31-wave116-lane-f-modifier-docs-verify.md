# wave116 lane F検証 — modifier関連specと文書driftを一括で揃える

- 日付: 2026-12-31
- lane: [wave116 prompts](2026-12-30-wave116-prompts.md) F
- 状態: 検証メモ（規範ではない）

## 問い

modifier / directive / record type / panic policyについて、実装または既存decisionがすでに決めている契約を spec・grammar・eval doc・problem へ反映できるか。新たな意味拡張は行わない。

## 反映した内容

- `@extern let`: spec §1.1の「`let`不可」を修正し、`@extern`は`fn` / `let`へ付与できる現行仕様へ揃えた。`@extern let`の契約は§8.10へ委ね、non-embed declarationだけがbacking witnessを持つ説明にした。
- `@tailrec`: 第一級値利用の禁止を marked function自身のbody内へ限定し、body外利用はconstant-stack証明の対象外と明記した。
- directive index: `//gom:noescape` / `//gom:result-notaint`の`<index>`を、source orderでflattenした0始まりpositional parameter indexと明記した。`@method`ではreceiverがindex 0、最初の通常パラメータがindex 1である。
- attribute cardinality: 1 declarationにつき最大1個であることをspec §1.2へ明記した。attribute合成の拡張は入れていない。
- panic install timing: `Panic.install`はいかなる`go` / `Task.spawn`の開始より前に完了しなければならず、開始済みgoroutineへ遡及しないことをspec §10へ明記した。
- anonymous record type: 現行実装の拒否を [decision](../decisions/2026-12-31-anonymous-record-types-rejected.md) として記録し、spec §3 / §3.2と [record type problem](../problems/2026-11-01-record-type-syntax.md) をnamed record必須へ揃えた。
- grammar / eval doc: record type syntaxを「spec never defines」とする古いPROVISIONAL注記を除去し、inline record typeはcheckがE0401で拒否するため構文上だけ受理する説明へ変えた。spec節参照も現行へ修正した。`internal/eval/doc.go`は、labeled parameter orderが`types.Equal`のtype identityに含まれる現行契約へ揃えた。

## generic method指摘の判定

監査は「Go methodはmethod自身のtype parameterを持てない」としていたが、この前提はGo 1.27では成立しない。`go version`は`go1.27.1`で、`$(go env GOROOT)/doc/go_spec.html`の`MethodDecl`は`MethodName [ TypeParameters ] Signature`を持つ。実際に`testdata/goiface/genericnamed.go`の`func (e Element) Label[V StringValue](v V) Element`は`go test ./testdata/goiface`でcompileできる。したがってspecのgeneric method表現は現行toolchainに対して正しく、変更しなかった。implementation-gapsの項目は「監査前提のずれ」として閉じた。

## 検証

- `go generate ./internal/tool/decisionsdoc`
- `go test ./internal/gomgen -run TestParseDocsGrammar -count=1`
- `gofmt -l .`（出力なし）
- `go vet ./...`
- `go test ./...`

## 残件・scope外

- `@method` resultの`Int` / `Uint` narrowing意味論、temporary pointer receiver semantics、`//gom:abstract` retire、attribute合成拡張はlane Fのscope外として変更していない。
- 連続する2個目のattributeやdirective typoの診断性改善はlane G側の実装課題のままである。
