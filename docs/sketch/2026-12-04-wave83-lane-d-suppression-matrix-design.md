# error recovery suppression matrix と fixture 規約の設計材料

- 日付: 2026-12-04
- lane: wave83 D
- 前提: [error-recovery-phase-boundary](../decisions/2026-12-03-error-recovery-phase-boundary.md)（cross-phase recovery は広げない。再評価する場合は suppression matrix と fixture 規約を先に decision 化する）

この文書は cross-phase recovery を**実装しない**まま、将来の再評価 lane が採否を決められる設計材料を用意するもの。decision ではなく設計下書きであり、採否はここでは決めない。

## 1. 損傷の分類（damage inventory）

cross-phase recovery が扱う入力欠損は、発生源と一次診断で分類できる。「損傷」とは、一次診断が既に報告された事実によって後続 phase の入力が欠けている状態を指す。

| ID | 損傷 | 一次診断 | 現行の局所 recovery（phase-local、既存） |
| --- | --- | --- | --- |
| DMG-V | 未定義の value 参照（裸の名前・module member） | E0201 | `valOf` は nil symbol を quiet meta（"an unresolved name"）へ落とす（check.go:914）。unification を通じて quiet フラグが伝播し、E0407 も mismatch も追報しない |
| DMG-T | 未定義の type 参照 | E0201（resolve）/ E0401 unknown type（check 側 qualified） | `typeCtor{arity: -1}` が「不明な型」の内部表現。unqualified は opaque な `types.Con` を捏造して続行する（typenv.go:611-675）。check は既に欠損入力で動くよう書かれている |
| DMG-TV | 未定義の type variable | E0201 | `tscope.lookup` は resolver binding がないと同名の implicit variable へ fallback する（typenv.go:213）。これは recovery ではなく implicit typevar 規約の副作用で、損傷時は誤った意味になりうる（後述） |
| DMG-C | 未定義の constructor（expression/pattern） | E0201 | `ctorOf` は nil を返し、呼び出し側は各所で個別に recovery する。`builtinVariant` は未知の ctor から signature ベースの detached entry を捏造する経路もある（pat.go:340-380） |
| DMG-F | record field の名前解決失敗 | E0401（`has no field named`） | field の型は nil のまま value 側だけ check され、二重報告は出ない（expr_literal.go:180-195） |
| DMG-R | record type の一意解決失敗（field set から record を引けない） | E0401 / E0407 | `recordByFields` 失敗時は quiet meta が recovery type になり、後続の use で mismatch を連鎖させない（expr_literal.go:140-160） |
| DMG-I | import 解決失敗（E0203、module 不在・`.gomi` なし） | E0203 | module symbol は束縛されるが member table が空。member select は別途 E0201 系になる（resolve/expr.go の `inQual` 経路） |
| DMG-D | duplicate definition（E0202） | E0202 | 2 件目以降の宣言が scope 登録に勝てず、参照は先勝ち側か未解決に揺れる。損傷としては declaration 登録の欠損 |
| DMG-P | parse hole / 欠損構文（E0101 系） | E0101 | `Hole` node または合成された Unit literal。apply 引数の hole は E0504 を立てたうえで Unit に復元する（apply.go:949-955） |

観察: **check phase は既にかなりの部分が欠損入力耐性を持って書かれている**。quiet meta / silent meta / `arity: -1` の typeCtor / detached variant entry はすべて phase-local recovery の既存機構で、cross-phase recovery はこれらの前提を「driver gate が落とす前の入力」へ拡張する話にすぎない。ただしその前提は暗黙で、損傷ごとの抑止規則は文書化されていない。

## 2. 既存の抑止機構（suppression primitives）

| 機構 | 強度 | 意味 |
| --- | --- | --- |
| quiet meta | 強 | 一次診断がこの meta の未解決を**所有**する。E0407 も、この meta に言及する mismatch も報告しない。unification で伝播する（unify.go:60-76） |
| silent meta | 弱 | E0407 は出さないが、後の conform 位置（sibling arm など）が共有する mismatch は報告する。失敗した expectation の残滓用（unify.go:98-114） |
| `quietMetasIn(span)` | 局所 | 投機的 check が死んだとき、span 内に作られた meta だけを静める。他で作られて unify しただけの meta は影響を受けない |
| driver phase gate | 粗 | error のある phase の出力を後続へ渡さない。現行の**唯一の cross-phase 抑止**で、情報を捨てることで連鎖を防ぐ |

