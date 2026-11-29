# import 追加 safe fix

- 状態: 採用・実装済み（wave62 lane A）
- 日付: 2026-11-28

## 決定

未 import stdlib module の exact/typo candidate から `import "list"` 形式の safe fix を出すことを採用する。ただし実装は次の条件を満たすものに限る。

1. import が既にあるファイルでは、formatter と同じ path 文字列 sort 順に挿入する
2. import がないファイルでは package clause と最初の declaration の間に import group を作る
3. import 直上の leading comment ownership を壊さない。comment block をまたぐ単純挿入は unsafe とする
4. 同じ import を複数 diagnostic が提案するときは 1 回だけ適用されることを `gom fix` レベルで保証する
5. alias は提案しない。candidate は unresolved qualifier が要求した default short-name import に限る

## 理由

`diag.Edit` は挿入位置を byte offset で表せるため、resolver が syntax.File の import decl・comment・layoutを見れば canonical formatting に近い edit を作れる。一方、`fixApplicable` の overlap 判定では同一点の zero-width insertion 同士が衝突しない。複数 diagnostic が同じ `import "list"` を提案すると duplicate import が挿入され、異なる module でも diagnostic 順で非 canonical な順序になりうる。これは個別 diagnostic の fix だけでは解けない edit ownership の問題なので、`gom fix` の選択段階で同一 import edit を dedup する必要がある。

alias 衝突は candidate 生成側ですでに厳しい。unresolved qualifier かつ同名 binding がない場合だけ候補になるため、safe fix が新たな衝突を増やさない。ただし同じ stdlib package が alias import 済みなら重複 import を出さない現行規則を維持する。

## 非目標

- import 対象を探索する goimports 相当の仕組み
- alias 追加・alias 変更
- 未使用 import 削除
