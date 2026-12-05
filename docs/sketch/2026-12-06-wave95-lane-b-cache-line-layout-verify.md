# wave95 lane B 検証: build cache line-layout fingerprint

- 目的: position-only editでgenerated `//line`が古いままcache hitするbugを直す
- 検証日: 2026-12-06
- 決定: [build-cache-line-layout-fingerprint](../decisions/2026-12-06-build-cache-line-layout-fingerprint.md)

## 再現と修正

red testとして`TestBuildCache_PositionOnlyEditMisses`を追加し、修正前はcomment挿入後もcache hitして失敗することを確認した。修正後は`.gom` input fingerprintへ`internal/syntax.CanonicalLineLayout`を足し、同testがpassする。

## 検証

- `go test ./cmd/gom -run 'TestBuildCache_(PositionOnlyEditMisses|SameLineCommentEditHits|TestOnlyLineShiftMisses)' -count=1`: pass
- `go test ./internal/syntax -run TestCanonicalLineLayout -count=1`: pass
- multifile fixtureの手動probe: `ops.gom`へcomment lineを入れる前は`//line shapes/ops.gom:5` / `:9`、挿入後のcached rebuildでは`:7` / `:11`へ更新された
- same-line trailing commentではcache hitを維持することをunit testで確認した
- test宣言内のblank insertionでも、後続implementation tokenの行が動く場合はmissすることをunit testで確認した

## 影響境界

comment・blank・column・byte offsetを完全に無視する従来keyではなく、実tokenの開始/終了行だけをkeyへ足す。行をまたがないformatting editはhitし、generated artifactの`//line`に影響する行移動だけmissする。
