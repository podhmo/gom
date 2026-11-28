# wave58 lane A: 未 import Gom stdlib module candidate 実装の検証

- 日付: 2026-11-28
- 対象: E0201 `namespace: "module"` の unresolved qualifier に対する stdlib short-name candidate

## red fixture

main 相当の worktree に今回の `.gom` / `.expected.json` だけをコピーし、実装なしで `go test ./internal/build -run 'TestSpec/E0201_stdlib_module_exact' -count=1` を実行すると red になった。

```text
diagnostics[0].data["candidates"]: key missing from actual data
diagnostics[0].notes[0]: expected note not found: "add import \"list\" to use the standard library package (...)"
```

同じ入力の実装前 JSON は `{"name":"list","namespace":"module"}` だけを持ち、`candidates` も import 手順 note もなかった。

## 実装

- `resolve.Config.ImportableModules`（short name → canonical path）を追加し、`build.Options` から注入する
- `gomimport.StdlibModulePaths` が `stdlibPaths` の copy を返し、CLI と spec fixture harness がそれを供給する
- `undefinedQual` だけが candidate を付ける。`notModule` は対象外のまま
- exact match は import 忘れとして `match: "exact"` / `edit_distance: 0` を返し、typo candidate を兼ねない
- OSA 距離 1 は `match: "typo"` / `edit_distance: 1` を返し、距離昇順・名前昇順に最大 3 件へ truncate する
- note は short name を主語にし、canonical path を 1 回だけ示す。`fixes` は付けない
- 候補名が module でない名前または別 package の module名として束縛されている場合は候補から外す。同じ stdlib package が import 済みなら import 手順を省略し、重複定義へ誘導しない

## fixture / test

- positive exact: `testdata/spec/E0201_stdlib_module_exact.gom`
- positive typo: `testdata/spec/E0201_stdlib_module_typo.gom`
- negative（距離 2 以上）: `testdata/spec/E0201_stdlib_module_negative.gom` — `data_absent` で candidate 非出力を固定する
- already imported: `testdata/spec/E0201_stdlib_module_typo_already_imported.gom` — typo 指摘は残し、重複 import 手順は出さない
- name collision: `testdata/spec/E0201_stdlib_module_typo_name_taken.gom` — 候補名が別 package の module名なら candidate 自体を出さない
- JSON fixture: 上記 `.expected.json` が `data.candidates` / note を固定する
- text fixture: `cmd/gom.TestCheckE0201UnimportedStdlibModuleText` が text renderer の note を確認する
- truncation: `internal/resolve.TestImportableModuleCandidates` が注入 index で最大 3 件と exact 優先を確認する

stdlib short name 5件は互いに離れているため、実表だけでは自然な 3 件超え truncate fixture を作れない。truncate は注入可能な index の unit test で固定した。

## 確認

```sh
go test ./internal/resolve -run TestImportableModuleCandidates -count=1
go test ./internal/build -run 'TestSpec/E0201_stdlib_module' -count=1
go test ./cmd/gom -run TestCheckE0201UnimportedStdlibModuleText -count=1
```

## 残件

- import 追加の safe fix は付けない。挿入位置の設計は別 decision
- goimports 的な Go package 探索は対象外
- `notModule` など qualifier が解決済みの `namespace: "module"` 診断には候補を付けない
