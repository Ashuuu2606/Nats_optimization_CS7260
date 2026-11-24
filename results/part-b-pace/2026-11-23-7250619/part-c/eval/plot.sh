#!/bin/bash
# Plots harness results with eval/plot.py in a local virtual environment
# (eval/.venv, created on first use with matplotlib).
#   eval/plot.sh results/part-c/<file>.jsonl [...]
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
if [ ! -x "$here/.venv/bin/python" ]; then
	python3 -m venv "$here/.venv"
	"$here/.venv/bin/pip" install -q matplotlib
fi
exec "$here/.venv/bin/python" "$here/plot.py" "$@"
