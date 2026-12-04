# wave88 lane C: match narrowing精度化対象の証拠比較

- 日付: 2026-12-04
- lane: C（match narrowingの次の精度化対象を選ぶか）
- prompts: [2026-12-04-wave88-prompts.md](2026-12-04-wave88-prompts.md)
- 状態: 調査記録（規範ではない）。実装なし

## 結論

次の対象は **root-level `as` bindingのalias解釈だけ**に絞る。guard条件解析、literal/field path narrowing、複数partial payload alternativeの合成、interprocedural narrowingは選ばない。

ただし実施対象は「`as` / or-pattern alias一般」ではなく、root patternそのものが`pat as name`のときに、`name`がscrutinee全体と同じ値である事実を既存のsame-scrutinee narrowingへ載せる最小scopeである。or-pattern内部やconstructor payload内の変数をaliasとみなす話は含めない。

## 現状

wave51で入ったnarrowingは、match腕本体のlexical scopeで、同じ安定なlocal variableに対するroot constructor domainだけを持つ。E0301のroot columnへだけ適用し、payload以降とE0302には使わない。aliasはrootの素朴な変数patternだけで、`as`とor-pattern内変数は第一段階から外れた。

実装上の中心は小さい。

- `stableSubject`: direct local variableだけを安定なscrutineeにする
- `rootDomain`: 可能なroot constructor key集合
- `positiveRootKeys` / `definiteRootKeys`: root shapeだけを見る
- `rootAlias`: rootが`VarPat`のときだけaliasを返す

## 実害例の確認

root-level `as`では現行E0301が残ることを再現した。

```gom
type Action =
  | Add Int
  | Remove Int
  | Archive

fn apply (action: Action) -> Int = match action {
  Add n -> n
  rest as x -> match x {
    Remove n -> n
    Archive -> 0
  }
}
```

`rest as x`の`x`はpattern semantics上root値全体を束縛する。それでもnested matchは`Add _`が不足というE0301を返す。一方、plain `rest -> match rest`なら既存narrowingが効く。これは高度なflow analysisではなく、既存alias規則の適用漏れである。

repo内のstdlib/tutorial/examples/benchを見る限り、match guard自体は少数で、root-level `as`やconstructor literalをnested narrowingへ必要とする実用例は見つからなかった。したがって大きい解析を需要だけで正当化する状況ではない。aliasを選ぶ理由は需要の多さではなく、semanticに直接裏付けられたfalse positiveをほぼ既存機構の延長で消せることである。

## 候補比較

| 候補 | 実害例 | 実装費用 | 判定 |
| --- | --- | --- | --- |
| guard条件解析 | `E0301_nested_match_guard_boundary`の形はあるが、repo内実用例は少数。guard本体は任意式で、等価・不等価・副作用をまたぐ証明が要る | 非常に大きい。簡易 equality 特化でもguard順序・重なり・否定条件のsafe subset設計が要る。誤るとE0301をfalse negativeにする | 選ばない |
| literal/field path narrowing | `E0301_nested_match_root_only`のようにpayloadへ波及しない境界はある。ただし実用codeでは通常destructureかflat matchで書ける | 大きい。現行domainはroot constructor key集合だけで、path間の相関やtuple/record columnを表せない。Int/Stringのような無限literal domainも扱えない | 選ばない |
| 複数partial payload alternativeの合成 | `Add 0`だけで`Add`全体を消せない境界はある。複数腕で有限payloadを分担する実害はrepo内で見つからない | 中〜大。matrix機構はあるが、constructorごとのpayload coverageを腕順・guardなし条件付きで蓄積する必要がある。rootDomainだけの拡張では済まない | 選ばない |
| interprocedural narrowing | 関数呼び出し後の値 refined typeが分かれば便利だが、具体例はhelper設計に依存する | 非常に大きい。関数contract、再帰、effect、cross-package summaryが要り、pattern phaseの構文的narrowingの枠を超える | 選ばない |
| alias解釈 | root-level `as`で`Add _`が残るfalse positiveを再現。plain variable aliasとの不整合 | 小さい。root patternが`AsPat`のときだけbinderを收集し、inner patternが`VarPat`ならそのbinderもroot aliasとして扱う。or-pattern内部やpayload内は対象外にできる | 次の対象に選ぶ |

## 選ぶscope

実装する場合のscopeは次だけにする。

1. root patternが`pat as name`なら、`name`をscrutinee全体のaliasとしてnarrowing domainへ登録する
2. `pat`自体がroot plain variableなら、その変数も従来どおりaliasである。`x as y`では`x`と`y`の両方を登録できる設計にする
3. `C x | D y as w`はparser上`as`がor全体へ付くので、`w`はroot aliasにしてよい。`x`/`y`はpayload binderなのでaliasにしない
4. constructor payload内の`as`、field path、関数結果、extern/Go variableは対象外
5. これまでどおりE0301のroot columnだけに使い、E0302へ広げない

## 選ばなかった理由の補足

### guard条件解析

guardはpattern matchの事実ではなく任意式の評価である。`n > 0`のような簡単な形だけを拾っても、次腕以降でどの値域が残るかを型付きに表す仕組みが別途要る。誤って広く除外すると、本来非網羅なmatchを通す。現行の「guard付き腕はnegative narrowingに使わない」は保守的で安全である。

### literal/field path narrowing

literalやfield pathを入れると、root constructor集合ではなく「pathごとの値域制約」が要る。例えばtuple片側だけの絞り込みは、root column独立の近似ではcross-column correlationを落とす。正確化しようとすると既存matrixのcontext表現を作り直すことになり、得られる実害削減に対して大きい。

### 複数partial payload alternativeの合成

これはguardやinterproceduralよりは現実的だが、有限enum payloadを複数腕で分ける実害例が見つからなかった。Int/String payloadではそもそも有限個のliteral列で全域を覆えない。需要先に出てから、constructor単位のpartial coverage matrixとして設計すべきである。

### interprocedural narrowing

関数contract推論は別言語機能級のscopeである。match narrowingの延長として入れるべきではない。

## 残件

- 実装は次wave以降。red-first fixtureはroot-level `as`と`x as y`の2系統にするとよい
- contextual E0302への移行はこのlaneの対象外のまま残す
- 実用codeでfield pathやpartial payload合成の痛い例が出たら、この比較を更新して再評価する

## 完了前確認

docs/decisionのみのlaneだが、lane branch上で実施済み:

- `gofmt -l .`: 出力なし
- `go vet ./...`: pass
- `go test ./...`: pass
- `sh scripts/check-sumtype.sh`: pass
- `sh scripts/check-staticcheck.sh`: pass
