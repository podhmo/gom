# Wave 開発プロセス

Gom の開発は「wave」という単位で回す。1 wave = 複数 lane（細切れの
作業項目）の束。各 lane は 1 ブランチ = 1 PR として進め、wave 末の
締め作業で次 wave の prompts 草案を準備し、採否対話を経て次の wave
を始める。

この文書は wave の回し方そのものを記録する。過去は prompts ファイル
間の申し送りで運用ルールを引き継いでいたが、wave24 頃に複数の項目が
脱落したため（skill 同期・prompts-drafting rules など）、規範側に
独立して置く。**メンテ対象の文書**（sketch のような書き切りではない）
— 運用が変わったらこの文書を更新する。

## 前提となる実行モデル

### 本来の形（並列）

- レーンを依存関係を考慮して切り分け、各 lane をサブエージェントが
  並行開発する。
- メインエージェントはオーケストレーターとして振る舞い、各 lane の
  PR をレビューし、マージ作業とレーン間の調整を担う。
- lane PR のレビュー・調整・merge では、コード差分だけでなく各 lane
  の発見や insight も取り込む。
- マージ後の作業: `skills/gom-agent-guide` の同期、各 lane の作業を
  まとめた際の不整合調整、pitfalls の記録（round 記録）。
- lane PR が merge されても closeout はまだ完了していない。closeout
  の準備はオーケストレーターが行う。
- サブエージェントは仕様を更新しても索引側を忘れることがある
  （README の表、エラーコード一覧など）。こういう簡易な差分は
  メインがレビュー・マージのタイミングで拾い、調整を乗せて
  squash merge する。

### 現在の形（単一エージェント）

コスト（クォータ）の関係で、全 lane を 1 つのセッションが直列に
実行する。仮想的には上のモデルの延長線上にある — つまり
「オーケストレーターの仕事」（レビュー対応・締め作業・台帳管理）も
同じエージェントが lane 間の合間に担う。

- 並列数が 1 なので lane 間の依存関係をあまり気にしなくてよく
  なった（副次的な効果）。それでも lane は base をチェーンした
  独立 PR として切り分ける。
- レビューは Devin Review が PR ごとに担う。CI は push-to-main /
  PR-to-main synchronize でしか走らないため、チェーン途中の PR は
  Devin Review のみが品質ゲートになる。
- オーケストレーターの役割の一部は podhmo が担う: マージは
  podhmo が行う（エージェントはマージしない）。base の
  retarget → `gh pr merge --merge` を下から順に。
- lane PR の merge 処理は入るが、その時点では closeout を完了しない。
  closeout の準備は closeout PR 作成時と、closeout より手前の lane PR
  群が merge された時点の 2 回に分けて行う。

### 共通の抽象

並列・単一どちらの実行形態でも、lane PR の merge は closeout の完了
ではない。closeout の準備が済んだあと、podhmo との対話で次 wave を
決める。この対話では準備済みの prompts 草案を変更・採否するだけで
なく、新しいテーマや議題を入れてよい。エージェントループをターン制で
回す以上、ここは wave 単位のメタチューニングの機会であり、次 wave
とは概ね次のターン（tick）で動く束を指す。

## フェーズ

### 1. 情報収集・実験

- 調査・検証は `docs/sketch/` にレポートを残す（規範ではない記録）。
  実験 → sketch → 仕様（spec/design/decision）にまとめる → 実施、
  が基本の流れ。
- 仕様・実装・文書のずれを見つけたら `docs/implementation-gaps.md`
  に追記する（AGENTS.md のルールどおり、大小・原因確定を問わない）。
- レビューや作業中に見つかった別件のタスクは `TODO.md` に積み、
  未決事項は `docs/open-questions.md` に書く。

### 2. Prompts 作成（次 wave の立案）

- 次 wave の lane 候補を `docs/sketch/YYYY-MM-DD-waveN-prompts.md`
  として草案化する。
