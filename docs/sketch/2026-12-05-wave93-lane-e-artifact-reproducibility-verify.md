# wave93 lane E 検証: generated artifact byte reproducibility

- 目的: generated comparator名のfile tagを入力path spellingではなくartifact-facing pathから作り、root/subdir invocationでgenerated `.go`をbyte-identicalにする
- 関連: [generated line path stability](../decisions/2026-12-05-generated-line-path-stability.md)、goast feedback [#609](https://github.com/podhmo/gom/pull/609)
- 検証日: 2026-12-05

## 結果

修正した。`build.Input.LinePath`をloweringの`Env.ArtifactPath`へ渡し、`gomEq<N>_<filetag>` / `gomShow<N>_<filetag>` / lowering temp名のfile tagをartifact-facing pathのfnv32aから作る。diagnostic spanの入力pathは変えず、generated artifact側の名前だけを安定化した。codegen/loweringの生成規則が変わるためincremental build cacheの`genVersion`を6から7へ上げた。

## red/green

実装前に`TestBuildLinePathsAreModuleRelativeAcrossCwd`へ`List Int`の等価比較を足してredを確認した。`//line`は両invocationとも`sub/pkg/main.gom`へ安定していたが、comparator名だけが`gomEq17036c83b`と`gomEq183d788b0`に分かれ、generated output全体がbyte-identicalではなかった。

実装後は同testがpassし、root invocation（module rootから`gom build sub/pkg`相当）とsubdir invocation（`sub`から`gom build pkg`相当）でgenerated `.go`全体が一致する。`internal/lower`のunit testでは、異なる入力spellingに同じartifact-facing pathを与えたとき同じcomparator名になることを固定した。

## 検証

- `go test ./cmd/gom -run TestBuildLinePathsAreModuleRelativeAcrossCwd -count=1`
- `go test ./internal/lower -run TestEqDeclNamesTagged -count=1`
- `go test ./internal/lower ./internal/build -count=1`
- `go test ./...`

## 残件

なし。formatterやpublic APIの変更はscope外どおり行っていない。
