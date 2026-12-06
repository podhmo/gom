#!/usr/bin/env python3
"""Extract the Go test result cache entries from a GOCACHE tree.

The Go build cache is content-addressed. Test caching uses small text
entries: the test input log starts with `# test log`, and the cached test
output ends with the package's `ok` line. Each `<action>-a` index entry
names the `<output>-d` payload it points at, so copying those payload files
plus every index entry that references them is enough to reconstruct the
test-result portion of a cache without copying compiled artifacts.
"""

import shutil
import sys
from pathlib import Path

TESTLOG_MAGIC = b"# test log\n"
OK_LINE_PREFIX = b"ok  \t"


def is_test_result_payload(data: bytes) -> bool:
    if data.startswith(TESTLOG_MAGIC):
        return True
    if len(data) < 2 or not data.endswith(b"\n"):
        return False
    last_line = data[:-1].rfind(b"\n") + 1
    return data[last_line:].startswith(OK_LINE_PREFIX)


def copy_payloads(src: Path, dst: Path) -> set[bytes]:
    selected = set()
    for shard in src.iterdir():
        if not shard.is_dir() or len(shard.name) != 2:
            continue
        for payload in shard.iterdir():
            if not payload.name.endswith("-d") or not payload.is_file():
                continue
            data = payload.read_bytes()
            if not is_test_result_payload(data):
                continue
            selected.add(payload.name[:-2].encode("ascii"))
            target_dir = dst / shard.name
            target_dir.mkdir(parents=True, exist_ok=True)
            shutil.copy2(payload, target_dir / payload.name)
    return selected


def copy_actions(src: Path, dst: Path, selected: set[bytes]) -> tuple[int, int]:
    count = 0
    total_bytes = 0
    for shard in src.iterdir():
        if not shard.is_dir() or len(shard.name) != 2:
            continue
        for action in shard.iterdir():
            if not action.name.endswith("-a") or not action.is_file():
                continue
            parts = action.read_bytes().split()
            if len(parts) < 3 or parts[2] not in selected:
                continue
            target_dir = dst / shard.name
            target_dir.mkdir(parents=True, exist_ok=True)
            shutil.copy2(action, target_dir / action.name)
            count += 1
            total_bytes += action.stat().st_size
    return count, total_bytes


def main(src_arg: str, dst_arg: str) -> int:
    src = Path(src_arg)
    dst = Path(dst_arg)
    if not src.is_dir():
        raise SystemExit(f"GOCACHE directory does not exist: {src}")
    if dst.exists():
        raise SystemExit(f"output directory already exists: {dst}")
    dst.mkdir(parents=True)

    selected = copy_payloads(src, dst)
    action_count, action_bytes = copy_actions(src, dst, selected)
    payload_bytes = sum(
        path.stat().st_size
        for path in dst.rglob("*-d")
        if path.is_file()
    )
    print(
        f"payloads={len(selected)} payload_bytes={payload_bytes} "
        f"actions={action_count} action_bytes={action_bytes}"
    )
    return 0


if __name__ == "__main__":
    if len(sys.argv) != 3:
        raise SystemExit("usage: extract-test-cache.py <gocache> <empty-output-dir>")
    raise SystemExit(main(sys.argv[1], sys.argv[2]))
