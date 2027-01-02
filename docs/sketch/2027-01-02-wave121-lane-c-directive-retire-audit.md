# wave121 lane C audit — `//gom:abstract` / `//gom:private` retire可否

- 日付: 2027-01-02
- lane: [wave121 prompts](2027-01-01-wave121-prompts.md) C
- 対象: positive-only regeneration 後の `//gom:abstract` / `//gom:private` reader、spec、再生成 carry、migration helper
- 形態: audit-only。implementation/spec/guideは変更しない。legacy reader削除そのものは別途採択する

## 結論

| retire候補 | 判定 | 根拠 | migration helper |
|---|---|---|---|
| `//gom:abstract` | retire可 | bare `type T` がすでにpositiveなabstractness contractであり、directiveは自分自身を再出力するだけ | 不要。retired tombstoneとして認識し、再生成時にdropするので足りる |
| `//gom:private` | retire可 | positive-only regenerationではabsenceがvisibilityの正であり、claimはimporter semanticsを持たない | `--repair-private` / `--drop-private-claims` / W0005 / W0006 / W0008 / E0611まで撤去できる |

両方とも「headをunknownへ落とすhard removal」は避けるべきである。unknown interface directiveは前方互換のためverbatim保存されるので、残ったlegacy行が逆に消えなくなる。`abstract` / `private` はactive directiveとしてはretireしつつ、headだけはretired tombstoneとして認識し、main moduleではdrop予告警告を出し、regenerationではcarryしない形がよい。

## 観測

### abstract directiveはsemantic no-op

probeでは、prior `.gomi`を次の2形で用意した。

```gom
//gom:abstract T
type T
```

```gom
type T
```

同じtransparent record implementationに対して`gom info`を実行すると、directive行を除く出力は一致した。directiveなしのbare `type T`もabstractのまま維持された。これはimplementationでも、抽象性判定が`scanAbstract`ではなく`priorAbstractTypes` / `keepsAbstractType`側へあることと一致する。

### absenceはprivate visibilityとして十分

`helper`を持つimplementationに対し、public declarationだけを持つprior `.gomi`から`gom info`を実行すると、`helper`は出力へ追加されなかった。positive-only defaultでは`//gom:private`を書かなくてもhiddenのままである。signature carry用metadataが更新されうるだけで、hidden memberの再公開は起きない。

### first-partyの現在状態

liveな`.gomi` artifactに対するscan結果は次のとおり。compilerのregression fixtureやdocs内の例はfirst-party projectの運用状態ではないため分けて扱う。

| project | 確認対象 | `//gom:private` | `//gom:abstract` |
|---|---|---:|---:|
| `podhmo/gom` | `bench` / `examples` / `tutorial` / `stdlib` のlive artifact | 0 | 2（`examples/module-layout/textkit/textkit.gomi`の`Slug`、`tutorial/26-packages-tooling/fraction/fraction.gomi`の`Fraction`） |
| `podhmo/selfish` | 4つのlive `.gomi` | 0 | 1（`internal/internal.gomi`の`App`） |
| `podhmo/gom-usecases` | `goparser`の3つのlive `.gomi` | 0 | 1（`goparser/scanner/scanner.gomi`の`ScannerState`） |

`selfish`のmainはpositive-only migration commit `6c03aa4`（`chore: Gom v0.2.0のpositive-only interfaceへ移行する (#53)`）、`gom-usecases`のmainはmigration commit `ec739cb`（同様の`(#60)`）にある。`v0.2.0` releaseはpublish済みで、release noteにpositive-only default、`--drop-private-claims`、v0.2.0 toolchain floorが書かれている。したがって[rollout decision](../decisions/2026-12-30-gomi-positive-only-default-rollout.md)のfirst-party条件は、private claimについては観測できた。

