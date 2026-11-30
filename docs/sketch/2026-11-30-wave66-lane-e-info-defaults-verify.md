# wave66 lane E: `gom info` regeneration default 見直し

- 日付: 2026-11-30
- lane scope: 新規 uppercase value / 型宣言 / 複数名 `let` を private default に含めるか調べ、小さい範囲で決める。visibility policy そのものは変えない

## 観察

現行実装は `internal/iface/draft.go` で、prior に公開宣言にも `//gom:private` claim にもない新規 lowercase value member を private 側へ落とす。type declaration は `valueMember=false`、複数名 `let` は `memberName` を持たないため、どちらも公開面へ残る。

粗い repository scan（top-level `let` の形だけを見る簡易 script）では:

- uppercase 単名 `let`: 0 件
- 複数名 `let`: 8 件。`testdata/golden` / `testdata/spec` の検証 fixture 中心で、stdlib/examples/tutorial の通常 API では主流ではない

## 検討

### uppercase value

uppercase は constructor/type 側の語彙で、uppercase value helper は通常の Gom コードに現れない。private default を足しても実害防止効果が小さい。

### 型宣言

新規 helper type を誤公開する事故はありうるが、新規 public function がその型を signature で使う場合、型だけを private にすると公開 signature が private 型を露出する。安全な default にするには型参照 closure と function visibility の連動が必要で、`gom info` の小さい default 変更では収まらない。

### 複数名 `let`

現行 `.gomi` 生成は destructuring を member ごとの `let` 行へ分解する。private claim は単一 declaration text の canonical 比較なので、複数 member を1つの private claim として安定して扱えない。また片方だけ public/新規の混在があり、実装拡張に対して利用頻度が低い。

## 決定

現行範囲を維持する。決定は [`gom-info-default-scope-unchanged`](../decisions/2026-11-30-gom-info-default-scope-unchanged.md)。

## 検証

記載場所の確認: 現行挙動は `docs/spec.md` §7 の `gom info` 項と付録 A `//gom:private`、`docs/design.md` §3 `internal/iface/`、`gom-agent-guide` Agent Workflow にすでに書かれている。lane E decision へもその cross-reference を足した。

ドキュメントのみの変更。`go generate ./internal/tool/decisionsdoc`、`gofmt -l .` 空、`go vet ./...`、`go test ./...`、`sh scripts/check-sumtype.sh` を通した。
