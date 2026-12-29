# positive-only regeneration を default にし、private claim migration は release 後に段階 rollout する

- 状態: 採用（wave111 lane A。検証: [lane A検証](../sketch/2026-12-30-wave111-lane-a-positive-only-default-verify.md)）
- 日付: 2026-12-30
- Supersedes: [gomi-stale-private-claim-warning](2026-12-05-gomi-stale-private-claim-warning.md) のうち「draft は fail-open で member を公開面へ出す」部分
- Supersedes: [gomi-private-claim-repair-assistant](2026-12-06-gomi-private-claim-repair-assistant.md) のうち「既定の `gom info` は fail-open 挙動を維持する」部分
- Supersedes: [gomi-private-reference-draft-suppression](2026-12-06-gomi-private-reference-draft-suppression.md)

## 文脈

[positive-only regeneration](2026-12-17-gomi-positive-only-regeneration.md) は、wave109 で `gom info --positive-only` と `gom info --drop-private-claims` の opt-in 実装まで進み、selfish / gom-usecases/goparser の probe で公開 API 同一性と migration 安全性を確認した。ただし default 化は保留だった。

legacy の通常再生成は、新規 lowercase value を private claim へ書き、型宣言や複数名 `let` を公開面へ出し、stale exact claim を fail-open で公開へ戻す。positive-only を opt-in のままにすると、migration 後の project が bare `gom info` を実行しただけで再公開や claim 再生成へ戻る。したがって rollout 前に default を決める必要がある。

## 決定

### default

bare `gom info` は、既存 `.gomi` がある package で positive-only regeneration を default とする。初回生成（既存 `.gomi` なし）は従来どおり maximal seed とする。`--positive-only` は script 互換のため受け付けるが、独立した mode ではなく bare `gom info` と同じ動作である。legacy の「新規 member を公開または private claim へ出す」再生成 mode は残さない。

positive-only では、公開宣言にも legacy private claim にもない新規 member を公開面にも private claim にも出さない。stale exact private claim から公開面へ戻さず、member を hidden のまま W0005 で review へ出す。既存公開 member が absence ベースの hidden 型を参照する場合は E0006 で止める。新規公開型を draft しないため、旧来の W0007 は retired とする。

canonical な `<package>.gomi`（raw path spelling ではなく実ファイル同一性で判定）が compile できない、または package 名が implementation と一致しない場合は、positive-only contract を検証できないので E0610 で止める。`-o` の出力先が別 package の既存 draft である場合は canonical interface ではないので、directive を移植せず新規 draft として扱う。

### private claim の位置づけ

`//gom:private` は legacy 互換入力とする。既存 claim は migration まで読み続けるが、再生成で新規には書かない。`--repair-private` は legacy claim を一時的に維持する project のための migration aid であり、新規 claim 運用を推薦しない。migrated package で member を隠す方法は `.gomi` からの absence とする。

legacy private claim の読み込み自体は positive-only default を含む最初の release では終えない。終了条件は次のとおりとし、実際の削除は別 wave で行う。

1. positive-only default と `--drop-private-claims` を含む release が publish されている
2. selfish と gom-usecases/goparser の migration PR が merge されている
3. first-party project で `//gom:private` が残っていないことを scan で確認している
4. external user 向けに migration runbook と release note が出ている

### migration rollout

migration は公開 API を変えないが、旧 toolchain での再公開を避けるため、project 側は先に positive-only default と `--drop-private-claims` を含む release へ toolchain を更新する。v0.1.1 は insufficient とする。release 採番時に concrete version を docs / guide / W0008 explanation へ反映する。

gom repository 内の dogfood artifact（`bench`、`examples/module-layout/textkit`、`tutorial/26-packages-tooling/fraction`）は source build を使う lane A prototype として先に移行する。外部 project への post-release rollout 順は次とする。

1. selfish（`pkg/commithistory/history`、`pkg/commithistory`、`internal`）
2. gom-usecases/goparser（`ast` / `scanner` を先に、consumer の `parser` を最後に）
3. gom-usecases 内の残りの `.gomi` 保有 package（該当が出た場合）

各 package では、先に bare `gom info` の公開 API 更新を review/commit し、無差分または review 済みの状態で `gom info --drop-private-claims` を実行する。E0611 で止まった場合は public API drift を先に解決し、E0610 で止まった場合は implementation または `.gomi` の positive contract を先に修復する。migration 後の generated `.go` に差分が出る場合は公開面同一性の前提を外れているため commit しない。

詳細な運用手順は [release runbook](../ja/release-runbook.md) を正とする。

## 根拠

positive-only の意味論は wave109 で検証済みで、default 化そのものに新しい意味論を足さない。default を変えないまま migration だけ進めると、migration 後の第一回 `gom info` が legacy mode で動き、消した claim や hidden member を再生成する。したがって rollout の前提として default 化が必要である。

in-repo dogfoodを先行させるのは、compiler source buildに追従するartifactでmigration検証を完結できるためである。外部 rollout を selfish → gom-usecases/goparser の順にするのは、wave109 の probe で検証済みであり、claim 数と consumer 影響が小さい順に実運用へ近づけるためである。goparser は `parser` が `ast` / `scanner` に依存するので、consumer を後にする。

legacy claim 読み込みを同じ release で終えないのは、external project の migration 時間を残すためである。一方、positive-only absence があれば claim は新規運用に不要なので、first-party migration と告知を条件に終了できる。

## 検証計画

- bare `gom info` が既存 interface の公開集合を保ち、新規 member / private claim を出さない CLI fixture
- `--positive-only` 指定が compatibility flag として成功する既存 fixture
- stale exact claim が公開へ戻らず W0005 になる fixture
- 既存公開 member の hidden 型参照が E0006 で止まる fixture
- in-repo dogfood artifact の `--drop-private-claims` migration と `gom check` / repository test

検証結果は [lane A検証](../sketch/2026-12-30-wave111-lane-a-positive-only-default-verify.md) に記録する。

## トレードオフ

- 既存 `.gomi` が invalid な project は、初回の positive-only regeneration で E0610 を受け取り、手修復が必要になる。公開面を空扱いして mass-publish するより安全側である
- 公開したい新規 member は `.gomi` へ明示的に書く必要がある。誤公開より意図的な公開を優先する
- private claim 読み込みの削除は残件として残る。終了条件を先に決めることで、互換コードを無期限には引きずらない
