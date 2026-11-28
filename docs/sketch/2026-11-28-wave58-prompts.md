# wave58 prompts 草案

状態: 採択済み（A+B+C+D+E、順 A → B → C → D → E）

## lane A: 未 import Gom stdlib module candidate の実装

TODO。`undefinedTerm` の unresolved module name に限定し、`list`/`option`/`result`/`cmp`/`str` の exact match を import 忘れ、OSA 距離 1 を typo candidate として note/data に出す。index は `build.Options` → `resolve.Config` へ注入する。positive/negative/exact/typo/truncate、text/JSON fixture。safe fix・Go package 探索は対象外。

## lane B: goroutine panic reporting policy の調査

運用 boundary の follow-up。`recover` による処理継続ではなく、gom が生成する `go {}` / `Task.spawn` の goroutine root で uncaught panic を必ず observer hook へ通し、report 後に rethrow する設計を調査する。report schema（payload/message/stack/source position/goroutine label）、policy install/default、JSON Lines encoder 例、`Task.await` rethrow の二重報告、`Scope` cleanup 順、policy 自身の panic/deadlock を probe で比較する。import した Go library 内部の raw goroutine には適用できないことを spec 上の境界として明記する。Go 本体の global fatal handler 提案は不採用だが、これは goroutine root の observer policy であり別物。capture API / global fatal handler / 処理継続 recover は対象外。実装は lane に入れない。

## lane C: dependency `.gomi` diagnostic path の調査

module-relative 表示へ正規化するかを調査する。JSON consumer が実 path を必要とするか、fixture portability、text/JSON の表示責任を分ける。実装は lane に入れない。

## lane D: module/type fallback constructor candidate の調査

`Option.Some` 系の constructor fallback を E0201 typo 候補に混ぜるかを、利用頻度・false positive・所有関係で評価する。constructor ownership/shadowing metadata が必要なら範囲を限定して扱う。実装は lane に入れない。

## lane E: call argument provenance の調査

E0401 provenance を呼出し引数へ広げるかを調査する。parameter span ownership、curried/flattened/labeled/deferred replay の index mapping を fixture 例で比較する。generic record field は別論点のまま。実装は lane に入れない。

## 候補外

- snippet 統合: wave56 lane D で見送り。頻出ノイズ実例が集まるまで戻さない
- message/details/note/fix title sanitization: source snippet とは別の attacker-controlled text 設計が必要
- import 追加 safe fix: lane A の後に別 decision
