# wave74 prompts

- 日付: 2026-12-01
- 状態: lane B/C/D/A/G/E/F 採択済み（2026-12-02、実行順 B → C → D → A → G → E → F）
- 入力: [wave73 round](2026-12-01-wave73-round.md)、goast/parser探索中に podhmo へ共有された Gom/toolchain gotchas

## B. codegen emission記述を現行 hybrid emissionへ合わせる（小）

TODO CODEGEN-DOC-1。design/spec が `Core IR → go/ast` / `go/printer` output と読める記述を、statement構造と `//gomsrc` sentinelを `bytes.Buffer` へ書き、`go/ast` / `go/printer` を式・型 fragment renderingへ使う現行実装へ合わせる。implementation-gapsの対応entryを解消する。codegen実装は変えない。

## C. 公開docs siteを latest-only と決めて反映する（小）

公開Pagesは main由来の latest/unversioned documentation入口に確定する。v0.1.0固定版や hybrid versioning基盤は作らず、版付きdocs基盤はv0.2以降の roadmap判断へ残す。decision recordを作り、landing/README/docsの表現が latest-only と矛盾しない範囲で最小反映する。large static-site dependencyは入れない。

## D. D-3 README最終化とD-4 module配置の v0.1.0向け最小判断を反映する（中）

D-1 minimum。`gom init` を project templateの正とし、`examples/module-layout` はcopy templateではなく publishable library / consumer / generated artifactの配置を示す参照例とする。READMEをv0.1.0向けに最終 copyeditし、generated `.go` の用途別policy（tutorial生成物はignore、publishable library artifactはcommit、consumer exampleは教材としてcommit、CLI examplesはtemp output）を明文化する。copy template用の `replace`除去/version書き換え、external dependency example、multi-package/workspace、実publish versioningはv0.1.0では扱わず先送り。`gom init` advanced semanticsはREADMEへ詳細を置かず、最小quick startとlinkだけにする。

## A. nested result shapeの direct tuple要素を nilable payload validationへ追加する（中）

A-1。wave73 lane Aは direct `T` / trailing-error `Result` payloadを実装したが、plain multi-result `(T, int64)` の direct tuple要素は diagnosticsなく通る。これを single-result `T` と同じ bare nil interface露出として拒否する。`([]T, error)` のcontainer内露出は既存のnested import mappingとの衝突が大きいため、wave74では拒否せずopen questionのまま残す。positive/negative spec fixtureとopen question更新を含める。

## G. goast/parser探索の Gom/toolchain gotchasを分類する（小〜中・調査）

提示されたgotcha群について、コミット済みのgoast/parser探索内容そのものを検証するのではなく、**機能不足・導線不足・長い探索の末にモデル理解を誤ったもの**などへ分類する。必要なら current main のspec/guide/toolchain挙動だけを確認する。experiment branchやコミット内容の audit はwave75以降へ送り、compiler実装・production統合は行わない。結果は調査レポートと、必要なTODO/open-questions/guide候補の整理に留める。

対象gotchas:

- application precedence trap: `f ((Ptr.get x).field)` の二重括弧が必要
- record values/updates は `=`。functional update `{ base with field = value }`。`Ptr.make`/`Ptr.get`
- bitwise OR/AND は `|||`/`&&&`。`token.Pos` 比較は `Go.conv pos : Int`
- `@extern fn ... -> Unit` の Go 実装は `struct{}` を返す。extern snake_case は generated では lower camel
- `Ref` に `List` を入れて分岐内で `Ref.set` すると W0501。tuple 返しに寄せる
- cross-package import は full path。`.gomi` regenerate 後は diff を見る
- `Ptr` equality は identity。`gom fmt -w` は generated churn を出すが許容
- multiline application は括弧。match arm 複数式は block body。mid-block の非 Unit 式は `ignore`
- `Go.Slice.to_list` / `Go.Slice.length` で slice 操作。`Go.len`/`Go.index` は存在しない
- Go error 値の nil check は Gom に確立パターンがない。extern helper で Go 側に閉じ込めるのが薄い
- `String + String` は使えないが string interpolation (`"expected ${msg}"`) は使える。parser diagnostics はこの interpolation で実装済み
- list pattern の rest wildcard は `[x, .._]`

## E. match constructor matrix benchmarkを実測する（小〜中・計測のみ）

E-1 measurement-only。generated matchの constructor数・payload数・nested match有無で generated/handwritten ratioを測り、結果と「最適化を次wave以降へ進めるか」の判断記録まで行う。wave74内では悪化が見えてもチューニング実装をしない。CI閾値、大規模suite恒久化、memory profile整備も入れない。

## F. `gom ide` の次の拡張境界を調査し小さい実験を残す（小〜中・調査）

現行 `gom ide` は same-package unitのhover/peek-def。unit外 definition、cross-package jump、references、rename、workspace fuzzy search、registry doc searchの需要と実装成本をdogfood観点で分類し、次waveで採るべき1つのvertical sliceか、dogfood観測継続かを提案する。最有力候補1件について `experiments/` 相当の小さい実験とレポートを行う。production統合・CLI実装・採用実装はしない。

## 実行上の注意

単一セッション直列で進めるが、コンテキスト圧迫により作業品質の低下が明らかになったらwaveを中断してよい。中断前に現在lane、各branch/PRのHEAD、未コミット差分、CI/Devin Review状態、次に実行する具体手順を含むresume promptを出力する。resume promptを出せないまま中断しない。
