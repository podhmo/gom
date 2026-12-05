# wave90 lane I: gom inspect紹介coverage検証

## dogfood

- `gom inspect -h`: subcommand形と`--loc FILE:LINE:COL --json`には辿り着けるが、役割差とcaveatはない
- `gom explain --concept exact-position-inspection`: concept cardには辿り着けるが、wave89時点のsummaryは`hover`/`peek-def`を一束にし、`compile_ok`を説明していなかった
- `gom explain`のtype error entries: wave88 lane Aのcurated案内があり、`compile_ok:false` caveatにも触れている
- `gom-agent-guide` command table / project-layout reference: command存在とhit modelには辿り着けるが、caveatの中心説明がなかった
- `references/diagnostics.md`: concept cardの`Guide`参照先なのにinspect節がなかった

## 判定

発見経路自体は足りている。不足は「到着した利用者が使い分けとbest-effort境界を読めるか」に限定された。したがって新しい導線やschema変更は行わず、concept summaryとdiagnostics referenceの最小補強を採用した。

## 実施

- `exact-position-inspection` concept summaryへ、hover/peek-defの役割差と`compile_ok:false`の意味を追加
- `references/diagnostics.md`へ`Exact-position inspection`節を追加し、座標系・inspect位置の選び方・parse error/ failed compileの境界を記載
- open-questionsの該当項目をclose

## 結果

- `go run ./cmd/gom explain --concept exact-position-inspection`: 補強後summaryを返すことを確認
- `go run ./cmd/gom explain --search hover`: concept searchで`exact-position-inspection`へ到達することを確認
- `go test ./skills`: pass
