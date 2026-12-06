#!/usr/bin/env python3
"""Make checkout mtimes deterministic for Go's test-result cache.

Git checkouts give every file the checkout time, so a fresh CI runner sees a
different mtime for unchanged inputs on every push. Go's test cache keys file
inputs by size, mode, and mtime rather than content. This script derives each
mtime from the file content or directory entry digest, keeping unchanged inputs
stable while still changing the mtime when same-sized content changes.
"""

import hashlib
import os
import sys
from pathlib import Path

# Use a past 20-year window so inputs are never "too new" for Go's cache and
# do not look like clock skew. Nanosecond precision gives the content digest
# much more entropy than whole-second timestamps would.
BASE_NS = 1_104_537_600_000_000_000  # 2005-01-01T00:00:00Z
RANGE_NS = 20 * 365 * 24 * 60 * 60 * 1_000_000_000


def deterministic_ns(digest: bytes) -> int:
    return BASE_NS + int.from_bytes(digest[:8], "big") % RANGE_NS


def file_digest(path: str) -> bytes:
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1024 * 1024), b""):
            h.update(chunk)
    return h.digest()


def normalize_fixed(path: str) -> None:
    """Give git metadata a constant mtime; test inputs must not depend on it."""
    os.utime(path, ns=(BASE_NS, BASE_NS), follow_symlinks=False)
    if os.path.isdir(path) and not os.path.islink(path):
        with os.scandir(path) as it:
            for entry in it:
                normalize_fixed(entry.path)


def normalize(path: str, is_root: bool = False) -> tuple[bytes, int]:
    st = os.lstat(path)
    if os.path.islink(path):
        digest = hashlib.sha256(b"symlink\0" + os.readlink(path).encode()).digest()
    elif os.path.isdir(path):
        entries = []
        with os.scandir(path) as it:
            children = sorted((entry.name, entry.path) for entry in it)
        for name, child in children:
            if is_root and name == ".git":
                normalize_fixed(child)
                continue
            normalize(child)
            child_st = os.lstat(child)
            # A real directory's mtime changes when its direct entries are
            # created, removed, or renamed, not when their contents change.
            # Content-derived child file mtimes are already visible to Go
            # when it opens the directory, so recursive content must not be
            # folded into every parent directory input.
            entries.append(name.encode() + b"\0" + str(child_st.st_mode).encode())
        digest = hashlib.sha256(b"dir\0" + b"\0".join(entries)).digest()
    elif os.path.isfile(path):
        digest = file_digest(path)
    else:
        digest = hashlib.sha256(b"other\0" + str(st.st_mode).encode()).digest()

    ns = deterministic_ns(digest)
    os.utime(path, ns=(ns, ns), follow_symlinks=False)
    return digest, ns


def main(root_arg: str) -> int:
    root = Path(root_arg)
    if not root.is_dir():
        raise SystemExit(f"checkout root does not exist: {root}")
    _, ns = normalize(str(root), is_root=True)
    print(f"normalized checkout mtimes; root mtime ns={ns}")
    return 0


if __name__ == "__main__":
    if len(sys.argv) != 2:
        raise SystemExit("usage: normalize-checkout-mtimes.py <checkout-root>")
    raise SystemExit(main(sys.argv[1]))
