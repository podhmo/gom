# wave58 lane C: dependency `.gomi` diagnostic path 調査

- 日付: 2026-11-28

## probe

同じ module 内の dependency `.gomi`（`example.com/main/lib`）を import し、foreign record candidate label を出すと、現行 JSON の foreign span は absolute host path だった。

```json
{"file":"/tmp/gompathprobe/lib/lib.gomi","start":{"line":3,"col":1,"offset":13}}
```

`replace` した別 module（`example.com/dep` → `/tmp/gompathdep`）でも同じく absolute host path だった。

```json
{"file":"/tmp/gompathdep/lib/lib.gomi","start":{"line":3,"col":1,"offset":13}}
```

text renderer は同じ path を `--> /tmp/gompathprobe/lib/lib.gomi:3:1` として表示し、snippet 取得にもその path を使う。

## 構造上の確認

- `gomimport.Loader` は `.gomi` を実 path `gomi` として `build.Input{Path: gomi}` に入れる。span の file 名はこの実 path を引く
- `diskFallbackResolver` は input/cache に無い file を `os.ReadFile(file)` で読む。absolute host path はそのまま source identity として機能する
- JSON wire の `span.file` は schema 上ただの string だが、実装では resolver / fix / test / editor 系が source lookup key として共有する
- spec fixture `-update` は wave57 lane D2 で、absolute foreign span file の `file` key を書き戻さず positions だけ残す。fixture portability と diagnostic semantics は既に分かれている

## module-relative 案の評価

main module 内では `lib/lib.gomi` のような相対表示は読みやすい。ただし external module では module-relative suffix だけでは owning module / version / replace 解決が分からず、実 path として開けない。module path や version を含む portable spelling は file path ではなくなり、resolver・schema・consumer 契約を変える。

diagnostic JSON は通常 compile した machine 上で即時に consumer へ渡される。editor/script が必要なのは portable な論理名より開ける path であり、checkout 移動後は offset/line 自体も stale になる。したがって JSON consumer のために実 path を残す利点の方が大きい。

## 結論

internal span / JSON / text の `span.file` は host path のまま維持する。module-relative 正規化は採用しない。text 側だけ cwd-relative に短くする presentation 改善は将来独立に検討できるが、この lane では導入しない。

詳細は [decision](../decisions/2026-11-28-dependency-gomi-diagnostic-path.md)。
