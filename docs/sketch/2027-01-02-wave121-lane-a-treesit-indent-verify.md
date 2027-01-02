# wave121 lane A: Emacs tree-sitter call continuation indentation検証

- 日付: 2027-01-02
- 対象: `EMACS-TREESIT-INDENT-CALL-CONTINUATION-1`
- 前提確認: [Emacs 31 gom-mode検証](2027-01-01-emacs31-gom-mode-verify.md)

## red確認

実装前のwave121 lane A branchで、Emacs 31.1のtree-sitter suiteを実行し、既存どおり`gom-mode-indent-formatted-files`が`testdata/fmt/match_complex_scrutinee.out.gom` line 10でredになることを確認した。期待は`"  parser_state) {"`、実際は`"parser_state) {"`だった。

```text
Ran 18 tests, 16 results as expected, 2 unexpected
FAILED gom-mode-indent-formatted-files
```

同じrunの`gom-mode-surface-live`失敗は、PATH上の古い`gom`が`surface` subcommandを持たなかったためである。laneのred対象ではなく、新しくbuildした`/tmp/gom-bin/gom`をPATHへ置いた後続runではpassした。

## 実装

tree-sitter indent ruleへ`apply_expr`のcontinuation規則を追加した。line開始のlargest nodeが`app_arg`でparentが`apply_expr`のとき、applicationを含むstatement行のindentへ`gom-indent-offset`を足す。

これにより、

```gom
fn parse_simple_statement_mode_for_repro (parser_state: Int) (simple_statement_mode: Int) -> Int = match (parse_start
  parser_state) {
  A n -> n
  B n -> n
}
```

のclose paren直前argumentが、tree-sitterでは0 columnへ落ちずregexp fallbackと同じ2 columnへ揃う。regexp fallback、formatter layout、indent engine全体の再設計は変更していない。

## 検証

Emacs 31.1 + tree-sitter runtime 0.25.10で確認した。

- tree-sitter suite: 18件中18 pass、0 unexpected。`gom-mode-treesit-active`、font-lock、surface browser、formatted-file reindentを含む
- regexp fallback suite: 18件中17 pass、0 unexpected、1 skip。skipは意図どおり`gom-mode-treesit-active`
- byte compile: exit 0、警告出力なし
- `testdata/fmt/match_complex_scrutinee.out.gom`の再indent結果はformatted outputと一致

```sh
go build -o /tmp/gom ./cmd/gom
mkdir -p /tmp/gom-bin && cp /tmp/gom /tmp/gom-bin/gom
(cd editor/emacs && PATH=/tmp/gom-bin:$PATH EMACS=/opt/emacs31/bin/emacs make test) # regex/treesit両方pass
LD_LIBRARY_PATH=/opt/tree-sitter-0.25.10/lib /opt/emacs31/bin/emacs --batch -Q -L editor/emacs --eval '(byte-compile-file "editor/emacs/gom-mode.el")' # exit 0
```

compiler/repo checksもpass。

```sh
gofmt -l .                    # 出力なし
git diff --check              # pass
go vet ./...                  # pass
sh scripts/check-sumtype.sh   # pass
go test ./...                 # pass
```

## 残件

なし。call continuation修正はtree-sitter indentationに限定し、regexp fallbackとformatter layoutには手を入れていない。
