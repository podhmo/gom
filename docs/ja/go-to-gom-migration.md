# Go から Gom への段階的な移行ガイド

既存の Go プログラムから、**入力と状態が決まれば次の処理を選べる部分**を一つ選ぶ。たとえば「何件たまったら送信するか」を Gom に移し、接続の確立や送信は既存の Go から呼び続ける。最初のゴールは、同じ入力に対して同じ結果を返し、判断の全ケースを I/O なしでテストでき、従来の方法で配布できること。

| 順序 | レビューする差分 | 次に進む条件 |
| --- | --- | --- |
| 1. 比較基準を作る | Go のテスト、入力、観測方法 | 旧版同士で比較が安定し、意図的に壊すと検出できる |
| 2. 忠実に移植する | 1 経路の Gom 実装、呼び出し元、生成 Go | 同じテストが新旧で通り、Go だけでビルドできる |
| 3. 判断を型に移す | 状態、分岐、失敗と副作用の境界 | 不正な組み合わせが減り、判断を単独で検査できる |
| 4. 仕上げる | 局所的な整理、再生成・配布の検査、移植記録 | クリーンな環境で再現でき、次に移す範囲を判断できる |

各段階を独立して戻せるコミットにする。小さな単位で 2〜4 を繰り返す。移行量は、型で保証できる規則がどれだけ増えたか、境界で必要な変換や保守の手間がどう変わったかで決める。[Why Gom](../why.md)

## 1. Go 版を比較基準にする

### 何を残すか決める

入口から出口まで一つの経路を追い、次の表を埋める。既存の利用者が依存する契約にはテストを置く。

| 調べる場所 | 書き出すもの | 初期配置の目安 |
| --- | --- | --- |
| CLI、公開 Go API | module と main のパス、引数、環境変数の優先順位、型、終了コード | 同じ入口を Go に残す |
| 入力の解釈 | 未指定とゼロ値、検証、正規化、不正入力時の扱い | 境界で一度だけ変換する |
| 中心の判断 | 分岐の優先順位、同時に成立できない状態、結果ごとに必要な値 | 最初の Gom パッケージ候補 |
| 外部とのやりとり | リクエスト、保存形式、既存データ、実行順、途中失敗後の状態、再試行 | 既存の Go コードで資源の寿命を管理する |

ライブラリなら公開関数、CLI なら引数から副作用までを一つの比較単位にする。薄い SDK ラッパーや実測で支配的なループを移す優先度は低い。境界をまたぐたびに巨大なデータを往復変換するなら、先に切り出す位置を変える。

### 比較用テストを移植前に通す

1. 基準のコミット、Go 版、OS、依存、テストコマンドと結果を記録する。既存の失敗を再現し、テストの修正や仕様変更は移植と別の差分にする。
2. 比較対象となる Go 実装（オラクル）を固定する。小さな関数ならテスト専用に残し、CLI なら基準コミットから別ディレクトリへバイナリをビルドする。候補側の実装を比較元から呼ばない。
3. 成功、境界値の前後、欠損、不正入力、複数条件の競合、途中失敗を表にする。既存データあり・なしを毎回独立に用意する。時計、外部 API、ファイル、サブプロセスはテスト側で制御し、実行の順序と回数も記録する。
4. 戻り値、エラーの種類と原因、終了コード、標準出力・標準エラー、実行前後のデータを比較する。時刻や一時パスは該当フィールドだけを正規化する。差が出たら最小入力と最初に違った値を残し、回帰テストにする。