`podhmo/gom`内の`cmd/gom/cli_test.go`、`internal/iface/noescape_test.go`、`testdata/fmt/interface_directives.*.gomi`のlegacy directiveは、reader/migrationのregression coverageであってproject運用の未移行ではない。implementation laneで撤去・置き換える対象になるが、first-party scanのblockerにはしない。

## retire候補ごとの影響範囲

### `//gom:abstract`

| 領域 | 影響 |
|---|---|
| active reader / carry | `internal/iface/private.go`の`scanAbstract`、`internal/iface/draft.go`の`d.abstract`とdirective再出力を撤去できる |
| 必ず残すもの | `priorAbstractTypes`、`keepsAbstractType`、E0610の`abstract_shape_changed`はbare `type T`のpositive contractなので残す |
| importer / typechecker | 影響なし。directiveはcommentであり、importerはbare `type T`だけを見る |
| directive validation | activeな`mutable`相当のpayload/attachment validationからは外す。head自体はretired tombstoneとして扱う |
| spec / guide | spec §7のcarry説明とdirective index row、guideのinterface-files説明を削る。bare `type T`の説明は残す |
| tests / fixtures | abstract carryを期待するCLI/unit testを削除または「directiveが落ちてabstract型だけ残る」期待へ変える。live artifact2件のdirective行は再生成または手動で落とす |
| migration helper | 新設不要。semantic no-opなので、通常の`gom info`がdropすれば足りる |

### `//gom:private`

| 領域 | 影響 |
|---|---|
| active reader / claim解釈 | `scanPrivate`、`privateClaim`、exact/durable一致判定、orphan claim carry、contradictory claim処理を撤去できる |
| positive-only本体 | `hideByPrivateClaim`末尾にある「prior positive surfaceにないmemberをabsenceで隠す」分岐は残す。private claim撤去と混ぜて消さない |
| hidden type参照検査 | `hiddenTypes`二回draftとE0006系の参照検査はabsenceベースでも必要なので残す |
| canonical signature helper | `canonicalPrivateText` / qualifier正規化は名前に反してprivate専用ではなく、`noescape` / `result-notaint` carryのprior signature比較でも使う。全部消せると仮定しない |
| CLI / migration helper | `--repair-private`と`--drop-private-claims`を撤去できる。`--positive-only`はscript compatibility flagとして別論点 |
| migration検査 | `DraftWithPriorSurfaceMigrationFindings`、E0611、W0008、`SurfaceDifferences` / `MetadataDifferences`の現行callerはprivate claim migrationだけなので、helper撤去と一緒に整理できる。将来用途を残すかはimplementation laneで判断する |
| diagnostics | W0005 / W0006 / W0008 / E0611はretired扱いにし、番号を再利用しない。E0006 / E0610はpositive-only contractのため残る |
| spec / guide / runbook | legacy input、repair、drop migration、W0005/W0006/W0008/E0611の説明を削り、absenceによるhidden化を正にする。release runbookのmigration節は完了済み手順としてarchive方向へ整理できる |
| tests / fixtures | `cmd/gom/cli_test.go`のprivate claim / migration coverageが最大の削除面。`testdata/fmt/interface_directives.*.gomi`やdocs内例も更新対象 |

## first-party project確認手順

retire implementationを採択した場合、external projectの状態を記憶や古いcheckoutで判断せず、次を再実行する。

1. `podhmo/gom`、`podhmo/selfish`、`podhmo/gom-usecases`の対象branchをfetchし、確認commitを記録する。
2. private claimがlive artifactへ残っていないことを確認する。gom repoのcompiler regression fixtureは対象外とする。

   ```sh
   rg -n '^\s*//gom:private\b' -g '*.gomi' bench examples tutorial stdlib
   rg -n '^\s*//gom:private\b' -g '*.gomi' /path/to/selfish /path/to/gom-usecases
   ```

   期待はいずれも出力なし。出力があればpackageごとに`gom info --drop-private-claims`時代のmigration済みか、単なる残存行かを切り分ける。
