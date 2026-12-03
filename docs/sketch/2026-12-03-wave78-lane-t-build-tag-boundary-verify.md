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

## 検討した境界

| 案 | 評価 |
| --- | --- |
| compiler 全体を constraint-aware compile unit にする | 意味論として正しいが、platform dependent `.gomi`、cross-compile、cache key、multi-config editing の再設計が必要。wave78 lane の範囲を大きく超える |
| `gom fix` だけ active sibling を filter する | build/check との不整合が残り、片側だけで見る composition が実際の Go build と一致しない |
| constraint 付き `.gom` ファイル名を拒否する | platform independent package の現行設計と整合する。半端に動く状態を消し、利用者へ早期診断できる。実装は小さい |
| 現状維持 | probe の2つの齟齬が残る |

## 決定

[platform-constrained-gom-files](../decisions/2026-12-03-platform-constrained-gom-files.md) のとおり、constraint 付き `.gom` ファイル名を unsupported として拒否する方向を採用。`gom fix` の write allowlist / name resolution scope は広げない。conditional compilation 自体は platform dependent `.gomi` を含む別設計として、需要が集まった場合に限り再検討する。

## メモ

- custom `//go:build` line は `.gom` のコメントが generated `.go` へ運ばれないため、現状効く constraint はファイル名 suffix (`_linux` など) のみ
- rejection 実装は後続 lane。実装時は `_GOOS` / `_GOARCH` / `_GOOS_GOARCH` suffix の判定規則（unknown suffix の扱い、`_test` との関係）を Go の `goodOSArchFile` 相当に揃えて spec fixture を用意する
