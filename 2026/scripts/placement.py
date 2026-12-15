#!/usr/bin/env python3
"""Measure how a Go function's placement in the binary affects a benchmark.

Run from the year directory, e.g.:

    python3 scripts/placement.py 12 findRoutes
    python3 scripts/placement.py 12 findRoutes --rounds 10 --benchtime 1s

It copies the day into a temporary directory, builds variants with a dead
function of growing size inserted just before FUNC (which shifts FUNC's start
address), keeps one variant per start offset modulo --modulo, and benchmarks
them together with the unmodified build, interleaved over --rounds rounds so
machine drift hits every variant equally. The day's sources are not touched.
"""

import argparse
import os
import re
import shutil
import statistics
import subprocess
import sys
import tempfile

PAD = """var padOn bool // never set: keeps padFn linked but never run

func init() {
\tif padOn {
\t\tpadFn()
\t}
}

var padSink uint64

//go:noinline
func padFn() {
%s}

"""


def run(cmd, cwd, env=None):
    r = subprocess.run(cmd, cwd=cwd, env=env, capture_output=True, text=True)
    if r.returncode != 0:
        sys.exit(f"{' '.join(cmd)} failed in {cwd}:\n{r.stdout}{r.stderr}")
    return r.stdout


def build(d, env):
    run(["go", "test", "-c", "-o", "t.bin"], d, env)


def address(d, func):
    out = run(["go", "tool", "nm", "t.bin"], d)
    pat = re.compile(r"^\s*([0-9a-f]+)\s+T\s+\S*\." + re.escape(func) + r"$")
    for line in out.splitlines():
        m = pat.match(line)
        if m:
            return int(m.group(1), 16)
    sys.exit(f"symbol {func} not found in {d}/t.bin (inlined or renamed?)")


def bench(d, name, benchtime):
    out = run(["./t.bin", "-test.run", "^$", "-test.bench", f"^{name}$",
               "-test.benchtime", benchtime, "-test.count", "1"], d)
    for line in out.splitlines():
        f = line.split()
        if f and f[0].startswith(name) and "ns/op" in f:
            return float(f[f.index("ns/op") - 1])
    sys.exit(f"no {name} result in {d}:\n{out}")


def main():
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("day", help="day directory, e.g. 12")
    ap.add_argument("func", help="function to move, e.g. findRoutes")
    ap.add_argument("--bench", default="BenchmarkSolve")
    ap.add_argument("--rounds", type=int, default=10)
    ap.add_argument("--benchtime", default="1s")
    ap.add_argument("--modulo", type=int, default=128, help="offset period to sample")
    ap.add_argument("--maxpad", type=int, default=60, help="largest pad (statements)")
    ap.add_argument("--keep", action="store_true", help="keep the temporary directory")
    a = ap.parse_args()

    day = os.path.abspath(a.day)
    sources = [f for f in os.listdir(day) if f.endswith(".go")]
    target = None
    for f in sources:
        if not f.endswith("_test.go"):
            with open(os.path.join(day, f)) as fh:
                if re.search(r"^func " + re.escape(a.func) + r"\(", fh.read(), re.M):
                    target = f
    if target is None:
        sys.exit(f"func {a.func}( not found in {day}/*.go")

    env = dict(os.environ, GO111MODULE="off")
    tmp = tempfile.mkdtemp(prefix="placement-")

    def make(name, pad):
        d = os.path.join(tmp, name)
        os.mkdir(d)
        for f in sources + ["input.txt"]:
            if os.path.exists(os.path.join(day, f)):
                shutil.copy(os.path.join(day, f), d)
        if pad is not None:
            p = os.path.join(d, target)
            with open(p) as fh:
                src = fh.read()
            body = "".join(f"\tpadSink = padSink*{2*k+3} ^ {k+1}\n" for k in range(pad))
            src = re.sub(r"^func " + re.escape(a.func) + r"\(",
                         lambda m: PAD % body + m.group(0), src, count=1, flags=re.M)
            with open(p, "w") as fh:
                fh.write(src)
        build(d, env)
        return d, address(d, a.func) % a.modulo

    try:
        print(f"building variants in {tmp} ...", file=sys.stderr)
        base, base_off = make("base", None)
        variants = {}  # offset -> dir
        for pad in range(a.maxpad + 1):
            d, off = make(f"v{pad}", pad)
            if off in variants:
                shutil.rmtree(d)
            else:
                variants[off] = d
        offsets = sorted(variants)
        print(f"offsets found: {offsets}; unmodified build at {base_off}", file=sys.stderr)

        runs = {d: [] for d in [base] + list(variants.values())}
        for r in range(a.rounds):
            print(f"round {r + 1}/{a.rounds}", file=sys.stderr)
            for d in runs:
                runs[d].append(bench(d, a.bench, a.benchtime))

        med = {d: statistics.median(v) for d, v in runs.items()}
        best = min(med[variants[o]] for o in offsets)
        print(f"\n{a.bench}, day {a.day}, {a.func} start offset mod {a.modulo}, "
              f"{a.rounds} rounds of {a.benchtime}\n")
        print(f"{'offset':>8} {'median μs':>10} {'spread':>7} {'vs best':>8}")
        rows = [(str(o), variants[o]) for o in offsets] + [(f"base@{base_off}", base)]
        for label, d in rows:
            v = runs[d]
            spread = (max(v) - min(v)) / med[d] * 100
            print(f"{label:>8} {med[d] / 1000:10.1f} {spread:6.1f}% {(med[d] / best - 1) * 100:+7.1f}%")
    finally:
        if a.keep:
            print(f"\nkept {tmp}", file=sys.stderr)
        else:
            shutil.rmtree(tmp, ignore_errors=True)


if __name__ == "__main__":
    main()
