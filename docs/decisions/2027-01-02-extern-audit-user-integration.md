# extern callback auditは`gom extern audit`のproject-local registry形式で公開する

- 状態: 採用（wave126 lane C prototype、[検証](../sketch/2027-01-02-wave126-lane-c-extern-audit-verify.md)）
- 日付: 2027-01-02
- Supersedes: [extern callback metadataはAST retention signal scannerとreviewed registryで監査する](2027-01-02-extern-callback-audit-scanner.md) のうち scanner内helper allowを一律に却下した部分

## 文脈

wave125 lane Bのextern callback AST scannerは、repo-internal toolと`scripts/extern-callback-audit.txt`でstdlibを監査している。user packageでも`//gom:noescape`を持つ`@extern` backingの実装差分をreviewしたいが、compilerが安全性を証明できるわけではないため、診断の意味づけとregistryの責任を分ける必要がある。

wave126 lane Cのscopeはuser-facing integration prototypeである。multi-GOOS / custom build tagの全variant監査、join済みgoroutineのlifetime解析、`result-notaint` value-flow解析は入れない。

## 決定

user-facing surfaceは`gom extern audit [DIR]`とし、`gom check` diagnosticへは統合しない。

- `gom check`はpackage compilation unitのparse / resolve / type / pattern検査であり、diagnosticは`.gom` sourceを正とする。extern auditはproject treeのhandwritten Go backingとregistryを読むreview gateであり、compile unitと走査範囲が違う
- audit failureは型エラーではない。compileへ混ぜると生成物抑止やwarning / error意味論を歪める
- `gom surface`と同じくstdoutをdeterministic JSON artifact、stderrを人間向けエラーに分離する

scanner本体は`internal/externaudit`へ置き、repo-internal wrapperの`internal/tool/externaudit`と`gom extern audit`で共有する。user-facing scanではtarget identityの`dir`をscan root基準のslash相対pathとする。repo-internal wrapperは既存registryとの互換性のため従来の`stdlib/...` prefixを維持する。

project-local registryはscan root直下の`extern-callback-audit.txt`を既定とし、`-registry FILE`で変更できる。formatはrepo-internal registryと同じ行指向textのままとする。

```text
target DIR NAME INDEX BACKING [reason]
allow DIR NAME INDEX SIGNAL DETAIL [reason]
```

`target`はreview対象の`noescape` extern backing、`allow`は人間がreviewして受け入れたsignalである。registry未作成でtargetがある場合はaudit failureとし、JSONへtarget候補とproblemを出す。targetがないprojectではregistryなしでも成功とする。

compiler同梱のnon-retaining helper allowは、最初は`slices.SortFunc`だけとする。`closure-pass` / `callback-pass`のdetailが`slices.SortFunc`なら`compiler-allowed`とし、project registryの`allow` entryなしでpassする。scannerはGo ASTだけを見るが、import aliasはbacking fileのimport表から`slices`へ解決し、`sl "slices"`のaliasもcanonicalな`slices.SortFunc`として扱う。`slices.SortStableFunc`や他のhelperは個別reviewなしに追加しない。

JSON artifactのschema名は`gom.externaudit.v1`とする。top-levelは`schema` / `root` / `registry` / `ok` / `summary` / `targets` / `problems`、target rowは`dir` / `name` / `index` / `backing` / `target_reason` / `signals`、signal rowは`kind` / `detail` / `file` / `line` / `status` / `reason`を持つ。`status`は`unregistered` / `allowed` / `compiler-allowed`。problemがあればJSON出力後にexit 1、usage / internal errorはexit 2、cleanならexit 0である。

## 理由

repo-internal prototypeの価値はproofではなくreview surfaceだった。user packageでも同じ責務を保つには、compile diagnosticsへ混ぜず、registry diffを明示する別commandが合う。行指向registryは既存stdlib registryと同じreview単位を使え、初回prototypeでschema migrationを増やさない。

`gom check`統合は見える場所が多い一方、Go backing implementationやproject-local registryまでcompile diagnosticの依存へ入れることになる。`gom check`を繰り返し実行するたびにproject treeを走査するcostと、`.gom`位置を持たないproblemをdiagnosticへ写像するcostが大きい。

compiler同梱helperは全てのcallback passを黙って許すものではない。`slices.SortFunc`は既存stdlib registryでreview済みの同期comparator helperであり、userへ毎回同じallowを書かせる価値は低い。一方、helper契約はGo source spellingではなくsemantic identityに紐付くべきなので、少なくともimport aliasはcanonical detailへ正規化する。

## 却下案

- **`gom check`へwarning diagnosticとして統合する**: compilation unit以外のfileとregistryを読み、type errorでないreview failureをexit semanticsへ混ぜる
- **registryをJSON / YAMLにする**: 構造化しやすいが、repo-internal registryとの二重formatになり、初回prototypeの変更面が大きい。review commentを自由文で末尾へ書ける現行formatを優先する
- **compiler同梱allowを持たない**: `slices.SortFunc`のような已定義helperをuser projectごとに再reviewさせる。stdlibとは別のuser-facing registryへ混ぜないという境界は保ちつつ、compilerが契約を所有する形にする
- **multi-GOOS / build tag全variantを初期対象にする**: scannerはcurrent build contextだけを見る。全variantはinput行列とcache / CI設計が必要なので別laneとする

## 影響

`gom extern audit`はread-onlyで、generated Go / `.gomi` / registryを書かない。registry更新は人間のreview actとして残す。stdlibの`scripts/extern-callback-audit.txt`はrepo CIの正として維持し、user projectのregistryと混ぜない。

このauditは`noescape` claimが正しいことの証明ではない。unregistered / stale / missing targetをfailし、reviewed retention signalとcompiler-known non-retaining helperを区別するtripwireである。

## 検証観点

- project-local registryのtargetだけで`slices.SortFunc`へのclosure passが`compiler-allowed`としてpassする
- import alias `sl "slices"`でもcanonicalな`slices.SortFunc`として扱う
- unregistered retention signalはJSON artifactへ`status=unregistered`とproblemを出してexit 1
- repo-internal stdlib gateは従来どおりpassする
