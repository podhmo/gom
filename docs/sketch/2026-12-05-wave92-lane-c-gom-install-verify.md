# wave92 lane C 検証: `gom install`の設計調査

- 目的: `gom install`をv1に入れるか判断する材料を作る。実装しない
- decision: [v1では`gom install`を公開せず`go install`向けartifact契約を優先する](../decisions/2026-12-05-gom-install-v1-scope.md)
- 調査日: 2026-12-05

## 1. 現行の事実

### Go側の`go install`

`go help install`の要点:

- `go install [build flags] [packages]`はmain packageの実行ファイルをGOBIN、なければGOPATH/binへ入れる
- `@version`付きではcurrent moduleを無視し、package pathまたはpatternだけを受け、relative/absolute file pathは受けない
- 複数引数は同じmoduleの同じversionに限り、対象はmain packageだけ
- vendorは使わず、対象moduleのreplace/excludeには制約がある
- cross compileではGOOS/GOARCH付きのinstall先を使う

つまりinstall先、binary配置、version解決、checksum、module cacheのほとんどはGo側がすでに所有している。

### Gom側のcompile/publish境界

現行compilerの境界:

- `gom build` / `gom run`はgenerated `.go`を入力`.gom`の隣へ書く（[generated placement](../decisions/2026-11-29-generated-go-placement-boundary.md)）
- `gom build` / `gom run`が自動compileするのは同一main module内のGom依存だけで、外部module・workspace sibling・module cacheのdirへは書かない（spec §6）
- external moduleの`.gomi`解決自体はある。`gomimport`はmain module、replace/workspace、vendor、module cacheを見て、`go list -m`だけではDirが空のとき`go mod download`でsource dirを得る
- external consumer向けlibraryは`.gomi`とgenerated `.go`をpublish artifactにする決定済み（[module publish workflow](../decisions/2026-11-30-module-publish-workflow-boundary.md)）
- compilerはstdlibの`.gomi`をtoolchain binaryへembedしてtypecheckするが、generated `.go`は`github.com/podhmo/gom/rt`や`github.com/podhmo/gom/stdlib/...`を通常のGo importとして出す

このため「compilerなしでinstallできる形」は既に存在する。publish側がgenerated `.go`をcommitすれば、Gom製CLIでも普通の`go install module/cmd/name@version`でbuildできる。`gom install`が必要なのは、generated `.go`をcommitしないsource-only module、またはpublish artifactをinstall時に検証・再生成したい場合だけである。

## 2. `go install`互換の分解

| 機能 | `go install` | 最小`gom install`での扱い |
| --- | --- | --- |
| `module/path@version`をcurrent moduleから独立にinstall | できる | 主対象 |
| install先（GOBIN/GOPATH/bin、cross compile） | Goが決める | compile後にversionなし`go install`へ委ねる |
| checksum/proxy/module download | Goが決める | `go mod download`へ委ねる |
| 複数package/pattern | 同一module/versionなら可 | 初期はexactly 1 package |
| versionなしlocal package | できる | 初期は対象外 |
| main以外のpackage build/cache | するがinstallしない | 対象外（mainだけ） |
| replace/exclude | 制約つき | 初期はreject |
| vendor | `@version`では使わない | 使わない |

`go install`互換を全部真似る必要はない。価値の中心はremote source-only installであり、local installやpatternは`gom build` + `go install`で代替できる。

## 3. 外部moduleとmaterialization

source-only moduleをcompileするにはgenerated `.go`を書く必要があるが、Go module cacheはimmutableなcacheであり、gomが書き込む場所ではない。既存decisionも「gomは別moduleのdirへ生成物を書かず、module cacheを書き換えない」としている。

したがって`gom install`を実装するなら、downloadしたmoduleをcopyするmaterializationが必要である。

1. `go mod download -json module@version`でconcrete versionとsource dirを得る
2. module全体をtemp dirまたはgom管理cacheへcopyする
3. copy内でtarget packageと同一module内依存を`gom build`相当でcompileする
4. copy内でversionなし`go install`を実行する

copyでもgenerated `//line`はmodule root relativeに保てる。wave91で入れたgenerated line path stabilityにより、同じmodule内ならinvocation cwdやcopy場所ではなくmodule-relative pathが出るため、installしたbinaryのstack traceがtemp pathに依存しにくい。一方、compile diagnosticのhuman-facing pathはcopy pathをそのまま見せるべきではなく、module/versionとrelative pathへ換える必要がある。

## 4. artifactと外部依存