- 入力は前 wave の round、TODO、open-questions、implementation-gaps。
  前 wave の残件は round だけに残っているものを探すのではなく、
  TODO / open-questions / implementation-gaps へ登録済みのものを、
  lane 候補・採否確認点・明示的な見送りのいずれかに載せて取りこぼさない。
  round の pitfalls、次への申し送り、小さな発見は必要に応じて参照する。
- **意思決定は人間（podhmo）と会話して済ませる。** 採択が要る点は
  lane 本文に「計測結果なら (a)、そうでなければ (b)」型の
  実行時採択を残さない（wave21 の Prompt-drafting rules）。
  ただし次 wave の採否対話は、closeout PR より手前の lane PR が
  merge されてから行う。prompts 草案や closeout PR ができただけでは
  エージェントからインタビューを開始しない。lane PR の merge 前に
  対話が必要な場合は、次 wave の採否ではなく lane PR の修正として
  扱う。「まだ決めない」という回答は wave を行わない確定ではなく、
  採否未決のまま処理中という意味として記録する。
- **インタビューで採択が確定したら台帳も同期する**: 採択された
  decision が既にあるときは `状態` を更新する。open-questions の
  該当項目は `[x]` + decision または採否確定済み prompts リンクに、
  採択済みの実作業を `TODO.md` に登録する（決まっていて手を動かす
  だけの lane だけ。調査 lane は open-questions 側の管理のまま）。
  採択時点の scope は prompts に記録し、実装中の技術決定は通常どおり
  lane の中で decision 化する。prompts の `状態` 更新だけでは各台帳が
  stale のまま残る。
- closeout PR の merge タイミングでは、セッションのコンテキスト逼迫具合
  （context summary発生の有無、長大なlane debugやcloseout差分の有無）
  を確認し、次waveを同じセッションで始めるか、resume promptを出して
  新規セッションへ移るかを明示する。summary済み、またはこれから
  実装laneを積む高負荷状態なら新規セッションを推奨する。セッションを
  またぐ場合は、promptsと台帳の同期を先にcommit/pushしておく。
- 実装中の細かい設計決定は decision (draft) → prototype 検証 →
  状態更新、の通常手順で記録する。これは分岐ではなく記録手順。
- decision と round は結論から始めず、対象となる問題・前提を先に書く。
  読み手が対象を正確に把握していない状態で結論だけを読んでも、
  それが何を意味するか判断できないためである。
- 採択されなかった候補の sketch/experiments は記録として残す
  （decision から却下理由つきで参照）。

### 3. 実施（lane 実行）

- wave 実施時点は完全自動運転。lane 本文は確定済みの形だけを
  書いてあるので、実行中に人間へ意思確認しない。
- 単一エージェント運用で、セッションのコンテキスト圧迫により
  継続すると作業品質を落とすと分かったときは、wave を途中中断して
  よい。中断前に現在 lane・各ブランチ/PR の HEAD、未コミット差分、
  CI/Devin Review の状態、次に実行する具体手順を含む resume prompt
  を出力し、次のセッションが採否インタビューや調査をやり直さない
  ようにする。resume prompt を出せないまま黙って中断しない。
- 1 lane = 1 ブランチ = 1 PR。前の PR が未マージなら前 lane の
  ブランチからチェーンして分岐する（A→B→C…）。
- PR 作成後の CI / Devin Review 待ちだけでは作業を止めない。
  単一セッションでも仮想的な並列 lane を一人で順に追うので、
  review findings や CI failure の通知にはその場で対応しつつ、
  待ち時間は次 lane の実装か締め作業を進める。停止して人間へ
  返すのは採否・大きな設計判断など人間の決定が必要なときだけにし、
  merge / base retarget は最後の調整点として podhmo に残す。
- Devin Review の finding は lane 内でトリアージして潰す
  （resolved = 修正 commit、rejected/escalated は理由つき）。
- 既存のメタテストや診断 fixture が足場としてある領域を変える lane
  では、実装へ入る前に期待値・fixture を追加・更新し、red を確認
  してから実装で green にする。red を再現できない場合は、その理由を
  lane の検証レポートに書く
