# wave69 prompts

状態: 草案（2026-11-30、wave68 closeout 作成時点）。採否は未確定。

前提: wave68 lane PR #416–#422 と closeout が merge 済みであること。未 merge なら最新の stack top から続ける。運用は従来どおり単一セッション直列、日本語簡潔報告、closeout PR 分離、Devin は merge しない。

## lane A: generic `Go.FuncN` parameter inference を直す

`ProtectResult[T](func() (T, error)) (T, error)` に `Go.func0` の `Result T GoError` thunkを渡す shape-matched adapter が E0407/E0401 になる bug を直す。`Go.funcN` の produced-vs-expected raw-view 互換判定を保ちつつ、expected `Go.FuncN` 内の type argument meta を bind する。positive/negative spec fixture と必要なら decision/update を入れる。

入口: lane F probe [wave68 lane F verification](2026-11-30-wave68-lane-f-panic-adapter-verify.md)、[panic capture decision](../decisions/2026-11-30-panic-capture-boundary-adapter.md)、`internal/check/gofunc.go`、`internal/check/unify.go`。

## lane B: interface underlying の 1-field record に `@method` を付けたとき check 段階で弾く

DMMF-1 で `Failure { cause: PlaceOrderError }` のような interface underlying の defined type に `@method` を付けると `gom check` は通るが generated Go は `go build` で落ちる。defined type underlying が interface 相当になる場合の前段診断を実装し、negative/positive fixture を入れる。guide に既に書いた警告と整合させる。

入口: `docs/implementation-gaps.md` DMMF-1 節、`@method` checker/lowering、wave68 lane B 検証。

## lane C: `.gomi` 未記載の型を exported Go 名で出す現行挙動の正を決める

`.gomi` に書かれない型が exported Go type として出る現行挙動について、spec/実装/guide のどれを正にするか decision まで行う。採用案が現行維持なら spec 明文化だけ、private に寄せるなら migration cost と emit 方針を整理する。実装は lane に含めない。

入口: `docs/implementation-gaps.md` DMMF-1 節、`.gomi` ownership/export decisions、wave68 lane B 検証。

## lane D: 型名前置 record literal を toolchain から発見可能にする

`Type { field = ... }` 前置 record literal へ `gom explain` または適切な diagnostic/help から辿れるようにする。E0407 の record candidate 表示に構文 note を足すか、explain catalog に concept entry を足すかを調べ、小さい実装まで行う。言語構文自体は変えない。

入口: `docs/implementation-gaps.md` DMMF-1 節、`gom explain` catalog、E0407 record candidate diagnostics。

## 採否の推奨

推奨順は A → B → C → D。A/B は明確な correctness bug、C は公開前に決めたい interface contract、D は小さい discoverability 改善。全部採用しても直列 1 wave に収まる見積もりだが、C だけ decision lane なので切り離しやすい。

## closeout で残ること

- round 記録 `docs/sketch/2026-11-30-wave69-round.md`
- TODO/open-questions/implementation-gaps の promotion と GC
- skill sync、index/README pass、decisions README regeneration
- wave70 prompts draft
- 全 lane merge 状況と main CI の確認。wave 完了は closeout PR merge
