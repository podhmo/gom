# `.gomi` diff noiseはpositive-only regenerationで分離済みとする

- 状態: 採用（wave123 lane C audit、[検証](../sketch/2027-01-02-wave123-lane-c-gomi-noise-audit.md)）
- 日付: 2027-01-02

## 文脈

legacyな`.gomi` regenerationでは、hidden memberを`//gom:private` claimとして残したため、internal refactorや型形状の変化がpublic contractのreview diffへ大量に混ざった。positive-only regeneration defaultとprivate claim migration後、hidden memberは`.gomi`へのabsenceだけで表す。wave123 lane Aではlegacy `//gom:abstract` / `//gom:private` directive自体もretired tombstoneとしてdropする。

残るreview noiseに対し、`.gomi`内のsection分離や外部summary toolが必要かは未決だった。

## 決定

`.gomi` diffのpublic/private noise分離は、positive-only regenerationで解決済みとする。section分離や外部summary toolは現時点では追加しない。

1. `.gomi`はpublic contractとconsumer-visible metadataだけを保持し、private implementationのreviewは`.gom` / generated `.go`のdiffで行う。
2. `result-notaint` / `noescape` / `role-method`などのdirectiveはconsumer-visible metadataであり、機械的な更新でもpublic declarationと一緒にreview対象へ残す。diff表示から分離しない。
3. legacy directive tombstone dropやcompiler rendering変更に伴うone-time migration diffは、継続的noiseとして扱わない。upgrade guideやrelease noteで扱う問題であり、恒常的なsummary toolの根拠にはしない。
4. positive-only後のsteady stateで、public API変更を伴わない周期的な`.gomi` diffがfirst-party projectで再観測された場合だけ、canonical formatting churn、metadata-only churn、dependency metadata carry churnを個別に再評価する。legacy private/abstract claimを前提にした表示分離へは戻らない。

## 理由

first-party migration差分では、gom/selfish/gom-usecases合計で769件のprivate claimと9件のhidden claim専用importが落ち、public declarationの追加・削除はなかった。したがって主要なnoiseはpositive-onlyでsource modelから除去済みである。現在のregeneration probeでも、hidden helperの追加・分割やhidden implementation専用のGo import追加では`.gomi` diffが起きず、public arity変更ではpublic signatureと`result-notaint` indexだけが変わった。

残るdiffはconsumer contractの変化を示す。ここをさらにsummary toolで圧縮すると、reviewerが見るべきpublic API変更まで隠れる。section分離はprivate noiseが残っていることを前提にするため、現在のpositive-only modelでは役割がない。

## 却下案

- **`.gomi`内でpublic declarationとprivate/internal sectionを分ける**: positive-onlyではprivate section自体が存在しない。legacy noiseを再導入する
- **directive/metadata行をdiff summaryから除く**: `result-notaint`などはconsumerのescape/taint判断へ効く。機械的変更でもsemantic metadataなので外さない
- **外部summary toolを今追加する**: 現行の残存diffは実質public contractだけであり、noise除去toolの対象がない。facts表示やimpact analysisが必要かは`gom surface diff`のconsumer feedbackで別途決める

## 影響

- open question「`.gomi` diffのpublic/private noise分離」はcloseする
- compiler / spec / guideのimplementation変更はない
- hidden implementationの変更は`.gomi` diffへ現れないことが意図的な契約として維持される
- 周期的なno-op diffが観測された場合は、legacy noiseへ戻らず個別のchurn sourceとして再評価する