設計の中心問題: driver gate を緩めたとき、quiet/silent の meta 単位の抑止だけではカバーできない**宣言単位の欠損**（型宣言・constructor 表・usefulness 入力）をどう扱うか。

## 3. declaration dependency — 欠損の波及単位

cross-phase recovery で独立した診断を得られるのは、損傷に**依存しない**宣言だけである。依存関係の単位:

- **value レベルの依存は unit-wide 相互参照でよい**: Gom は file 内の順序に関係なくトップレベル宣言が見える。`fn a` が未定義名 `x` を参照しても `fn b` の check には影響しない。value 依存で損傷が波及するのは参照している宣言自身だけで、これは quiet meta が既に処理する
- **type/constructor 依存は構造的に波及する**: type 宣言 `type T` が損傷（重複・body 解決失敗）すると、(a) `T` を annotation に持つ全宣言の型が不透明化し、(b) `T` の variant を pattern に持つ全 match の usefulness 入力が欠ける。これは meta 単位では抑止できない
- **import 依存は module 単位**: DMG-I は module の全 member を欠損させるが、利用側の各参照は DMG-V/DMG-T と同じ局所 recovery に落ちる。module 自体を特別扱いする必要はない

したがって dependency の切り分けは **declaration 単位 × type/constructor 表の欠損** だけを対象にすればよい。具体的には: ある宣言が参照する type/constructor の owner 表が欠損しているとき、その宣言の **pattern usefulness のみ** を skip 対象にする。check（型推論）自体は quiet meta 系で既に衰退動作する。

## 4. usefulness 欠損の扱い

pattern phase が必要とする入力:

1. scrutinee の型（型が sum のとき variant 集合）
2. 各 constructor pattern の owner・variant index・payload shape
3. sibling/imported type declaration の variant 表（`po.Decls` 経由）

欠損ケースと規則の設計:

| 欠損 | 規則案 |
| --- | --- |
| scrutinee の型が quiet meta / 不明型 | usefulness は元来ドメイン不定。**E0301/E0302 を出さない**。現行でも meta 上の match は sum ドメインを持たないため自然にそうなるはずだが、fixture で pin する |
| ある arm の constructor が不明（DMG-C） | その arm を coverage matrix へ入れない（unknown arm は unknown として扱い、「どの variant か分からないが何かはカバーする」意味で wildCard 相当に**しない** — 過大な網羅扱いで真の missing を隠すのは二次損害が大きい）。E0301 の missing pattern 計算では既知 variant のみ列挙する |
| owner type 自体が損傷（宣言重複・body 欠損） | variant 表が信用できないので、その型を scrutinee に持つ match 全体の usefulness を skip する。**宣言単位ではなく match 単位**の skip で十分（依存解析を宣言グラフまで作らなくてよい） |
| or-pattern の一部 alternative が不明 | 不明 alternative を落として残りで評価し、不明だったことは一次診断（DMG-C）が所有する |

## 5. suppression matrix

行が損傷、列が後続の診断カテゴリ。セルは `抑止`（一次診断が所有するので出さない）/ `衰退`（弱い形・skip で継続）/ `独立`（損傷と無関係なら普通に出す）/ `維持`（出すべき）。

| 損傷 \ 後続診断 | E0401 mismatch | E0407 注記要求 | E0301/E0302 usefulness | E04xx field 系 | W系 lint | 独立した別 declaration の全診断 |
| --- | --- | --- | --- | --- | --- | --- |
| DMG-V（value 未定義） | 抑止（quiet meta、既存） | 抑止（quiet、既存） | scrutinee がその値なら衰退（ドメイン不定） | 関係なし | 衰退（損傷部分木の lint は skip） | 独立 |
| DMG-T（type 未定義） | 衰退（`arity:-1` は mismatch しない opaque として扱う） | 抑止 | その型を持つ match は skip | annotation 経由で波及する field 診断は衰退 | 同上 | 独立 |
| DMG-C（constructor 未定義） | 抑止 | 抑止 | unknown arm は matrix から除外、missing 計算は既知 variant のみ（§4） | payload field 診断は抑止 | 衰退 | 独立 |
| DMG-F（field 名なし） | 該当 field のみ抑止（既存）、他 field は維持 | — | 関係なし | 一次診断が所有 | 維持 | 独立 |
| DMG-R（record 引けない） | 抑止（quiet recovery type、既存） | 抑止（既存） | 関係なし | 一次診断が所有 | 衰退 | 独立 |
| DMG-I（import 失敗） | member 参照は DMG-V/DMG-T に帰着 | 同左 | 同左 | 同左 | 衰退 | 独立 |
| DMG-D（重複宣言） | 先勝ち symbol で継続、重複宣言自体の内部は check するか要決定（後述） | — | owner が重複だと variant 表が不確か → skip | — | 衰退 | 独立 |
| DMG-P（parse hole） | 抑止（hole は quiet） | 抑止 | hole を含む match arm は matrix から除外 | 抑止 | 衰退 | 独立 |

