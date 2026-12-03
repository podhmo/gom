# wave80 prompts 草案

- 日付: 2026-12-03
- 状態: 採否インタビュー済み — podhmo指定で主項目RT-POS-UX（runtime error file:line:col表示）を追加。b/c/d相当はopen questionsで実現性評価へ

### A0. RT-POS-UX runtime error / eval panic で `.gom` file:line:col を表示する（中・podhmo指定の主項目）

以前見送られた診断UX件。runtime errorの位置を `.gom` のfile:line:colで表示する。TODO登録済み。

### A. `_test.gom` filename conditionalの分類（小・調査）

wave79 lane Bの残件（implementation-gaps）。`x_test.gom` はGoではtest-only file `x_test.go` を生成するが、gomは無条件にpackage unitへ入れる。E0004と同じ構造の齟齬。分類して拒否/許容を決める。独立。

### B. inspect implementation jumpのdogfood（小〜中・調査）

wave79 lane Aで実装したimplementation jumpを実際の探索タスクで使い、fallback経路（implementation不在・parse不可・対応不明）の観測を集める。reference index/rename/workspace searchの再評価条件を満たすか判断材料にする。open questionの条件に直結。

### C. goast adapter本体へのmetadata適用（中・goast側作業）

M2 scratch prototypeの結果をgoast adapter本体へ適用する作業。gom repo外の責務だが、lane D再評価の前提（需要観測）を作る。goast repoの所在と作業範囲の確認から。採択はpodhmo判断次第 — gom repoのwave laneとしてはscope外の可能性あり。

### D. v0.1.0 release準備の残件確認（小・調査）

tag/publishはpodhmoのrelease gateだが、wave laneとして残っているrelease-blocking項目（changelog/導線/spec整合）の棚卸しだけは可能。未観測なら見送り。

### E. ADT metadata残り制限の再評価（中・調査）

wave79 lane Dは実査として成立しなかったため、実施しなかった扱いで取り下げて本waveへ持ち越す。imported type-only generic ADT overlay、複数file重複emit、generated行readabilityの3件について、単に未着手を理由に見送らず、base branchと現在のorigin/mainをrebase/mergeした状態でgoast adapter適用を試し、観測結果をレポートする。Cのgoast adapter適用と依存関係あり。

## 実行記録（closeout追記）

A0/A/B/Dを実行した。C/Eは、goast stackへのmetadata適用が別エージェントで進められているというpodhmo報告を受け、wave80 laneとしては実行しない判断をcloseout前に確認した。lane Bで見つけたinspect implementation jump gapsはwave81候補へ送る。