大きな構造を比較する場合は、片方の出力を既存型に戻すアダプターを用意すると差分を読める。gom-usecases のパーサーは共通の設定で実行し、変換後の AST とエラーを比較する。比較から外す機能も明示している。[比較テスト](https://github.com/podhmo/gom-usecases/blob/a54803921a64164d6e4560f65c89b1b6f0b442d7/goparser/parser/oracle_test.go) / [差分の表示](https://github.com/podhmo/gom-usecases/blob/a54803921a64164d6e4560f65c89b1b6f0b442d7/goparser/internal/oraclediff/oraclediff.go)

## 2. 一つの経路を忠実に移植する

### ツールとエージェントの準備

以下は Go 1.27 以上、Gom v0.2.0 の例。既存の Go module のルートで作業する。コンパイラ、生成 Go が使う runtime・標準ライブラリ、エージェントが読むスキルの版を揃える。

```sh
go install github.com/podhmo/gom/cmd/gom@v0.2.0
export PATH="$(go env GOPATH)/bin:$PATH"  # GOBIN を設定している場合はその directory を使う
gom version
go version -m "$(command -v gom)"
gom guide gom-agent-guide/SKILL.md
gom guide idiomatic-gom/SKILL.md
```

`gom version` は compiler の module version を1行で確認する。source checkout から build した binary は `(devel)` または未publishのVCS pseudo-versionを表示するため、release binaryの版やVCS revisionを確認するときは `go version -m` も残す。参照だけで運用するなら、移行 Issue や移行先の AGENTS.md に次を残す。

> .gom / .gomi を読む・書く前に `gom guide gom-agent-guide/SKILL.md` を読む。設計・レビュー時は `gom guide idiomatic-gom/SKILL.md` も読む。`gom guide` で参照先を列挙し、必要なファイルを同じコマンドで読む。API は `gom list` と `gom info <標準ライブラリ名>`、診断は `gom explain <コード>` で確認する。

リポジトリに同梱するなら `gom guide -o .devin/skills` で両方を展開し、上記の読み順とパスを示す。更新時は同梱directoryがgenerated copy専用であることを確認したうえで `gom guide -o .devin/skills --update` を使う。`.gom-guide-manifest.json` も一緒にcommitする。manifest導入前のcopyを最初に移行するときだけ `--update --adopt` を付ける。gom-usecases は main に追従して同梱している。リリースを固定するプロジェクトでは、その版のバイナリを使う。[AGENTS.md の例](https://github.com/podhmo/gom-usecases/blob/a54803921a64164d6e4560f65c89b1b6f0b442d7/AGENTS.md) / [同期スクリプト](https://github.com/podhmo/gom-usecases/blob/a54803921a64164d6e4560f65c89b1b6f0b442d7/scripts/check-goparser.sh)

### 混在期間の配置

- 1 ディレクトリに Go と Gom で同じパッケージを作れる。`foo.gom` は隣の `foo.go` を生成する。手書きの同名ファイルには書き込めない。別のファイル名を選び、同名の宣言も重複させない。
- 最初は Go の入口 → `internal` 配下の Gom → 独立した Go ライブラリ、という一方向の依存にすると移しやすい。入口の型を Gom 側から import し直すと循環する。必要な値を引数で渡す。
- `main` 以外にはパッケージ名と同名の `.gomi` を一つ置く。Go や他の Gom パッケージに公開する操作を絞る。既存 API の型や名前に合わせる処理は Go の関数に残せる。
- `gom info -o - ./internal/batch` でインターフェースの下書きを確認できる。既存の `.gomi` を読むときは直接開く。実装ディレクトリへの `gom info` はファイルを書き換え得る。再生成は positive-only が default なので、既存 `.gomi` にない内部型や helper は下書きへ出ない。公開するつもりの宣言が欠けていないか、retired `//gom:abstract` / `//gom:private` が残っていないかを確認する。残っていれば通常の再生成が interface fileごとに1回 W0013 を出して落とす。[インターフェースの運用](../../skills/gom-agent-guide/references/interface-files.md)

### 例 — バッチ送信の判定

件数は非負とする。空なら終了時でも何もしない。1 件以上あれば、10 件に達したときか終了時に送信し、それまでは追加を待つ。Go の呼び出し元は従来の表示文字列を使う。例だけを試すなら空のディレクトリで `go mod init example.com/queue` と `mkdir -p internal/batch` を実行する。

旧関数を `internal/batch/oracle_test.go` に残し、新しい関数と突き合わせる。

```go
package batch

import (
	"fmt"
	"testing"
)

func original(n int, closing bool) string {
	if n == 0 {
		return "idle"
	}
	if closing || n >= 10 {
		return fmt.Sprintf("flush:%d", n)
	}
	return "wait"
}

func TestStatus(t *testing.T) {
	for _, n := range []int{0, 1, 9, 10, 11} {
		for _, closing := range []bool{false, true} {
			want, got := original(n, closing), Status(int64(n), closing)
			if got != want {
				t.Errorf("n=%d closing=%t: got %q, want %q", n, closing, got, want)
			}
		}
	}
}
```

`internal/batch/batch.gomi` で公開する関数は一つ。Go からは `batch.Status(int64(n), closing)` と呼べる。Gom の `Int` は Go の `int64` になる。

```gomi
package batch

fn status (count: Int) (closing: Bool) -> String
```

最初の `internal/batch/policy.gom` は分岐の順番も戻り値もそのまま写す。

```gom
package batch

fn status (count: Int) (closing: Bool) -> String = if count == 0 { "idle" } else {
  if closing || count >= 10 { "flush:${count}" } else { "wait" }
}
```

初回はテスト用 runtime の依存まで取得する。`go mod tidy` は生成後に実行する。Go からまだ参照されていない依存は整理時に消えるため、次の段階で初めて Gom の `test` を足す場合も `go get` から実行する。取得前に `gom test` を実行した場合は、E0001 が `missing go.sum entry for github.com/google/go-cmp/cmp` と実行すべき `go get github.com/podhmo/gom/rt/testutil@...` コマンドを報告する — 表示されたコマンドをその module で実行して再試行する。

`import go` で外部 Go package を使う場合も同じ順序にする。E0203 が missing module を報告したら、まず module root で `go get <imported-package>@<version>` を実行する。require 済みで checksum だけ足りない missing go.sum なら、診断の `go mod download <module>` を実行する。`go mod tidy` は generated Go ができるまで実行しない — tidy は `.gom` を読まず、まだ生成物に現れない依存を落とす。E0203 の data にある `require_state` / `go_sum_state` / `underlying_error` は、不足しているのが require なのか checksum なのか、package 自体なのかを切り分けるためのものである。

```sh
go get github.com/podhmo/gom/rt/testutil@v0.2.0
gom fmt -w internal/batch
gom check internal/batch
gom build internal/batch
gom test internal/batch
go mod tidy
go test ./...
```

`check` は型とパターンまで、`build` は Go の生成まで進む。`test` はテスト用 Go も生成し、同じパッケージの Go テストも実行する。既存の呼び出し元を切り替え、全体の比較が通ったらここで一区切りにする。失敗したら同じ入力を旧版で再実行し、変換・判断・実行のどこで最初に違ったかを調べる。

例だけを試している場合、ルートに次の `main.go` を置くと配布の手順まで試せる。`go run .` の出力は `flush:10` になる。

```go
package main

import (
	"fmt"

	"example.com/queue/internal/batch"
)

func main() {
	fmt.Println(batch.Status(10, false))
}
```

## 3. 判断を型に移す

処理全体を **入力を読む → 検証する → 判断する → 実行する** と描き直す。先に副作用の位置と状態の種類を決め、局所的なパイプ化や命名は後に回す。型の変更と書き味の整理を別々に比較すると、挙動が変わった箇所を絞れる。

同じ `policy.gom` を次で置き換える。表示用の文字列を作る手前に、送信時だけ件数を持つ `Plan` を置く。`batch.gomi` と Go のテストはそのまま使う。

```gom
package batch

type Plan =
  | Idle
  | Wait
  | Flush Int

fn decide (count: Int) (closing: Bool) -> Plan = match count {
  0 -> Idle
  n -> if closing || n >= 10 { Flush n } else { Wait }
}

fn status (count: Int) (closing: Bool) -> String = match decide count closing {
  Idle -> "idle"
  Wait -> "wait"
  Flush n -> "flush:${n}"
}

test "flush policy" {
  assert_eq (decide 0 true) Idle
  assert_eq (decide 9 false) Wait
  assert_eq (decide 10 false) (Flush 10)
  assert_eq (decide 1 true) (Flush 1)
}
```

前節のコマンドを再実行し、新旧の結果と判断単体の両方を確認する。試しに `Plan` に `| Paused` を加えて `gom check internal/batch` を実行すると、`status` の未処理ケースが E0301 に出る。確認後は追加した行を戻す。自分で管理する状態を `_` で一括処理すると、この通知を失う。

ここで `gom info -o - ./internal/batch` を試しても、既存 `.gomi` にない新しい型 `Plan` は positive-only regeneration で下書きへ出ない。implementation-only の型追加が公開面を広げないことを確認できる。もし `Plan` を公開したい場合は、明示的に `batch.gomi` へ宣言を書く。

### 何をどう直すと効くか

| Go 版で見つけた形 | Gom で試す変更 | 確認すること |
| --- | --- | --- |
| フラグと任意の値を複数箇所で照合する | 排他的な状態は sum type、同時に必要な値は名前付き record にまとめる | 状態ごとに必要な値が揃い、関係のない値を渡せないか |
| 同型の引数が並び、検証が繰り返される | 必須のラベル付き引数、検証済みの型、構築を制限する `.gomi` を使う | 入れ替えや検証忘れを呼び出し側で検出できるか |
| nil、空、未指定が混在する | 業務上の欠損を `Option` にする。ポインタの読み取りは `Ptr.to_option`、同一性が必要なら境界で `Ptr.is_nil` を使う | ゼロ値や空配列と欠損を区別する外部形式が保たれるか |
| 失敗時の分岐が処理を覆う | 末尾が error の Go 多値戻り値を `Result` で受け、同じ失敗を伝播するなら `try`、段階に文脈を付けるなら `\|?>` を使う | 復旧する失敗は明示的に分岐し、原因、表示、打ち切り位置が保たれるか |
| 判断中に共有オブジェクトを書き換える | 判断には不変の値を渡し、更新を実行側に集める。必要な可変状態は局所的な `Ref` などに閉じる | 途中失敗時の更新、二重実行、別名経由の変更をテストできるか |

たとえば gom-usecases のパーサーでは、再同期位置を `Option` にしても「位置がないのに回数が正」という状態が残った。`SyncUnset | SyncAt token.Pos Int` にまとめると、位置と回数を一緒に扱える。可変なパーサー全体を作り直さずに適用できる。[変更と検証の記録](https://github.com/podhmo/gom-usecases/blob/a54803921a64164d6e4560f65c89b1b6f0b442d7/docs/sketch/ja/2026-12-05-goparser-sync-state-sum.md)

Go のライブラリはまず `import go` で直接呼ぶ。既存の Go 関数の戻り値を欠損などとして解釈するなら `extern go`、手書き Go の実装が要るなら `@extern fn` を検討する。Go のインターフェースを満たす必要があるときは `@method` や薄い Go アダプターを使い、実際の Go 呼び出し元で検査する。Go の型スイッチには Gom の網羅性検査が及ばないため、判断の分岐は Gom 側に集める。[Go 境界の設計](../../skills/idiomatic-gom/references/go-boundary.md) / [設計チェックリスト](../../skills/idiomatic-gom/SKILL.md#decision-checklist)

## 4. 再生成・配布まで確かめる

### 作成者側

`.gom` と `.gomi` を編集元とし、生成した `.go` を同じコミットに入れる。例では `policy.go` と `policy__internal_test.go`。ファイルを改名・削除したときは旧生成物の残存も調べる。生成物はデバッグ時に読み、修正は元のソースに戻す。

クリーンな checkout で次を実行する。複数パッケージなら検査・再生成の対象をすべて列挙する。新規生成ファイルも検出し、生成先が ignore されていないことを確認する。

```sh
set -eu
gom fmt --check internal/batch
gom check internal/batch
gom test internal/batch
go mod tidy
go vet ./...
go test ./...
git diff --exit-code HEAD
test -z "$(git status --porcelain --untracked-files=all)"
```

遅延や割り当てに制約がある経路は同じ入力で Go 版と比較する。判断単体と、実際の呼び出し元でアダプター・コピーを含めた場合の両方を測る。変換が支配的なら境界を変えるか、その処理を Go に戻す。[計測方法](../../skills/idiomatic-gom/references/performance.md) / [大規模移植での観測](https://github.com/podhmo/gom-usecases/blob/a54803921a64164d6e4560f65c89b1b6f0b442d7/docs/sketch/ja/2026-12-06-goparser-language-fit-gap-inventory.md)

### 利用者側

CLI は既存の `package main` の場所を保つ。配布する module に生成 Go を含め、必要な `github.com/podhmo/gom` を通常の依存にする。ローカルの `replace` や workspace に依存せず、利用者は Go だけでインストールできる。外部の Gom パッケージも配布元で生成 Go と `.gomi` を用意する。[配布契約](../decisions/2026-12-05-gom-install-v1-scope.md) / [構成例](../../examples/module-layout/README.md)

1. **PR のコミットだけで確認する。** 別のクリーンな checkout で再生成する前に、ルートがコマンドなら次を実行する。既存のコマンドがサブディレクトリにある場合は `.` をそのパスに変える。インストールされたバイナリで代表入力を実行する。

   ```sh
   tmp=$(mktemp -d)
   GOWORK=off GOMODCACHE="$tmp/mod" GOBIN="$tmp/bin" go install .
   ```

2. **公開された候補を確認する。** module 外から取得できるコミットまたはタグを指定する。次の `example.com/queue` と `VERSION` は実際のコマンドの import path と版に置き換える。別の空キャッシュで取得し、`go version -m` で組み込まれた版を照合してから同じ入力で確認する。

   ```sh
   tmp=$(mktemp -d)
   (cd "$tmp" && GOWORK=off GOMODCACHE="$tmp/mod" GOBIN="$tmp/bin" \
     go install example.com/queue@VERSION)
   go version -m "$tmp/bin/queue"
   ```

3. **リリース後に従来のインストール手順を確認する。** `@latest` が過去のタグを選ぶことがある。取得した版と候補の版を照合し、未公開の段階ではリリース後の確認を引き継ぐ。

## 移行中に残す記録

各段階で移行先の調査メモに追記する。最後に同じ事象をまとめ、採用した版で再確認する。成功例も、Go に残した判断も次の移行範囲を決める材料になる。

```markdown
### 対象の処理と移行段階

- 再現条件（Go / Gom の版、OS、基準と候補のコミット、入力、実行コマンド）
- うまくいった点（以前の制約、変更、型検査やテストで確認できた効果）
- うまくいかなかった点（期待と実際、影響範囲、Go に残した理由）
- 不備・落とし穴と迂回策（最小例、診断、回避後の結果、残るコスト、再確認方法）
- Gom への提案（解きたい問題、既存手段の限界、仕様・実装・標準ライブラリ・ツール・文書のどこで改善できるか、受け入れ例）
- 根拠（テスト、差分、計測、再現用ファイルへのリンク）と未検証の条件
```

たとえば上の例では、`Paused` の追加で検出できた E0301 が成功例になる。初回の `gom test` でテスト用依存の go.sum エントリが足りなければ、実行順と Go の診断を記録し、同じ版の `rt/testutil` の取得後に再実行する。提案は「既存 module で初めてテストを生成する際に必要な依存を案内できるとよい」のように、再現条件に結び付ける。

不備の候補には小さい再現コードと期待結果を添える。仕様上の制約、ドキュメントの不足、実装の不一致、原因未確認を区別し、解消済みなら再確認した版を残す。次の担当者には、最後に比較が通ったコミット、再実行コマンド、残った差分、次の対象を順に渡す。

## 移行完了報告の checkpoint

「移行完了」は目的によって意味が違うため、報告では少なくとも次の語彙を分ける。issue の checkbox や依頼文に同じ段階名がある場合は、その語彙を優先する。

| checkpoint | 報告すること |
| --- | --- |
| 忠実移植 | Go 版の振る舞いをどこまで写したか。構文変換や生成が終わっただけで idiomatic 化を含めない |
| idiomatic 化 | 型への状態移動、`Option` / `Result` 境界、所有権の整理を独立 pass として実施したか。未実施なら「未実施」と書く |
| 広域リファクタ | 呼び出し元、API、配置、公開面まで変えたか。局所置換だけなら混同しない |
| oracle 検証 | 新旧の出力比較、テスト、clean checkout、再生成差分のどこまで確認したか |
| 残存リスク | panic 経路、nil sentinel、validation 未実施、性能未計測など安全性に関わる未完了 |

安全性に関わる残件は file link へ任せず、本文に 1 行で明示する。たとえば「忠実移植と oracle 検証は完了、idiomatic 化は未実施。malformed input の panic 経路は残存リスクとして残る」のように書く。
