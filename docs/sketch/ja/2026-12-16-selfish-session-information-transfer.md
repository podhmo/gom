# selfish Gom 移行セッションの情報伝達分析

- 日付: 2026-12-16
- 対象セッション: [Implement podhmo/selfish issue #42](https://app.devin.ai/sessions/36780b7e7d71487083830ff2572dbb96)（2026-12-15 UTC）
- 対象作業: [selfish#42](https://github.com/podhmo/selfish/issues/42)、PR [#43](https://github.com/podhmo/selfish/pull/43) / [#44](https://github.com/podhmo/selfish/pull/44) / [#46](https://github.com/podhmo/selfish/pull/46)
- 関連フィードバック: [gom#668](https://github.com/podhmo/gom/issues/668), [gom#669](https://github.com/podhmo/gom/issues/669), [gom#670](https://github.com/podhmo/gom/issues/670), [gom#671](https://github.com/podhmo/gom/issues/671), [gom#672](https://github.com/podhmo/gom/issues/672), [gom#673](https://github.com/podhmo/gom/issues/673)
- 状態: 調査記録。規範ではない

## 要約

移行自体は完了し、feedback issue も最小再現つきで作成された。一方、情報伝達には 4 系統の摩擦があった。

1. **bootstrap 情報**: `go install` 後に `command -v gom` が空でも失敗と分かりにくく、`gom version` は存在しない。移行ガイドと Issue のコマンドは PATH 未設定環境でそのままコピーするとつまずく。
2. **skill の届け方**: `gom-agent-guide` と `idiomatic-gom` の両方を読む指示はあったが、skill activation は置換型に見え、同時参照の仕方が利用者から分かりにくい。初期の移植中に syntax guide → idiomatic guide → syntax guide 再 activation という順序になった。
3. **CLI / diagnostic**: `E0901 invalid conversion kind 0` は内部 invariant 色が強く、`E0203 cannot resolve import` は module dependency 解決の次アクションが分かりにくい。`gom explain` には充実した面もあるが、concept catalog は `nil` に届かず、empty search も「答えがない」ことが分かりにくい。
4. **shell 実行の情報損失**: compiler 出力を `head` や `/dev/null` へ流すと exit code や診断が消えた。397 件の shell 完了イベントのうち 59 件が非 0 exit、さらに少なくとも 17 件は error らしい出力を含みながら exit 0 だった。後者の多くは pipeline 末尾や出力捨てによるもので、Gom の exit code 自体の問題とは限らない。

特に優先度が高いのは、移行ガイドの bootstrap コマンド修正、`gom-agent-guide` への shell exit code playbook 追加、`E0901` / `E0203` の次アクション明示、`nil` / empty slice / variadic interop への discovery 改善である。

## 方法と観測範囲

対象セッションの message、shell event、skill activation event、最終的な移行メモ、作成された gom issue を対照した。shell event は pagination できた範囲で 397 件を数えた。

| 集計 | 件数 | 注意 |
| --- | ---: | --- |
| shell 完了イベント | 397 | list API で観測できたもの |
| exit 0 | 338 | error 出力を含むものもある |
| exit 1 | 52 | compile/test failure と意図的な最小再現を含む |
| exit 2 | 6 | shell syntax や verification script 系を含む |
| exit 99 | 1 | 自作 verification loop が出力なく終了したもの |
| error らしい出力を含む exit 0 | 少なくとも 17 | list summary ベースの下限。pipeline や redirection で exit が潰れた候補 |

頻出 diagnostic は nonzero exit のものだけで `E0401` 14 件、`E0001` 13 件、`E0407` 5 件だった。これは大規模移植中の試行錯誤なので単純な品質指標にはできないが、type mismatch と Go / generated artifact 境界の `E0001` が主な摩擦だったことは分かる。

## 良かった点

- `gom` の help は `build/check/test/run/fmt/info/guide/explain/list` を列挙し、unknown command 後でも次の探索先が見える。
- `gom info Ptr` は `Ptr.nil` / `Ptr.to_option` などの surface を返し、nil 境界の調査には有効だった。
- `gom explain E0502` は「Gom types have no methods」「対応する Gom function を呼ぶ」「`gom inspect hover` で receiver を確認する」まで書いてあり、良い curated explanation になっている。
- `references/go-interop.md` は 1 フィールド record が interface underlying に潰れる場合の `@method` 制約と multi-field wrapper 回避策を既に説明している。
- `E0803` の explanation は assertion が test block 限定である理由と open question を説明している。少なくとも制約の存在自体は隠れていない。
- 移行メモは「機能不足」「文書不足」「仕様上の制約」をある程度分けており、gom#668〜#673 も最小再現つきだった。情報が最終成果物へは十分に残っている。

## 観測された不足

### 1. bootstrap: PATH と version 確認

セッション開始直後、次の形で install と version 確認が行われた。

```sh
go install github.com/podhmo/gom/cmd/gom@v0.1.0
go version -m "$(command -v gom)"
```

この環境では `command -v gom` が空で、出力は `stat : no such file or directory` だったが、shell 全体の exit code は 0 だった。直後に `$(go env GOPATH)/bin/gom` の存在確認へ移ったため実害は小さいが、失敗の見え方は悪い。

[selfish#42](https://github.com/podhmo/selfish/issues/42) と [go-to-gom-migration.md](../../ja/go-to-gom-migration.md) のコマンドはこの形に近い。ガイド本文には「Go のインストール先を PATH に入れる」とあるものの、コマンド列自体は PATH 未設定環境でそのまま失敗する。さらに `gom version` は存在せず、unknown command の help からは `go version -m` へ進めない。

改善候補:

- ガイドのコマンドを `export PATH="$(go env GOPATH)/bin:$PATH"` または `GOMBIN="$(go env GOPATH)/bin/gom"` を使う形へ変える
- `gom version` を追加するか、unknown command / help に「release binary の版は `go version -m`」を出す
- install 確認では pipeline にせず、binary path と exit code を個別に表示する

### 2. skill activation の同時参照が分かりにくい

観測された activation 順:

| 時刻 (UTC) | skill |
| --- | --- |
| 14:36:49 | builtin `stacking-prs` |
| 14:37:45 | `gom-agent-guide` |
| 14:37:48 | `idiomatic-gom` |
| 15:08:18 | `gom-agent-guide` 再 activation |

selfish#42 は「Gom の読み書き前に gom-agent-guide、設計・レビュー前に idiomatic-gom」を要求していた。一方、activation は置換型に見え、2 つを同時に active にできるのか、片方を activate すると前の skill が失われるのかがユーザーから分かりにくい。実際には shell から `gom guide` や repo 内ファイルを読み直していたので情報へのアクセス自体はあったが、activation の意味と file read の関係は曖昧だった。

これは Gom の文書だけでなく Devin harness 側の問題でもある。Gom 側で可能な緩和策は次になる。

- `gom-agent-guide` 冒頭で「design judgment は idiomatic-gom を別途開く。activation が 1 つだけなら file path 経由で両方読む」という運用を明示する
- `idiomatic-gom` 側にも逆方向の同じ注意を置く
- harness 側では複数 skill を同時参照できるのか、置換なのかを UI / tool description で明確にする

### 3. pipeline と output suppression による情報損失

compiler 出力を短くするための `| head` が、exit code を繰り返し隠していた。最小再現を作った場面では、例えば次の形になっていた。

```sh
gom check . 2>&1 | head -80; echo RC=$?
```

この `RC` は `gom check` ではなく `head` の exit status なので、diagnostic と `summary.ok=false` が出ていても `RC=0` になる。同様に `gom build . 2>&1 | head -160; echo build-status=$?` でも `E0901` の後に `build-status=0` と出ていた。

別の verification loop では `gom test "$pkg" >/dev/null || exit 99` としていた。失敗時の compiler 出力を捨てたため、shell 完了イベントは `exit_code=99` で output 空になり、どの package で何が失敗したか分からなかった。直後に package 名と rc を出す debug command を再実行して原因へ辿り着いている。

これは `gom` CLI の defect ではない。ただし agent が写しやすい playbook としては不足している。`gom-agent-guide` には exit code の表はあるが、pipeline で exit code が消える注意はない。

改善候補:

```sh
set -o pipefail
logdir=$(mktemp -d)
gom check -format text . 2>&1 | tee "$logdir/gom-check.log"

# または bash では
gom check . 2>&1 | tee "$logdir/gom-check.log"
test ${PIPESTATUS[0]} -eq 0
```

また verification loop では少なくとも package 名、log path、失敗時の tail を残す。

```sh
logdir=$(mktemp -d)
for pkg in "${packages[@]}"; do
  echo "== $pkg"
  log="$logdir/gom-test-${pkg//\//_}.log"
  if ! gom test "$pkg" >"$log" 2>&1; then
    tail -80 "$log"
    exit 1
  fi
done
```

### 4. `gom fmt` の成功 summary と後続 error が混ざる

複数箇所で、出力が次の順に見えた。

```text
{"kind":"summary","ok":true,"errors":0,...}
error[E0803]: ...
```

一見すると compiler が成功と失敗を同時に返したように見える。実際には `gom fmt -w ... >/dev/null` の message stream が stderr に残り、後続の `gom test` / `gom check` の error と連結されたものだった。`gom fmt` は stdout を artifact、stderr を message stream とする仕様なので単独では一貫しているが、agent が編集→fmt→check を 1 command に連結すると attribution が失われる。

改善候補:

- guide 側で「fmt と check/test を同じ shell output に混ぜない」を明示する
- machine-readable summary に command / phase 名を含めるか、`fmt` 成功時の summary を `-q` で消せるようにする
- text format で人向け出力を選んだときは、成功 summary を JSON のまま出さない選択肢を検討する

### 5. `E0901` は inline message だけでは行動を決めにくい

variadic option の変換では次が出た。

```text
error[E0901]: core invariant violation: invalid conversion kind 0
```

この後、直近のコード変形、`..[option]`、`Go.Slice`、手書き shim などが試された。最終的には `Go.conv ... : github.ClientOptionsFunc` で pure Gom 化できたが、inline message だけでは「compiler bug evidence なのか」「ユーザーが明示 conversion を書くべきか」「どの conversion kind か」が分からない。

`gom explain E0901` には「compiler-bug evidence であり `.gom` program の mistake ではない」とある。しかし対象セッションでは `E0901` に対する `gom explain` 実行は観測できなかった。error text が毎回 `For more information ...` を出していても、内部詳細らしき `invalid conversion kind 0` が先に見えると、利用者は局所的な書き換えへ進みやすい。

改善候補:

- inline diagnostic に `lowering invariant` や `compiler invariant` であることを出し、`invalid conversion kind 0` は data/detail へ下げる
- conversion 対象がある場合は expected/actual type を structured data に入れる
- `E0901` explanation に、selfish で起きた variadic defined function type の例と「まず最小再現を残す」「`Go.conv` で明示できるか試す」を追加する
- これは [concept 自動提示をしない decision](../../decisions/2026-12-05-concept-discovery-evidence-criteria.md) と矛盾しない。concept を出すのではなく、code 固有の curated explanation を厚くする方向である

なお問題自体は [gom#668](https://github.com/podhmo/gom/issues/668) に最小再現つきで登録済み。

### 6. `E0203` は module dependency の次アクションへ繋がりにくい

最小再現の scratch module で、次が繰り返し出た。

```text
error[E0203]: cannot resolve import "github.com/google/go-github/v93/github"
```

`go mod download`、dummy Go file、`go mod tidy`、module cache 確認、go.mod copy などが試された。最終的には selfish の `go.mod` / `go.sum` を写して解決した。2026-12-16 に v0.1.0 binary で同じ形を再現すると、direct require を足しただけでは `go list -export` が `missing go.sum entry for module providing package github.com/google/go-querystring/query` を返し、`go get github.com/google/go-github/v93/github@v93.0.0` で indirect dependency まで入って `gom check` が成功した。さらに `.gom` 中の import は `go mod tidy` から見えないため、生成 Go がまだない段階で tidy すると外部依存が消える。つまり原因は単なる「package がない」ではなく、module graph / go.sum / tidy の運用順序である。

現在の `gom explain E0203` は「Gom package の `.gomi` が読めないか、Go package を toolchain が見つけられない」という汎用説明で、module root、require の有無、`go list` の underlying error、`.gom` import が `go mod tidy` の対象外という運用上の落とし穴へは進めない。今回必要だったのは `go mod download` ではなく、import する Go package に対する `go get` だった。

改善候補:

- diagnostic data に module root、import path、underlying loader error を入れる。少なくとも text rendering では `go list` が返した missing go.sum / missing module / no such package を分けて見せる
- Go package unresolved の場合に「scratch reproduction では `go get <imported-package>@<version>` を先に実行する」「`go mod tidy` は generated Go が import へ現れてから実行する」を text explanation へ書く
- migration guide に「`.gom` import は tidy へ見えない。外部 Go module を使う最小再現では package 単位の `go get` で go.mod / go.sum を作り、生成後まで tidy しない」を追加する

### 7. `gom explain` / concept discovery は `nil` に届かない

対象セッションでは nil / Ptr / Option 境界を調べるため、次が試された。

```text
gom explain --concept nil
gom explain: no concept "nil" is registered
```

v0.1.0 binary で再確認すると、`gom explain --search nil` は空の summary を exit 0 で返す。`gom info Ptr` は `Ptr.nil` / `Ptr.to_option` を返すので discovery の出口はあるが、central な用語 `nil` から concept へ進めない。

[concept discovery の decision](../../decisions/2026-12-05-concept-discovery-evidence-criteria.md) は、新規 entry に canonical docs と観測需要の両方を求める。今回のセッションは `nil` という明示 query が実際に使われた需要実証になる。ただし catalog 件数の上限や既存 entry との優先順位は別途判断が必要である。

改善候補:

- `nil` / `null` / `zero value` / `empty slice` を keyword か alias として、少なくとも `option-type` / `go-slice-ownership` / 将来の `nil-and-option` concept へ繋げる
- `--search` が 0 hit のときは text mode で `no matching concepts; use --concepts` と出す。JSON でも warning または machine-readable な zero-results 情報を検討する
- `gom info Go.Slice` の synthetic inspection には member 一覧だけでなく、nil slice と empty non-nil slice の違い、作れない操作、代表的な回避策への link を出せるとよい

empty non-nil slice 自体は [gom#670](https://github.com/podhmo/gom/issues/670) の feature gap なので、ここでは「作れるようにする」ではなく「現状の操作不能と回避策へ辿れるようにする」ことを問題にしている。

### 8. explanation と guide の詳細度がずれている箇所がある

`E0420` の inline diagnostic は、1 フィールド record が interface underlying に潰れる場合を正確に示した。`references/go-interop.md` も multi-field record wrapper の回避策を持つ。一方、`gom explain E0420` は一般的な `@method` 制約中心で、この特殊ケースと workaround には届いていない。

`E0803` は制約理由を説明するが、table-driven test をどう組むかの推奨 pattern はない。これは [gom#671](https://github.com/podhmo/gom/issues/671) の feature request 本体とは別に、「禁止する間の代用 pattern」を docs へ置ける。

改善候補:

- `E0420` explanation に one-field interface underlying case と multi-field wrapper workaround を追加する
- `E0803` explanation または `references` に「helper は値 / Bool / Result を返し、assertion は test block に置く」canonical pattern を追加する
- explanation は guide 全文の複製にせず、特殊ケースと reference への pointer に留める

### 9. 完了報告は「移植完了」と「改善完了」の境界が曖昧だった

最初の完了報告は、全面 Gom 化、oracle、clean checkout 再生成まで正確に伝えていた。ただしユーザーはその後、「過去実験のような idiomatic 化・広域リファクタは入っているか」「安全性は向上したか」を追加で尋ねている。回答では、広域リファクタと oracle 検証は入っている一方、idiomatic 化を独立 pass としては実施していない、malformed CSV や `Ptr` 境界は残る、と整理された。

これは最初の報告が誤りだったというより、「完了」の粒度が読み手によって違う問題である。selfish#42 自体は段階を要求していたため、完了報告も同じ段階名で伝えると齟齬が少ない。

改善候補:

- 移行系タスクの完了報告では、少なくとも `忠実移植` / `idiomatic 化` / `広域リファクタ` / `oracle 検証` / `残存リスク` を分ける
- 「完了」と書く場合は、何の完了条件を満たしたかを issue の checkbox 語彙に合わせる
- 残件を file link へ任せる場合でも、安全性に関わる未完了（panic 経路、nil sentinel、validation 未実施）は 1 行で明示する

## 改善候補の優先順位

| 優先度 | 候補 | 種別 | 既存 issue / decision との関係 |
| --- | --- | --- | --- |
| 高 | migration guide / issue template の setup command を PATH 明示にする | docs | 直接の関連 issue は未作成 |
| 高 | `gom-agent-guide` に pipeline exit code と log preservation の playbook を追加 | skill docs | shell 情報損失の再現あり |
| 高 | `E0901` の inline/explanation を invariant + conversion context + repro 保存へ改善 | CLI diagnostics | #668 が需要実証 |
| 高 | `E0203` に module resolution の原因と `go get` / explicit require の案内を追加 | CLI diagnostics + migration docs | `.gom` import が tidy へ見えない観測あり |
| 中 | `gom version` 追加、または help/unknown command から `go version -m` へ誘導 | CLI UX | bootstrap で実際に誤実行 |
| 中 | `nil` / empty slice / variadic interop の concept discovery を改善 | `gom explain` / concept catalog | concept decision の需要実証になる |
| 中 | `E0420` / `E0803` explanation を guide の特殊ケースと同期 | diagnostics docs | #669 / #671 は feature gap。docs gap は別 |
| 中 | 複数 skill activation の意味を harness 側で明確化しつつ、Gom skill 側は file path 経由の読み順を書く | harness + skill docs | activation 順の観測あり |
| 低 | `gom fmt` summary に command/phase attribution または quiet mode を検討 | CLI output design | chained command で誤読が起きた |
| 低 | 移行完了報告の checkpoint 語彙を guide に追加 | process docs | ユーザーとの往復で必要性が観測された |

## 結論

今回のセッションでは、Gom 自体の機能不足（variadic defined function type、empty non-nil slice、`@method`、cross-package call）は最小再現つきで issue 化できた。情報伝達の主な改善対象は、それらと同じ列ではなく、**導入直後の bootstrap、shell 実行時の証拠保全、diagnostic から次アクションへの誘導、concept discovery**にある。

特に `E0901` / `E0203` は、利用者が文法を疑って局所的な trial-and-error に入る前に「compiler invariant」「module graph 未解決」へ分類できると、再現作成と feedback 化までの時間を短くできる。`nil` の明示 query が observed demand として得られたので、concept catalog へ追加判断する際の入力にできる。
