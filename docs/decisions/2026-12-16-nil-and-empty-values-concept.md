# `nil-and-empty-values` conceptをcatalogへ追加する

- 状態: 採用（wave105 lane B1実装、[検証](../sketch/2026-12-16-wave105-lane-b1-nil-empty-concept-verify.md)）
- 日付: 2026-12-16
- 関連: [concept discovery evidence criteria](2026-12-05-concept-discovery-evidence-criteria.md)、[wave104 lane D audit](../sketch/2026-12-16-wave104-lane-d-nil-empty-concept-audit.md)

## 文脈

selfish移行sessionで`gom explain --concept nil`が実際に使われたが、現行catalogにはexact lookupできるentryがなかった。`nil` / empty non-nil collectionのcanonical docsはspec §8とguide `references/go-interop.md`にあり、`Go.Slice.empty` / `Go.Map.make` / `Ptr.is_nil` / `Ptr.to_option`も実装済みである。一方、catalogは19件で上限20まで残り1件だけだった。

## 決定

catalogへ`nil-and-empty-values`を1件追加し、20件の上限を埋める。entryはaudit案どおり次の役割に限定する。

- Go nilそのものが意味を持つ場面では`Go.nil`を使う
- pointer読み出しでは`Ptr.is_nil` / `Ptr.to_option`へ進む
- nilではないempty collectionが必要な場面では`Go.Slice.empty` / `Go.Map.make`を使う
- canonical docs本文は複製せず、spec §8と`references/go-interop.md`へのpointerに留める

aliasは`nil` / `null` / `empty slice` / `nil slice` / `zero value`とする。keywordには`Go.nil`、`Ptr.nil`、empty/non-nil collection、JSON null、Option境界を示す語を入れるが、summaryはGo nilとempty non-nil collectionの区別に限定し、`None`との混同を避ける。zero-hit warningやsearch algorithm変更は行わない。

## catalog上限との関係

この追加でcatalogは20件ちょうどになる。`newline-and-block-separation`を後で追加する場合は、既存のcatalog入替decisionどおり、frequency evidenceとstructural coverageを比較して入替を判断する。nil conceptの追加はnewline conceptを永久に拒否する決定ではない。

## 却下した形

- **既存conceptへ`nil` aliasを足す**: `option-type`へ寄せるとGo nilと`None`を混同させ、`go-slice-ownership`へ寄せるとPtr/GoError/Go.Anyのnilを外す。
- **zero-hit warningだけを実装する**: `nil`がないことは分かってもcanonical docsへ届かない。warning/output designは将来の別問題とする。
- **search algorithmを変える**: 現行のdeterministic substring searchを維持し、まずaliases/keywordsの不足を直す既存方針に従う。
