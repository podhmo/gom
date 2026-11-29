#!/usr/bin/env python3
"""Render gom/handwritten ratios from `go test -bench` output."""

import re
import sys
from pathlib import Path

line_re = re.compile(
    r"^(Benchmark(?:Dispatch|Match|MatchMatrix|InlineBoundary|Allocation))/(gom|handwritten)(?:/([0-9A-Za-z]+))?(?:-\d+)?\s+"
    r"\d+\s+([0-9.]+)\s+ns/op\s+([0-9.]+)\s+B/op\s+([0-9.]+)\s+allocs/op"
)

def main(path: str) -> int:
    rows = {}
    for line in Path(path).read_text().splitlines():
        m = line_re.match(line)
        if m:
            bench, side, size, ns, bytes_, allocs = m.groups()
            if size:
                bench += "/" + size
            rows.setdefault(bench, {}).setdefault(side, []).append(tuple(float(x) for x in (ns, bytes_, allocs)))
    for pair in rows.values():
        for side, samples in pair.items():
            pair[side] = tuple(sorted(values)[len(values) // 2] for values in zip(*samples))
    missing = [name for name, pair in rows.items() if "gom" not in pair or "handwritten" not in pair]
    if missing or not rows:
        raise SystemExit(f"incomplete benchmark pairs in {path}")
    print("| benchmark | ns/op ratio | B/op ratio | allocs/op ratio |")
    print("| --- | ---: | ---: | ---: |")
    for name in sorted(rows):
        gom = rows[name]["gom"]
        hand = rows[name]["handwritten"]
        def ratio(i: int) -> str:
            if hand[i] == 0:
                return "n/a" if gom[i] == 0 else "inf"
            return f"{gom[i] / hand[i]:.2f}x"
        print(f"| {name} | {ratio(0)} | {ratio(1)} | {ratio(2)} |")
    return 0

if __name__ == "__main__":
    if len(sys.argv) != 2:
        raise SystemExit("usage: bench_ratio.py <bench-output>")
    raise SystemExit(main(sys.argv[1]))
