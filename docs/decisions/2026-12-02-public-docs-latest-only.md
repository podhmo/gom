# 公開 documentation site は latest-only とする

- 状態: 採用
- 日付: 2026-12-02

## 文脈

`https://podhmo.github.io/gom/` は Tutorial Pages workflow が `main` から生成する公開 documentation entrypoint である。v0.1.0 releaseを前に、初見の利用者が読む公開文書を release版に固定するか、進行中の `main` を示すかを決める必要があった。

v0.1.0固定版は install した toolchain と説明を一致させやすい一方、tag 前に内容を確定できず、版付きURL・更新運用・latest との関係を追加で決める必要がある。hybrid versioningも利用者導線としては自然だが、生成器と公開運用の責務が増える。v0.1.0では large static-site dependency を入れず、公開面の複雑さを増やさないことを優先する。

## 比較

### latest-only

`main` 由来の latest/unversioned documentation入口だけを公開する。生成器は現行の小さい static generationのままで済み、repository内の spec / decisions / guides との齟齬も少ない。利用者が install した release版と公開文書の内容がずれうる点は、active development であることを明示して受け入れる。

### v0.1.0固定版

release版利用者にとって説明と toolchain が一致しやすい。ただし tag 後でなければ正確な内容を確定できず、修正反映のたびに release documentation の更新手順が必要になる。v0.1.0の最小公開基盤としては重い。

### hybrid

landing / why / tutorial は latest、install や spec の一部だけ v0.1.0へ pin する案。利用者導線としては柔軟だが、どの page をどちらの版へ置くかの規則と生成器の責務が増える。large static-site dependency を入れない方針と相性が悪い。

## 決定

公開 documentation site は **latest-only** とする。

1. `https://podhmo.github.io/gom/` は `main` 由来の latest/unversioned documentation entrypoint とする
2. v0.1.0固定版および hybrid versioning基盤は作らない
3. 版付き documentation基盤は v0.2以降の roadmap判断へ残す
4. large static-site dependency は導入しない

## 影響

公開文書は常に `main` の状態を示す。v0.1.0利用者は release版と公開文書がずれうることを前提に読む必要があるため、READMEとlanding pageでは latest-only であることを明示する。将来 versioned documentation が必要になった場合は、この決定を置き換える roadmap判断として別途設計する。

検証: [wave74 lane C verification](../sketch/2026-12-02-wave74-lane-c-public-docs-latest-only-verify.md)
