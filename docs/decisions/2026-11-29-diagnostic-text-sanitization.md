# diagnostic free text の terminal control sanitization

- 状態: 採用（DIAG-4 として実装済み）
- 日付: 2026-11-29

## 決定

diagnostic の human-facing free text（`message`、`details` の label/lines、`notes`、`fixes` の title。同種の `labels[].message` を含む）は、**text renderer で** source snippet と同じ terminal-active control replacement へ通す。C0 control は Unicode control picture、DEL は `␡`、C1 control は `�` とする。tab は free text でも source snippet と同じく 4 空白へ展開する。note/fix title の newline は wire invariant へ追加せず、内部表現と JSON payload の exact text を保ったまま、text renderer で `␊` へ置き換える。

JSON Lines 側では payload を sanitize しない。JSON encoder が control character を escape するため wire 自体は terminal-safe であり、decode 後の値は machine-facing wire data として保存する。`data` は従来どおり一切 sanitize しない。LSP は wave23 で撤回済みで現行提供面にないため、今回は責任分界を決めない。将来復帰する場合は client capability と plaintext/markup context を含めて別 decision にする。

## 根拠

- source snippet は既に text renderer が sanitize するが、free text は素通しだった
- record field struct tag は valid な tag 内に raw ESC を入れられ、implementation/interface mismatch E0603 の `message` にそのまま出る。fixture で text output に raw ESC が残り、source snippet 側だけ `␛` へ置き換わる非対称を確認した
- note/fix title は `Validate` が newline を拒否しないため、text renderer の continuation が attacker-controlled text で診断構造らしき行を作れる。newline を wire invariant として禁止するか、renderer が visible replacement へ潰すかは DIAG-4 で fixture を作って決める
- JSON Lines は ESC/newline を `\u001b`/`\n` として escape するため、stream を端末へ出しても制御文字としては実行されない。decode 後の描画安全性は consumer の責任とする

## 非目標

- diagnostic 生成箇所ごとの手動 quoting を全面義務化すること
- JSON wire compatibility を変えること
- `data`、fix edit の `text`、test `output` の sanitize
- LSP の再導入判断

調査記録: [sketch/2026-11-29-wave60-lane-d-text-sanitization-verify](../sketch/2026-11-29-wave60-lane-d-text-sanitization-verify.md)。

## 実装結果（2026-11-29）

wave61 lane F で text renderer に実装した。renderer-level fixture で `message` / detail label / detail line / note / fix title / label message の ESC・DEL・C1・tab・newline を確認し、struct tag mismatch E0603 の end-to-end fixtureで text output に raw ESC が残らず、JSON payload/message/data が exact text を保つことを確認した。
