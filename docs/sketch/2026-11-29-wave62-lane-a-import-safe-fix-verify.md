# wave62 lane A: E0201-4 import 追加 safe fix 検証

- 日付: 2026-11-29
- 状態: 検証記録（規範ではない）
- lane scope: 未 import stdlib module candidate へ default short-name import の safe fix を付ける

## 実装

- unresolved module qualifier の先頭 import candidate に `add import "<name>"` の safe fix を付けた
- edit 生成は resolver が `syntax.File` の import 列・comment・layout から計算する
  - import あり: gom fmt と同じ path・Go flag・name 順の位置へ 1 行挿入
  - import なし: 最初の declaration の前に `import "x"` と空行を挿入
  - 連続する own-line `//` / `///` comment は直後の import/declaration に付随するものとして、comment block の前へ挿入して ownership を保つ
  - block comment が contiguous leading trivia に絡む場合は ownership を安全に決められないため fix を付けない
  - 既存 import 列が既に非 canonical で、1 挿入では canonical sort を作れない場合は fix を付けない
- alias import を含め、同じ stdlib package が既に import 済みなら重複 import の note/fix を付けない
- `gom fix` は `diag.ImportEdit` metadata を使い、同じ import の複数 diagnostic を dedup し、同一点 insertion を canonical sort で連結する。新規 import group では最後の import だけが declaration 前の空行を担う

## fixture / 検証

- 実装前に 4 fixture を追加して red を確認した
  - `E0201_stdlib_module_fix_no_import`: fix 未実装で failure
  - `E0201_stdlib_module_fix_comment_sort`: fix 未実装で failure
  - `E0201_stdlib_module_fix_block_negative`: 期待どおり fix なし
  - review 後追加の `E0201_stdlib_module_fix_trailing_block_negative` / `E0201_stdlib_module_fix_same_line_negative`: 期待どおり fix なし。`E0201_stdlib_module_fix_leading_block` はコメント開始位置への挿入を安全側へ残す positive fixture
  - `E0201_stdlib_module_fix_alias_negative`: alias import でも import note が出て failure
- 実装後は上記 spec fixture が pass
- `cmd/gom` end-to-end
  - 同一 import の重複適用が 1 件へ dedup される
  - `option` → `list` の利用順でも `list` → `option` の canonical 順に挿入される
  - 新規 import group の declaration 前空行が重複しない
  - line comment ownership が保たれる
  - alias import 済み package へ重複 import が入らない
- file 指定の `gom fix` は direct sibling `.gom` を package-unit name resolution にだけ含め、write allowlist は明示 input に限定する。兄弟 file の `result` record が stdlib `result` import fix を抑え、sibling 内の safe fix も適用されないことを CLI test で確認。sibling lookup は glob ではなく directory entry 走査なので `[` を含む directory でも壊れず、`gom fix` の compile grouping だけは相対/絶対 path を canonicalize して同一 directory へ寄せ、build/interface/cache の path 契約は変えない。write identity は symlink 解決後の physical path を使い、relative/absolute input は dedup、directory alias 経由の同一物理 file への import insertion は 1 回へ merge する
- `go test ./internal/resolve ./internal/build ./cmd/gom` — pass
- spec §12、design §2.3、error-codes、decision index を同期

## 残件

- build tag や package 条件付きの sibling `.gom` をどう解釈するかは未決。現行は directory/package unit の前提どおり direct sibling をすべて resolution context に入れる

- declaration が 1 件もないファイルでは safe な declaration boundary がないため fix を出さない。需要が出たら package clause 直後の空白正規化を別途設計する
- 既存 import 列が非 canonical な場合の並べ替えは gom fmt の責務とし、safe fix は挿入だけに限定する
- package 句と同じ行にある既存 import、または次行まで続く trailing block comment の中には safe fix を挿入しない。どちらも conservative に fix なしへ倒す。block comment の開始位置そのものはコメント外なので挿入を許可する
- typo candidate が複数ある場合でも自動適用対象は従来の先頭候補だけ。複数候補の選択 UI は `gom fix` の単一パスモデルに入れない
