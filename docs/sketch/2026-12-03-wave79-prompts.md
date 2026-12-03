# wave79 prompts

- 日付: 2026-12-03
- 状態: lane A/B/C/D 採択済み（2026-12-03、実行順 A → B → C → D）
- 元wave: wave78

## 候補 lane

### A. INSPECT-IMPL-JUMP cross-package implementation jump実装（中・実装）

[gom-inspect-next-vertical-slice](../decisions/2026-12-03-gom-inspect-next-vertical-slice.md)の実装lane。dependency packageの`.gom` implementationが利用できるとき、imported symbolのdefinitionを`.gomi`ではなく対応する`.gom` declarationへ辿れるようにする。少なくとも`fn`とtype/constructorを対象、sourceがない・対応を特定できない場合は`.gomi` fallback。references/rename/workspace searchは対象外。wave78 lane I2の直接の続き。

### B. BUILD-TAG-REJECT platform条件付き`.gom`ファイル名の拒否診断（小〜中・実装）

[platform-constrained-gom-files](../decisions/2026-12-03-platform-constrained-gom-files.md)の実装lane。`_GOOS`/`_GOARCH`/`_GOOS_GOARCH` suffix付き`.gom`をunsupportedとして診断で拒否する。判定規則はGoの`goodOSArchFile`相当に揃え、診断は「platform固有の実装はGoで書く」旨と`@extern` backingパターンへのreferenceを示す。spec fixtureとspec/error-codes同期を含む。wave78 lane Tの直接の続き。

### C. `gom inspect` module qualifier hover `?a` の分類と修正（小・調査/修正）

implementation-gapsに登録した観測。module qualifier位置のhoverが`?a`を返すのは仕様上許容か、typeを持たないmodule参照として`found`の形を変えるべきかを分類し、修正可能なら行う。Aと同じinspect領域だが独立。

### D. ADT metadata残り制限の再評価（中・調査）

open questionの1件。imported type-only generic ADT overlay、複数file重複emit、generated行readabilityの3件について、goast側適用（M2の続き、goast repo）の実害観測があれば対応範囲を決める。goast側適用がまだなら需要未観測として見送りもあり得る。

## 見送り候補（参考）

- resolve/type errorのエラー回復拡大、`gom eval`/REPL公開、match narrowing精度化: いずれもopen questionだが大きく、v0.1.0 release前の必須ではない
- v0.1.0 tag/publish/post-tag proxy smoke: podhmoのrelease gateでありwave laneではない
