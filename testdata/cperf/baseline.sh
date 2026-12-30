#!/bin/sh
# Replay the seven measured rounds saved by scripts/bench_c.py --reference.
set -eu
exec python3 -B scripts/bench_c.py docs/c-baseline-66.1.json
