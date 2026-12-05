# v1では`gom install`を公開せず`go install`向けartifact契約を優先する

- 状態: 採用（wave92 lane C調査 — 実装なし、[検証](../sketch/2026-12-05-wave92-lane-c-gom-install-verify.md)）
- 日付: 2026-12-05

## Context

`gom install` は、Gom製CLIをリポジトリ指定で入れる `go install` 相当の経路としてfuture workに置かれてきた。module-local dependency emitは解消済みだが、外部module、install先、cache、Go module version解決、stdlib/toolchain version一致性が未設計だった。

現行の前提は次のとおりである。

- `gom build` / `gom run` はgenerated `.go`をソースの隣へ書く。別moduleのdirやmodule cacheへは書かない
- module-localなGom依存だけを推移的にcompileし、外部module dependencyはcompileしない
- external moduleやworkspace siblingから使うlibraryは`.gomi`とgenerated `.go`をpublish artifactにする。Go-only consumerがcompilerなしでlinkできるようにするためである
- compilerはstdlibの`.gomi`をbinaryにembedしてtypecheckするが、生成されたGoは`github.com/podhmo/gom/rt`と`stdlib/...`を普通のGo module dependencyとしてlinkする
- `go install module/path@version`はcurrent moduleを無視し、main packageだけを対象にし、GOBIN/GOPATHとcross compileのinstall先規則をGo側が持つ

## Decision

v1では`gom install`を公開しない。Gom製CLIやlibraryを外部へ配布するときの正は、generated `.go`を含むmodule artifactをpublishし、consumerには通常の`go install` / `go get`を使わせる。

これは「`gom install`を永久に作らない」という意味ではない。source-onlyなGom moduleをcompiler付き環境からinstallする意味はある。ただし、v1の公開面に入れるには次の未解決コストが大きい。

1. Go module cacheはimmutableかつ書き込み先ではないため、source-only moduleのcompileにはmodule全体のmaterialized copyが要る
2. compilerが生成するコードはcompiler binaryにembedされたstdlib interfaceでtypecheckされる一方、linkはtarget moduleがrequireする`github.com/podhmo/gom` versionに依存する。version skewの契約がない
3. source-onlyな外部Gom dependencyを再帰的にmaterializeすると、module graph・replace・vendor・cache invalidationの設計が一気に広がる。再帰 materializeしないなら対象を制限する必要がある
4. install先・binary名・cross compile・GOBIN/GOPATHはGoが既に正しく持つ規則なので、gomが再実装せず`go install`へ委ねるべきである

## 将来採用するときの最小設計契約

`gom install`を将来採用する場合、最初の公開形はremote source installだけに限定する。

1. 入力は`gom install MODULE/PACKAGE@VERSION` exactly 1件とする。relative/absolute path、pattern、`...`、versionなしlocal install、複数packageは初期scopeに入れない
2. version queryの解決とchecksum検証は`go mod download -json module@version`へ委ね、 concrete versionを確定してから処理する
3. target moduleの`go.mod`にreplace/excludeがある場合は`go install ...@version`と同じくrejectする。vendor directoryは使わない
4. module cacheへは書かない。downloadしたmoduleをinvocation-scopedまたはcache-scopedなcopyへmaterializeし、そのcopy内でbeside-source emitする。target packageと同一module内のGom依存だけをcompileする
5. external Gom dependencyは`.gomi`とgenerated `.go`を持つpublish artifact済みだけを対象にする。source-only external Gom dependencyの再帰compileは初期scopeに入れず、判別できた場合はGo toolchainのgeneric errorではなく専用diagnosticで説明する
6. target moduleがrequireする`github.com/podhmo/gom`とinstallに使うcompilerのversionが一致しない場合は初期scopeではfailする。黙ってtarget moduleのtoolchain requireを書き換えない。これはpre-v1のstrict contractであり、artifact format/version negotiationができたら緩和してよい
7. compile後のinstall実行は、materialized copy内でversion suffixなしの`go install`を呼ぶ形に寄せ、GOBIN/GOPATH、binary名、GOOS/GOARCHのinstall先規則をGoへ委ねる
8. copy pathをuser-facing diagnosticに漏らさない。generated `//line`は既存のmodule-root relative path stabilityを維持し、diagnostic上のsource identityはmodule/versionとmodule-relative pathから作る
9. bespokeなinstall artifact cacheは初版の必須要件にしない。入れる場合もmodule path、resolved version、compiler identity、Go version/GOOS/GOARCH/GOFLAGSをkeyに含め、atomic renameで作り、失敗は常にcache missへ倒す。Go build cacheと既存`gom build` cacheを優先する

## Alternatives

- **published generated `.go`に頼り、`gom install`を作らない**: v1ではこれを採用する。artifactをcommitしたGom CLI moduleはcompilerなしでも`go install`できる
- **full `go install`互換を最初から公開する**: 不採用。local install、複数package、pattern、replace/vendor、recursive source-only dependency、version skewまで公開契約が広がる
- **`gom install`を`go install`の薄いwrapperにする**: 不採用。generated `.go`済みmoduleでは`go install`そのもので足り、gom側の追加価値がない
- **compiler versionをtarget moduleへ合わせて自動取得する**: v1では不採用。toolchain bootstrapを再帰的に増やし、initial release前の公開面として大きすぎる

## Consequences

- v1の利用者向け導線は、publishするGom packageでは`.gomi`とgenerated `.go`をartifactに含めること、CLI配布も同じartifact契約を使うことに寄せる
- `gom install`はfuture workとして残るが、再検討時は上の最小設計契約から始める
- wave92 lane CではCLI・module cache・install実装を変更しない
