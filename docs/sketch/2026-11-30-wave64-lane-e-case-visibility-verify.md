# wave64 lane E 調査: Go 式 case-based visibility

## 結論

**Go 式の大文字 export / lowercase unexported を Gom の値名へ導入する案は採用しない方向がよい**。visibility を名前だけで推せるようにはなるが、`.gomi` の主要な役割は visibility list だけではないため所有モデルはほとんど簡略化できず、代わりに構文・constructor namespace・既存 surface・移行コストが大きい。少なくとも現時点で得られる簡潔さより失うものが大きい。

この lane は調査だけで、言語変更や `.gomi` 仕様変更は行っていない。

## 現行モデル

- spec 5 章: 公開されるのは `.gomi` に書いた定義だけで、`pub` keyword はない。lowercase の `fn area` が公開なら Go 側では `Area` になる
- spec 7 章: library package は `.gomi` 必須。依存側は実装ではなく `.gomi` だけで compile し、interface hash が変わったときだけ再 compile する
- `.gomi` は visibility だけでなく、型の transparent/abstract、シグネチャ契約、`//gom:noescape` / `//gom:result-notaint` / `//gom:mutable` / `//gom:private`、conformance、incremental build boundary を担う
- lexer は lowercase/`_` identifier (`tokIdent`) と uppercase identifier (`tokUIdent`) を分け、parser は uppercase の関数名を受理しない（"a function name must be a lowercase identifier"）
- constructor は uppercase で、curried function としても渡せる（例: `List.map Num xs`）
- repository 内の heuristic scan では top-level `fn`/`let` 名 2344 件のうち lowercase が 2335 件、uppercase は invalid fixture 用らしき 1 件だけだった。stdlib/examples/tutorial の公開関数も `map`、`filter`、`make`、`add` のように lowercase が normal

## `.gomi` 所有モデルを簡略化できるか

できない。case-based visibility が置き換えられるのは「どの値を公開するか」の一部だけで、次は残る。

| `.gomi` の役割 | case visibility で消せるか |
| --- | --- |
| 値メンバの公開/非公開 | 一部は消せるが、`.gomi` との矛盾 rule が要る |
| 関数シグネチャの明示契約 | 消せない。本体推論結果をそのまま API にすると意図しない一般化・型変更まで public contract になる |
| sum/record の transparent/abstract 境界 | 消せない。型名の case では constructor や field を公開するか決まらない |
| `noescape` / `result-notaint` / `mutable` metadata | 消せない。external/abstract implementation では本体から再推論できない |
| dependency interface hash / incremental build | 消せない。implementation text ではなく stable interface を見る必要がある |
| implementation と公開 API の適合検査 | 消せない。公開意図の正が source 内だけになるとしても artifact は要る |

したがって「case だけ見れば公開か分かる」一方で、実際には `.gomi` を読む必要は残る。さらに `.gomi` に lowercase メンバが書かれた場合に矛盾として reject するのか、legacy として許すのか、という第二の rule が増える。現行の explicit `.gomi` 所有モデルより単純にならない。

## 構文・意味論上の衝撃

最大の問題は、Gom では uppercase がすでに constructor/type 側の語彙であることだ。

- constructor は値としても使え、高階関数へ渡せる
- uppercase public function を許すと、式中の `Num` / `Map` / `Mod.Circle` のような名前について、constructor・型・public function の namespace resolution を再設計する必要がある
- pattern では lowercase が variable binding、uppercase が constructor head という読み分けがある。uppercase function を pattern 位置に置けないとしても、構文上の意味を declaration table 依存にすると error recovery・formatter・resolver が複雑になる
- 現行 parser は uppercase `fn` を明示的に reject するため、単に visibility rule を足すのではなく grammar/token/namespace の前提を変える change になる

Go の case rule は Go の構文では自然だが、Gom は ML 系の constructor/pattern 体系を持つので、そのまま移すと構文上の直交性を壊す。

## 既存コードと ergonomics

