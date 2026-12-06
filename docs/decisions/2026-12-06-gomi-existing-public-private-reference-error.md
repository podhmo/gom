# 既存public memberがprivate typeを参照するときはdraft生成をerrorで止める

- 状態: 採用（wave98 lane A調査[検証](../sketch/2026-12-06-wave98-lane-a-non-type-private-refs-verify.md)、wave99 lane A実装[検証](../sketch/2026-12-06-wave99-lane-a-private-reference-error-verify.md)）
- 日付: 2026-12-06
- 関連: [gomi-private-reference-draft-suppression](2026-12-06-gomi-private-reference-draft-suppression.md)、[gomi-durable-private-type-claim](2026-12-04-gomi-durable-private-type-claim.md)

## Problem

typeを後からprivate化すると、そのtypeを参照する既存public memberを含む`.gomi`はinterface fileとしてtypecheckできない。wave96のW0007は「新しく公開面へ出すtype declaration」を抑止する方針だったが、実装確認では既存public type / type aliasも抑止される一方、既存public `fn` / `let`はwarningなしでinvalidな宣言が残った。member種で挙動が分かれ、既存public APIを静かに消すかどうかの境界も決まっていなかった。

## 決定

prior `.gomi`に明示public declarationがあるmemberが、private claimで隠された同package typeを参照する場合、`gom info`はそのmemberを抑止せず、invalidな宣言も残さず、専用errorで再生成を失敗させる。write modeでは`.gomi`を更新しない。authorは次のどちらかを明示してから再実行する。

1. 参照先typeをpublicまたはabstract interface memberとして公開する
2. 参照するmemberをexact private claimで隠す

新しく公開面へ出るtype declarationについては、従来どおりW0007で抑止する。新規memberには既存APIの互換性がないためである。逆にprior public declarationがあるmemberは、type / type alias / `fn` / `let` / `@method fn`の種別を問わず既存APIとして扱い、auto-privateもauto-publishもしない。

## 根拠

既存public memberを抑止すると、2回目以降のregenerationでprivate defaultやclaim生成へ乗り、実質auto-privateになる。かといって参照先typeを公開面へ残せばauto-publishになる。どちらもauthor intentを推測しすぎる。invalid artifactを残すとdownstream compileまで発見が遅れる。したがって既存public APIが絡む衝突では、compilerが代わりにvisibilityを選ばず、fail fastでexplicit repairを要求する。

new draftとexisting public memberを分けるのは互換性責任の違いである。new draftはまだ公開されていないのでwarning付きで抑止してよい。existing public memberは削除も変更もbreaking changeになり得るので、draft assistantが黙って選んではいけない。

## 実装メモ

実装laneではdriver系の新規error codeを採番し、memberと参照先をstructured dataへ入れる。`internal/iface`はnew draft suppressionとexisting public conflictを別結果として返す。判定はrendered textではなくtyped surfaceで行い、hidden type集合は既存のfixed-point計算を使う。`gom info -o -`での診断表示とwrite modeの非更新挙動をCLI testで固定する。
