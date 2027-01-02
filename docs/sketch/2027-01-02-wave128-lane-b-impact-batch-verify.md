# wave128 lane B impact batch simulation検証

- 日付: 2027-01-02
- lane: wave128 lane B
- TODO: `IMPACT-BATCH-SIMULATION-1`
- 入力: [wave128 prompts](2027-01-02-wave128-prompts.md)、[wave127 lane C audit](2027-01-02-wave127-lane-c-impact-mutation-audit.md)、[wave128 lane A検証](2027-01-02-wave128-lane-a-impact-mutation-verify.md)
- 状態: prototype実装済み、検証pass

## 実施内容

`internal/tool/impactaudit`へ`-batch`を追加した。batch modeはbaseline `.gomi` ASTからcandidateをsource orderで列挙し、1候補ずつbaselineへ戻して独立simulationする。`-hypothetical` / `-hide` / `-abstract`との併用はerrorにする。

candidateは`fn` /単一binding `let` / `type`の`hide`に加え、transparent sum / record typeだけの`abstract`である。transparent alias、already abstract type、constructor、record fieldはcandidateにしない。idは`hide:example.com/m/lib.Slug`形式である。

batch reportはexperimental `gom.impact.batch.v1`とし、各resultへmutation metadata、candidate status、`interface_dependents`、consumer summary、nested `gom.impact.v1`を入れる。top-level summaryはcandidate数の集計で、consumer数はnested impact reportを見る。

baseline consumer compileはbatch全体で1回だけ行い、mutated compileだけをcandidateごとに行う。並列化、artifact directory管理、最終公開面の自動選択は入れない。

## red確認

最初のtest追加時点では次のcompile errorでredだった。

```text
undefined: batchReport
undefined: batchCandidateReport
undefined: analyzeBatch
unknown field batch in struct literal of type config
```

実装後は`go test ./internal/tool/impactaudit -count=1`がpassする。redを再現できなかった項目はない。

## controlled fixture結果

temporary module `example.com/m`でtarget `lib`を使い、manual CLI runで`impactaudit -target example.com/m/lib -scan-root "$tmp" -batch`を実行した。consumerは`normalize`だけを使うfixtureで、結果は次だった。

```text
schema = gom.impact.batch.v1
summary = {candidates:8 simulated:8 invalid_interface:2 affected:2 unchanged:4 unobserved:0 errors:0}
statuses = [
  hide CaseStyle: invalid-interface
  abstract CaseStyle: affected
  hide Slug: invalid-interface
  abstract Slug: unchanged
  hide normalize: affected
  hide make_slug: unchanged
  hide slug_text: unchanged
  hide unused: unchanged
]
hide Slug interface_dependents = [make_slug slug_text]
```

unit testでは次を確認した。

- candidate orderはbaseline `.gomi` source orderで、type declarationでは`hide`の次に`abstract`が並ぶ
- hide fnはvalid interfaceでconsumer impactを持ち`affected`になる
- hide typeでsignature dependentがあると`invalid-interface`になり、batch resultのarray形`interface_dependents`とnested invalid `gom.impact.v1`が出る
- abstract recordは`representation-use`、abstract sumは`constructor-use`で`affected`になる
- 使われていないfnのhideは`unchanged`になる
- transparent aliasとalready abstract typeは`abstract` candidateを持たず、単一binding `let`は`hide` candidateになる
- direct consumer 0件ではvalid mutationが`unobserved`になる
- baseline failureだけのconsumerではvalid mutationが`unobserved`になり、nested impactの`baseline_failed`が残る
- `-batch`と`-hypothetical`の併用はerror

## lane内で決めたこと

- batch resultの`interface_dependents`は単一candidate向けのarray形にする。nested `gom.impact.v1`内ではlane Aのmap形も残る
- batch summaryの`affected` / `unchanged` / `unobserved`はconsumer数ではなくcandidate数にする
- type declarationの同一source位置では`hide`を先、`abstract`を後に並べる
- batch全体のtop-level limitationsに、独立candidate Evidenceであってcombined mutationのproofではないことを書く

## repo checks

検証時点の結果は下記のとおり。

- `go test ./internal/tool/impactaudit -count=1`: pass
- `gofmt -l .`: 出力なし
- `git diff --check`: pass
- `go vet ./...`: pass
- `go test ./...`: pass
- `sh scripts/check-sumtype.sh`: pass（既知のcanary出力あり）
- `sh scripts/check-staticcheck.sh`: pass

## 残件・境界

- batch結果は候補選択のEvidenceであり、最終公開面のproofではない。採用候補はrepeatable `-hide` / `-abstract`の同時mutationで再検査する
- 並列化、artifact directory管理、最終公開面の自動選択は入れない
- `gom surface`はcandidate primary sourceではなく、`gom surface diff`はimpact oracleではない
- nested impact reportをself-containedで埋め込むため、大規模workspaceではreport sizeが増える
