# Emacs `gom-mode`へsurface inventoryのread-only browserを追加する

- 状態: 採用（wave119 lane C prototype、[検証](../sketch/2027-01-01-wave119-lane-c-editor-surface-verify.md)）
- 日付: 2027-01-01

## 文脈

`EDITOR-SURFACE-UPDATE-1`は、compiler-owned surface情報を使うeditor側consumerを作る残件だった。repo内の対象editor拡張は`editor/emacs/gom-mode.el`だけで、VSCode extensionやLSP serverはない。LSPは既にwithdrawn decisionがあり、今回のscopeに復帰を含めない。

`gom.surface.v1`はpackage単位のinventoryであり、式位置やdiagnostic spanを持たない。そのため、位置連動のdiagnostic UXへそのまま載せるより、まずpackage surfaceをeditor内で読める形にするほうが小さい。

## 決定

対象はEmacs `gom-mode`とし、`gom surface DIR`を消費するread-only browserを追加する。新しいeditor拡張やLSP実装は作らない。

```elisp
M-x gom-surface
```

current bufferのdirectoryを対象に`gom surface`を実行し、`gom.surface.v1` JSONをtabulated list bufferへ表示する。列は`Kind` / `Name` / `Visibility` / `Go` / `Logical` / `File`とし、`RET`で現在rowのfull summaryをecho areaへ出す。長いlogical signatureがcolumn幅で切れても読めるようにするためである。`g`で同じdirectoryのinventoryを再取得する。

このbrowserはread-only inspectionであり、generated Go file、`.gomi`、baseline fileを書かない。diagnostic連携、surface diff UI、jump-to-definition、handwritten additiveの絞り込みUIは今回のscope外とする。surface diffをeditorへ出す場合も、まず`gom surface diff`のCLI artifactを使う別consumerとして設計する。

## 理由

Emacs modeは既に`gom check`のFlymake backendと`gom fmt`連携を持ち、`gom` commandを呼ぶ依存方向が確立している。同じ方向で`gom surface`を呼ぶと、compilerはJSON schemaのproducer、editorはconsumerという境界を保てる。

surface inventoryはpackage-level informationなので、tabulated listはraw JSONをeditorへ貼るより情報密度が高い。一方、diagnosticはsource位置が主役であり、現行schemaには位置がないため無理に紐付けると誤解を招く。

## 却下案

- **VSCode extensionを新設する**: laneのscopeに対して大きく、配布・検証環境をcompiler repoのtestだけでは確かめにくい
- **LSPへ載せる**: withdrawn decisionを巻き戻す。今回のscope外
- **diagnostic連携を最初に作る**: inventory rowはsource位置を持たず、diagnostic spanへ対応づけられない
- **raw JSONを dedicated bufferへ出すだけにする**: row kindやvisibility、Go/logical facetの比較がしにくく、editor consumerとしての価値が薄い

## 影響

`gom-mode`は`gom surface`を同期実行する。大きなpackageでは再表示時にcompile時間だけ待つが、明示command / refreshなので編集中の自動負荷は増えない。`gom` executableがない場合やcompile error時はbufferを書かず`user-error`で通知する。

## 検証観点

- inventory JSONがtabulated entriesへ変換され、labelを含む`Logical`列が見える
- browser bufferが`gom-surface-mode`でread-onlyになる
- `gom surface`実出力をparseできる
- byte compileが通る
