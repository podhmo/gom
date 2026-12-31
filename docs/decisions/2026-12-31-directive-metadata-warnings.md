# malformed/misplaced directiveはwarning、連続attributeはerrorにする

- 状態: 採用（wave116 lane G prototype、[検証](../sketch/2026-12-31-wave116-lane-g-directive-warnings-verify.md)）
- 日付: 2026-12-31

## Context

`//gom:` directiveはheadが登録済みでも、置き場所・付着先・payloadが崩れると個別scannerが静かに無視していた。特に`//gom:role-method`のguard typoはpackage-level functionの公開状態を逆転させたまま、再生成時にdirective自体も消えうる。一方で、外部依存の`.gomi`は新しいtoolchainのmetadataを受け取ることがあり、未知・未解釈metadataをdependency compileのエラーへしてはいけない。

`//gom:embedded`のようなhead token prefix overmatchは、`//gom:embed`のmalformed payloadとunknown directiveの両方へ二重に乗っていた。また、grammarが1 declaration 1 attributeと決めているにもかかわらず、連続する2個目のattributeは「attribute applies only to fn/let」という misleadingなparse errorになっていた。

## Decision

- 登録済みdirectiveを効かないfile kindへ置いた場合、宣言からdetachedしている場合、または付いた宣言種が合わない場合は W0009 warningとする。
- `noescape` / `result-notaint` / `mutable` / `abstract`のpayload形状またはguard名が対象declarationと合わない場合は W0010 warningとする。
- `//gom:role-method`のpayloadなし、非`@method`への付着、guard名不一致は W0011 warningとする。visibilityを変えるclaimなので独立codeで説明する。
- これらはerrorにしない。metadataが壊れていてもsource本体はcompileできることが多く、warningは`gom info`再生成前に表示すれば十分である。`@extern let`に付いた`//gom:embed`のように既存の意味論error（E0512）がある場合はそちらを優先し、重複warningは出さない。
- 外部依存`.gomi`ではW0004に加えW0009 / W0010 / W0011も黙って無視する。main moduleまたは明示入力の`.gomi`では報告する。
- `//gom:embed`のhead判定はwhitespace区切りまたはmalformed glued payloadを意図した形だけに限定する。`embedded`のようなidentifier continuationはembedではなくunknown directiveとしてだけ扱う。
- 連続する2個目のattributeはwarning化しない。1 declaration 1 attributeはgrammar上のhard constraintなので、専用messageのE0101 errorのままとする。

## Consequences

- main moduleの壊れたinterface metadataはimport時、interface compile時、`gom info`のprior interface読み込み時にwarningへ出る。同じwarningが複数経路で出た場合は報告直前にdedupする。
- 外部dependencyを新しいtoolchainのmetadataで壊さないforward compatibilityは維持される。
- malformed directiveの意味解釈は変えない。warningを足すだけで、scannerが今まで無視していたlineを新たに有効化はしない。
