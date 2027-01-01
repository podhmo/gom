# Emacs 31 gom-mode検証（2027-01-01）

podhmo指定に従い、Emacs 31.1で`gom-mode`のbatch testとbyte compileを確認した記録。wave119 lane Cのsurface browser実装後、wave120 lane A実装前の基準確認。

## 環境

- Emacs: 31.1（`--without-x`、`--with-tree-sitter`でbuild）
- tree-sitter runtime: 0.25.10
- grammar: `tree-sitter-gom`の`src/parser.c`（tree-sitter v0.25.10でgenerate済み、ABI 15）
- `gom`: 検証時点の`main`からbuildしたものを`PATH`へ追加
- 実行時は`LD_LIBRARY_PATH`でtree-sitter 0.25.10を指す

このVMのapt `libtree-sitter-dev` 0.20.3はABI 14までで、ABI 15のgrammarをloadできない。0.20 headersでbuildしたEmacsを0.25 runtimeへ差し替えると`TSTreeCursor`のsize mismatch（0.20では24、0.25では32）により`treesit-subtree-stat`でabortする。Emacs本体も0.25 headersでbuildし、実行時も同系runtimeを使う必要がある。

## 実行コマンド

```sh
cd editor/emacs
PATH=/tmp/gom31-bin:$PATH \
LD_LIBRARY_PATH=/opt/tree-sitter-0.25.10/lib \
EMACS=/opt/emacs31-correct/bin/emacs \
make test-regex

PATH=/tmp/gom31-bin:$PATH \
LD_LIBRARY_PATH=/opt/tree-sitter-0.25.10/lib \
EMACS=/opt/emacs31-correct/bin/emacs \
make test-treesit

LD_LIBRARY_PATH=/opt/tree-sitter-0.25.10/lib \
/opt/emacs31-correct/bin/emacs --batch -Q -L . \
  --eval '(byte-compile-file "gom-mode.el")'
```

## 結果

- byte compile: exit 0。警告出力なし
- regexp fallback suite: 18件中16 pass、1 failure、1 skip
  - failureは`gom-mode-indent-formatted-files`の`testdata/fmt/match_complex_scrutinee.out.gom` line 11。期待`"  A n -> n"`、実際`"    A n -> n"`。wave120 lane Aとして採択済みの既存bug
  - skipは`gom-mode-treesit-active`。regexp suiteでは意図どおりtree-sitter grammarをloadしない
- tree-sitter suite: 18件中17 pass、1 failure
  - `gom-mode-treesit-active`はpassし、grammarはEmacs 31で実際にactive
  - font-lock、surface browser、flymake、format、imenu系はpass
  - failureは同じfixtureのline 10。期待`"  parser_state) {"`、`indent-region`後は`"parser_state) {"`となり、call continuationのindentが消える。これはregexp fallbackとは別のtree-sitter indentation bug
- Emacs 27ではskipされていた`gom-mode-font-lock-gom` / `gom-mode-font-lock-gomi`はEmacs 31では実行され、regexp/tree-sitter両suiteでpassした

## 結論

Emacs 31.1では、surface browserを含む`gom-mode`の主要機能はbatch test上で動く。wave120 lane Aの対象はregexp fallbackのarm indent failureのままとし、tree-sitter pathで新たに確認したcontinuation indent failureは別TODOとして追跡する。lane Aではtree-sitter indent redesignを行わないため、`make test-treesit`全体のgreenはlane Aの完了条件にしない。
