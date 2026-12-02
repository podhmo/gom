#!/usr/bin/env python3
"""Small cross-package definition probe for the wave74 `gom ide` investigation.

This is not production integration. It shells out to the current `gom ide`,
then uses the consumer module's `replace` edge and the dependency `.gomi` as
public artifacts to emulate one enriched definition response.
"""

import json
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
APP = ROOT / "examples/module-layout/gom-app"
TARGET = APP / "main.gom"
LOC = f"{TARGET.relative_to(ROOT)}:7:25"


def run_ide() -> dict:
    proc = subprocess.run(
        ["go", "run", "./cmd/gom", "ide", "hover", "--loc", LOC, "--json"],
        cwd=ROOT,
        text=True,
        capture_output=True,
        check=False,
    )
    if proc.returncode != 0:
        raise SystemExit(f"gom ide failed: {proc.stderr}\n{proc.stdout}")
    return json.loads(proc.stdout)


def replace_target(module: str, gomod: Path) -> Path:
    pat = re.compile(rf"^replace\s+{re.escape(module)}\s*=>\s*(\S+)\s*$", re.M)
    m = pat.search(gomod.read_text())
    if not m:
        raise SystemExit(f"no replace edge for {module} in {gomod}")
    return (gomod.parent / m.group(1)).resolve()


def gomi_definition(gomi: Path, name: str) -> dict:
    lines = gomi.read_text().splitlines()
    needle = re.compile(rf"^fn\s+{re.escape(name)}\b")
    for index, line in enumerate(lines, 1):
        m = needle.search(line)
        if m:
            return {
                "file": str(gomi.relative_to(ROOT)),
                "start": {"line": index, "col": m.start() + 4},
                "end": {"line": index, "col": m.start() + 4 + len(name)},
                "surface": "gomi",
            }
    raise SystemExit(f"no fn {name} in {gomi}")


def main() -> int:
    hover = run_ide()
    sym = hover.get("symbol") or {}
    if sym.get("name") != "make_slug":
        raise SystemExit(f"unexpected probe symbol: {sym!r}")
    dep = replace_target("example.com/gom-textkit", APP / "go.mod")
    definition = gomi_definition(dep / "textkit.gomi", sym["name"])
    out = {
        "current_ide_has_definition": "definition" in sym,
        "probe": "gomi-backed cross-package definition",
        "member": f"textkit.{sym['name']}",
        "type": hover.get("type"),
        "definition": definition,
    }
    print(json.dumps(out, indent=2, sort_keys=True))
    return 0


if __name__ == "__main__":
    sys.exit(main())
