# wave79 lane B platform条件付き`.gom`ファイル名の拒否診断 検証

- 日付: 2026-12-03
- lane: wave79 B（BUILD-TAG-REJECT）
- 対象: [platform-constrained-gom-files](../decisions/2026-12-03-platform-constrained-gom-files.md) の実装

## 実装

- 新規error code `E0004`（PhaseDriver）: `.gom` の base nameが `_GOOS`/`_GOARCH`/`_GOOS_GOARCH` suffixで終わるファイルをcompile前に拒否
- 判定は go/build の `goodOSArchFile` に揃えた: 末尾のunderscore区切り要素がknown GOOS/GOARCHに一致する場合だけ。`value_helper.gom` や known list外のsuffixは制約ではなく通常どおりcompileされる
- GOOS/GOARCH listはgo/buildの既知値をstatic mirror（廃止済みの `armbe`/`sparc64` 等も旧fileのconstraintとして有効なため残す）
- 検出位置は `build.Compile` / `CompileFiles` の driver boundary（`pathDiags`と同じ箇所）なので、CLI全commandとtransitive dependency emitの両方をcoverする
- メッセージは1行でガイドを兼ねる: "write the platform-specific implementation in Go backing an @extern declaration"。詳細な手順は `gom explain E0004` のExplanationが `@extern` backingパターンとdecisionへ誘導する

## fixture改名

`_arm` は GOARCH なので、既存spec fixtureの `E0302_lit_vs_record_arm` / `E0302_unreachable_arm` / `ok_go_any_if_arm` が正しく拒否対象になった。Goでも `x_arm.go` はarm専用fileであり、拒否はGo-faithfulな動作。3件を `_matcharm`  suffixへ改名し、expected.json内のspan fileも更新した。repo内の他 `.gom` に制約suffixはないことを全件scanで確認。

## 検証

- spec fixture `E0004_platform_linux` 追加: E0004が出てcompileが止まることをpin
- `/tmp/gom-buildtag-probe`（wave78 lane Tのprobe再利用）: `value_linux.gom`/`value_windows.gom` が両方E0004になり、従来のsilentな意味論不一致が早期診断へ変わったことを確認
- `value_helper.gom` 相当の非制約suffixは影響なし（既存fixture群がpass）

## 残件

- `_test.gom` は `x_test.go`（test-only file）を生成する別種のfilename conditionalで、今回のdecision scope外。同じ構造の齟齬がありうるためimplementation-gapsへ登録する

## checks

- `gofmt -l` 空、`go vet` pass、`go test ./internal/build ./internal/diag` pass。`go generate ./internal/diag` でerror-codes.md同期済み
