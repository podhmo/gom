# `.gomi` の再生成は公開集合を保存する positive-only に寄せる

- 状態: draft
- 日付: 2026-12-17
- Supersedes: [gom-info-default-scope-unchanged](2026-11-30-gom-info-default-scope-unchanged.md) のうち「型宣言と複数名 `let` は従来どおり公開面へ出す」default、[gom-info-new-helper-private-default](2026-11-29-gom-info-new-helper-private-default.md) のうち「初回 draft は maximal seed」「新規メンバの private claim を生成する」部分、[gomi-type-export-visibility](2026-11-30-gomi-type-export-visibility.md) のうち「`gom info` の private default の範囲は変えない」部分

## 文脈

[公開シンボル制御の探索メモ](../sketch/ja/2026-12-17-visibility-control-exploration.md) と [absence-private の十分性メモ](../sketch/ja/2026-12-17-absence-private-sufficiency.md) で、compile-time visibility はすでに `.gomi` positive list による private-by-default であり、誤公開の主経路は `gom info` の再生成規則だと確認した。selfish#52 と goparser の事例では、private claim が `.gomi` の 6 割を占めるほどのノイズになっている。

別系統のレビュー(セカンドオピニオン)は「`.gomi` は公開契約だけを記述し、`gom info` による再生成は公開集合を保存する」方針を提案した。方向性は同意できるが、以下の批判を織り込んで決める必要がある(評価の全文は十分性メモ)。

1. 新規 lowercase `fn` / 単一名 `let` の private default はすでに採用済みで、残る gap は型宣言・複数名 `let`・初回 maximal seed の 3 経路だけである
2. 型の private default は公開 signature の型参照 closure 問題があり、明示的に先送りされていた
3. 初回公開集合を空にするのは破壊的 UX 変更である
4. bare `gom info` の再編は既存の再生成導線(selfish の `make verify-gom` 等)を壊す breaking change である
5. `.gomi` は公開契約であると同時に importer の型検査 oracle であり、「公開契約だけを記述する」原則は method 契約で両者が分かれるケースを扱えない

## 決定(draft)

### 基本原則

**公開契約に影響しない implementation-only の変更では、`.gomi` に一切差分が生じない。** 型推論は compiler の仕事、公開するかどうかは author の仕事とする。

visibility の正は引き続き `.gomi` positive list とする。`pub` / case-based visibility / compile-time `@private` は導入しない(いずれも既存 decision と一致する再確認)。

### positive-only regeneration

`gom info` の再生成は公開集合を保存する。

- 公開宣言にも private claim にもない新規メンバは、公開面にも private claim にも自動追加しない。型宣言・複数名 `let`・uppercase value も同様に扱い、既存の lowercase value 限定の private default を全メンバへ拡張する
- 既存の公開宣言の signature は型推論の結果に追随して更新する。新しい名前を勝手に公開せず、公開済みの名前を勝手に削除せず、abstract type を transparent にしない
- 公開 signature が非公開型を必要とする場合(公開関数が hidden type を引数・戻り値に使う場合)、その場で型を公開連鎖させず、診断を出して更新を止める。author が型を公開するか関数を非公開にするかを明示的に決める。closure を自動公開しない代償として、author が公開連鎖を手で辿る運用負荷を受け入れる
- private claim は regeneration input として読み続けるが、新規の claim は生成しない

### private claim の廃止

終着点として `//gom:private` を廃止する。移行は次の順で行う。

1. 既存の claim は引き続き読み込む(互換期間)
2. 新しい claim は生成しない(positive-only regeneration の一部)
3. `gom info --drop-private-claims` のような explicit migration で既存 claim を削除できるようにする。通常の再生成で無断削除しない
4. 移行前後で公開 API が同一であることを検査できるようにする

「意図的に非公開」と「未検討」を区別する永続的な negative cache は現時点では導入しない。必要になってから考える。

### 初回 seed と CLI の扱い(未決部分)

次の 2 点は prototype で検証してから確定する。

- 初回 draft の公開集合を空にするか、従来の maximal seed を維持するか。空にする場合は tutorial/オンボーディング導線の再設計が必要で、`gom info --all` 相当の明示的な全公開 seed 手段を用意する
- bare `gom info` の意味を変えるか。read-only 表示への変更は selfish の `make verify-gom` など既存の再生成導線を壊す breaking change なので、意味を変える場合は移行期間または新しい flag/サブコマンド体系を用意する

### scope 外とするもの

- `.gomi` の visibility/oracle 二重性、「Go interop に必要だが見せたくない method 契約」の扱いは本 decision の対象外とし、別途検討する([implementation-gaps](../implementation-gaps.md) 登録済み)
- lowercase / unexported Go method の emit は保留。現行は handwritten Go shim または private package-level function で回避する
- abstract record や生成 Go surface の強い隠蔽は追求しない。Go API inventory は generated Go の再解析ではなく compiler の emit inventory 拡張で出す方向を検討する
- 仮 `.gomi` で consumer を再型検査する影響検査(impact analysis)は将来候補として記録する。reverse-reference の文字列検索より abstract 化の影響まで取れる利点があるが、見えるのは workspace 内の既知 consumer に限られる

## 検証計画

prototype を作り、selfish と goparser(gom-usecases)で検証する。合格条件:

- 移行前後で公開 API が一致する
- implementation-only の変更で `.gomi` に差分が出ない
- 再生成が冪等である(何度実行しても結果が変わらない)

検証結果は `docs/sketch/` にレポートを書き、この decision の状態を更新する。

## トレードオフ

- author が公開連鎖を手で辿る負荷と引き換えに、tool が公開集合を勝手に広げない単純さを得る
- private claim の廃止で「hidden intent の記録」が消えるが、surface report と参照情報で運用を代替できるかは検証対象である
- 初回 seed を空にすると安全側に倒れるが、新規プロジェクトの導線を損なう。maximal 維持なら初回の誤公開リスクは残る

## 関連

- [absence-private の十分性メモ](../sketch/ja/2026-12-17-absence-private-sufficiency.md)
- [公開シンボル制御の探索メモ](../sketch/ja/2026-12-17-visibility-control-exploration.md)
- [Issue #734](https://github.com/podhmo/gom/issues/734): 公開集合を保つ再生成と影響検査
