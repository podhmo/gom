# wave85 prompts

- 日付: 2026-12-04
- 状態: 採択済み（2026-12-04、podhmoインタビュー）
- 入力: [wave84 round](2026-12-04-wave84-round.md)、TODO、open-questions、implementation-gaps、[goast main追従再評価](https://github.com/podhmo/gom/blob/152a2531d87a7cc53b0dcb0d4dd282bac6d61f1e/docs/sketch/ja/2026-12-04-goast-main-update-recheck.md)

実行順: A → C → D → E → F → G（podhmo確定）。実行順の前提: wave84 lane PR #545/#546/#548/#549 とcloseoutがmerge済みで、origin/mainが清浄なbase。未mergeなら従来どおりchainする。

## lanes

- A. errorを含むunitで独立宣言だけlower/codegenへ進めるか（中〜大・調査）: wave84 lane A残件。宣言依存graphで損傷宣言だけ除外できるか、lower/codegen契約を宣言単位へ分解できるかをprototypeで見る。error outputの利用価値が薄いなら現状維持を decision 化する
- B. `gom eval`/REPL公開の採否（中・調査、**wave85では不採用・繰り越し**）: `internal/eval` oracleとcompiled semanticsの差、Go interop/並行の扱い、需要を整理して公開範囲を決める。podhmoが低優先なら再度繰り越し
- C. 同一type内の同名variant payload slotのimplementation jump（小・条件付き調査）: wave84 lane Eで残ったowner内曖昧性。実害例を1つ作り、variant identity配線が必要か判断する。実害が作れなければ現状fallback維持を記録
- D. qualified builtin typeのhover doc（小）: `Go.Slice`/`Go.Map`/`Go.Any`/`Go.FuncN`にspec 8.3/8.8への短い説明を出すか決める。wave84 lane Dの残り
- E. required labeled argumentsの言語価値をdocsへ書く場所を決める（小・doc）: podhmoメモ。Goではstruct fieldをrequiredにできず、関数引数もlabeledではなくpositionalなので、Gomのrequired labeled argumentsは比較上の強み。`docs/why.md`に書くか、言語説明/guideへ書くかを決めて反映する
- F. `.gomi` 再生成の実運用負荷を下げるか（小〜中・調査）: goast再評価で `Mode` alias spellingの喪失と大きなprivate type/helper claimが確認された。alias spelling保持とprivate claimの見通しを分けて調査する。**このlaneは調査のみで、実装は次wave以降へ送る**（podhmo確定）
- G. `_test.gom` 移行のstale artifact案内（小）: 古い `<base>_test_test.go` が残るとGo側redeclarationになる。compiler/toolchainがwarningやcleanup候補を出すか決める

## 明示的な見送り候補

- lane Cのowner内曖昧性について、実害例がないままvariant identityを実装すること
- primitive typeへfake declarationを与えること（wave84 lane Dで不採用）
- error時lower/codegenを宣言依存graphなしで通すこと（wave84 lane AでE0901を確認）

goast再評価の補足: レポート時点のmainではambiguous fieldが`.gomi` fallbackだが、wave84 lane Eでowner type wiring済み。wave85 lane Cは「同一type内のvariant間で同名payload slot」だけを残件として扱う。レポートはforward navigationとADT metadata overlayの改善がgoastで実用レベルへ届いたことも確認している。

## 台帳同期メモ

採否が決まったら、採択laneに対応するopen questionを`[x]`または採択済みpromptsリンクへ更新し、実作業だけをTODOへ登録する。調査laneはopen question側の管理のままにする。
