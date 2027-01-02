# wave126 lane A: migration recovery UX 検証

対象: `MIGRATION-DIAGNOSTIC-HINT-1` / `GO-TOOLCHAIN-BUILD-GUIDE-1`

## Red-first

実装前に`TestCheckStdlibLabelsMigrationHint`を追加し、`str.slice 1 2 s`のlegacy positional callでmigration note / dataを期待した。初回実行は`legacy migration hints = 0, want 1`で失敗し、従来どおり2件のE0401だけが出ることを確認した。

## 実装

- finite migration tableを`internal/migration`へ分離し、`gom fix`とcheckerが同じ対象表を参照するようにした
- checkerはrewrite対象位置を1つ以上供給するsimple positional applicationだけを記録し、applicationそのものまたはtop-level argument位置の最初のE0401へnoteと`data.migration` / `data.function`を付ける
- typed tree上でpipeline `List.append`を除外し、rewrite不能なcaseへcodemod案内を出さないようにした
- `gom-agent-guide`へGo toolchain alignmentとE0203確認順を追加した

## 確認した挙動

| case | 結果 |
| --- | --- |
| `str.slice 1 2 s` | 最初のE0401に`gom fix -migration=stdlib-labels FILE|DIR...`のnote、`migration=stdlib-labels`、`function=github.com/podhmo/gom/stdlib/str.slice`。2件目のE0401は従来どおりnoteなし |
| `str.slice "x" ~hi: 2 s` | already-labeled callなのでmigration noteなし |
| `xs \|> List.append [2]` | finite rewrite対象外なのでmigration noteなし |
| `str.slice 0`だけのpartial application | rewrite対象位置を供給していないためmigration noteなし。既存の`unfilled_labels` noteは出る |
| `gom fix -migration=stdlib-labels` | 既存migration fixtureが同じrewriteを維持 |

## End-to-end確認

gom#853と同じ`str.slice 0 10 lit`形で、最初のE0401にmigration noteと`data.migration` / `data.function`が出ることを確認した。同じファイルへ`gom fix -migration=stdlib-labels`を実行すると`~hi:`が挿入され、後続の`gom check`が成功した。`-format text`でも最初のE0401へ同じnoteが描画される。

## 検証コマンド

- `go test ./cmd/gom -run 'TestCheckStdlibLabelsMigrationHint|TestFixStdlibLabelsMigration' -count=1`: pass
- `go test ./internal/build -run 'TestSpec/E0401_stdlib_label_migration_hint' -count=1`: pass
- `gofmt -l .`: 出力なし
- `git diff --check`: pass
- `go vet ./...`: pass
- `go test ./...`: pass
- `sh scripts/check-sumtype.sh`: pass（canary検出あり、exit 0）
- `sh scripts/check-staticcheck.sh`: pass

## 残件・境界

- noteはapplicationそのものまたはtop-level argument位置のE0401にだけ付ける。argument内部の独立した細かいspanへは付けないが、whole-expression argumentの型エラーはlegacy call形状の一部としてnote対象になりうる。
- noteはcodemodの存在を示すsignpostであり、そのE0401自体が必ず修復されることを意味しない。rewrite対象外のpipeline `List.append`やalias変数経由callは従来どおり手動migrationである。
- Go toolchain mismatchの自動修復は入れていない。guideへ確認順とbinary再buildルールを書くに留めた。
