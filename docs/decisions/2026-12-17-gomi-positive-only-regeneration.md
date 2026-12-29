# `.gomi` の再生成は既存のインターフェースを尊重する positive-only に寄せる

- 状態: 採用（wave109 lane Eで`gom info --positive-only`、lane Fで`gom info --drop-private-claims`をopt-in実装。検証: [lane E](../sketch/2026-12-29-wave109-lane-e-positive-only-verify.md) / [lane F](../sketch/2026-12-29-wave109-lane-f-private-claim-migration-verify.md)）
- 日付: 2026-12-17
- Supersedes: [gom-info-default-scope-unchanged](2026-11-30-gom-info-default-scope-unchanged.md) のうち「型宣言と複数名 `let` は従来どおり公開面へ出す」default、[gom-info-new-helper-private-default](2026-11-29-gom-info-new-helper-private-default.md) のうち「新規メンバの private claim を生成する」部分、[gomi-type-export-visibility](2026-11-30-gomi-type-export-visibility.md) のうち「`gom info` の private default の範囲は変えない」部分

## 文脈

[公開シンボル制御の探索メモ](../sketch/ja/2026-12-17-visibility-control-exploration.md) と [absence-private の十分性メモ](../sketch/ja/2026-12-17-absence-private-sufficiency.md) で、compile-time visibility はすでに `.gomi` positive list による private-by-default であり、誤公開の主経路は `gom info` の再生成規則だと確認した。selfish#52 と goparser の事例では、private claim が `.gomi` の 6 割を占めるほどのノイズになっている。

別系統のレビュー(セカンドオピニオン)との往復で、初回生成の UX や CLI 体系まで変更対象に含めるのは早計だと絞り込まれた。本 decision は再生成の規則だけを対象とする。

## 決定

### 核となる原則

- 初回生成は従来どおり全宣言を提示する
- 再生成では新規メンバを自動公開しない
- 非公開メンバを列挙する必要をなくす
- 公開済みの宣言、型の抽象性、method 契約を暗黙に失わない
- 公開契約を維持できない場合は診断を出し、更新を止める
- 公開契約に影響しない実装変更では `.gomi` に差分を生じさせない

### 初回生成と再生成の区別

| 操作 | 方針 |
| --- | --- |
| `.gomi` が存在しない | 従来どおり全宣言を生成する(maximal seed を維持) |
| `.gomi` が存在する | 既存の公開集合を保存する |
| 空の公開集合を持つ `.gomi` が存在する | 空のまま維持する |

初回生成はインターフェースを書くための支援であり、全宣言が出るのは合理的である。一度 `.gomi` が作られたら、そこには author の意思がある。それ以降は author の意思を尊重する。CLI 体系の再設計は行わず、bare `gom info` の役割(再生成して書き込む)は維持する。

### 再生成の規則

- 公開宣言にも private claim にもない新規メンバは、公開面にも private claim にも自動追加しない。型宣言・複数名 `let`・uppercase value も同様に扱い、既存の lowercase value 限定の private default を全メンバへ拡張する
- **stale になった private claim からの再公開も防ぐ**。現行は exact claim の canonical 宣言が drift すると W0005 とともにメンバが公開面へ戻るが、positive-only では drift したメンバを公開面へ戻さない。診断を出して author の判断を求める
- stale claimおよびimplementation memberが消えたorphan claimは、explicit migrationまで保持する。hidden memberの削除は公開契約に影響しないimplementation-only変更なので、通常再生成でclaimを無断削除しない
- 既存の公開宣言の signature は型推論の結果に追随して更新する。新しい名前を勝手に公開せず、公開済みの名前を勝手に削除せず、abstract type を transparent にしない
- 公開 signature が非公開型を必要とする場合、公開連鎖を自動解決しない。`Config` を transparent / abstract で公開するか、`load` を非公開にするか、設計を変えるかは author にしか決められない。compiler は必要な型の依存関係を計算して診断に出し、author が公開方法を決める。[E0006 の設計判断](2026-12-06-gomi-existing-public-private-reference-error.md) の延長線上で扱うが、exact private claim がない absence ベースの隠蔽でも参照解析が機能するようにする必要がある。E0006 の repair 手順にある「exact private claim で隠す」は、positive-only では「`.gomi` から宣言を除く」に読み替わる

