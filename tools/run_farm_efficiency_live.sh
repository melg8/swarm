#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
# SPDX-License-Identifier: MIT
#
# Launch the live three-bot farm efficiency run against the local Mobius
# stack: the hunt loop, the client proxy, the web UI on 127.0.0.1:8081
# and the navmesh tile pack under data/navmesh.
#
# Usage: tools/run_farm_efficiency_live.sh [extra swarm flags...]

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
cd "${REPO_ROOT}"

exec go run ./cmd/swarm \
    -hunt \
    -proxy \
    -login 127.0.0.3:2106 \
    -web 127.0.0.1:8081 \
    -bots 3 \
    -navmesh ./data/navmesh \
    "$@"
