# legacy `.gomi` directive `abstract` / `private` を retired tombstone として drop する

- 状態: 採用（wave123 lane A。検証: [lane A検証](../sketch/2027-01-02-wave123-lane-a-directive-retire-verify.md)）
- 日付: 2027-01-02
- Supersedes: [gomi-abstract-private-carry](2026-11-26-gomi-abstract-private-carry.md)
- Supersedes: [gomi-positive-only-default-rollout](2026-12-30-gomi-positive-only-default-rollout.md) のうち legacy private claim の読み込み継続、migration helper、rollout 手順に関する部分

## 文脈

positive-only regeneration では、abstractness は bare `type T` そのものが contract であり、hidden visibility は `.gomi` へ宣言を書かない absence だけで表せる。`//gom:abstract` は自分自身を再出力するだけで、`//gom:private` も importer semantics を持たない legacy migration 入力にすぎなかった。

wave121 lane C の audit では、first-party project の migration は済んでおり、残っている legacy directive は gom repository の dogfood artifact 2 件と external artifact 2 件だけだった。unknown interface directive は前方互換のため verbatim 保存されるので、`abstract` / `private` を単に unknown へ落とすと legacy 行が逆に残り続ける。

## 決定

1. `.gomi` の bare `type T` だけを abstractness contract とする。`//gom:abstract` は active directive として持たない。
2. `.gomi` へ宣言を書かない absence だけを Gom import visibility の hidden 表現とする。`//gom:private` は active directive として持たない。
3. positive-only regeneration は legacy `//gom:abstract` / `//gom:private` 行を carry しない。head は unknown directive へ落とさず retired tombstone として認識し、main module では W0013 で drop される旨を warning し、出力から落とす。外部 dependency `.gomi` では従来どおり metadata warning を出さない。
4. `--repair-private` と `--drop-private-claims` は finite migration helper として撤去する。通常の positive-only regeneration が legacy 行を落とすため、専用 mode は残さない。
5. W0005 / W0006 / W0008 / E0611 は retired code とし、番号を再利用しない。E0006 / E0610、bare abstract type の shape 保存、absence ベースの hidden type 参照検査は positive-only regeneration 本体なので残す。
6. first-party project では live `.gomi` の legacy directive scan を行い、gom repository内artifactが0件であることを確認する。external project artifactの残存は検証へ記録するが、external projectへの追加PRはこのdecisionの範囲外とする。

## 根拠

positive-only absence は private claim と同じ hiding を、declaration diff の少ない形で表す。bare `type T` も abstractness をすでに完全に表す。したがって legacy directive の reader を残す意味は migration だけであり、first-party migration が終わった後は finite helper ごと撤去する方が surface を小さくできる。

retired head を known tombstone として残すのは、unknown directive preservation と衝突しないためである。unknown directive は未来の toolchain metadata を保存する仕組みなので、過去の retired directive をその仕組みへ混ぜない。

## 却下した案

- legacy claim reader だけを残す → importer semantics がないまま warning と repair 規則の複雑さだけが残る
- retired head を unknown directive として扱う → verbatim preservation によって legacy 行が再生後も残る
- migration helper を永久に残す → finite migration の完了後も CLI surface と public API verification 専用コードを保守し続ける

## 検証

- retired directive を持つ prior `.gomi` が W0013 を出し、通常の `gom info` で legacy 行を落とし、bare abstract type と positive public surfaceを保つ CLI fixture
- `.gomi` 内の retired directive が W0013、`.gom` 内では従来どおり file-kind warning W0009 になる spec fixture
- retired head が W0004 unknown directive候補へ出ない spec fixture
- positive-only absence、bare abstract sum / alias、hidden type参照検査、prior import alias spelling の既存 regression
