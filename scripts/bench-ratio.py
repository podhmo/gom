#!/usr/bin/env python3
"""Render gom/handwritten ratios from `go test -bench` output."""

import re
import sys
from pathlib import Path

line_re = re.compile(
    r"^(Benchmark[^\s]+?)(?:-\d+)?\s+"
    r"\d+\s+([0-9.]+)\s+ns/op\s+([0-9.]+)\s+B/op\s+([0-9.]+)\s+allocs/op"
)


def median(values):
    xs = sorted(values)
    n = len(xs)
    if n % 2:
        return xs[n // 2]
    return (xs[n // 2 - 1] + xs[n // 2]) / 2


def main(path: str) -> int:
    rows = {}
    for line in Path(path).read_text().splitlines():
        m = line_re.match(line)
        if not m:
            continue
        name, ns, bytes_, allocs = m.groups()
        parts = name.split("/")
        if len(parts) < 2 or parts[1] not in {"gom", "handwritten"}:
            continue
        bench = parts[0]
        if len(parts) > 2:
            bench += "/" + "/".join(parts[2:])
        side = parts[1]
        rows.setdefault(bench, {}).setdefault(side, []).append(tuple(float(x) for x in (ns, bytes_, allocs)))
    stats = {}
    for bench, pair in rows.items():
        stats[bench] = {}
        for side, samples in pair.items():
            cols = list(zip(*samples))
            stats[bench][side] = tuple(
                (median(values), min(values), max(values)) for values in cols
            )
    missing = [name for name, pair in stats.items() if "gom" not in pair or "handwritten" not in pair]
    if missing or not stats:
        raise SystemExit(f"incomplete benchmark pairs in {path}")
    print("| benchmark | ns/op ratio | B/op ratio | allocs/op ratio | gom ns/op median [min,max] | handwritten ns/op median [min,max] | gom ns spread | handwritten ns spread |")
    print("| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |")
    for name in sorted(stats):
        gom = stats[name]["gom"]
        hand = stats[name]["handwritten"]
        def ratio(i: int) -> str:
            if hand[i][0] == 0:
                return "n/a" if gom[i][0] == 0 else "inf"
            return f"{gom[i][0] / hand[i][0]:.2f}x"
        def spread(side, i=0):
            med, lo, hi = side[i]
            if med == 0:
                return "n/a"
            return f"{(hi - lo) / med * 100:.0f}%"
        def medrange(side, i=0):
            med, lo, hi = side[i]
            return f"{med:.3f} [{lo:.3f},{hi:.3f}]"
        print(
            f"| {name} | {ratio(0)} | {ratio(1)} | {ratio(2)} | "
            f"{medrange(gom)} | {medrange(hand)} | {spread(gom)} | {spread(hand)} |"
        )
    return 0


if __name__ == "__main__":
    if len(sys.argv) != 2:
        raise SystemExit("usage: bench_ratio.py <bench-output>")
    raise SystemExit(main(sys.argv[1]))
