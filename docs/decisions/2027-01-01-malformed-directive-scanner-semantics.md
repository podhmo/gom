# malformed directiveのscanner消費をwarning semanticsへ合わせる

- 状態: 採用（wave118 lane B prototype、[検証](../sketch/2027-01-01-wave118-lane-b-malformed-directive-scanner-verify.md)）
- 日付: 2027-01-01

## Context

wave116はdirective metadata warningとして、付着先を失ったdirective、宣言kindの合わないdirective、guard名やpayloadの合わないdirectiveにW0009 / W0010 / W0011を出すようにした。warning本文とspecは、これらのmalformed directiveを適用できない入力として扱う。一方で`.gomi` scannerはpayload形状だけを見ており、`//gom:mutable Queue`が`fn`へ付いていても`Queue`を消費し、同名typeがあればmutable semanticsを与えた。`//gom:noescape` / `//gom:result-notaint`もtarget宣言kindやguard名を見ず、wrong-target / guard-mismatch lineを消費しえた。

wave117 lane Dは、malformed known directiveを修理可能な原文としてpositive-only regenerationでverbatim保持するようにした。しかしscannerが同じlineを消費すると、broken原文とは別にcanonical directiveが再生成され、`//gom:mutable Queue`のような文字列が2か所へ出ることがあった。warning済みのlineが二重に意味を持つ状態は、metadata warningの説明とずれていた。

## Decision

malformed directiveはimporter semantics、regenerationのcanonical carry、interface metadata比較のどこへもscanner入力として供給しない。directive scannerは、付着規則とpayload形状だけでなく、対象宣言kindとguard名の一致も確認する。

- `//gom:mutable <name>`は、直上の対象が`type`宣言で、かつ宣言名が`<name>`と一致するときだけ消費する
- `//gom:noescape <name> <index>...`と`//gom:result-notaint <name> <index>...`は、直上の対象が`fn` / `let`で、かつその宣言が`<name>`を束縛するときだけ消費する
- payload形状が既にinvalidなlineは従来どおり消費しない。今回の変更は、payload形状がvalidでもtarget kindまたはguardが合わないlineを同じく無視する点にある
- scannerはparsed interface declarationとdirective attachment offsetを対応付ける。`@extern`や`@method`のattribute lineへ付いたdirectiveは、そのattributeが修飾する宣言を対象として判定する
- wave117 lane Dのpositional preservationはそのまま維持する。malformed lineは原文だけを残し、canonical carryは並行して発生しない。したがって専用dedup規則は導入しない
- `//gom:abstract`は既にtarget kindとguardを見ており、`//gom:role-method`も`@method` targetとguardを見ている。今回は既存の検査済みscannerと同じ方向へ`mutable` / indexed directivesを揃えるものであり、role-methodの意味変更ではない
- legacy private claim reader、unknown directive、Go shim directive、`.go` source内directiveの取り扱いは変えない

## 却下した案

- **現行消費を仕様化しdedupだけ決める**: wrong-target / guard-mismatch lineに意味を残すと、W0009 / W0010の「directiveは適用できない」という利用者向け説明と永続的に矛盾する。dedupで出力文字列だけ減らしても、warning済みlineがsemanticsを持つ問題は残る。
- **regenerationだけcanonical carryを止める**: importerは引き続きmalformed lineを消費し、保存原文とcanonical carryの重複だけが消える。同じ`.gomi`がimportでは効き、draft出力では効かないという説明しにくい分裂になる。
- **directiveのtarget仕様を広げてwrong-targetも合法化する**: `//gom:mutable Queue`を`fn`へ付けても同名typeへ効くとなると、directiveの局所性が失われ、改名時の事故を追跡できない。guard名を持つ必要がなくなり、既存warning設計を大きく覆す。

## Consequences

- malformed directiveはwarningどおりsemanticsを持たない。偶然効いていたwrong-target / guard-mismatch directiveは無効になるbreaking changeである
- regenerationではmalformed lineがverbatim 1か所だけ残り、canonical directiveとの重複は起きない
- 著者がdirectiveを正しい対象へ直せばwarningが消え、通常のscannerが消費してcanonical carryが再開する
- `gom info --drop-private-claims`のmetadata比較も、semanticsを持たないmalformed directiveをcontract差分として数えない
- scannerがinterface parseを使うため、lexical scanだけより費用は増える。対象は`.gomi`の小さなinterface fileであり、compile自体も同じfileをparseするため、実用上のcostは限定的と判断する
