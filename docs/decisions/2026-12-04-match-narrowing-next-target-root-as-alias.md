# match narrowingの次対象はroot-level `as` aliasだけに絞る

- 状態: 採用（調査済み。実装は次wave以降 — [検証](../sketch/2026-12-04-wave88-lane-c-match-narrowing-investigation.md)）
- 日付: 2026-12-04
- 関連: [match-nested-narrowing](2026-11-27-match-nested-narrowing.md)

## Context

same-scrutinee root constructor narrowingはwave51で入り、plainなroot variable aliasは扱う。一方でguard条件解析、literal/field path narrowing、複数partial payload alternativeの合成、interprocedural narrowing、`as` / or-patternのalias解釈は先送りだった。wave88 lane Cでは、実害例と実装費用が釣り合う次対象を1つ選べるかを調査した。

## Decision

次の精度化対象は、root patternそのものが`pat as name`のときのalias解釈だけに絞る。実装は次wave以降とし、wave88では行わない。

実装時のscopeは次に限定する。

- `pat as name`の`name`はpattern semantics上root値全体を束縛するので、root-levelではscrutineeのaliasとしてnarrowing domainへ登録する
- `x as y`のようにinner patternもroot plain variableなら、`x`と`y`の両方をaliasとして扱える設計にする
- `C x | D y as w`では`w`だけをroot aliasにする。or-pattern alternative内の`x`/`y`や、constructor payload内の変数はaliasにしない
- E0301のroot columnだけへ適用し、E0302、payload narrowing、guard semanticsへは広げない

guard条件解析、literal/field path narrowing、複数partial payload alternativeの合成、interprocedural narrowingは現時点で採用しない。

## 理由

root-level `as`は高度なflow analysisではなく、既存のplain variable aliasと同じsemantic factである。実際、`rest as x`の`x`をnested matchすると現行は`Add _`不足のE0301を返すが、`rest -> match rest`ではnarrowingが効く。この不整合は小さい実装で消せる。

一方、guard条件解析とinterprocedural narrowingは任意式や関数contractの証明が要り、誤ると非網羅matchを通す危険がある。literal/field path narrowingはroot constructor key集合のcontext表現を超える。partial payload合成はmatrix機構を再利用できる余地があるが、有限payloadを複数腕で分担する実害例がrepo内に見つからなかった。いずれも現時点の証拠では費用が見合わない。

## 採らなかった案

### guard条件解析を equality / literal だけに限定して入れる

不採用。safe subsetを定めても、guard順序、否定条件、重なり、副作用のある式との境界を仕様化する必要がある。得られる narrowing より診断の意味論を複雑にする。

### field pathやliteral narrowingへcontext表現を拡張する

不採用。tuple/record pathのcross-column correlationや無限literal domainを扱う必要があり、root constructor集合の小さい仕組みでは済まない。

### 複数partial payload alternativeを合成する

不採用。実装は比較的現実的だが、実害例が不足している。有限enum payloadを分担する実用例が出てから再評価する。

### interprocedural narrowing

不採用。関数contract推論はmatch narrowingの延長ではなく別機能である。

## 影響

現行挙動は変わらない。実装laneではroot-level `as`と`x as y`をred-first fixtureにし、or-pattern内部やpayload内のbinderをaliasにしない境界も固定する。contextual E0302への移行は引き続き別decisionである。

## Verification

wave88 lane Cとして、wave50/51の境界fixture、現行`internal/pattern`実装、repo内のmatch使用状況、root-level `as`の再現例を調査した。実装は行っていない。詳細は[調査レポート](../sketch/2026-12-04-wave88-lane-c-match-narrowing-investigation.md)。
