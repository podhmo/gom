# 「.gomi 未記載は private」で十分か

- 日付: 2026-12-17
- 状態: 調査・検討メモ。規範ではない
- 前提: [公開シンボル制御を模索する](2026-12-17-visibility-control-exploration.md) の続き。あちらは 3 方向を広く比較し、こちらは「未記載 private だけでよいのではないか」を絞って考える

## 短い結論

**Gom consumer に対する compile-time visibility としては十分である。というより、現行仕様がすでにそのものである。** `.gomi` に書かれていない型・関数・値は package 外から参照できず、exact `//gom:private` claim を置いても診断は変わらなかった。

したがって、core language に新しい `pub` / case-based visibility / compile-time `@private` を足す方向は要らない、というのが現時点の答えである。公開の正は `.gomi` の positive list でよい。

一方、**公開面管理の全体としてはそれだけでは足りない**。不足しているのは visibility 意味論ではなく、次の 3 点である。

1. `gom info` が absence を壊して `.gomi` へ公開候補を書き戻すことがある
2. `.gomi` は generated Go method や record field までそのまま制御するわけではない
3. `.gomi` は Go interop の型情報 oracle でもあるため、単純な export list としてだけは扱えない

つまり、「未記載 private」は正しい core rule だが、**その rule を崩さない tooling と、Go surface を観測する tooling** が別に要る。

## 小さい検証: absence と private claim は consumer から同じに見える

`examples/module-layout` を `/tmp` へ copy し、`textkit` の `normalize` について 3 パターンを試した。consumer の `gom-app/main.gom` から `textkit.normalize` を参照する。

| `.gomi` の状態 | `gom check` の結果 |
| --- | --- |
| `normalize` の宣言を完全に書かない | E0201 `` `textkit` has no member `normalize` `` |
| exact `//gom:private fn normalize ...` を書く | 同じ E0201 |
| public declaration として `fn normalize ...` を書く | check 通過 |

この結果から、少なくとも cross-package の Gom consumer に対しては、**absence と exact private claim の意味論上の差はない**。private claim は compiler visibility を強めるものではなく、現行では主として `gom info` regeneration へ「公開へ戻すな」と伝える seed である。

## 十分な部分

### 1. Gom package boundary は positive list で閉じられる

`.gomi` に書かれていない member は import 側の member table に入らない。これは simple で、OCaml `.mli` に近い。利用者が公開 API を見る場所も 1 つに定まる。

この意味では、現在の core rule を変える必要はない。むしろ「private-by-default へ寄せる言語仕様変更」はすでに済んでいる、と考えるべきである。

### 2. package-level generated Go symbol もおおむね追随する

`.gomi` にない関数・型は、generated Go の package-level symbol も lowercase 始まりになる。単純な helper function / internal type については、Gom visibility と Go package visibility が自然に揃う。

したがって、多くのアプリケーション内部コードでは「`.gomi` に書かない」だけで十分である。

### 3. positive interface は review artifact として強い

公開 API は「書いたものだけ」。この性質は、PR diff で API 追加を見る用途に向いている。API を増やす操作が explicit になるのは利点である。

## 十分でない部分

### 1. 「書かれていなければ private」は、書かれてしまったものを防がない

事故の主経路は compiler が hidden member を勝手に公開することではない。`gom info` が `.gomi` へ書くことである。

- 初回 draft は maximal seed で全 member を書く
- regeneration では新規 `fn` / 単一名 `let` は private claim になるが、型と複数名 `let` は public draft へ出る
- 一度 public declaration として入ったものは explicit intent とみなされて残る

つまり、absence-private は正しいが、**authoring tool が absence を維持してくれない**のが問題である。ここは言語意味論ではなく `gom info` の生成規則を変えるべき場所である。

### 2. private claim を残す必然性は薄いが、今すぐ消せるわけではない

compile-time には absence と private claim が同じなら、理想形では private claim は要らない。positive-only regeneration にすれば、hidden member は何も書かなくてよい。

ただし現行の `gom info` はまだ type / multi-name `let` を public draft へ戻す。したがって移行前に private claim を消すと誤公開が増える。順序は次であるべきである。

1. `gom info` に positive-only regeneration（または opt-in flag）を入れる
2. private claim を regeneration から emit しない
3. 既存 claim は migration input として読み、新規には書かない
4. application repository 側で claim を整理する

ここで前回のメモより少し修正したいのは、**negative cache を必ずしも永続 artifact として保存する必要はない**という点である。hidden intent を `.gomhidden` のような別ファイルへ移す案もあったが、candidate report が「公開 API diff」ではなく「implementation-only inventory + 参照情報」を出すなら、審査済みかどうかを言語 artifact に保存しなくても運用できる可能性が高い。特に application layer では、VCS diff 上の新規 member と参照元が分かれば足りる。

