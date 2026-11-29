# wave64 lane F 調査: library/module boundary example の置き場

## 結論

user-facing な置き場は **examples に 1 つだけ project-template 型の module boundary example を足す**のがよい。tutorial や testdata へ主体を置くのは合わない。ただし実装時は「feature catalog を増やす例」ではなく、generated `.go` / `.gomi` publish layout を示す canonical template に絞るべきである。

この lane は調査だけで、example は追加していない。

## 前提

wave63 lane B の decision により、external module から使う library package は `.gomi` だけでなく generated `.go` も artifact として publish する。main module 内の application/tutorial/test fixture は generated output を ignore してよいが、library boundary では Go link のために generated `.go` が要る。

現状のカバーは分かれている。

- `examples/gist-cli` / `linkcheck` / `rgrep`: user-facing だが、すべて main module 内の CLI application。third-party dependency、publishable library、handwritten Go consumer はない
- `testdata/multifile`: handwritten Go から generated package を呼ぶ executable regression はあるが、ユーザー向け layout guide ではない。名前も fixture 用で、publish/commit 方針や module metadata の説明はない
- tutorial step 26/27: multi-file package、`.gomi`、`gom info`、`@extern` shim を教えるが、external module publish layout は教えない。tutorial generated `.go` は ignore 前提なので、commit artifact を示す題材とも相性が悪い

## 置き場比較

| 置き場 | 適合 | 不適合 |
| --- | --- | --- |
| `examples/module-layout/`（仮称） | user-facing template として README・layout・build/run 手順を置ける。generated `.go` commit の意味を実物で示せる | examples の freshness 保守対象が増える。generated artifact diff noise を受け入れる必要がある |
| tutorial 新 step | 学習順に乗せられる | tutorial fixture は generated output ignore が前提で、publish artifact を commit する layout と矛盾する。27 step の言語ツアーに module publishing を足すと scope が膨らむ |
| `testdata/multifile` 拡張 | compiler regression としては正しい。既に handwritten Go consumer がある | fixture は discovered documentation にならない。module publish の README 的説明や third-party dependency 方針を置く場所ではない |

したがって **examples を正、testdata/multifile は regression として残す**のがよい。testdata 側を広げるのは、compiler の挙動が増えたときだけにする。

## example に含めるもの

### 必須

1. **publishable Gom library module**
   - `<pkg>.gom`、`<pkg>.gomi`、generated `<pkg>.go` を commit する
   - public API は小さく、transparent type と abstract typeを 1 つずつ程度にする
   - `gom info` 再生成 workflow を README に書く
2. **handwritten Go consumer module**
   - generated package を ordinary Go API として呼ぶ小さい `main.go` / test を持つ
   - `.gomi` ではなく generated `.go` が Go link に必要なことを示す
3. **Gom consumer module**
   - `.gomi` を通じて Gom 側型検査が効くことを示す
   - Go consumer と Gom consumerで artifact の役割が違うことを README で分ける

Gom consumer を省くと `.gomi` の価値が見えず、Go consumer を省くと generated `.go` publish の価値が見えない。どちらも小さい harness に留めるべきである。

### 入れてよいが最小化するもの

4. **`@extern` backing layout**
   - 1 関数だけ `shim.go` に置くのは有用。beside-source emit、handwritten file naming、generated caller、wave64 lane A の backing type witness を実 layout で示せる
   - 複数 extern や complex shim は入れない。module boundary example の主題から外れるため

### 初版には入れないもの

5. **third-party Go dependency**
   - 今回の主題は Gom package を module boundary 越しに publish/consume することであって、third-party dependency management ではない
   - external network/module version の保守点を増やし、example の failure 原因を compiler boundary から遠ざける
   - 既存 examples も third-party dependency を持たない方針なので、初版は stdlib Go packageだけでよい。dependency policy の example が必要なら別の project-template lane に分ける
6. **multi-package Gom application**
   - module-local transitive emit はすでに compiler/testdata の主題であり、この example に入れると「external module publish」と「同一 module 内 multi-package app」の2題になる
   - 初版は library module + consumer modules に絞る。multi-package application template が必要なら examples ではなく quick start / `gom init` story と一緒に別検討する

## 推奨 layout

名前は仮で、実装 laneで決めればよい。

```text
examples/module-layout/
  README.md
  textkit/                  # publishable Gom library module
    go.mod                  # module example.com/gom-textkit など
    textkit.gom
    textkit.gomi
    textkit.go              # generated; commit する
    shim.go                 # 1 つだけ @extern backing
  gom-app/                  # external module として見立てた Gom consumer
    go.mod
    main.gom
  go-app/                   # handwritten Go consumer
    go.mod
    main.go
    main_test.go
```

consumer modules は `replace example.com/gom-textkit => ../textkit` を使う。これは真の module cache 配布ではないが、repository 内で hermetic に external module boundary を示せる。README には、実際の公開では module path を canonical にし、`.gomi` と generated `.go` を tag/publish artifact に含める必要があると書く。

root `go test ./...` は nested module の中へ入らないため、integration test は root module 側の `examples/module-layout` test か script が consumer module を explicit に実行する必要がある。実装 laneでは最初にこの test harness を決めるべきである。

## 残課題

- nested module example を root CI/freshness audit へどう組み込むか
- generated `.go` commit の freshness を `gom build` 後 diff で検査するか、content hash で検査するか
- module pathに `example.com` を使うか、`github.com/podhmo/gom/examples/...` 風の実 path を使うか。copy/paste template としては `example.com` が安全だが、実 publish 手順の説明は別途必要
- `gom init` / quick start ができたとき、この example を canonical template へ昇格するか

## wave64 closeout への提案

open question は「examples に project-template 型 example を 1 つ追加する」方向で close 候補にし、実装 TODO を切るのがよい。ただし scope は上記の必須 3 件 + 最小 `@extern` に限定し、third-party dependency と multi-package Gom application は別課題へ分ける。