公開 API の主流は lowercase だ。stdlib も `List.map`、`List.filter`、`Result.sequence` のように pipeline で前置されることを意識した lowercase naming になっている。case rule を採ると `List.Map`、`Result.Sequence` のような surface になり、Gom の ML/OCaml 風の読み味と大きくずれる。

generated Go では公開関数が uppercase なので一見一致するように見えるが、Gom author は generated Go 名を直接書かない。現行は `List.map`（Gom surface）→ `list.Map`（Go artifact）という変換が仕様化しており、利用者側で特に混乱は起きていない。uppercase Gom 名にすると、この変換の利点より source ergonomics の悪化が先行する。

## 型・`let`・member の扱い

- 型名と constructor は既に uppercase が normal なので、Go 式 case rule は値だけの話になり、言語全体の統一規則にはならない
- record field は `.gomi` visibility とは独立に Go struct field として PascalCase export される。abstract/transparent は `.gomi` が決めるため、case ruleでは置き換えられない
- polymorphic `let` も公開 contract を持つので `fn` と同じ rename/contract 問題がある。複数名 destructuring `let` は visibility の単位が 1 declaration でなく、case rule を個別名へ適用する extra rule が要る
- `@method` では Go interface 適合のため `ExportName` または verbatim GoName を使う。Gom の visibility case と Go method case を一致させると、既存 lowercase method implementation の命名と衝突する

## 移行規則と tooling

仮に採用しても、移行は rename 以上の cost がある。

1. grammar が uppercase function を受け付ける必要がある
2. 既存の lowercase public API は全部 private になるか、legacy public として例外的に残すかを決める必要がある
3. `gom fix` で同一 module 内の declaration/reference rewrite は可能でも、external module consumer を同時に直せない。`.gomi` artifact だけを配布する依存では source rewrite の対象外になる
4. lowercase alias を互換用に残すと公開面が倍増し、簡略化目的に反する
5. `map` private implementation と `Map` public wrapper を並べる移行形は、emit collision・shadowing・curried alias の generalization を増やす
6. `gom fmt` は意味を変えない formatter に留めるべきで、case migration は `gom fix` 側の explicit rewrite にする必要がある。resolver precision、shadowing、member access、partial application、test-only symbol を含むため小さくない

つまり移行支援は作れるが、低コストではない。しかも完了後も `.gomi` は残るので、移行に見合う恒久的な簡略化が得られない。

## `gom fmt` / `gom fix` 比較

- `gom fmt`: case visibility そのものを支援する役割はない。uppercase fn を grammar が受けるようになれば書式は持てるが、rename は formatter の責務ではない
- `gom fix`: `fn map` → `fn Map` と参照 rewrite、`.gomi` regeneration、deprecated alias removal の codemod は原理的に可能。ただし module boundary を越える consumer は救えない
- `gom info`: case rule を採っても draft generator は必要。新規 lowercase helper private default の問題は小さくなるが、uppercase 新規 helper が常に public intent とは限らないため事故は別形で残る（private uppercase utility を書けばよいだけで、naming intent を強制する代償がある）

## 残す価値のある小さい代替案

case-based visibility を入れず、現行モデルのまま次だけ改善する方が費用対効果が高い。

- `.gomi` の private claim / abstract / directive を `gom info` で引き継ぐ現行機構を維持する
- tutorial/guide で「lowercase でも公開されうる。公開の正は `.gomi`」を明示する
- `.gomi` の formatting / serialization mismatch（implementation gap 登録済み）を直し、再生成 diff を安定させる
- 必要なら別 lane で `gom info` の新規 uppercase/type/multi-name `let` default だけを見直す

## wave64 closeout への提案

open question は **「case-based visibility は採用しない」で close する**のがよい。ただしこの lane は調査 scope だったため decision/spec/open-questions は変更していない。closeout か次 wave の採否で close を確定し、その場合は現行 `.gomi` 所有モデルの説明補強と `gom info` serialization の安定化を別 TODO に分ける。
