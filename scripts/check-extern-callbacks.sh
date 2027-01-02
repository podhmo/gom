#!/bin/sh
# Validates scripts/extern-callback-audit.txt against AST retention signals
# in handwritten Go backing functions for noescape extern callbacks.

set -eu
GO=${GO:-go}
"$GO" run ./internal/tool/externaudit -root stdlib -registry scripts/extern-callback-audit.txt >/dev/null