source-only installの範囲を決めるうえで一番大きい分岐は、external Gom dependencyをどうするかである。

- 同一module内依存: copy内にあるためcompileできる。module-local transitive emitの既存仕組みを再利用できる
- external Gom dependency: module cacheや他moduleにある。publish decisionどおりgenerated `.go`を持つなら、gomがcompileし直さなくてもGo linkerが使える
- source-only external Gom dependency: Go linkerにはimplementationが見えない。これを救うには依存moduleも再帰的にcopyしてcompileする必要があり、module graph・replace・vendor・cache invalidationまで設計が広がる

したがって最小scopeでは、external Gom dependencyはgenerated `.go`をpublish artifactに持つものだけを対象にするのが自然である。source-only external dependencyを見つけた場合は、genericな`go build`失敗ではなく、「そのdependencyをartifact publishするか、consumer側でversioned generated artifactを使う」ことを説明する専用diagnosticが要る。

## 5. stdlib/toolchain version一致性

stdlibは2か所に現れる。

- compile時: compiler binaryにembedされた`.gomi` interfaceでtypecheckする
- link時: target moduleの`go.mod`がrequireする`github.com/podhmo/gom` moduleから`rt`とstdlib packageを解決する

このため、installに使うcompiler versionとtarget moduleのtoolchain dependencyがずれると、interfaceとimplementationの版ズレが起きうる。unknown `.gomi` directiveをexternal artifactでは読み飛ばすforward compatibilityはあるが、それは構文上の拡張であって、generated codeが期待するruntime/stdlib ABIの一致を保証しない。

取りうる契約:

| 案 | 評価 |
| --- | --- |
| exact version一致だけ許可 | 最小で安全。pre-v1/初期実装には適するが不便 |
| compilerがtarget moduleのrequireを自身のversionへ書き換える | Go module解決を侵し、黙って依存を変える。不適 |
| target moduleが要求するcompiler versionを自動取得して使う | 正しい方向だがtoolchain bootstrapが再帰し、scopeが大きい |
| artifact/compiler format versionを導入して互換判定する | 将来的には必要になりうるが未設計 |

最小設計ではexact version一致を要求し、mismatchはfailにするのが安全である。

## 6. cache

cacheは3層に分けて考える必要がある。

1. Go module cache: `go mod download`が持つ。gomは書き換えない
2. Go build cache: `go install`/`go build`が持つ。generated `.go`が同じなら再利用される
3. gom側のmaterialization/compile cache: copyと`gom build` incremental cacheの再利用

3は必須ではない。installは反復操作ではなく、最初はtemp copyでもよい。導入するなら、module versionはimmutableなのでmodule path+resolved versionを基本keyにできる。ただしgenerated outputはcompiler identity、Go version、GOOS/GOARCH/GOFLAGSに影響されうるため、それらもkeyへ入れる必要がある。failureは常にcache missへ倒し、atomic renameで作るべきである。

既存`gom build` cacheは`.gomi`、Go dep dir、go.mod/go.sum/go.work、compiler generation、`rt`/stdlib ABI、Go envをmanifest keyへ入れている。materialized copy pathを固定すれば再利用できるが、これは最適化であって初版のcorrectness contractではない。

## 7. v1 scope判断

`gom install`をv1へ入れないことを推薦する。理由は需要がないからではなく、Goが既に持つ配布経路で大部分を賄える一方、source-only installはmodule materialization、version skew、external dependency、cache contractを同時に決める必要があるためである。

実用上の配布経路:

- compilerを入れる: `go install github.com/podhmo/gom/cmd/gom@vX.Y.Z`
- generated `.go`をcommitしたGom CLIを入れる: `go install <module>/<cmd>@vX.Y.Z`
- Gom libraryを使う: `.gomi`とgenerated `.go`をpublishし、`go get`する

`gom install`の追加価値は、generated `.go`をcommitしないsource-only moduleをcompiler付き環境からinstallすることに限られる。v1の公開面を増やしてまで入れる必要性は低い。

## 8. 残る論点

将来実装するときにprototypeで確認すべきこと:

- copy内compileのdiagnostic source identityをtemp pathに漏らさず表示できるか
- generated `//line`がinstall後binaryでmodule-relative pathを保つか
- source-only external Gom dependencyを事前検出できるか（`go build`のgeneric failure前に）
- target moduleの`github.com/podhmo/gom` versionとcompiler build infoの比較を、development binaryやpseudo-versionでどう扱うか
- materialization cacheがcopy容量と無効化複雑さに見合うか