3. abstract directiveの残存を列挙する。

   ```sh
   rg -n '^\s*//gom:abstract\b' -g '*.gomi' bench examples tutorial stdlib
   rg -n '^\s*//gom:abstract\b' -g '*.gomi' /path/to/selfish /path/to/gom-usecases
   ```

   現時点の既知4件以外があれば、その型がbare `type T`で公開されていることを確認する。bare abstract declarationがある限り、directive削除でconsumer semanticsは変わらない。
4. retire implementation後は、各projectで`.gomi`を再生成し、retired directive warningが1回だけ出て行が落ちること、次回実行が無差分であることを確認する。generated `.go`に差分が出た場合はcomment migrationの前提を外れているのでcommitしない。
5. project固有検証を実行する。gom repoはrepo checks、selfishは`make verify-gom`、gom-usecasesは`sh scripts/check-goparser.sh`を使う。
6. 最後に同じscanでlive artifactの`//gom:private` / `//gom:abstract`が0件であることを確認する。docsや過去のsketchに残る例はmigration対象にしない。

## decision草案

以下はimplementation laneを採択するときのdecision草案であり、このaudit自体は採用済みdecisionではない。

```md
# legacy `.gomi` directive `abstract` / `private` をretireする

- 状態: draft
- 日付: 2027-01-02
- Supersedes: gomi-abstract-private-carry の abstract/private carry、positive-only rollout の legacy private claim互換期間

## 決定

1. `.gomi`のbare `type T`だけをabstractness contractとする。`//gom:abstract`はactive directiveとして持たない。
2. `.gomi`へ宣言を書かないabsenceだけをGom import visibilityのhidden表現とする。`//gom:private`はactive directiveとして持たない。
3. positive-only regenerationではlegacy `//gom:abstract` / `//gom:private`行をcarryしない。headはunknown directiveへ落とさず、retired tombstoneとして認識する。main moduleでは再生成時にdropされる旨のwarningを1回出し、出力からは落とす。外部dependency `.gomi`では従来どおりmetadata warningを出さない。
4. `--repair-private`と`--drop-private-claims`はfinite migration helperとして撤去する。通常のpositive-only regenerationがlegacy行を落とすため、専用modeは残さない。
5. W0005 / W0006 / W0008 / E0611はretired codeとし、番号を再利用しない。E0006 / E0610、bare abstract typeのshape保存、absenceベースのhidden type参照検査はpositive-only regeneration本体なので残す。
6. first-party projectでは、live `.gomi`のlegacy directive scanが0件であることを確認してからcloseする。
```

warningに新codeを使うか既存codeへ寄せるかはimplementation detailとして残してよいが、messageは「unknown / typo」ではなく「retired directiveをdropする」意味にする。unknown扱いのままではforward-compatible verbatim保存と衝突するため、少なくともpreservation側ではretired headを特別扱いする必要がある。

## audit後に残る判断

- retired tombstone warningに新codeを割り当てるか、warningなしでdropするか
- migration専用だった`SurfaceDifferences` / `MetadataDifferences`をdead codeとして消すか、将来のsurface migration基盤として残すか
- release runbookのprivate migration節をどのタイミングで完了済みarchiveへ移すか

## 検証

audit-onlyでimplementation/spec/guideは変更していない。probeは`/tmp`の使い捨てmoduleで確認し、repo checksは次がすべてpassした。

```sh
gofmt -l .                    # 出力なし
git diff --check              # pass
go vet ./...                  # pass
sh scripts/check-sumtype.sh   # pass
go test ./...                 # pass
```

残件はない。retire implementationそのものは別laneの採択対象である。

## 非目的

- `//gom:mutable` / `//gom:noescape` / `//gom:result-notaint` / `//gom:role-method`のretire判断
- `--positive-only` compatibility flagの削除
- `.gomi` positive listそのものやabstract type意味論の変更
