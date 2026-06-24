#!/usr/bin/env python3
"""Volatility 3 wrapper - handles common path/config issues.
Usage: python3 vol3_wrapper.py [args...]
"""
import sys
import os
import subprocess

# Try to find vol.py
vol_candidates = [
    os.environ.get("VOL3_PATH", ""),
    os.path.join(os.path.dirname(__file__), "..", "volatility", "volatility3", "vol.py"),
    "vol",
    "vol.py",
]

vol_exe = None
for c in vol_candidates:
    if c and os.path.exists(c):
        vol_exe = c
        break

if not vol_exe:
    print("Error: Volatility 3 not found. Set VOL3_PATH or install volatility3.", file=sys.stderr)
    sys.exit(1)

py3 = os.environ.get("PY3_PATH", sys.executable)
cmd = [py3, vol_exe] + sys.argv[1:]
sys.exit(subprocess.call(cmd))
