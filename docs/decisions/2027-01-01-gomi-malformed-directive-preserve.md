# malformed known directiveをdiagnostic付きでregeneration保持する

- 状態: 採用（wave117 lane D prototype、[検証](../sketch/2027-01-01-wave117-lane-d-malformed-directive-verify.md)）
- 日付: 2027-01-01

## Context

wave116で`//gom:` directiveのfile kind、付着、対象宣言、payloadを検査し、main moduleではW0009 / W0010 / W0011を出すようにした。しかしpositive-only regenerationはscannerが意味付けできないknown directiveを落としていた。特に`//gom:role-method`のguard typoはmethod contract visibilityを変えるauthor metadataなのに、一度`gom info`を通すと原文が消え、修正対象がwarningの一度きりの出力だけに残っていた。

unknown directiveはforward compatibilityのためverbatim保存している。known directiveだけが、壊れていることをtoolchainが診断できた途端に失われるのは非対称である。一方で、malformed metadataを永久保持するとcanonical interfaceが壊れた注釈で汚れ続けるリスクもある。

## Decision

malformed known directiveはwarningを十分な通知とはみなさず、diagnostic付きのままpositive-only regenerationで保持する。

- 保持対象は、interface metadata検査がpayload / guard / 付着 / 対象宣言のbroken metadataとしてW0009 / W0010 / W0011を出した登録済みdirectiveとする。legacy `//gom:private` claimは独自のpositive-only / migration規則を持つので、このpositional preservationの対象外とする
- file kind不一致でW0009になったdirectiveは保持しない。`.gom`専用directiveやGo shim directiveは`.gomi`へ置かれてもinterface metadataになりえないため、positive-only surfaceへ持ち越さない
- 保持は意味解釈ではない。unknown directiveと同じpositional規則で、宣言直上の連続comment / attribute runにあるlineはそのmemberの前へ、それ以外はtop-level blockへverbatim保存する
- warningの意味解釈は変えない。malformed directiveを新たに有効化も無効化もしない。従来のscannerが部分的に消費できたlineは従来どおりのcanonical carry対象にもなりうる。この場合、broken原文とcanonical carryの両方が出ることがあるが、warningが消えず著者の修理対象が残ることを優先し、今回はdedupしない
- 著者がdirectiveを修正すればmetadata検査のwarningが消え、以後は通常のscannerが消費してcanonical形へ再生成する。著者が削除すれば保持対象自体も消える

## 却下した案

- **warningを十分な通知とみなす**: `gom info`はeditor task、script、batch compileから走りうる。warningを見落とした一回のregenerationでvisibilityやescapeに関わるauthor intentを不可逆に失う。
- **明示migrationでのみ落とす**: malformed metadata専用のmigration commandを新設する必要があり、通常のpositive-only regenerationは壊れたlineをcanonical contractの一部のように永久保持する。削除意図は普通の編集で表せるため、専用migrationまでは要らない。
- **wrong-file-kind directiveも保持する**: `//gom:allow`や`//gom:slice-nonmutating`は`.gomi`では意味を持たず、保持しても将来のtoolchainがinterface metadataとして解釈する根拠がない。canonical interfaceを汚すだけである。

## Consequences

- guard typoした`//gom:role-method`やpayloadの壊れた`//gom:noescape`はW0011 / W0010とともに再生成後も残り、著者が原文を見て修正または削除できる
- detachedまたは対象宣言の合わないinterface directiveもW0009とともに残る
- `.gom`専用directive、Go shim directiveが`.gomi`へ紛れ込んだ場合はこれまでどおりwarning後に落ちる
- validだがsignature変更などでstaleになったdirectiveのcarry規則は変えない。例えばextern signatureが変わった`noescape`は従来どおり再推論不能なpositional claimとして落ちる
- malformed lineの保持はpositional preservationなので、memberがhiddenになった場合はunknown directiveと同じくtop-level blockへ集まりうる
- このdecisionはlegacy private claim readerの再設計や削除を行わない
