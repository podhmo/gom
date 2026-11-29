# wave60 lane D: diagnostic text sanitization の調査

- 日付: 2026-11-29
- lane: D（調査のみ。実装なし）
- 対応 decision: [../decisions/2026-11-29-diagnostic-text-sanitization.md](../decisions/2026-11-29-diagnostic-text-sanitization.md)

## 調査方法

`internal/diag/emit_text.go`・`emit_json.go`・`diagnostic.go`、wave57 lane D1 の snippet sanitize 検証、struct tag の E0603 経路を読み、2 種類の一時 fixture で出力 byte を確認した。repo の実装 fixture は変更していない。

## fixture 比較

### renderer-level probe

`message` / detail label / detail line / note / fix title に ESC (`\x1b`) を入れ、note/fix title には newline も入れた temporary unit probe。

| output | 結果 |
| --- | --- |
| text | raw ESC がそのまま残った。note/fix title の newline は continuation indent 付きの複数行になり、診断構造らしき行を作れた |
| JSON Lines | raw ESC は stream に残らず、`\u001b` / `\n` として escape された。1 object = 1 line は保たれた |

text の先頭は実際には次の形だった（ESC は raw byte）。

```text
error[E0001]: message <ESC>[2K end
   |  detail <ESC>[2K label:
   |    detail <ESC>[2K line
   = note: note <ESC>[2K first
           forged note line
   = help: fix <ESC>[2K first
           forged fix line (unsafe)
```

### attacker-controlled end-to-end probe

temporary module `/tmp/wave60-iface-control` で、implementation の record field tag に raw ESC を入れた。

```gom
-- x.gom
package x

type R = { v: Int `json:"a<ESC>[2Kb"` }

-- x.gomi
package x

type R = { v: Int `json:"safe"` }
```

`validStructTag` は quoted value 内の raw control byte を受け入れるため E0515 にはならず、tag mismatch E0603 へ到達した。`gom check -format text` の出力は:

- `message` には raw ESC が残った
- 同じ diagnostic の source snippet では ESC が wave57 lane D1 どおり `␛` へ置き換わった
- JSON Lines では `message` と `data.implementation_tag` の ESC が `\u001b` として escape され、raw ESC byte は stream に残らなかった

つまり attacker-controlled text が free text に届く経路は空想ではなく、現行 text renderer だけが危険な状態にある。

## 実装構造から分かったこと

- source snippet だけが `sanitizeTerminalControls` を通る。`message`、detail label/lines、note、fix title、label message は素通し
- `Validate` は `message`、label message、detail label、detail line の CR/LF を拒否するが、other control characters は拒否しない
- `Validate` は note と fix title の CR/LF を拒否しない。text renderer の `labeled` は newline split を continuation indent で表示するため、構造 injection になる
- JSON Lines は Go の JSON encoder が control character を escape する。`SetEscapeHTML(false)` は HTML escaping を外すだけで control escaping は残る
- `data` は machine-facing の正で、text renderer は generic に描かない。renderer sanitize の対象にする必要はない
- fix edit の replacement `text` はソース編集内容であり、free text sanitization の対象ではない
- `gom lsp` / `internal/lsp` は wave23 で撤回済みで現行 repo に存在しない。したがって lane prompt の LSP 比較は現行出力ではなく、将来復帰時の責任分界としてだけ扱える

## 責任分界の評価

| 出力 | 現状 | 判断 |
| --- | --- | --- |
| text | terminal-facing なのに free text が raw control byte を出す | renderer で human-facing free text を sanitize すべき |
| JSON Lines | control character は wire escape される。decode 後は raw text を保持する | payload は sanitize しない。consumer が描画責任を持つ |
| LSP | 現行提供面にない | 今回は決めない。将来復帰時に client capability / plaintext / markup context と一緒に決める |
| compiler 内部表現 | exact text を保持できる | 内部表現では sanitize しない。 renderer 境界で扱う |

## 結論

1. text renderer で human-facing free text も sanitize する方向を採用する
2. JSON Lines payload と `data` は sanitize しない
3. LSP は現行提供面にないため判断を留保する
4. note/fix title の newline を wire invariant として禁止するか、renderer replacement に任せるかは実装 lane で red-first fixture を作って決める

lane D では実装しない。実装作業は TODO DIAG-4 として登録する。

## 残課題

- tab を free text でも 4 空白へ展開するか
- note/fix title の newline 規則
- struct tag 以外の attacker-controlled text 経路の棚卸し
- spec §12 と design §2.3 に残る LSP 記述の扱い
