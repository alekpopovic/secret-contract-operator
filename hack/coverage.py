"""Enforce package coverage across unit, manager and envtest test binaries."""
from pathlib import Path
import sys

floors = {"internal/contract": 95, "internal/controller": 90,
          "internal/mutation": 95, "cmd": 70, "cmd/contract-check": 90}
blocks = {name: {} for name in floors}
for line in Path(sys.argv[1]).read_text().splitlines()[1:]:
    location, count, hits = line.split()
    package = location.split("secret-contract-operator/")[-1].rsplit("/", 1)[0]
    if package in blocks:
        entries = blocks[package]
        entries[location] = (int(count), int(hits) > 0 or entries.get(location, (0, False))[1])
passed = True
for package, floor in floors.items():
    entries = blocks[package].values()
    pct = sum(n for n, hit in entries if hit) * 100 / max(sum(n for n, _ in entries), 1)
    print(f"{package} {pct:.2f}% (minimum {floor}%)")
    passed &= pct >= floor
sys.exit(0 if passed else 1)