### 3. public signature が hidden type を参照すると interface が成立しない

absence-private は、hidden type を public signature から隠す魔法ではない。public `fn` が hidden type を引数・戻り値に使うなら、その型も公開か抽象公開するか、関数自体を公開しないかを選ぶ必要がある。

これは制限というより positive interface の当然の帰結である。W0007/E0006 系の repair は残る。つまり、absence-private で十分なのは visibility 判定だけで、**公開 API の依存閉包を設計する作業**までは消えない。

### 4. `.gomi` は Go interop の型情報 oracle でもある

[selfish#52](https://github.com/podhmo/selfish/pull/52) で見えたように、`.gomi` から method を外すと generated Go method が残っていても、Gom importer 側の interface satisfaction を失いうる。

これは「公開する/しない」の話に見えて、実際には importer が receiver type の method set を知っているかの話である。absence-private は名前を隠せるが、Go interface 経由で使うべき method まで隠すと、consumer 側の型検査が壊れる。

したがって method については、少なくとも次を分けて考える必要がある。

- package-level function として見せるか
- Gom importer の method set へ入れるか
- generated Go method として物理的に emit するか

現行はこの 3 つが 1 つの `@method` + `.gomi` declaration に潰れている。absence-private だけでは、この分解を表現できない。

### 5. generated Go surface は `.gomi` だけでは決まらない

前回のメモと重複するが、Go consumer まで含めるなら次の差が残る。

- `@method` implementation は `.gomi` から外れても generated Go method を emit しうる
- public record の field は exported field である
- public `let` は Go では mutable exported `var` に見える
- abstract record は Gom consumer には表現を隠しても、Go consumer には表現を隠さない

このため、「`.gomi` 未記載は private で十分」は **Gom package boundary の話としては yes** だが、**Go API encapsulation の話としては no** である。Go 側まで厳密に隠したいなら、generated package を内部側へ置くか、handwritten/generated Go facade を別に置く必要がある。

## 設計上の整理

ここまでを踏えると、visibility に関する責務は 3 層に分けた方がよい。

| 層 | 正となるもの | absence-private で足りるか |
| --- | --- | --- |
| Gom import visibility | `.gomi` positive list | 足りる。現行どおり |
| interface/type oracle | `.gomi` の signature、transparent/abstract、`@method` | visibility だけでは足りない |
| generated Go physical surface | codegen と package layout | `.gomi` だけでは足りない |

この整理を受け入れると、やるべきことはかなり絞られる。

## 提案

### 採るもの

1. **compile-time visibility は現行のまま固定する**: `.gomi` 未記載は private。新しい visibility keyword は足さない
2. **`gom info` を positive-only regeneration へ寄せる**: 新規 member を勝手に public draft へ出さない。private claim も新規 emit しない
3. **surface report / reverse-reference index を作る**: public/hidden/candidate、generated Go export、`@method` surface、参照元 file/line を見る
4. **method surface を明示する**: `.gomi` method contract、generated Go method、package-level function の対応を report し、必要なら将来の制御構文を分離する
5. **Go encapsulation が必要な箇所は facade/adapter にする**: abstract `.gomi` を Go 側の information hiding と混同しない

### 採らないもの

- `pub` の追加
- uppercase/lowercase による visibility
- compile-time visibility としての `.gom` 側 `@private`
- `.gomhidden` のような恒久的な negative cache の即時導入

最後の negative cache については完全否定ではない。ただ、positive-only regeneration と参照 report があれば、まず不要かを試せる。goparser ほど hidden member が多い repository でノイズが実害になってから分離を考えるのでよい。

## 残る問い

- positive-only regeneration で既存 public member の signature 更新をどこまで自動化するか
- private claim を読む互換期間をどれくらい置くか
- candidate report は compiler が VCS diff を知らなくても useful に作れるか
- `@method` の「Gom importer の method set」「package-level function」「Go method emit」を分ける必要があるか
- `.gomi` から外した `@method` が generated Go method を export し続ける現行挙動を、仕様として固定するか warning にするか

## 関連

- [公開シンボル制御を模索する](2026-12-17-visibility-control-exploration.md)
- [selfish#52](https://github.com/podhmo/selfish/pull/52)
- [gom interface files decision](../../decisions/2026-11-01-gomi-interface-files.md)
- [gom info private default decision](../../decisions/2026-11-29-gom-info-new-helper-private-default.md)
- [type export visibility decision](../../decisions/2026-11-30-gomi-type-export-visibility.md)
