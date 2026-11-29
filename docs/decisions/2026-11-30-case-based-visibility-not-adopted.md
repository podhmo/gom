# Go 式 case-based visibility は Gom の値名へ導入しない

- 状態: 採用
- 日付: 2026-11-30

## 文脈

Go 式の大文字 export / lowercase unexported を Gom の値名へ導入すると、visibility を名前から推せる一方で `.gomi` 所有モデルを簡略化できるかが open question だった。wave64 lane E で現行 surface、構文、`.gomi` の役割、移行規則を調査した。

## 決定

Gom の値 visibility に Go 式 case-based rule を導入しない。公開の正は引き続き `.gomi` とし、lowercase public value を許す現行 surface を維持する。

## 理由

- `.gomi` は visibility list だけでなく、transparent/abstract type、シグネチャ契約、`noescape` / `result-notaint` / `mutable` metadata、conformance、incremental build の interface hash を担う。case rule を入れても所有モデルは消えない
- Gom では uppercase が constructor/type 側の lexical convention で、constructor は値としても渡せる。uppercase public function を入れると grammar/namespace/pattern resolution の再設計になる
- stdlib/tutorial/examples の public value は lowercase が normal で、`List.map` のような pipeline surface を `List.Map` へ変える ergonomics cost が大きい
- migration は module boundary を越える consumer を同時に書き換えられず、互換 alias を残すと公開面が増えて簡略化目的に反する

調査記録: [wave64 lane E](../sketch/2026-11-30-wave64-lane-e-case-visibility-verify.md)。
