# wave118 lane B verification — malformed directive scanner semantics

## 結論

malformed known directiveはscannerへ供給しない方針を採用した。`mutable` / `noescape` / `result-notaint` scannerはparsed target declarationのkindとguard名を確認し、wrong-targetまたはguard-mismatch lineをimporter semanticsとcanonical regeneration carryの両方から外す。wave117 lane Dのverbatim preservationは残るため、broken原文だけが1か所へ残り、canonical carryとの重複は起きない。

## decision

[docs/decisions/2027-01-01-malformed-directive-scanner-semantics.md](../decisions/2027-01-01-malformed-directive-scanner-semantics.md)

採用内容:

- `//gom:mutable <name>`は直上の同名`type`へ付いたときだけ消費する
- `//gom:noescape` / `//gom:result-notaint`は直上の`fn` / `let`がguard名を束縛するときだけ消費する
- malformed lineはwarningどおりsemanticsを持たず、positive-only regenerationではpositional preservationだけが残る
- dedup規則は追加しない。canonical carryが発生しないため不要である

## red-first

実装前に追加した検証:

- `TestScanDirectiveRequiresMemberTargetAndGuard`: wrong-target、guard mismatchを含む入力で、現行scannerは`Queue` / `wrong`も消費してfailした
- `TestScanMutableRequiresTypeTargetAndGuard`: wrong-targetの`Queue`とguard mismatchの`Wrong`を現行scannerは消費してfailした
- `TestInfoMalformedMutableDoesNotDuplicateCanonicalCarry`: malformed原文とcanonical carryの両方が出る重複を確認するCLI regression testを追加した

## 実装後の検証

```sh
go test ./internal/iface -run 'TestScan(DirectiveRequiresMemberTargetAndGuard|MutableRequiresTypeTargetAndGuard|DirectiveAttachesToAttributeLine|MutableRequiresAttachment)' -count=1 -v
go test ./cmd/gom -run TestInfoMalformedMutableDoesNotDuplicateCanonicalCarry -count=1 -v
go test ./internal/gomimport -run 'TestLoad(Noescape|ResultNotaint|Mutable)' -count=1 -v
go test ./internal/iface ./internal/gomimport ./internal/stdlib ./cmd/gom -count=1
gofmt -l .
go vet ./...
go test ./...
```

結果はすべてpass（`gofmt -l .`は出力なし）。

## 検証した振る舞い

- wrong-targetの`//gom:mutable Queue`は同名typeへ適用されない
- guard mismatchの`//gom:mutable Wrong`は`type Queue`へ適用されない
- wrong-target / guard mismatchの`//gom:noescape` / `//gom:result-notaint`は消費されず、gomimportのmember metadataにも反映されない
- `@extern` attribute lineへ付いたvalid directiveは引き続き消費される
- regenerationではmalformed `//gom:mutable Queue`が1回だけ残り、canonical carryと重複しない
- metadata warningは引き続きseed compileで出る

## 残存制限

- 偶然効いていたmalformed directiveは無効になるbreaking changeである。利用者はwarningに従ってdirectiveを正しい宣言へ付け直す必要がある
- scannerはdirective意味の再設計をしない。legacy private claim reader、unknown `.go` directive warning、extern signature drift時のcarry規則はscope外である
- `let`が複数の名前を束縛する場合、directive guardがそのいずれかへ一致すればscanner入力として消費する。個別のmemberへ付ける表記の再設計はしない
