# wave91 lane B: document responsibility 検証

## 監査基準

- `docs/spec.md`: 利用者から見える意味規則・CLI/output契約だけを置く
- `docs/design.md`: compiler内部の architecture、表現、検証方針だけを置く
- `skills/idiomatic-gom`: 書き方・設計判断・boundary/ownership/error flowの指針を置く

spec/design の各節と `idiomatic-gom` の SKILL/references をこの基準で読み、wave90 closeoutで移した Scope/`|?>`/DMMF境界以外に残る違反を監査した。

## 移動・整理

- spec §1.4/§1.5 に残っていた pipeline の使い方指針（長い処理はパイプ、stdlibのdata-last、`<|`の用途、長い適用の複数行化）を `idiomatic-gom` の新しい `Write flow as pipelines` へ移した。spec側は演算子の意味と precedence/associativity だけに絞った
- spec §8.4 の「自動の対応付けで不都合なときだけ書く」は go-boundary reference の tool ladder が既に保持しているため spec から除去した
- spec §8.5 の「コピーを避けたいときは Go.Slice を使う」も同じく boundary table が保持しているため spec から除去し、spec側は copy/no-copy の意味規則だけにした
- spec §9.1 の動機説明は `Errors are data flow` へ移し、spec側は `|?>` の位置づけの一文だけにした
- spec §11 冒頭は `_test.gom` 導入後の現行規則とズレていたため、ordinary file の `test` declaration と file-level test-only source の両方を指す規範文へ直した
- design の stdlib artifact説明は lane Aの新しい `__internal_test.go` 名へ同期した。design に移すべき利用者向け設計パターンは今回の監査では見つからなかった
- `idiomatic-gom` は broad design（Go boundary、ownership、concurrency、state space、error flow、validation）を先に、local pattern（record/Option/pipeline/performance/small record）を後に並べ替えた

## 残置判断

- spec内の例・usageに見える表現でも、意味規則を確定するための例（pipe例、Scope例、Go interop例）は残した
- design §1/§4/§5 は言語設計の理由やcompiler representationの記述であり、アプリケーション設計の指針ではないため残した
- `references/go-boundary.md` は既に tool ladder/copy table/Scope/error boundary を保持しており、今回のspec移動先として重複追加はしなかった

## 結果

- `git diff --check`: pass
- `go test ./skills -count=1`: pass

## 残件

なし。
