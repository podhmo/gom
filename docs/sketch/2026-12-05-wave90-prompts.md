# wave90 prompts

- 日付: 2026-12-05
- 状態: 採択済み（2026-12-05、podhmoインタビュー）
- 入力: [wave89 round](2026-12-05-wave89-round.md)、TODO、open-questions、[goast parser stage3 repros](https://github.com/podhmo/gom/blob/71904f86679136839b5402c0aee55d4f9b0ed2a2/docs/sketch/ja/2026-12-05-goast-parser-stage3-repros.md)（[PR #584](https://github.com/podhmo/gom/pull/584)）

実行順: C → A → D → B → G → I（podhmo確定）。採用: A/B/C/D/G/I。見送り: E/F/H。

## lanes

goast parser stage3の再現セット由来:

- A. `.gomi` private claim driftへの対応を再評価する（中）: wave87ではname-only durable private claimを見送ったが、stage3ではexact representationのstale claimが`gom check`成功のままdraft public surfaceへinternal typeを出す再現が得られた。warning、name-only/abstract private claim、draft生成時の理由表示の採否を決め、採用なら最小実装する
- B. nonempty list invariantの採否を調査する（中・調査）: parserの`parseExprList`相当で必要なnonempty invariantが`List`に表せず、stage3はlocal recordへ迂回した。stdlibに再利用可能なnonempty list表現を置くか、local record方針をguide化するかを決める。実装は採用時のみ最小範囲
- C. generated Goの`//line` pathをstableにする（小〜中）: invocation cwd/argumentで`//line` prefixが変わり、committed generated artifactが全行diffになる。module/repo root基準のpath正規化を実装するか、少なくとも診断・運用ルールを決める
- D. complexな`match` scrutineeのformatter/layout方針を決める（小・調査）: 長い関数適用がdirect scrutineeにあるとcanonical outputが読みにくく、stage3は`let`へ手動回避した。formatter layout改善とguide style ruleの採否を決める

既存の台帳由来:

- E. compile error textからconcept自動提示を行うか調査する（小・調査）: wave89で`gom explain --concept/--search/--concepts`が入った。compiler diagnostic textや`gom explain CODE`出力からrelated conceptへ自動誘導する価値・noise・表示位置を調べる。採用なら最小表示契約だけ設計し、実装は次laneへ分けてよい
- F. concept catalogのcoverageをdogfoodして拡張する（中）: 現行14件のseed catalogを`gom explain`利用者視点で点検し、頻出error code/既存guide chapterから不足conceptを追加する。guide長文の複製はせず、spec/guide/error codeへのpointer中心を維持する
- G. OptionをResultへ畳むtraverse系helperの採否を閉じる（小・調査）: open-questionsに残る既存項目。`List.traverse_result`導入後の実利用と命名需要を再調査し、採用なら最小signatureと配置、不採用なら再検討条件をdecisionへ書く
- H. `gom install`の設計調査を行う（中・調査）: future workのpodhmo要望。module-local dependency emitは解消済みなので、外部module/install先/cache/Go module version解決の境界を調べ、v1に入れるかどうかの判断材料を作る。実装しない
- I. `gom inspect` subcommand紹介のcoverageを調査する（小・調査）: 目的はexact `--loc`自動生成ではなく、利用者/agentが`hover`と`peek-def`の役割・使い分け・`compile_ok` caveatへ辿り着けるかの確認。wave88 lane Aのerror entry案内とwave89 lane Aの`exact-position-inspection` conceptでどこまで埋まっているかをdogfoodし、不足ならconcept entry/guide/examplesの最小改善方向を決める。compile error textへの直接案内やdiagnostic schema拡張は対象外

## 台帳同期メモ

採択laneに対応するopen questionへ採択済みpromptsリンクと固定scopeを記録する。今回採択したlaneはいずれも採否/技術方針の決定を含むため、確定済み実作業としてのTODO追加はない。wave90実行中に実装方針が決着したら、通常どおりdecision/spec/guideと必要なTODOを同期する。

## 明示的な見送り候補

- stdlib `str`の走査/fold系・panicしないslice/range操作（wave89 lane Dで現時点不採用）
- Unicode一般処理（string byte surface decisionで対象外のまま）
- `gom inspect` reference index/rename/workspace fuzzy search（wave82で現行forward navigation scope維持）
- `FuzzCompilePackageContext`の長時間soak基盤変更（findingが出たら通常のfuzz finding triageとして扱う）