行列の読み方の原則:

1. **一次診断所有原則**: 損傷ごとに一次診断が1件あり、その損傷が原因の二次診断はすべて一次診断が「所有」して出さない。所有関係は meta 伝播（既存機構）か、構造的な属する関係（その型の match、その ctor の arm）で決める
2. **独立性原則**: 損傷に構造的に依存しない宣言・式の診断は必ず出す。cross-phase recovery の価値はこの列だけが生む
3. **no-false-positive 優先**: 不明なものを「カバーされている」とみなして真のエラーを隠す方向には倒さない。逆に不明なものを「エラー」とみなして偽の二次エラーも出さない。判断できない場合は skip で、silence ではなく absence of judgment とする

## 6. fixture 規約案

`testdata/spec/` に recovery 系 fixture を追加する規約:

1. **命名**: `recovery_<damage>_<aspect>.gom`（例: `recovery_value_usefulness.gom`、`recovery_ctor_match_arm.gom`）。package unit 版は directory fixture
2. **構造**: 1 fixture = 損傷 1 件 + 独立した正しい診断 1 件以上 + 連鎖観測点。独立診断は損傷と構文的に離れた宣言に置き、「cross-phase で見えるべき情報」の証人とする
3. **期待値の pin 内容**:
   - 一次診断が code・位置ともに 1 件だけあること
   - 独立診断が**存在する**こと（cross-phase recovery の価値の回帰テスト）
   - 抑止対象の二次診断 code が expected.json に**存在しない**こと（matrix の各行を検証する）。harness が「存在しないこと」を pin できるかは要確認 — 現行の expected.json は診断列の完全一致なので、自然に pin できる
4. **matrix 行ごとの最小 fixture セット**: suppression matrix の行（損傷）× 意味のある列の交点に 1 fixture。全網羅でなく、「抑止」「衰退」「独立」の各判定が変わる交点だけでよい（概算 12〜18 fixture）
5. **負の control**: 損傷を除いた twin fixture を残さない。spec fixture は入力全体の期待診断を列挙するので、損傷なし版は通常 fixture が既にカバーしている

meta-test 分類: `internal/gomtest` ハーネスで recovery fixture を識別できるようにするかは実装時の判断。名前規約で十分なら meta-test は要らない。

## 7. 未解決の論点（再評価 lane へ残す）

1. **DMG-D の重複宣言の内部を check するか**: 先勝ち symbol で敗北側宣言の本体を check すると、勝者と矛盾する型で noise が出うる。本体を skip すると独立 error を見落とす。prototype で観測して決めるべき論点
2. **DMG-TV の implicit typevar fallback**: 未定義 typevar が同名 implicit variable へ落ちる現行挙動は、明示宣言を書いたつもりの入力では誤った意味になる。cross-phase 以前に phase-local の問題として分離すべきか
3. **lower/codegen へのゲート**: pattern が skip された宣言を lower へ通すか。現行は pattern error で止まる。usefulness skip は「error なし」なので通ることになるが、unknown ctor を含む宣言は typed AST 上どう表現されるか（detached variant entry で十分か）
4. **`check.Error` 系の driver 見え方**: driver が phase 診断をどう集約するか。wave82 prototype で確認したように、gate を外すだけでは情報は増えない — 上記の入力側 contract が先
5. **cost 見積もり**: 入力 contract の文書化と fixture 整備が本体で、機構追加は小さい可能性が高い（quiet meta 系は既存）。再評価 lane ではまず matrix の fixture 2〜3 件を prototype し、独立性原則が実際に成立するかを確認する

## 8. 結論（設計材料として）

cross-phase recovery の採否は「driver gate を緩めるか」ではなく、「損傷入力を受け入れる phase 間 contract と抑止 matrix を採用するか」と定義できる。check/pattern は既に局所 recovery 機構を持ち、足りないのは (a) type/ctor 表の欠損時の usefulness skip 規則、(b) matrix を pin する fixture 群、(c) DMG-D/DMG-TV の個別論点である。再評価 lane はこの matrix をベースに prototype し、一次診断所有原則と独立性原則が fixture で観測可能かを確かめてから採否を決めるべき。
