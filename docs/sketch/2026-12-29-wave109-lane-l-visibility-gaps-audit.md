# wave109 lane L audit — visibility implementation gapsの分割

- 日付: 2026-12-29
- lane: [wave109 prompts](2026-12-29-wave109-prompts.md) L
- 対象: implementation-gapsの2件（abstract type説明、`@method` / private claimのGo method surface）をdecision候補またはpositive-only `.gomi`のscopeへ分割する
- 形態: audit-only。implementation/spec/guideは変更しない

## 結論

visibilityの責務は3層に分けるのが正しい。

| 層 | 正となるもの | wave109での扱い |
|---|---|---|
| Gom import visibility | `.gomi` positive list。書かれていないmemberはimportできない | lane E/Fの主対象 |
| type/method oracle | `.gomi`の型の抽象性、signature、`@method` declaration | lane E/Fで「既存contractを失わない」制約として扱う |
| generated Go physical surface | codegenとpackage layout。`.gomi`だけでは決まらない | lane E/Fのscope外。surface report/Go facade側の論点 |

この分割では、positive-only regenerationはvisibility toolであって、Go encapsulationやmethod oracle表現の再設計ではない。lane E/Fは次の境界で実装する。

1. 既存のpositive declaration、抽象性、`@method` declarationを暗黙に失わない
2. private claimを新規生成せず、stale claimから公開面へ戻さない
3. absenceベースのhidden type参照を公開連鎖診断へ入れる
4. oracle-only method表現、lowercase method emit、generated Go surfaceの強い隠蔽は作らない

## gap 1: abstract type説明とGo consumer表現露出

### 現状のずれ

`skills/idiomatic-gom`側の説明はabstract typeをinvariant境界のように強く読める。一方spec §8.7はrecordをexported field付きstructとし、1 field recordはdefined typeへ潰す。spec §7はtype/variant構造体のexport visibilityを`.gomi`へ寄せるが、record field自体のGo ABI公開をabstractにしない。

つまりabstractは「Gom consumerからrepresentationを隠す」意味であって、「handwritten Go consumerからrepresentationを隠す」意味ではない。これはimplementation bugというよりdocsの語りが強すぎるずれである。

### 規範修正案

implementationは変えず、normative/guideの語彙を次へ揃えるのがよい。

- abstract type: Gom import側ではrepresentationを隠す
- generated Go ABI: representationを露出しうる。record fieldはexported、1 field recordはdefined type、公開`let`はmutableに見える`var`
- Go consumerへ強いencapsulationが必要なら、generated packageを内部側へ置くかhandwritten/generated Go facadeを置く

### scope割り当て

lane E/Fへは入れない。positive-only regenerationはabstractの意味を変えないため、このgapを解消しない。独立した小さいdocs修正として`DOC-ABSTRACT-GO-SURFACE-1`をTODOへ登録するのがよい。implementation-gapsの当該項目はそのdocs修正でcloseできる。

## gap 2: `@method`とprivate claimのGo method surface

### 分解

現行の`@method`は3つの異なる事実を1つのdeclarationへ潰している。

| 事実 | 現行の正 | private claimとの関係 |
|---|---|---|
| package-level functionとしてGom consumerへ見せるか | `.gomi` positive declaration | private claimにすると見えない |
| receiver typeのmethod setをGom importerのoracleへ入れるか | `.gomi` positive `@method` declaration | private claimはcommentなのでoracleへ入らない |
| generated Go methodを物理的にemitするか | `@method` implementation/codegen | `.gomi`から外してもemitは残りうる |

重要なのは、`//gom:private`はloaderから見た宣言ではないことである。private-claim化した`@method`は、すでにGom importerのmethod oracleへ入っていない。したがってselfish#52で観測されたinterface satisfaction喪失は、positive-only移行で新たに発生する退行ではなく、現行private claimの意味である。

### positive-only E/Fへの含意

- lane Eはpositive `@method` declarationをmethod contractとして保存する必要がある。signature追随で型を更新しても、`@method` / `@method(GoName)`属性を落としてはいけない
- stale private claimからの再公開禁止は`@method`にも適用する。ただしprivate claimはmethod oracleではないので、「claimを残さないとinterface satisfactionが壊れる」という意味での保持は不要である
- lane Fの`--drop-private-claims`はcompiler semantics上はcontract非破壊にできる。private claimはimport visibility/oracleへ効いていないため、loader surfaceのsnapshotが同じなら公開API同一性を満たす。失われるのはhidden intentの記録であり、explicit migrationをauthorが選ぶことで受け入れる
- それでもmigration前後検査では名前集合だけでなく、positive signature、型の抽象性、positive `@method` contractを比較する必要がある。private claim自体は比較対象のcontractではない

### 残る独立論点

次はlane E/Fのscope外であり、既存open questionのまま残す。

- 「直接呼び出せる関数として公開する」と「interface satisfaction oracleへ入れる」を分ける構文
- lowercase/unexported method emit。特にexported typeのprivate helper methodをGo公開面から外したい需要
- generated Go physical surfaceのreport/制御。hidden receiverのexported methodは意図的な場合もあるため、 blanket error ではなくmatrix reportが必要

### 規範修正案

spec §8.9の「`.gomi`は`@method`行を保持する」を、次の3層へ分解して説明するのがよい。

1. positive `@method` declarationはpackage-level function visibilityとmethod oracleの両方を持つ
2. `//gom:private`はpositive declarationではないのでmethod oracleを構成しない
3. generated Go methodの物理的emitは`.gomi` visibilityと別であり、Go API surfaceは別途surface report/facadeで扱う

この規範修正はlane E/Fの実装前提として必要だが、oracle-only構文を決めるものではない。lane Eでは少なくともregeneration semantics側をspecへ反映し、3層の説明を明確化するのがよい。

## lane Eへの入力チェックリスト

- positive memberのsignatureは追随更新するが、名前・抽象性・`@method`属性を落とさない
- 新規memberは公開面にもprivate claimにも追加しない。type宣言、複数名`let`、uppercase valueも同じ
- stale exact private claimはW0005相当を出しつつ公開面へ戻さない。`--repair-private`はpositive-onlyではcanonical claim更新ではなく、hidden intentの扱いをauthorへ示す診断へ意味を変えるか、廃止候補として明示する必要がある
- 公開signatureがhidden typeを必要とするとき、absenceベースのhiddenも拾ってE0006系で更新停止する
- implementation-only変更で差分を出さず、冪等であること
- `//gom:private`の新規emitを止めても、既存claimは互換期間中readerが解釈できること

## lane Fへの入力チェックリスト

- migrationはexplicitコマンド/flagであり、通常regenerationではclaimを消さない
- 移行前後でloaderが見るpositive surface（名前、signature、抽象性、`@method` contract）が同一であることを検査する
- `.gomi`にpositive `@method`がない型は、migration前からmethod oracleを持たない。これを退行として扱わない
- 移行後は旧toolchainの`gom info`で再公開/再claim生成が起きうるため、toolchain version下限をdocsとCLI出力へ明記する
- hidden intentの永続保存は作らない。必要ならsurface reportやreview artifactで運用する

## 台帳への反映提案

- `DOC-ABSTRACT-GO-SURFACE-1`はTODOへ追加済み（wave109の採択laneではない独立docs修正）
- implementation-gapsの2件はこのauditだけではcloseしない。1件目はdocs修正、2件目はlane E/Fのspec同期と将来のsurface/oracle設計でclose判定する
- method oracle-only表現のopen questionは残す。positive-only `.gomi`で解決したかのように見せない
