# wave123 lane A: legacy `.gomi` directive retire 検証

- 日付: 2027-01-02
- lane: wave123 A / `GOMI-LEGACY-DIRECTIVE-RETIRE-1`
- decision: [gomi-legacy-directive-retire](../decisions/2027-01-02-gomi-legacy-directive-retire.md)

## red-first

実装前に `TestInfoDropsRetiredAbstractPrivateDirectives` を追加し、legacy `//gom:private` / `//gom:abstract` を持つ prior `.gomi` に対して `gom info` を実行した。初回実行は W0013 が出ず warnings 0 のまま regenerate されるため失敗した（`retired directive warning fragment "\"code\":\"W0013\"" missing`）。この red を確認してから実装した。

## 実装した境界

- `.gomi` の bare `type T` だけを abstractness contract とする。`//gom:abstract` は再生成へ出さない。
- `.gomi` へ宣言を書かない absence だけを hidden visibility とする。`//gom:private` reader、exact/durable claimの解釈、repair/migration専用の公開面比較を撤去した。
- `abstract` / `private` headはknown directiveのまま retired tombstoneとして扱う。unknown directive preservationへは載せず、W0004の typo候補にも出さない。
- main moduleの`.gomi`ではinterface fileごとに1回だけW0013を出す。`data.directives`はfile内に存在するretired headのsorted list、spanは最初のretired行とする。`.gom`へ置いた場合は従来どおりW0009のfile-kind warningとする。外部dependency `.gomi`ではmetadata warningを抑止する既存挙動を変えない。
- `--repair-private` / `--drop-private-claims`をCLIから撤去した。`--positive-only`はscript互換flagとして残る。
- W0005 / W0006 / W0008 / E0611はretired codeとして説明だけを残し、番号を再利用しない。E0006 / E0610 / bare abstract typeのshape保存 / hidden type参照検査は残る。

## 挙動確認

legacy行を持つ一時packageで `gom info` を実行すると、W0013が1回だけ出てexit 0、warnings 1で再生成された。3行のlegacy directive（private 2、abstract 1）に対して重複警告はなかった。再生成後の `.gomi` は次の形で、bare abstract typeとpositive public surfaceだけを残し、legacy行とclaim専用importを落とした。

```gomi
package lib

type Public = { value: Int }

type Opaque

fn public (x: Public) -> Int
```

2回目の `gom info` はW0013なし・無差分だった。legacy行が残るmain moduleへの `gom check` でも、interface compileとdependency compileの重複経路でW0013が2件へ増えないことを確認した。external dependency `.gomi`ではW0013を含むmetadata warningが出ないCLI regressionを残した。bare abstract sum type、bare abstract alias、hidden type参照のE0006、positive-only contract violation、import alias spelling carryの既存regressionは残した。

## fixture / docs / artifact

- 新規spec fixture: `testdata/spec/W0013_retired_gomi_directives/`
- W0004 fixtureはretired `private`候補を出さないことを避けつつ、candidate機能を`mutable` typoで維持
- W0009 fixtureは`.gom`内ではretired headも従来どおりfile-kind warningであることを維持
- `testdata/fmt/interface_directives.*`からlegacy private行を除去
- spec / design / README / release runbook / migration guide / gom-agent-guide / error-codes / decisions READMEを更新
- gom repository内dogfood artifactの`examples/module-layout/textkit/textkit.gomi`と`tutorial/26-packages-tooling/fraction/fraction.gomi`から`//gom:abstract`行を除去

## first-party scan

gom repository内のlive `.gomi`では、W0013専用spec fixtureを除く`//gom:abstract` / `//gom:private`は0件である。

external projectへのPR作成はlane scope外だが、live scanではまだ次が残っている。これらは新toolchainで再生成したときW0013後にdropされるlegacy artifactで、compiler/specのclose条件とは分ける。

- selfish `internal/internal.gomi`: `//gom:abstract App`（scan commit `6c03aa4`）
- gom-usecases `goparser/scanner/scanner.gomi`: `//gom:abstract ScannerState`（scan commit `ec739cb`）

## 検証コマンド

後述のPR作成時点で次を実行した。

```sh
git diff --check
sh scripts/check-sumtype.sh
gofmt -l .
go vet ./...
go test ./...
go test ./internal/build -run 'TestSpec/W0013|TestSpec/W0004' -count=1
go test ./cmd/gom -run TestInfoDropsRetiredAbstractPrivateDirectives -count=1
```
