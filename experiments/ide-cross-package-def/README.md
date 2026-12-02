# ide cross-package definition probe

wave74 lane Fの small experiment。production統合ではない。

目的: 現行 `gom ide` が cross-package memberの typeは返すが `definition`を省略する状況で、dependency `.gomi` が jump先として十分な情報を持つことを確認する。

```sh
python3 experiments/ide-cross-package-def/probe.py
```

2026-12-02のrunでは次を得た。

```json
{
  "current_ide_has_definition": false,
  "definition": {
    "end": {"col": 13, "line": 12},
    "file": "examples/module-layout/textkit/textkit.gomi",
    "start": {"col": 4, "line": 12},
    "surface": "gomi"
  },
  "member": "textkit.make_slug",
  "probe": "gomi-backed cross-package definition",
  "type": "example.com/gom-textkit.CaseStyle -> String -> example.com/gom-textkit.Slug"
}
```

補助確認として、`cmd/gom/ide.go` に一時的なuncommitted probeを入れ、missing dependency fileだけ diskから `LineIndex`を作ると、現行compilerが返す `make_slug` symbolには既に `textkit.gomi:12:4-13` のdefinition spanがあることを確認した。probeはrevert済みで、compiler implementationは変更していない。

このexperimentは `.gomi` interface jumpのcostが低いことを示す。implementation `.gom` へのjump、references、rename、workspace searchは対象外。
