# stdlib `str` の走査/fold系と安全なrange操作の拡張は現時点で追加しない

- 状態: 不採用（調査済み。需要が集まったら再検討 — [調査](../sketch/2026-12-05-wave89-lane-d-str-surface-investigation.md)）
- 日付: 2026-12-05
- 関連: [string-byte-surface](2026-11-26-string-byte-surface.md)、[go-slice-ops](2026-11-05-go-slice-ops.md)

## Context

wave48では`str.length/get/slice/runes`の最小面を採用し、Unicode一般処理とmutable string builderを対象外とした。残問として、中間`List Char`を作らない走査/fold系と、panicしないslice/range操作を追加するかがあった。wave89 lane Dでは、repo内の実利用、既存のGo interopによる代替、既存のslice/get設計との整合を調査した。実装は行わない。

## Decision

現時点ではstdlib `str`へ走査/fold系もpanicしないslice/range操作も追加しない。公開面は`length/get/slice/runes`のまま維持する。

再検討条件は、Gomで書かれた文字列scanner/parser/formatterなどで、次の具体的需要が複数集まることとする。

- `str.runes s |> List.fold ...`の中間`List Char`確保が測定上の問題になる
- byte offset付きのrune走査や、UTF-8不正byte列を自分で扱う必要がある
- 動的な`lo/hi`を扱う処理で、`str.length`による事前検査より`Option`返しのrange操作が明確に簡単になる

## 理由

repo内の文字列処理例（`examples/rgrep`、`examples/linkcheck`、`examples/gist-cli`）は、regexp、Go stdlib `strings`/`unicode/utf8`、JSON/HTTP boundaryを中心に構成され、`str.runes`や`str.slice`への実利用はtutorial/spec fixtureに限られる。中間Listを避けたい熱い文字列走査や、動的rangeを多用する処理は見つからなかった。

`str.slice`のpanicはbyte surface decisionで明示的に選ばれた意味であり、`Go.Slice.slice`でもOption返しを採らず、Goのrange意味と事前の`length`確認を境界にすると決まっている。stringだけ安全なrange操作を足すと、同じbyte-index面の中で失敗表現が分かれる。`str.get`が`Option`を返すのは1 byte読み出しが`List.get`/`Go.Map.get`と同じmissable readだからで、range readの設計をそのまま覆す根拠にはならない。

走査/fold系は`runes`と`List.fold`で表現できる。O(n)の中間Listはあるが、現状はそれを問題とする計測や利用箇所がない。APIを足すならbyte indexを渡すか、不正UTF-8のwidthをどう扱うか、fold callbackへindexを含めるかなど、最小面に見えて意味設計が必要であり、需要なしに確定するのは早い。

## 採らなかった案

### `fold_runes`だけ追加する

不採用。rune走査の言語内表現としては自然だが、現行需要では`runes`+`List.fold`で足りる。byte offsetなしの`fold_runes`はscanner需要を外し、byte offsetありのsignatureは利用例なしにAPI意味を固定する。

### `fold_bytes`と`fold_runes`を追加する

不採用。byte/rune両面を揃えると対称性はあるが、Go stdlib `strings`/`unicode/utf8`へ素直に渡せる処理をstdlib `str`へ重複させる。中間List回避の性能需要が示されていない。

### `slice_opt`またはclampするrange操作を追加する

不採用。`Option`返しはrange readごとにmiss表現を支払わせ、clampは`lo > hi`や負indexのbugを隠す。現行のpanicする`slice`と事前検査の組み合わせは`Go.Slice`設計と整合する。

## 影響

言語・stdlibの現行挙動は変わらない。実装タスクは作らない。将来再検討する場合は、まず具体的なGomコードと計測を示し、byte index付きrune foldの要不要、invalid UTF-8の扱い、range操作の失敗表現（`Option`、clamp、事前検査）を一緒に決める。

## Verification

wave89 lane Dとして、現行`stdlib/str`公開面、文字列処理例、tutorial/specでの利用、既存のbyte string / Go slice decisionを調査した。実装は行っていない。詳細は[調査レポート](../sketch/2026-12-05-wave89-lane-d-str-surface-investigation.md)。
