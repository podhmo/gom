# wave82 lane C: Go external test package相当の採否

- 日付: 2026-12-03
- lane: wave82 C
- decision: [external-test-package-boundary](../decisions/2026-12-03-external-test-package-boundary.md)

## 現行確認

最小fixture:

- `lib.gom`: `package lib`
- `lib.gomi`: `package lib`
- `lib_test.gom`: `package lib_test`

に対して `gom test .` を実行すると、現行compilerは `E0605 package clause "lib_test" conflicts with earlier "lib"` を返し、test outputを生成しない。これはspec/designどおりで、1 directoryの `.gom` が1 package unitに入ることを確認した。

## 設計論点

### package grouping

`compileInputs` / `build.CompileFiles` / resolve.Filesはdirectory内 `.gom` を1つのpackage unitとして扱う。external test packageを認めるには、同じdirectoryをproduction packageとtest-only external packageへ分割する新しいgroupingが要る。diagnostic routing、build cache、output atomicity、inspectのpackage unit前提にも波及する。

### `.gomi`

`foo_test` はlibraryではないためinterfaceを公開しない。しかし現行規則は非main packageへ `<package>.gomi` を要求し、さらに同じdirectoryには既にproduction packageの `foo.gomi` がある。`foo_test`専用のinterface免除または無名test package contractを導入する必要があり、1 directory 1 interfaceの単純さを失う。

### generated Go ownership

wave80 lane Aで `<base>_test.gom` が自然な `<base>_test.go` を所有する形は解決済み。しかしexternal packageでは、generated fileのpackage clauseだけでなく、production package内declarationへのunqualified参照を禁止し、imported surface経由へ書き換える必要がある。現行compiler-internal test halfとuser-owned `_test.gom`のoutput ownershipだけでは足りない。

### dependency/import解決

black-boxにするには `foo_test` から `foo` をimportする必要がある。同じdirectoryのsourceを2 unitへ分けるため、filesystem上は自己importに近い特例になる。implementation import cycle検査、build cacheのdirectory manifest、gomimportの `.gomi` discoveryへ影響する。

### test-only visibility

`@test` helperや別 `_test.gom` の宣言を共有するとblack-box性が弱まる。共有しないと、既存の `_test.gom` が持つinternal testの利便性と外部test packageの利便性を両立できず、利用者が2種類のtest-only visibility規則を理解する必要がある。

## 代替手段

black-box testは別directoryにconsumer packageを作れば現行機能で書ける。この場合、libraryの `.gomi` に出たdeclarationだけを通常のimport解決で使うため、compiler特例は要らない。API usabilityの検証はexamples / integration test / consumer fixtureに置ける。

## package clause grouping prototype

review指摘を受けてthrowaway prototypeを行った。`compileInputs`のgroup keyをdirectoryだけでなくpackage clause込みにする変更自体は小さく、既存compileの一部は通った。一方で外部test fixtureは `import "m"` がE0606 `m -> m` になった。原因はimplementation import cycle検査がdirectory内 `.gom` をpackage clause無関係に走査し、production fileと `lib_test` fileを同一implementation graphへ混ぜるためである。またdirectory前提のbuild cache keyを変えたprototypeではcache testが失敗した。

`.gomi` 側は初版調査の見積もりより小さい。test-only fileだけのpackageは既に `.gomi` を要求されないため、`foo_test.gomi` の衝突は主要なblockerではない。残る実装costはpackage-aware cycle scan、build cache/dependency scheduling、自己import許可の境界、任意package混在を拒否するvalidationである。

## 結論

「単にpackage clauseでgroupingするだけ」で完了するほど小さくはないが、恒久的に不可能な領域でもない。wave82ではintegration costが残るため実装を見送り、現行では別directory consumerをblack-box testの書き場所にする。詳細は [decision](../decisions/2026-12-03-external-test-package-boundary.md)。
