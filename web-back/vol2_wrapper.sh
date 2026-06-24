#!/bin/bash
# Volatility 2 wrapper for Linux/macOS
# Usage: ./vol2_wrapper.sh [args...]

PY2="${PY2_PATH:-python2}"
VOL2="${VOL2_PATH:-vol2}"

exec "$PY2" "$VOL2" "$@"