- lane 内で scope を削る・後続へ送る場合は、lane では実装と検証に
  集中し、残件を lane の検証レポート（`docs/sketch/...-verify.md`）と
  round 入力へ具体的に記録する。TODO / open-questions への登録は
  締め作業で行う。検証レポート側に残件の中身がなければ closeout で
  拾えないため、「対象外」の一言だけで済ませない。ただし
  仕様・実装・文書のずれは AGENTS.md どおり発見時に
  `docs/implementation-gaps.md` へ即時登録する。
- workaround の寿命や実装候補を判定する evidence/audit lane は、その
  workaround を詳細化する docs lane より先に置く。逆順になった場合でも、
  次 wave の prompts に実装/decision候補として入りそうな制約へ詳細な
  暫定 workaround docs は書かない。実装後にも残る制約だけを docs 化し、
  途中で方針が変わった lane は `[-]` の部分完了として扱う。

### 4. 締め作業（lane ではない独立作業）

規範としては **lane PR 群とは別の closeout PR** でやる作業。
lane PR は実装・decision/spec・lane 検証レポートまでに絞り、
podhmo は lane PR 群を先に merge してよい。wave の完了は lane PR
ではなく closeout PR の merge とする。単一エージェント運用では
2 段に分かれる:

- **closeout 準備の一次 pass（エージェント）**: 全 lane の PR が
  揃った時点で、stack 最上位または lane merge 後の follow-up として
  closeout PR を作る。round 草案、残件台帳登録、索引・guide 同期、
  不足調整をここに入れる。lane merge 前でも内容はレビュー可能に
  してよいが、round の merge 状態と main CI 結果は未確定のまま
  明記する。
- **closeout 準備の二次 pass（エージェント）**: podhmo が closeout
  PR の 1 つ手前までの lane PR を merge したあと、round の merge
  状態と main CI、lane merge で取り込まれた発見や insight を更新
  する。一次 pass の round に置いた `lane PR の残件監査` と
  `発生タスクと台帳の動き` は、残件が TODO / open-questions /
  decision / spec へ登録されたか、登録しない判断が明示されたかを
  確認して削除する。この時点ではまだ closeout を閉じない。lane merge 後に既存
  実装の review/CI 修正だけが見つかった場合は、closeout に混ぜず
  小さい follow-up PR として分離し、その merge と main CI を確認
  してから採否対話へ進む。実装の意味変更や新規 scope が必要に
  なった場合は次 lane / 次 wave 扱いにする。
- **次 wave 採否対話と仕上げ（podhmo + エージェント）**: 準備済みの
  prompts 草案を入力に、podhmo と対話して次 wave の採否・変更を
  決める。ここで新しいテーマや議題が入ってもよい。採択結果を
  prompts と台帳へ同期したあと、podhmo が closeout PR を merge
  して wave を閉じる。この merge タイミングでセッションの
  コンテキスト逼迫を確認し、次 wave を同じセッションで始めるか、
  resume prompt を出して新規セッションへ移るかを決める。次 wave
  は概ね次のターン（tick）として開始する。

締め作業の内容:

