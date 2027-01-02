# wave123 lane C audit — `.gomi` diff noiseの残存評価

- 日付: 2027-01-02
- lane: [wave123 prompts](2027-01-02-wave123-prompts.md) C
- 前提: positive-only regeneration default（wave111 lane A）、private claim migration、wave123 lane Aのlegacy directive retired tombstone drop
- 形態: audit-only。compiler / spec / guide implementationは変更しない

## 結論

open question「`.gomi` diffのpublic/private noise分離」はcloseしてよい。section分離や外部summary toolは現時点では追加しない。positive-only regenerationそのものが分離機構であり、`.gomi`にはpublic contractだけを残し、hidden implementationのreviewは`.gom` / generated `.go`のdiffへ委ねる。

残るdiffの多くはnoiseではなく、consumerへ効くpublic declarationまたはescape/taint / method contract metadataである。legacy directive tombstone dropはone-time migration diffだが、first-partyでは数行程度で、継続的なreview noiseにならない。

## migration差分の分類

positive-only migration commitの`.gomi` diffを`git show --unified=0`で分類した。`other_removed`はclaim行削除に伴うblank separatorであり、public declarationの追加・削除はなかった。

| project / commit | removed private claims | removed import lines | public declaration additions/removals | 評価 |
|---|---:|---:|---:|---|
| podhmo/gom `6bf7a9ad` | 35 | 0 | 0 / 0 | in-repo dogfood migration |
| podhmo/selfish `6c03aa4` | 48 | 8 | 0 / 0 | hidden claim参照にだけ使われていたimportも落ちた |
| podhmo/gom-usecases `ec739cb` | 686 | 1 | 0 / 0 | goparserの大規模claim noiseが支配的だった |
| 合計 | 769 | 9 | 0 / 0 | 継続noiseの主因はprivate claimそのものだった |

この結果はopen questionの観測入力と一致する。大規模な`.gomi` diffのほとんどはpublic/private混在ではなく、positive-onlyで消えるprivate claimと、そのclaim専用importだった。wave123 lane Aでlegacy `abstract` / `private` directiveもretired tombstoneとしてdropするため、同じ種類の行は再生成されない。

## 現在のregeneration差分probe

lane A/Bを含むcompilerで小さいmoduleを作り、prior `.gomi`にはpublic declarationだけを残して検証した。

1. hidden helperを追加・分割しても`gom info`は`outputs: []`で、`.gomi` diffはなかった
2. hidden functionが`time.Time`だけを参照するようにimplementationへ`import go "time"`を追加しても`outputs: []`で、`.gomi` diffはなかった
3. public functionへ`label: String` parameterを追加すると、`.gomi` diffはpublic signatureと`//gom:result-notaint public 0`→`//gom:result-notaint public 0 1`だけだった

3のdirective diffは機械的ではあるがnoiseではない。`result-notaint` indexはconsumer側のescape/taint判定へ効くsemantic metadataであり、public arity変更に追随して当然である。逆に1・2は、private implementationがどれだけ変わっても`.gomi` reviewを汚さないことを示す。

gom repository内のlive artifactでも、`gom info bench examples/module-layout/textkit tutorial/26-packages-tooling/fraction`はexit 0・warnings 0・`outputs: []`で冪等だった。

## noise分類と残存実害

| 分類 | 現在の状態 | 実害判断 |
|---|---|---|
| `//gom:private` claim行 | positive-onlyで生成しない。wave123 lane Aでreader/carryもretire | 解消。再導入しない |
| hidden member専用import | hidden member自体が`.gomi`へ出ないためsteady stateでは発生しない | 解消。migration時だけのone-time cleanup |
| legacy `//gom:abstract` / `//gom:private` tombstone | lane Aでdrop。gom repoのlive artifactは0件。selfish `App`とgom-usecases `ScannerState`に1行ずつ残る | one-time transitional diff。各行1行なのでtooling不要。external projectは次回regenerationで落ちる |
| public declaration / type shape変更 | `.gomi`へ残る | noiseではない。consumer contractの変化なのでreview対象にすべき |
| `result-notaint` / `noescape` / `role-method`などのmetadata | public contractと一緒に残る。arity変更でindexが変わる | 機械的だがsemantic metadata。分離するとconsumerへ効く変更を見落とすためdiffから外さない |
| canonical formatting / compiler version migration | 現行probeとfirst-party migration後には継続証拠なし | toolchain upgrade時のone-time migration diffとして扱う。再発証拠が出るまでtooling不要 |
| hidden implementation変更 | `.gomi`へ出ない | これは欠損ではなく分離の効果。reviewは`.gom` / generated `.go`側で行う |

### 残存する実害

1. `.gomi` diffはnoise-freeに近づいた分だけ高密度になる。public API変更のreview負荷自体は残るが、それはprivate noiseではない。`gom surface diff`などのfacts表示を育てるかは別のconsumer evidenceで判断すべきである。
2. 新しいmemberをpublicへ出すつもりで`.gomi`へ書き忘れた場合、absenceはsilentである。これはdiff noiseではなくvisibility設計の副作用であり、impact analysisやsurface reviewの別論点として扱う。
3. `.gomi`がhidden implementation signatureの索引でなくなったため、private helperの変化は`.gom` / generated `.go`を読む必要がある。positive-onlyではこれを意図的なtrade-offとする。

## 判断

open questionをcloseする。最小toolingとしてsection分離や外部summary toolを追加しない。理由は次のとおりである。

- migration差分の主因だった769件のprivate claimはsource modelから消えた
- hidden-only implementation/import変更は現在のregenerationでdiffを作らない
- 残るdirective行はconsumer-visible metadataであり、public declarationから分離して表示すると意味変更を見落とす
- legacy tombstone dropとtoolchain rendering migrationはone-time diffであり、継続的な表示分離の費用を正当化しない

再検討条件は、positive-only後のsteady stateでpublic API変更を伴わない周期的な`.gomi` diffがfirst-party projectで再観測された場合とする。観測対象はcanonical formatting churn、metadata-only churn、dependency metadata carry churnであり、legacy private/abstract noiseへは戻らない。
