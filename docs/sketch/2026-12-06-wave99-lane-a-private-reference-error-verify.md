# wave99 lane A 検証: existing public memberのprivate参照error

- 目的: prior `.gomi`に明示public declarationがあるmemberがhidden typeを参照するとき、auto-private/auto-publishせず専用errorで再生成を止める
- 検証日: 2026-12-06

## 実装

`gom info`はexisting public memberのtyped surfaceがhidden same-package typeを参照するとE0006を出し、そのpackageのdraft outputを行わない。new public type draftだけは従来どおりW0007で抑止する。判定はrendered textではなくimplementation surfaceの型を辿り、type/type aliasは公開されるbody、fn/let/@method fnはsignatureを検査する。abstract typeとして維持される宣言はbodyを公開しないため対象外である。

write modeでは`.gomi`を更新せず、`-o -`ではdraftをstdoutへ出さない。diagnosticには`member`と`reference`をstructured dataとして載せる。

## 検証

`Hidden`へdurable private claimを持ち、prior public declarationが次のmemberを含むfixtureをCLI testで確認した。

- transparent type `Exposed`
- type alias `HiddenAlias`
- fn `use_hidden`
- let `hidden_default`
- `@method` fn `use_hidden_method`
- 複数名を束縛するtop-level `let`の各bound member

結果:

- 5 memberともE0006になり、`member`/`reference` structured dataを持つ
- W0007は出ない
- write modeでは`.gomi`がbyte-for-byte unchanged
- `-o -`ではexit 1、stdoutは空、stderrにE0006が出る
- 従来のnew public type draft suppressionのW0007 CLI testは引き続きpass
- `//gom:abstract`でbodyを公開しないexisting public typeはE0006/W0007を出さずabstract declarationを維持する

## 完了前確認

実施: `gofmt -l .`空、`go vet ./...`、`go test ./...`、`sh scripts/check-sumtype.sh`、`sh scripts/check-staticcheck.sh`。