- `docs/sketch/YYYY-MM-DD-waveN-round.md` の round 記録。round は
  個別 lane を読まない評価者が wave を把握する summary。中心は
  lane 結果と、実行・review で分かったことを蒸留した pitfalls。
  詳細本文や網羅監査の再録ではない。

  最終 round の構成は: 先頭の日付・
  prompts・実行形態・merge/CI 状態、`lane 結果`、`wave の経過`、
  `発見メモ`、`pitfall 一般化`、`後片付け`、`次への申し送り`。
  `wave の経過`と`発見メモ`は記録すべき内容がなければ省略してよいが、
  書く場合は具体的な発見メモと一般化した pitfall を分ける。後片付け
  は省略せず、なければ「なし」と書く。`pitfalls`
  を review finding の列挙や lane 本文の再録だけで済ませない。

  closeout 一次 pass の round 草案では、残件登録の作業管理として
  `lane PR の残件監査` と `発生タスクと台帳の動き` を置く。
  これらは恒常章ではなく、lane PR merge 後の二次 pass で登録先を
  確認して削除する temporary な章である。最終 round には残さない。

  必須:

  - lane 表: lane/PR/結果/レビュー経過。レビュー経過には修正ラウンドの
    回数と主な論点を wave の概観に必要な範囲で書く。正確な全件記録は不要
  - pitfalls: 発見や事後理解から次回以降に効く形へ蒸留したもの。
    round の主な蓄積
  - 後片付け: decisions/error-codes/guide/TODO archive/索引/main CI の
    確認結果。なければ「なし」と書く
  - 次への申し送り: 次の実装者・採否者へ必要な技術的な注意、設計
    境界、残件の証拠や優先順位を書く。merge/CI確認、closeout merge、
    PR操作、session continuation、採否済み実行順のような手続き状態は
    ここへ書かない。それらは先頭のmerge/CI状態、後片付け、または
    この文書の手順で扱う

  必要に応じて:

  - 発見メモ: 一般化しきれない小さな発見、事後的に気づいて対応した
    こと、計画や当時の認識とずれたこと。網羅ではなく思い出すための
    数行の index
  - wave の経過: review/merge/closeout をまたいで方針や実装が変わった
    部分の概観。commit 群のおおまかな把握を助ける程度でよい

  ただし finding→fix の対応表、commit 全件の把握、ドキュメント差分の
  精密な追跡は round の目的ではない。詳細は PR の review thread、
  decision、sketch、台帳を正とし、round からリンクする。
- `skills/gom-agent-guide` の同期（その wave で変わった
  ユーザー可視の振る舞い・診断・構文の分）。
- **全体を眺めての修整・調整**: 個別のレビュー・マージ時点では
  人間が注意力を持てないため、締め作業の中で wave 全体の差分を
  読み、索引系の更新忘れ（README の表、`docs/error-codes.md`、
  decisions README — `go generate ./internal/tool/decisionsdoc`）
  やレーン間の不整合を拾って直す。
- **scope 外・後送り残件の台帳登録**: 各 lane の検証レポート、review、
  round 入力から残件を集め、対応意思のある実作業は wave 番号を持たない
  独立な `[task]` として `TODO.md` に、未決定の設計判断は
  `docs/open-questions.md` に登録する。round や検証レポートに
  「将来 wave」「今回は対象外」と書くだけでは管理したことにしない。
  仕様・実装・文書のずれは発見時登録が正なので、closeout では
  `docs/implementation-gaps.md` への登録漏れがないかを確認するに留める。
  `implementation-gaps` はずれの台帳であり、実作業の管理先ではない。
  この登録を終えるまで wave を閉じない。
- 台帳の掃除: open-questions / implementation-gaps / TODO.md の
  解消済みチェック漏れ sweep、problems/ 残件の台帳化判定。
  TODO.md の `[x]` エントリは todo-md skill の GC 手順どおり
  `TODO-archive.md` へ移し、live な TODO.md には `[ ]` / `[-]`
  だけを残す。wave ごとの見出しは進行中の作業 queue であり、
  完了済み lane の進捗表として残さない。GC は必須の独立作業では
  ない。他の lane PR がすべて close/merge されたあとであれば
  closeout PR に含めてよい。closeout PR の merge 後、次 wave を
  始める前に追加で挿入したい作業がある場合だけ、独立した PR を
  作る。
- 次 wave の prompts 草案を作る。closeout PR より手前の lane PR が
  merge された後、closeout PR を merge する前に、次 wave の採否を
  podhmo と対話して決め、採択後の台帳同期まで行う。closeout PR の
  merge で wave が完了し、そのタイミングの context 確認を経て、
  フェーズ 2 の採択済み状態から次 wave へ進む。

## 運用上の細目

- チェーン PR 群の base 変更（retarget）と merge は podhmo 側の
  操作。エージェント側は PR とブランチを整えるだけ。
- prompts ファイル自体も PR（最終 lane のブランチの先）に乗せて
  記録する。
- wave 中に立てた decision は冒頭に `- 状態:`・`- 日付:` を
  必須とする（`TestDecisionsReadmeInSync` が検査する）。
