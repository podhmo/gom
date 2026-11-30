# 配布版 guide は binary embedded resource、compiler-registered 索引は `gom info` に置く

- 状態: 採用
- 日付: 2026-11-30

## 文脈

`gom-agent-guide` / `idiomatic-gom` は repo 内では `skills/` にあるが、`go install` や prebuilt binary で配布された環境からは発見しにくい。一方、compiler-registered な builtin 面（`Go.Map` / `Go.Slice` / `Ptr` / `Ref` / `Array` / `View` / `Chan` / `Task` / `Panic` / `Scope` 等）は `.gomi` を持たず、`gom info` が列挙できない。どちらも「利用者が toolchain だけを持った環境で、どうやって正確な言語面を発見するか」という同じ discovery 問題である。

既存の [agent-skill-tool-inventory](2026-11-27-agent-skill-tool-inventory.md) は、stdlib inventory を guide へ転写せず `gom list` / `gom info` に問い合わせる方針を決めている。この決定を compiler-registered 面へ拡張する必要がある。

## 比較

### dist guide の提供経路

| 候補 | 利点 | 問題 |
| --- | --- | --- |
| `gom init` が簡易 SKILL.md を生成 | project 内で発見できる。agent が file を読む起点になる | agent ごとの skill 配置規約が違い、root/`.claude`/`.devin` のどこへ置くか自明でない。本文ではなく pointer だけでは offline の知識源にならず、全文コピーは古い版が project に残る。module 外 `gom run` だけの利用者には届かない |
| binary embedded resource + dump/print コマンド | toolchain version と一致し、offline で完結する。prebuilt binary でも利用でき、module/init に依存しない。対象は現状 200KB 未満で埋め込み可能 | コマンドの存在を help から発見できる必要がある。binary size が少し増える |
| module 同梱 | module zip には既に `skills/` が入り、version と一致する | module cache path は利用者向けの安定 interface ではない。prebuilt binary では module を持たない。発見経路がない |
| upstream link | 最新の canonical document を参照できる | network 必須、offline 不可。version 無指定なら toolchain と drift し、tag 固定なら release ごとの運用が要る |

### compiler-registered メンバ索引

| 候補 | 利点 | 問題 |
| --- | --- | --- |
| 配布 reference へ署名表を増補 | offline で読める。説明文と同じ場所に置ける | `agent-skill-tool-inventory` が避けた静的転写と同じく腐る。`Go.Map` の `comparable` 制約や channel direction conversion のような compiler 知識を正確に写すほど、表の保守コストが上がる |
| `gom info` を拡張 | 既存の API inspection 経路に乗る。compiler が実際に使う member table/signature から出せば toolchain version と一致する | `.gomi` を持たない面は output を「valid な `.gomi` artifact」にできないものがある。inspection rendering であることを明示する必要がある |
| `gom explain` を拡張 | binary embedded の説明体系に乗る | `explain` は diagnostic code catalog であり、API inventory の責務ではない。利用者が API discovery 時に `gom explain` へ行く理由が弱い |

## 決定

### 1. dist guide の正は binary embedded resource とする

`gom-agent-guide` / `idiomatic-gom` の SKILL.md と references を `go:embed` で toolchain binary に同梱し、`gom guide` から取り出せるようにする。少なくとも次を満たす。

- embedded resource の一覧と個別 file の stdout 出力
- agent/human が自分の環境に合わせて copy できる directory 出力
- `gom -h` と関連 help から発見できること

`gom init` は project に SKILL.md を生成しない。生成ファイルを増やさず、init の stdout/help と `gom -h` が `gom guide` を指すだけにする。upstream URL と module zip 内の `skills/` は補助的な mirror であって、配布の正にしない。

### 2. compiler-registered メンバ索引は `gom info` に置く

compiler-owned member table の署名索引は static reference へ転写せず、`gom info` の inspection 対象へ拡張する。対象はプロンプトに挙がった `Go.Map` / `Go.Slice` / `Ptr` / `Go.conv` だけでなく、compiler が table を持つ面全体 — `Chan`、`Task`、`Panic`、`Ptr`、`Ref`、`Array`、`View`、`Scope`、`Go.Map`、`Go.Slice`、および `.gomi` module に追加される compiler-registered conversion/forwarding member（例: `List.view`、`Result.to_option`）— とする。

`gom explain` には置かない。`explain` は diagnostic code catalog の責務を維持する。

compiler-registered 面の inspection output は、valid な `.gomi` として再投入できる artifact とは限らない。`Go.Map` の `comparable` 制約、channel direction、Go boundary conversion のような `.gomi` で spell できない事実があるため、synthetic な read-only rendering であることを output か help で明示する。`-o` による interface 生成対象にはしない。

### 3. guide/reference の責務は semantics と pitfalls に限定する

`Go.conv` の許容変換、`os.Args` の `List String` への写像、`Go.Slice` の copy/read-only boundary、channel direction conversion、`Array` freeze 後の書き込み禁止などは member inventory ではなく言語 semantics なので、guide/reference と spec が説明を持つ。ただし exhaustive な signature table は書かず、個別 member の正確な型は `gom info` に問い合わせる。

`Go.conv` は member table を持つ普通の関数ではなく conversion operator/special form なので、`gom info` の member 索引には無理に載せない。許容変換関係は reference の説明を正とし、診断からの導線は `gom explain E0507` 系に残す。

## 却下した方針

- `gom init` による簡易 SKILL.md 生成を正にする: 配置規約が agent 依存で、offline knowledge の中身を解決しない。project を汚染しても pointer 以上の価値が薄い
- module 同梱を正にする: module cache path は公開 interface ではなく、prebuilt binary 利用者へ届かない
- upstream link を正にする: offline で使えず、version drift がある
- reference へ exhaustive signature table を増補する: inventory が二重化し、compiler 変更で最初に腐る
- `gom explain` へ API 索引を入れる: diagnostic explanation と API inspection の責務を混ぜる

## 影響

実装 TODO は次の 2 件に分ける。

1. `gom guide` と embedded dist guide resource を実装する
2. `gom info` に compiler-registered member inspection を実装する

どちらも user-visible contract になるため、実装 lane で spec §12、CLI help、guide の tool-inventory 記述、必要な fixture/test を同期する。`gom init` の生成物は変えない。

調査記録: [wave67 lane G](../sketch/2026-11-30-wave67-lane-g-dist-index-verify.md)。
