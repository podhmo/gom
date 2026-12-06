# wave98 lane A 検証: non-type public memberのprivate参照repair境界

- 目的: 既存public `fn` / `let` / type aliasがprivate化typeを参照する場合の現行挙動を確認し、repair境界をdecisionする
- 検証日: 2026-12-06
- compiler: main `93f0ddc2`相当

## fixture観測

private claim済み`Hidden`を参照する既存public memberを1つのpackageへ並べた。

```gom
type Exposed =
  | ExposedHidden Hidden

fn use_hidden (h: Hidden) -> Int = h.value

type alias HiddenAlias = Hidden

let hidden_default: Hidden = { value = 1 }
```

prior `.gomi`には`//gom:private type Hidden`と4 memberのpublic declarationを置いた。現行`gom info`では:

- `Exposed`はW0007を出し、public type draftから消えた
- `HiddenAlias`もW0007を出し、public type draftから消えた
- `use_hidden`はwarningなしで`fn use_hidden (h: Hidden) -> Int`のまま残った
- `hidden_default`もwarningなしで`let hidden_default: Hidden`のまま残った

つまりtype / type aliasは既存publicでも抑止され、fn / letはinvalidな公開宣言が残る。specとwave96 decisionが対象にしていた「新しく公開面へ出すtype declaration」ともずれている。

## 判断

[decision](../decisions/2026-12-06-gomi-existing-public-private-reference-error.md)を採択した。prior `.gomi`に明示public declarationがあるmemberがhidden typeを参照する場合は、member種に関係なくauto-private/auto-publishせず、専用errorで再生成を止める。new public type draftだけは従来どおりW0007 suppressionを使う。

実装はこのlaneでは行わず、TODOへ登録した。
