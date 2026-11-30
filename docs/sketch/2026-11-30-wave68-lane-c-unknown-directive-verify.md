# wave68 lane C: unknown `//gom:` directive warning の検証

- 日付: 2026-11-30
- lane: C（unknown `//gom:` directive warning を実装する）
- 対応 decision: [unknown `//gom:` directive の診断方針](../decisions/2026-11-30-unknown-gom-directive-diagnostics.md)
- prompts: [2026-11-30-wave68-prompts.md](2026-11-30-wave68-prompts.md)

## 実施

- 新しい warning code `W0004`（unknown `//gom:` directive）を diagnostic table、`gom explain`、generated error-codes catalog に登録
- `.gom` / `.gomi` source text を lexical に scan し、行頭 `//gom:` comment の未知 head を warning にする。block comment・文字列・raw string・行末 comment の中の directive-looking text は対象外
- typo 候補は既知 directive head との optimal string alignment distance 1 のものだけ note / structured data に出す
- `allowE0301` のような glued `allow` は既存 W0003、``embed"x"`` のような glued `embed` payload は既存 malformed embed 診断へ委ね、W0004 と二重報告しない
- main module の dependency `.gomi` を gomimport が compile したときは W0004 を command 側の diagnostic stream へ forward し、external module dependency（module cache / vendor / replace 先）では unknown directive scan を無効化
- `gom info` が既存 `.gomi` を seed に読むときも seed 自体を scan して W0004 を出す
- `gom info` regeneration は未知 directive を解釈せず保持する。宣言直上の連続した comment/attribute run にあるものはその宣言前へ、それ以外は top-level block へ書く。private claim によって member 自体が消える場合も top-level block へ退避して落とさない
- spec 付録 A と §12 の `gom info` 記述を同期
- spec fixture `W0004_unknown_directive.gom`、CLI test（main module warning / external ignore / regeneration verbatim / hidden member preservation）、diag unit test、explain example classificationを追加

## 検証

```sh
go test ./...
git diff --check
```

pass。最終 commit 前に `gofmt -l .`、`go vet ./...`、`sh scripts/check-sumtype.sh` も確認する。

## 残件・境界

- unknown directive の付着規則は toolchain が知らないため、regeneration の宣言付き保存は contiguous comment/attribute run に対する positional preservation であり、意味の解釈ではない
- `.gomi` の既知 directive の用途外使用（例: `.gom` 内の `//gom:noescape`）は unknown ではなく known-head misuse なので、decision どおり W0004 の対象外。個別 directive の専用診断へ委ねる
- incremental cache hit では compile が走らないため、loader 経由の dependency `.gomi` warning は再計算されない。direct input / seed scan の warning は従来どおり入力処理側で出る