### `.gomi` の定義

`.gomi` は「公開契約だけを記述する」ではなく、次のように定義する。

**`.gomi` は、他の Gom パッケージがそのパッケージを利用し、型検査するために必要な契約を記述する。**

これには公開された関数・値・型、型の抽象性、interface satisfaction に必要な method 契約が自然に含まれる。直接呼び出せる関数として公開することと、ある型が interface を満たすと証明できることは別の能力であり、将来的には独立して表現できる方がよい。ただし今回、そのための構文は決めない。

### `//gom:private` の廃止

終着点として廃止する。移行は次の順で行う。

1. 既存の claim は引き続き読み込む(互換期間)
2. 新しい claim は生成しない(positive-only regeneration の一部。wave109 lane Eで実装)
3. `gom info --drop-private-claims` で既存 claim を明示的に削除する。通常の再生成で無断削除しない（wave109 lane Fで実装）
4. 移行前後で公開 API が同一であることを、compiled before/after interfaceの名前集合・signature・arity・method契約・型パラメータ形状・抽象性に加え、importerへ効く`//gom:noescape` / `//gom:result-notaint`契約で検査する。同一でなければE0611で止める。公開メンバ消失などのpositive-only契約違反はE0610が先に出る
5. **移行後に旧バージョンの `gom info` を実行すると、claimを知らない/positive-onlyを持たない再生成で再公開や再claim生成が起きうる**。下限はpositive-only regenerationを含む最初のrelease（v0.1.1は含まない）。release採番前は`gom info -h`に`--positive-only`と`--drop-private-claims`の両方があるsource buildを下限とし、spec/guide/W0008へ明記する

「意図的に非公開」と「未検討」を区別する永続的な negative cache は現時点では導入しない。必要になってから考える。

### scope 外とするもの

- 初回 seed の変更、CLI 体系の再設計(いずれも今回は変更しない)
- 「Go interop に必要だが見せたくない method 契約」の独立表現(将来課題、構文は決めない)
- lowercase / unexported Go method の emit(保留。現行は handwritten Go shim または private package-level function で回避)
- abstract record や生成 Go surface の強い隠蔽。Go API inventory は generated Go の再解析ではなく compiler の emit inventory 拡張で出す方向を検討する
- 仮 `.gomi` で consumer を再型検査する影響検査(将来候補。見えるのは workspace 内の既知 consumer に限られる)

## 検証計画

wave109 lane Eでは`gom info --positive-only`としてopt-in実装し、selfishとgoparser(gom-usecases)で検証した。default化は別途判断する。合格条件:

- 移行前後で公開 API が一致する。ここで公開 API とは名前の集合だけでなく、**公開宣言の signature、型の抽象性、method 契約を含む**。名前の集合が同じでも型検査に必要な情報が失われれば互換性は壊れる
- implementation-only の変更で `.gomi` に差分が出ない
- 再生成が冪等である(何度実行しても結果が変わらない)

検証結果は[wave109 lane E検証](../sketch/2026-12-29-wave109-lane-e-positive-only-verify.md)。公開API同一性、implementation-only変更無差分、新規hidden member無差分、冪等を確認した。

## トレードオフ

- author が公開連鎖を手で辿る負荷と引き換えに、tool が公開集合を勝手に広げない単純さを得る
- private claim の廃止で「hidden intent の記録」が消えるが、surface report と参照情報で運用を代替できるかは検証対象である
- 初回 maximal seed を維持するので、初回の誤公開リスクは残る。ただし初回は author がこれから公開面を設計する場面であり、review 対象として許容する

## 関連

- [absence-private の十分性メモ](../sketch/ja/2026-12-17-absence-private-sufficiency.md)
- [公開シンボル制御の探索メモ](../sketch/ja/2026-12-17-visibility-control-exploration.md)
- [Issue #734](https://github.com/podhmo/gom/issues/734): 公開集合を保つ再生成と影響検査
