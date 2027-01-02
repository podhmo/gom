# impact analysis prototypeはread-onlyな`gom.impact.v1` reportを出す

- 状態: 採用（wave125 lane C prototype、[検証](../sketch/2027-01-02-wave125-lane-c-impact-analysis-verify.md)）
- 日付: 2027-01-02

## 文脈

positive-only `.gomi`では、公開memberを消すhideや透明型をbare typeへ変えるabstract化は小さなdiffに見える。一方、consumer側ではdirect member use、constructor use、record representation use、interface satisfactionが壊れうる。wave124 lane C auditは、`gom surface diff`がimpact oracleにならない一方、`.gomi` loaderへhypothetical bytesを渡すoverlay hookがあればworkspace限定のread-only prototypeを作れると示した。

wave125 lane Cのscopeは初回prototypeである。`--hide` / `--abstract`のmutation DSL、workspace scan、module proxy外部consumer、handwritten Go consumer、runtime behavior、interface satisfaction lossの完全分類は入れない。

## 決定

repo-internal tool `internal/tool/impactaudit`としてread-only prototypeを採用する。`gom`の公開subcommandにはしない。command surfaceを`gom impact` / `gom api simulate`などへ進めるかは、prototype reportの usefulnessを見て別decisionで決める。

入力は次である。

```text
impactaudit -target IMPORTPATH -target-dir DIR -hypothetical FILE consumer FILE|DIR [...]
```

- `-target`: 差し替えるGom packageのcanonical import path
- `-target-dir`: baseline `.gomi`を持つtarget package directory。prototypeではmodule-local resolutionを明示するため必須とする
- `-hypothetical`: 利用者またはtoolingが編集済みの仮`.gomi`
- consumer `FILE|DIR`: 調査対象。Gomのcompile unitはpackage directoryなので、`FILE`を指定した場合もtype-check自体はそのfileを含むdirectoryのdirect `.gom`集合をpackage unitとして行い、report対象は指定FILEに限る。`DIR`はdirect `.gom`集合をcompileしreport対象にもする。これはworkspace scanではなく、明示inputが指すpackage unitへの展開である

`gomimport.Config`へ`OverlayGomi` hookを追加する。hookはimport pathごとにdisk上の`.gomi` bytesではなくreplacement path / bytesを返せる。通常compileではnilであり、impact prototypeだけがtarget import pathへhypothetical bytesを返す。baseline compileとhypothetical compileはそれぞれ新しいloaderで行い、persistent build cacheは使わない。

reportはdeterministic JSON `gom.impact.v1`とする。主要fieldは次である。

- `target`: canonical import path、target dir、baseline interface path
- `hypothetical`: hypothetical pathと`valid` / `invalid`
- `scope`: explicit inputs、観測したconsumer package、`external_consumers: unknown`
- `summary`: consumer package数、`baseline_failed`、`affected`、`unchanged`、`unchecked`
- `interface_diagnostics`: mutated interface自体の診断
- `findings`: consumerで新規または悪化した診断、classification、confidence

mutated interfaceがinvalidならconsumer impactへ混ぜず、`unchecked`へ数える。baselineですでにerrorのconsumerは`baseline_failed`へ数える。`unchanged`はsafeの意味ではなく、「観測scope内で新しいtype errorがなかった」ことだけを意味する。reportの`limitations`にもこの解釈と外部consumer / handwritten Go / runtime behavior / interface satisfactionの限界を常に書く。

consumer diagnostic比較はseverity、code、message、span、structured dataを含む multiset差分とする。同じ診断が増えた場合やwarningからerrorへ悪化した場合もfindingへ残す。structured dataが変わった診断は同一視しない（保守側）。

E0201の`data.in`はcanonical import pathではなくconsumer file内のbinding名である。classificationではconsumer fileごとのimport binding表を`syntax` ASTから作り、binding名をtarget import pathへ解決する。解決できない場合はhigh confidenceにせず`unclassified`へ落とす。分類は次の限定版とする。

| classification | 条件 | confidence |
| --- | --- | --- |
| `direct-member-use` | E0201の`data.name`がbaseline interfaceのpublic type / fn / letで、`data.in`がtarget import pathへ解決できる | high |
| `constructor-use` | E0201の`data.name`がbaseline transparent sumのconstructorで、`data.in`がtarget import pathへ解決できる | high |
| `representation-use` | E0401の`data.type` / `data.actual` / `data.expected`がtarget typeのcanonical nameと一致する | medium |
| `unclassified` | 上記に当てはまらない新規・悪化診断 | unknown |

interface satisfaction loss、higher-order経由、alias / generic展開でtarget type名が出ないcaseは`unclassified`にする。`unclassified`を0扱いしてはいけない。

## 却下案

- **mutation DSLを初版に入れる**: `hide` / `abstract`のrewriteはpositive-only `.gomi`のdecl依存処理が必要で、impact simulation本体より別の失敗面を持つ。編集済みfile入力に限定する
- **workspace scanを初版に入れる**: reverse dependency graph、multi-module、go.work、vendor、test-only consumerのcontractが未決。explicit consumerだけに限定する
- **`gom surface diff`をimpact oracleにする**: 公開面差分は出るが、consumer内のどの式が型errorになるかは分からない。surface inventoryは候補列挙やmetadataには使える
- **初版から`gom`公開subcommandにする**: command名、target解決、scan root、human output、安定schemaの責務が未決。repo-internal toolでevidenceを取ってから決める
- **`-gcflags`やgenerated Go compileまでimpactに含める**: handwritten Go consumerやruntime behaviorはscope外。初版はGom typecheckerの差分に限定する

## 影響

- `gomimport.Config`は`OverlayGomi`を持つ。通常compileの行動は変わらない
- `internal/tool/impactaudit`はrepo-internal prototypeとして使える。CI gateにはしない
- reportの`external_consumers`は常に`unknown`であり、外部consumerの非破壊性を主張しない
- consumer `FILE`はpackage unitへ広がるため、reportの`scope.inputs`は指定input、`scope.packages`は実際にcompileしたpackageを示す

## 後段の論点

- target dir / import pathの推論と外部module targetのresolution UX
- workspace scanとreverse dependency pruning
- mutation候補列挙への`gom surface`利用
- interface satisfaction lossを高確度分類するためのstructured diagnostic拡張
- report schemaを公開安定化するか、experimental versionを進めるか
