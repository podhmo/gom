# `gom guide -o` generated copyをmanifest確認付きupdateにする

- 状態: 採用（wave107 lane R実装、[検証](../sketch/2026-12-29-wave107-lane-r-guide-update-verify.md)）
- 日付: 2026-12-29

## 文脈

`gom guide -o DIR`は、binaryへembedした`gom-agent-guide` / `idiomatic-gom`のsnapshotをofflineで展開する。gom-usecasesのように生成copyをrepositoryへcommitしているconsumerは、toolchain更新後に同じコマンドでcopyを更新したい。しかし現行は異なる内容の既存fileを拒否するため、sync scriptは一時directoryへ展開してから置き換える必要があった。

拒否自体はユーザー編集fileを守るための振る舞いである。ここで盲従の`--force`を付けると、generated copyではなく手編集したfileまで上書きする事故が増える。一方、manifest導入前のlegacy generated copyとユーザー編集fileは bytes だけからは区別できない。したがって、通常更新は証拠付きにしつつ、manifest導入前のcopyだけ利用者の明示的な意思確認で移行する必要がある。

## 決定

`gom guide -o`は、copy先rootに`.gom-guide-manifest.json`を書く。manifestはversion 1のJSONで、copyしたguide fileのslash区切りrelative pathごとにSHA-256を記録する。

defaultの`gom guide -o DIR [FILE]`は従来どおり、異なる内容の既存fileを拒否する。新規fileの作成とbyte-identicalなfileの再利用は許し、成功時にmanifestを作成・更新する。

`gom guide -o DIR --update [FILE]`はgenerated copyの更新modeとする。既存fileがembed内容と異なる場合、manifestにそのfileのentryがあり、記録されたSHA-256が現在のfile bytesと一致するときだけ上書きする。manifestがない、entryがない、hashが合わないfileはユーザー編集または由来不明のfileとして拒否する。更新に成功したらmanifestを新しいembed内容のhashへ更新する。

manifest導入前のgenerated copyを移行するため、`--update --adopt`だけはmanifest確認を bypassする。`--adopt`単独は使用エラーとする。これはlegacy copyとユーザー編集を機械的に区別できないという制約への移行口であり、通常のsync scriptへは使わない。利用者は対象directoryがgenerated copy専用であることを確認したうえで一度だけ使う。

symlink拒否は変更しない。guide fileの中間directoryとfileに加え、manifest fileのread/writeもsymlinkなら拒否する。updateはoverwriteだけを扱い、embed対象から消えたfileの削除や stale entryの掃除はしない。

## 理由

manifest hashは「現在あるbytesが、以前このtoolchainが生成したbytesから変わっていない」ことを確認できる。したがって、toolchain更新でembed内容が変わっても、ユーザー編集済みfileを黙って消さずにgenerated copyだけを更新できる。盲従の`--force`やmanifestなしのupdate modeより、sync scriptの自動実行に向く。

`--adopt`を分けるのは、安全性を機械的に証明できない操作と、証明できる通常操作を別の入力にするためである。一度manifestを作れば、以後のsync scriptは一時directoryなしで`gom guide -o DIR --update`を実行できる。

## 適用範囲

このdecisionは`gom guide -o`のoverwrite semanticsだけに適用する。guide内容自体、install時の自動同期、embed対象から消えたfileの削除、copy先directory全体のownership管理は変更しない。

## 却下した形

- **manifestなしの`--force`**: 明示的ではあっても、generated copy以外の手編集fileを不可逆に消しやすい。git diffで復旧できる環境とは限らない。
- **manifestなしの`--update`**: 名前がupdateでも、legacy copyとユーザー編集fileを区別できない問題は残る。安全性がflag名への期待だけに依存する。
- **guide本文へ生成markerを埋め込む**: copy先のfile内容を識別しやすい一方、配布するguide本文へtooling用のnoiseを混ぜる。参照fileごとの形式（Markdown/YAML）に合わせたmarker管理も必要になる。
- **git statusやgit履歴で判定する**: `gom guide`はgit repository外でも使えるtoolであり、copyの由来証明をVCSへ依存させない。
