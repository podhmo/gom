# `gom inspect` 発見性は `gom explain` entryのcurated案内に載せる

- 状態: 採用（実装・検証した — [検証](../sketch/2026-12-04-wave88-lane-a-inspect-explain-guidance-verify.md)）
- 日付: 2026-12-04

## Context

`gom inspect hover --loc FILE:LINE:COL --json` はexact-positionの型確認を提供するが、compile errorや`gom explain`の説明から存在に辿り着きにくい。一方、error code diagnosticのprimary span先頭は、inspectで見るべきcallee・operand・binderと一致しないことがある。parse errorではtyped ASTへ到達せず、type errorでも回復中の型はbest-effortである。

## Decision

型確認が自然な次行動になるerror codeの`gom explain` entryへ、codeごとにinspectすべき位置を説明するcurated案内を載せる。案内は`gom inspect hover --loc FILE:LINE:COL --json`の形と、compile error時の結果はbest-effortで`compile_ok`がfalseになることを示す。

対象はE0304、E0306-E0309、E0401、E0404、E0406、E0408、E0409、E0410、E0411、E0418、E0502、E0507-E0511、E0514とする。compile error textへの直接案内、primary spanやlabelからexact `--loc` commandを自動生成する仕組み、JSON diagnostic schema/dataの拡張は行わない。

## Alternatives

- **compile errorがexact `--loc` commandを提示する**: primary span先頭がmodule qualifier・recovery expression・outer callなどを指すことが多く、誤った位置へ誘導する。codeごとのtarget位置ownershipを診断へ持たせるのは現時点では大きすぎる。
- **compile error textへgeneric案内を1行足す**: 発見性は高いが、全errorあるいは高signal codeへ出す範囲のnoise調整が未検証。まず既存の`gom explain`導線から1ホップで届くexplain entryへ限定する。
- **JSON diagnosticへinspect hintを構造化して載せる**: JSON diagnosticには既にline/col/offsetがある。agent向け発見性はexplain本文とagent guideで足り、schema/fixtureを広げるコストに見合わない。
- **全error codeへ画一的に案内する**: parse errorではtyped ASTがなく、name resolution/package/runtime系ではinspectが次の行動にならない。案内しないcodeを分ける。

## Consequences

- `internal/diag/codes.go`の対象entryと生成済み`docs/error-codes.md`が同期される。
- `TestInspectGuidanceEntries`がcurated setと、案内しないrepresentative setを固定する。
- compile error textとJSON diagnosticのwire formatは変わらない。
- E0408/E0509はinspectで得られる情報が薄めなので、実利用でnoiseならcurated setから外して再評価する。
