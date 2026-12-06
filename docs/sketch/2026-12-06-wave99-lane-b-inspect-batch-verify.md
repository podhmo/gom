# wave99 lane B 検証: inspect declaration hitとbatch inspect

- 目的: type/constructor宣言名をinspect hitにし、同じpackage unitの複数exact positionsを1 compileで検査する
- 検証日: 2026-12-06

## 実装

type/constructor宣言名はresolve済みsurface syntaxの`Defs` tableからexact-position hitへ入る。fn宣言名やtype annotation/useと同じく、declarationそのものがintroduceするsymbolとdefinition/docを返す。

batch inspectはrepeated `--loc FILE:LINE:COL`を受け取る。positionsは先頭fileを含む同じpackage unit内に限る。package unitは1回だけcompileし、fileごとのtyped/resolved resultを使ってinput順に検査する。出力はpositionごと1 objectのJSON Linesで、各objectは`loc`をechoする。一部missでも全positionを出してexit 1、usage/input errorはexit 2で出力しない。single `--loc`は長さ1の同じ形で、従来objectに`loc` fieldが加わるだけである。

## 検証

CLI testで次を固定した。

- `type Shape`のtype宣言名が`kind:type` / `name:Shape`でhitし、implementation declarationへjumpする
- sum variant `Circle`のconstructor宣言名が`kind:ctor` / `name:Circle` / `type:Int -> Shape`でhitし、implementation declarationへjumpする
- sibling `.gom` fileをまたぐ2 positionsを1 invocationで検査し、2 objectsがinput順に返る
- 一部missでは2 objectsを返してexit 1になる
- 別package unitのfileを混ぜるとstdoutなしでexit 2になる
- 同じfileをrelative pathとabsolute pathで混ぜてもcanonical lookupでは同一package unitとして扱う。同じmodule context内のdirectory/module-root symlink aliasは同一packageとして扱うが、別module/workspace contextのaliasやfile symlink先一致だけでは別package directoryのfileを同一扱いしない。symlinkを含むpathでは`..`をsymlink解決後に評価する

## 起動回数の効果

gom-usecases `goparser`の`parser/parser.gom:101:7`を10 positions指定したad-hoc計測では、同一checkoutでbuilt `/tmp/gom-wave99b`を使い、single inspectを10回sequential実行したwallが約1.09s、10個の`--loc`を1 invocationへ渡したbatchが約0.11sだった。同一positionの繰り返しでありwrapper workloadそのものではないが、process起動とpackage compileの重複がbatchで除去されていることを確認するには十分な差である。

## 完了前確認

実施: `gofmt -l .`空、`go vet ./...`、`go test ./...`、`sh scripts/check-sumtype.sh`、`sh scripts/check-staticcheck.sh`。
