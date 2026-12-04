# wave88 lane A: `gom explain` へのinspect案内検証

- 日付: 2026-12-04
- 状態: 検証記録（規範ではない）
- lane scope: 監査 + `gom explain` entryへのcurated案内prototype。compile error textへの直接案内、exact `--loc`自動提示、JSON diagnostic schema/data拡張は対象外
- 入力: closed PR #572の事前監査をwave88 lane用に再構成したもの

## 結論

`gom explain` の該当entryへ、error codeごとに「どこをinspectするとよいか」を短く書く方式を採用した。compile error textへprimary spanから自動生成したexact `--loc` commandを出す案は採用しない。primary spanの先頭が、利用者が見るべき式・callee・operandと一致しないことが多いためである。

直接compile error textへ出すとしても、exact commandではなく、ごく少数の高signal codeに限ったgenericな1行案内までが上限である。wave88ではexplain entryへのcurated案内だけをprototypeとして実装した。

## 既存の発見導線

wave76 lane Dでは、発見導線として root usage の discovery 文、`gom info -h` のcross-reference、embedded `gom-agent-guide` / project-layout referenceへ入れることが決まり、実装済みである。`gom inspect` 自体はexact-position inspectionとして確立しているが、compile error textと`gom explain`のerror code説明からは案内がない。

compile error textはerrorごとのblockのあとに、codeごと1回だけ `gom explain E....` を案内する。したがって、explain entryへ入れた案内には既存の1ホップ導線がある。一方、JSON diagnosticにはline/col/offsetが既に構造化されているため、machine consumerには位置情報そのものを追加する必要はない。

## probeで確認した前提

- diagnostic出力のline/columnと `gom inspect --loc FILE:LINE:COL` の座標系は同じ（どちらも1-based、columnはUnicode code point）なので、text/JSONの位置をそのまま使える
- resolve/check/pattern errorではbest-effort typed ASTが残り、`compile_ok:false` でもhitがあれば `gom inspect hover` はexit 0で型を返す
- parse errorではtyped ASTへ到達せず、`gom inspect` はexit 2で `the input did not reach the typed AST` になる。multi-file unitでは1ファイルのparse errorがunit全体を止める
- error回復中の型はbest-effortであり、`compile_ok:false` を見ずに鵜吞みにすると misleading なことがある。例えばmissing elseのprobeではif式自体が回復上`Unit`に見えた
- diagnosticのprimary span先頭は、inspectで見るべき位置と一致しないことがある

代表的なprobe:

| case | primary span先頭でのhover | 判定 |
| --- | --- | --- |
| E0401 `expected Int, got String` | 多くの場合String literalや関連expressionの型が取れる | 比較的良い |
| E0304 or-pattern binding | constructor `A`のtype `S`が返り、binding `a`/`c`ではない | curatedな位置説明が要る |
| E0306 type-test scrutinee | arm binder `s:String`が返り、scrutinee `n`ではない | primary span案内には向かない |
| E0407 ambiguous record | `?a`が返る | 単体ではほぼ役に立たない |
| E0408 unresolved labeled callee | type variable `a`が返る | unknownである確認にはなるが情報は薄い |
| E0409 function equality | `Int -> Int`が返る | 良い |
| E0418 spread-not-record | 全体callの型が返り、spread operandではない | curatedな位置説明が要る |
| E0507 invalid conversion | conversion全体のtarget typeが返る | 比較的良い |
| E0510 non-function adapter argument | `Go` module hitになりtypeなし | primary span案内には向かない |
| E0511 invalid field assignment | assignment全体が`Unit` | primary span案内には向かない |
| E0513 `Go.nil` | `Go` module hitになりtypeなし | primary span案内には向かない |

## error codeごとの適性

### explain entryへcurated案内を載せる候補

「inspectすれば次の一歩になるが、見るべき位置はcodeごとに説明が要る」もの。prototypeではこのグループにだけ短い節を足すのがよい。

| code | 案内すべきinspect対象 | 価値 |
| --- | --- | --- |
| E0304 | or-patternの各alternativeがbindする同一名variable | bindingごとの型差を確認できる |
| E0306/E0307/E0308/E0309 | type-test matchのscrutineeと必要ならarmのtype名 | scrutineeがinterfaceかどうか、Go表現で重複する型を確認できる |
| E0401 | mismatchを起こしたsubexpression、operand、argument | inferred typeとexpected typeのずれを局所化できる |
| E0404/E0406/E0408 | module qualifierではなくcallee memberまたはcallee式 | labeled parameterを持つ関数型を確認できる。E0408ではunknownなことの確認に留まる |
| E0409 | `==`の左右operand | function/type variableを含む型を確認できる |
| E0410/E0411 | `try`式そのものではなく、呼んでいるcalleeまたはResultを返す宣言 | `try`式hoverはpayload typeに見えることがあるため、Result全体を持つ対象を見る必要がある |
| E0418 | `~..`の後のspread operand | operandがrecordでないことを確認できる |
| E0502 | method call風に書いたreceiver | receiverがGom型かGo型かを確認できる |
| E0507/E0508 | conversion operand/target、generic type argument周辺 | Go conversion/constraintに効く型を確認できる |
| E0509 | extern entryとGo memberのsignature位置 | view-compatibleでない型を比較できる |
| E0510 | `Go.funcN`へ渡したfunction argument | arityやGom-only typeを確認できる |
| E0511 | assignment文全体ではなくreceiverの`ptr.Field`前半 | receiverが`Ptr T`かどうかを確認できる |
| E0514 | `Go.try_as`のoperandとascription target | operandが`Go.Any`か、targetが`Option T`かを確認できる |

### 条件付き・弱い候補

