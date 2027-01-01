# wave119 lane C: editor surface inventory follow-up検証

- 日付: 2027-01-01
- 対象: `EDITOR-SURFACE-UPDATE-1`
- decision: [Emacs surface inventory browser](../decisions/2027-01-01-editor-surface-inventory.md)

## 実施内容

対象editor拡張はrepo内に存在するEmacs `gom-mode`とした。VSCode extensionやLSPは対象外である。

`gom-mode`へ`M-x gom-surface`を追加した。current bufferのdirectoryで`gom surface DIR`を実行し、`gom.surface.v1` inventoryをread-onlyな`gom-surface-mode` bufferへtabulated listとして表示する。列は`Kind` / `Name` / `Visibility` / `Go` / `Logical` / `File`。`g`でrefresh、`RET`で現在rowのfull summaryをecho areaへ出す。長いlabel付きlogical signatureが列幅で切れても確認できる。

editor側はconsumerとしてJSONを読むだけで、generated Go fileや`.gomi`を書かない。`gom` executableがない場合やcompile error時は`user-error`で通知する。

## テスト

`editor/emacs/test/gom-mode-test.el`へ次を追加した。

- inventory JSONからtabulated entriesを作り、member / method / record fieldの表示名、visibility、Go facet、label付きlogical signatureを固定
- render bufferが`gom-surface-mode`でread-onlyになり、`RET`のecho area summaryにlogical signatureが出る
- 実際の`gom surface testdata/surfacematrix`をparseできる

Emacs 27.1で実行したsurface testは3/3 pass。

```text
Running 3 tests (selector "gom-mode-surface")
   passed  1/3  gom-mode-surface-entries
   passed  2/3  gom-mode-surface-live
   passed  3/3  gom-mode-surface-render-buffer
Ran 3 tests, 3 results as expected, 0 unexpected
```

`gom-mode.el`のbyte compileもexit 0。Emacs 27にはtree-sitterがないため既存どおり`treesit-*`に関するwarningは出るが、lane Cで追加したsurface browserにwarning/errorはない。batch smokeでは`gom-surface`が`testdata/surfacematrix`の43 rowを`gom-surface-mode`で表示し、compile error inputではdiagnostic message付きの`user-error`になることを確認した。

## 既存のeditor test failure

`make test-regex`全体では、lane C以前からある`gom-mode-indent-formatted-files` failureが残る。対象は`testdata/fmt/match_complex_scrutinee.out.gom`のregexp fallback indentationで、wave118 merge後の`4b5126eb` worktreeでも同じfailureを再現した。今回のsurface browser変更とは独立なので、このlaneでは直していない。lane Cのsurface testは上記のとおりpassする。

## 検証コマンド

compiler/repo checksはpass。Emacs側はsurface selectorのみを完走確認し、`make test-regex`全体の既存indent failureは上記のとおりlane外の既存件として残す。

```sh
gofmt -l .                    # 出力なし
git diff --check              # pass
go vet ./...                  # pass
sh scripts/check-sumtype.sh   # pass
go test ./...                 # pass
cd editor/emacs && emacs --batch -Q -L . -f batch-byte-compile gom-mode.el  # exit 0（Emacs 27のtreesit warningのみ）
cd editor/emacs && PATH=/tmp/gom-bin:$PATH emacs --batch -Q -L . -l test/gom-mode-test.el --eval '(ert-run-tests-batch-and-exit "gom-mode-surface")'  # 3/3 pass
```
