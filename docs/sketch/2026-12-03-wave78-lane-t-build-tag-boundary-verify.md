# wave78 lane T `gom fix` sibling resolutionの build-tag 境界 prototype

- 日付: 2026-12-03
- lane: wave78 T
- 対象: build tag / platform 条件付き sibling `.gom` の扱い。write allowlist・name resolution scope のdecision

## probe

`/tmp` に2つの scratch module を作り、`/tmp/gomcurrent`（現在の compiler binary）で観測した。

### probe 1: 排他 platform file の同名 binder

```
value_linux.gom:   let value = 1
value_windows.gom: let value = 2
main.gom:          fn main () -> Unit = ignore value
```

- `gom check .` / `gom build .` → E0202 duplicate definition of `value`
- Go の意味では2ファイルは GOOS ごとに排他で衝突しないが、Gom は両方を無条件で同一 scope へ入れる
- `gom fix main.gom` は sibling を resolution context に含めるため `value` は defined と見なす。つまり fix 時には名前が解決でき、build では duplicate error になる不一致がある

### probe 2: 片方だけの platform file

```
value_linux.gom: let value = 1
main.gom:        fn main () -> Unit = ignore value
```

- `gom build .` は成功し、`value_linux.go` と constraint なしの `main.go` が生成される
- `GOOS=linux go build` → pass
- `GOOS=windows go build` → `./main.gom:3: undefined: value`
- Gom compiler は `value` を無条件に解決するため、windows 側で参照が切れることを検出しない

### probe 3: 正しい代替 — `@extern` + 手書き platform 別 `.go` backing

podhmo の review 指摘（PR #503）を受け、platform 固有処理を Go 側で書く正規パターンを検証した。

```
plat/plat.gom:        @extern fn platform_value () -> Int
plat/value_linux.go:  func PlatformValue(_ struct{}) int64 { return 1 }
plat/value_windows.go: func PlatformValue(_ struct{}) int64 { return 2 }
main.gom:             import 経由で plat.platform_value () を呼ぶ
```

- `gom info` が生成する `plat.gomi` には通常どおり `fn platform_value () -> Int` が出る。依存側は platform を意識せず使える
- `gom build .` pass（module-local dependency の推移 emit 込み）
- `GOOS=linux go build` / `GOOS=windows go build` — ともに pass
- `GOOS=darwin go build` — `undefined: PlatformValue`。backing 未対応の platform が Go compile で正しく検出される。platform coverage の検査は Go toolchain の責務であり、この境界でよい
- generated output には witness `var _ func(struct{}) int64 = PlatformValue` が出るため、参照されない backing の drift も同じ Go compile error になる
- 1 点注意: Gom `Int` の Go 表現は `int64` であり、backing を `int` で書くと witness が型不一致を報告する。この不一致も Go compile で即検出される

つまり「`.gom` に platform 分岐を書く」需要は、既存の `@extern` + 手書き `.go` backing で完全に賄える。`.gom` 側に conditional compilation 機構は要らない。

## 検討した境界

| 案 | 評価 |
| --- | --- |
| compiler 全体を constraint-aware compile unit にする | platform dependent `.gomi`、cross-compile、cache key、multi-config editing の再設計が必要。加えて probe 3 のとおり platform 固有処理は `@extern` + Go backing で書けるため、Gom 側に機構を足す需要自体が弱い |
| `gom fix` だけ active sibling を filter する | build/check との不整合が残り、片側だけで見る composition が実際の Go build と一致しない |
| constraint 付き `.gom` ファイル名を拒否する | platform independent package の現行設計と整合する。半端に動く状態を消し、利用者へ早期診断できる。実装は小さい |
| 現状維持 | probe の2つの齟齬が残る |

## 決定

[platform-constrained-gom-files](../decisions/2026-12-03-platform-constrained-gom-files.md) のとおり、constraint 付き `.gom` ファイル名を unsupported として拒否する方向を採用。診断は「platform 固有の実装は Go で書く」というメッセージと `@extern` backing パターンのリファレンスを示すものにする（probe 3 で検証済み）。`gom fix` の write allowlist / name resolution scope は広げない。

## メモ

- custom `//go:build` line は `.gom` のコメントが generated `.go` へ運ばれないため、現状効く constraint はファイル名 suffix (`_linux` など) のみ
- rejection 実装は後続 lane。実装時の要件:
  - `_GOOS` / `_GOARCH` / `_GOOS_GOARCH` suffix の判定規則（unknown suffix の扱い、`_test` との関係）を Go の `goodOSArchFile` 相当に揃えて spec fixture を用意する
  - 診断メッセージは「platform 固有の実装は Go で書く」旨と `@extern` backing パターンへの reference（spec §1.9 / idiomatic-gom go-boundary）を示す