| code | 理由 |
| --- | --- |
| E0301/E0302 | scrutinee typeを見る意味はあるが、diagnostic自体がmissing patternや重複の説明を持ち、inspectの追加価値は小さい |
| E0407 | ambiguous recordではhoverが`?a`にしかならない。candidate declarationはdiagnostic labelsが既に示す。inspectを案内しても利益が薄い |
| E0513 | errorがnil-ableでない型名を既に示し、primary位置は`Go` module hitになる。annotation位置を見ればよいが追加価値は小さい |
| E0701/E0801 | messageがgot typeを示す。block tailやtest bodyの型確認は可能だが、一般的なtype mismatchほど需要が明確でない |

### 案内しない候補

- syntax/parse系（E0101-E0106、E0204）: parse errorではtyped ASTへ到達せず、inspect自体が使えない
- driver/toolchain系（E0001-E0005、W0003/W0004）: source positionの型確認ではなく、出力path・toolchain・directive運用の問題
- name resolution系（E0201-E0203）: undefined nameにはinspect対象symbolがなく、diagnostic側が候補やsafe fixを既に持つ。duplicate definition/import failureもtype確認の問題ではない
- E0303: refutable/irrefutableはpattern形状の規則であり、型を見ても解決しない
- E0402/E0403/E0405/E0412-E0417/E0419/E0420: messageが型または規則を直接示す、またはblock/annotation/scope/declarationの規則の問題で、inspectより本文説明が必要。E0403では回復型がmisleadingになることをprobeで確認した
- E0501/E0504/E0505/E0506/E0512/E0515/W0501/W0502: unrepresentable symbolはinspect対象として露出しない、または配置/directive/contractの問題
- package/interface/codegen系（E0601-E0609、W0602）: `.gomi`やpackage layout、emitted Go名の問題。package interfaceには`gom info`があり、exact-position type inspectionの主題ではない
- concurrency/test/lowering/evaluator系（E0702-E0705、W0701/W0702、E0802/E0803、W0801、E0901-E0907、W0901、E9001-E9006）: control-flow、attribute、initialization、runtime evaluatorの問題が中心で、inspectが次の行動にならない

## 実装案の比較

| 案 | 内容 | 利点 | 問題 | 判定 |
| --- | --- | --- | --- | --- |
| E1. explain entryへのcurated案内 | 上記候補codeの`explanation`に、inspect対象とコマンド形を1短節追加 | compile textの既存explain導線から1ホップで発見できる。JSON/text両方で同じ説明が出る。位置を誤導しない | compile error画面そのものには新情報が出ない | 第一候補 |
| E2. E1 + compile textのgeneric案内 | 高signal codeだけ、text trailerに`gom inspect hover --loc FILE:LINE:COL --json`のgeneric案内を1行追加 | compile errorから直接発見できる | どのcodeへ出すかのnoise調整が要る。spec 12 item 11とtext renderer testの変更が要る | 必要ならE1の後 |
| E3. compile errorがexact `--loc`を提示 | primary spanまたはlabelからcommandを生成 | 一番手軽に見える | probeのとおりprimary span先頭が正しいinspect対象と一致しない。codeごとにtarget位置のownershipを持たせると診断設計が大きくなる | 現状は不採用候補 |
| E4. JSON diagnosticへinspect hint/data追加 | machine consumer向けにhintを構造化 | agentには便利な可能性 | JSONには既にline/colがあり重複する。`data` schema/fixtureを広げる割に発見性はagent guide/explainで足りる | 現状は不採用候補 |

## 実装結果

E1を実装した。

1. `internal/diag/codes.go` の20 code（E0304、E0306-E0309、E0401、E0404、E0406、E0408、E0409、E0410、E0411、E0418、E0502、E0507-E0511、E0514）へ、codeごとのinspect対象と `gom inspect hover --loc FILE:LINE:COL --json`、best-effort caveatを追加した
2. `go test ./internal/diag -run TestErrorCodesDocInSync -update` で `docs/error-codes.md` を同期した
3. `TestInspectGuidanceEntries` で、案内を持つcurated setと、E0301/E0402/E0403/E0407/E0513のように案内しないrepresentative setを固定した。baseの`codes.go`では20件のmissing guidanceでredになり、実装後はgreenである
4. compile error text renderer、diagnostic schema、diagnostic dataは変えていない
5. `go run ./cmd/gom explain -format text E0404` で、callee memberを見るべき旨とコマンド形がtext explanationへ出ることを確認した
6. E0509のfixtureを孤立した一ファイルpackageへcopyし、extern entryの`Option` type occurrenceへhoverすると、`compile_ok:false`で`Option`の型情報が返ることを確認した。testdata/spec上で直接実行するとsibling file群が1つのpackage unitになり、今回のfixture単体の検証には使えない

E2（compile textへのgeneric案内）へ進める場合は、対象codeをさらに `E0401` / `E0409` / `E0507` 程度へ絞り、exact positionではなくgeneric commandをtext trailerへ出すかを別waveで決めるべきである。

## 残る論点

- `compile_ok:false`の意味は各entryで短くbest-effortと明示した。`gom inspect`自体のdoc/usageへより詳しく書くかは別判断
- error code explanationに操作手順を入れる文化を広げすぎないため、inspect案内は「型やdefinition確認が自然な次行動のcode」に限定する必要がある
- compile textへの直接案内は、E1を使った実利用でexplain経由では不足が分かってから判断するのがよい
- E0408とE0509はinspectで得られる情報が他codeより薄い。prototypeの実利用でnoiseと感じるならcurated setから外す

## 完了前確認

lane branch上で実施済み:

- `gofmt -l .`: 出力なし
- `go vet ./...`: pass
- `go test ./...`: pass
- `sh scripts/check-sumtype.sh`: pass
- `sh scripts/check-staticcheck.sh`: pass
