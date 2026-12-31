# wave116 lane G検証 — directive metadataのfail-safe warning

- 日付: 2026-12-31
- lane: [wave116 prompts](2026-12-30-wave116-prompts.md) G
- 状態: 検証メモ（規範ではない）

## 問い

`//gom:role-method`のguard typo・payloadなし・非`@method`付着をmain module `.gomi`でwarningへできるか。併せて、`.gom`へ置かれた`.gomi`専用directive、payload typo、head token prefix overmatch、連続する2個目のattributeについて、warning/errorの境界を決めて実装できるか。

## 決めた境界

[decision](../decisions/2026-12-31-directive-metadata-warnings.md) に記録した。要点は次のとおり。

- file kind mismatch、detached directive、付着した宣言種の不一致は W0009 warning。
- `noescape` / `result-notaint` / `mutable` / `abstract`のpayload形状またはguard名不一致は W0010 warning。
- `//gom:role-method`のpayloadなし、非`@method`付着、guard名不一致は、visibilityを変えるclaimなので説明を分けて W0011 warning。
- 外部依存`.gomi`ではW0004と同じくこれらのmetadata warningを黙って無視し、main moduleまたは明示入力では報告する。
- `embedded`のようなidentifier continuationは`embed`ではなくunknown directiveとしてだけ扱う。`embed"x"`のようなglued payloadは従来どおりmalformed embedである。
- 連続する2個目のattributeはgrammarのhard constraintなのでwarning化せず、専用messageのE0101 errorとする。

## 実装した内容

- clean parse後の`validateGomDirectives`をsingle-file / multi-file compile双方へ入れ、登録済みdirectiveのfile kind、付着、対象宣言、payloadを検査するようにした。
- `.gomi`をimportするloader経路ではwarningを`OnDiagnostics`へforwardし、同じwarningがinterface compile / dependency load / report aggregationで重複しないよう出力直前にdedupするようにした。
- `gom info`が既存`.gomi`をseedとして読む経路でもW0009 / W0010 / W0011を報告するようにした。directiveの意味解釈や再生成保持規則は変えていない。
- `embedBefore`とformatterのpositional preservationをtoken境界付きのembed判定へ揃えた。`//gom:embedded hello.txt`はE0512へ乗らずW0004だけになり、`//gom:embed"hello.txt"`は従来どおりE0512である。
- 2個目のattributeを`only one attribute may apply to a declaration, found a second attribute`というE0101へした。
- spec付録Aと`//gom:role-method`の説明へwarning境界を反映し、W0009 / W0010 / W0011をdiagnostic catalogへ登録した。

## 検証

- red確認: 追加したspec fixture / CLI testは期待値未作成またはwarning未実装では失敗した。
- `go test ./internal/build -run 'TestSpec/(W0009_gomi_directive_in_gom|W0009_gomi_directive_multifile|W0004_embedded_unknown_directive|E0512_embed_glued_pattern|E0101_second_attribute)' -count=1`
- `go test ./cmd/gom -run 'Test(CheckWarnsMalformedInterfaceDirectives|CheckIgnoresUnknownDirectiveInExternalModuleGomi|InfoWarnsMalformedRoleMethodSeed)' -count=1`
- `go test ./internal/format -run TestGolden/embed_head_boundary -count=1`
- `go run ./cmd/gom check stdlib/list/list.gomi stdlib/cmp/cmp.gomi examples/module-layout/textkit/textkit.gomi` — warnings 0。現行のvalidなmachine/handwritten interfaceをnoiseなく通ることを確認した。
- 手動probe: guard `fir` / target `fire`の`.gomi`でW0011が1件出てcompileは成功する。
- `go generate ./internal/diag`
- `go generate ./internal/tool/decisionsdoc`
- `gofmt -l .`（出力なし）
- `go vet ./...`
- `go test ./...`

## 残件・scope外

- malformed known directiveを再生成後もverbatim保持するかは変えていない。現状は`gom info`がwarningを出し、従来どおりscannerが消費できないknown directiveは再生成で落ちうる。
- `//gom:private`のlegacy declaration payload自体の構造検査は入れていない。既存のW0005 / W0006の領域である。
- `//gom:abstract` / `//gom:private` retire、directive意味の再設計、unknown `.go` directive全般の警告はlaneのscope外である。
- parse errorのあるfileではdeclaration attachmentを確定できないため、このmetadata validationは実行しない。
