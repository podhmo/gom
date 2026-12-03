# wave82 prompts 草案

- 日付: 2026-12-03
- 状態: lane A/B/C/D/E 採択済み、lane F 保留（2026-12-03、実行順 A → B → C → D → E）

## lane

### A. `gom inspect` 修正後dogfoodとreference index再評価（中・調査）

wave81 lane B/C/Dで implementation jump の3 gap（builtin module cwd依存、generalized `let` fallback、type/pattern位置未到達）を解消した。修正後の `gom inspect` を実際のcross-package navigationでdogfoodし、forward definition jumpの残り弱点とreverse navigation需要を分類する。その結果で reference index / rename / workspace search / registry doc searchへ進むか、現行scopeを維持するかを decision 化する。reference index実装自体はこのlaneに含めない。

### B. imported type-only generic ADT overlayの調査（中・調査）

wave81 lane Fでは production overlay の重複emitとreadabilityを解消したが、imported Gom packageのgeneric ADTがtype declaration fieldにだけ現れconstructor useがない場合、unit内でowner variant payload shapeを再構成できず constructor overlayを出せない制限が残る。`.gomi` / type oracle / metadata schemaのどこにowner shapeを持たせるべきかを調査し、需要に対して実装costが合うかを decision 化する。goastでは未観測なので、まず再現 fixture と実害境界を作る。

### C. Go external test package相当の採否（中〜大・調査）

wave80 lane Aで `_test.gom` をfile-level test-only sourceとして受け入れたが、現行modelは「1 directory = 1 Gom package」のまま。Goの `package foo_test` 相当のblack-box testを許すかを評価する。package grouping、`.gomi`、generated Go ownership、dependency/import解決、test-only symbol visibilityへの影響を整理し、v0.1後も見送るか小さいmodelへ進むかを decision 化する。

### D. resolve/type error後の回復幅（中・調査）

未定義名をerror typeとしてcheckへ通す、pattern checkを宣言単位で走らせると、1回の `gom check` で見える情報は増える。一方で連鎖診断やrecovery noiseが増える。fixture設計と診断抑止の境界を調査し、回復を広げる範囲を decision 化する。実装は採択範囲が小さい場合のみ lane に含める。

### E. goimport export data decode共有のprototype（中）

大きなbuildで stdlib export data decodeがhotspotになりうる。`importer.ForCompiler` が返すreaderをprocess内で共有しつつ decoded type identityを保てるかを小さくprototypeし、効果と安全性を計測する。効果がなければ採用しない。

### F. `gom eval` / REPL公開の採否（中・調査、保留）

`internal/eval` はoracleとしてあるが、Go interopや並行のカバー範囲はcompiledより狭い。公開する場合の返し値表示、compiledへ落とす式の境界、REPL需要を整理し、公開/非公開を decision 化する。実装は別laneへ分ける。wave82では保留。

## laneにしないもの

- v0.1.0のtag/publish/post-tag proxy smoke: podhmoのrelease gate。wave laneにしない
- lane Fで残したtest-only ADT overlay dedup: production outputを単体で成立させる境界を壊すほどの実害が確認されていない。実害が出たら独立lane候補へ戻す
- `gom fix` の `.gomi` 適合検査: safe fixがない間は観測差がなく、状況不変なら再検討しない
