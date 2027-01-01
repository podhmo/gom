# wave120 lane A: Emacs regexp fallback multi-line match scrutinee indentation検証

- 日付: 2027-01-01
- 対象: `EMACS-REGEX-INDENT-MATCH-SCRUTINEE-1`
- 前提確認: [Emacs 31 gom-mode検証](2027-01-01-emacs31-gom-mode-verify.md)

## red確認

実装前のwave120 lane A branchで、Emacs 31.1のregexp fallback suiteを実行し、既存どおり`gom-mode-indent-formatted-files`が`testdata/fmt/match_complex_scrutinee.out.gom` line 11でredになることを確認した。期待は`"  A n -> n"`、実際は`"    A n -> n"`だった。

```text
Ran 18 tests, 16 results as expected, 1 unexpected, 1 skipped
FAILED gom-mode-indent-formatted-files
```

## 実装

regexp fallbackのbracket base計算を調整した。`{`が同じ行のclose paren直後へ来るときは、matching open parenがある行のindentationをbrace baseに使う。これにより、

```gom
fn parse_simple_statement_mode_for_repro (parser_state: Int) (simple_statement_mode: Int) -> Int = match (parse_start
  parser_state) {
  A n -> n
  B n -> n
}
```

のように、scrutineeのclose parenと`{`がcontinuation lineへ来ても、brace innerをcontinuation line基準の4 columnではなくmatch statement開始基準の2 columnへ寄せる。closing braceもmatch statement開始の0 columnへ揃う。

tree-sitter indent ruleとformatter layoutは変更していない。

## 検証

Emacs 31.1 + tree-sitter runtime 0.25.10で確認した。

- regexp fallback suite: 18件中17 pass、0 unexpected、1 skip。skipは意図どおり`gom-mode-treesit-active`
- byte compile: exit 0、警告出力なし
- `testdata/fmt/match_complex_scrutinee.out.gom`の再indent結果はformatted outputと一致
- tree-sitter suite: `gom-mode-treesit-active` / font-lock / surface browserはpass。`gom-mode-indent-formatted-files`はline 10のcall continuation indentが消える既知bug`EMACS-TREESIT-INDENT-CALL-CONTINUATION-1`でredのまま。lane A scopeどおりtree-sitter indentは直していない

```sh
go build -o /tmp/gom ./cmd/gom
(cd editor/emacs && PATH=/tmp:$PATH LD_LIBRARY_PATH=/opt/tree-sitter-0.25.10/lib EMACS=/opt/emacs31/bin/emacs make test-regex)  # pass
(cd editor/emacs && PATH=/tmp:$PATH LD_LIBRARY_PATH=/opt/tree-sitter-0.25.10/lib EMACS=/opt/emacs31/bin/emacs make test-treesit) # 別登録bug1件でred
(cd editor/emacs && LD_LIBRARY_PATH=/opt/tree-sitter-0.25.10/lib /opt/emacs31/bin/emacs --batch -Q -L . --eval '(byte-compile-file "gom-mode.el")') # exit 0
```

compiler/repo checksもpass。

```sh
gofmt -l .                    # 出力なし
git diff --check              # pass
go vet ./...                  # pass
sh scripts/check-sumtype.sh   # pass
go test ./...                 # pass
```
