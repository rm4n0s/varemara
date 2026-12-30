#!/usr/bin/env python3
"""Measure the C pipeline on fixed inputs. Run from the repository root."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import csv
import hashlib
import json
import math
import os
from pathlib import Path
import platform
import re
import shutil
import statistics
import subprocess
import tempfile
import threading
import time

REFERENCE = "9bf4b37f6671d3b10e4c3c75e8c31ad0aa7af55c"
FLAGS = ("build", "-backend", "c", "-cc", "clang", "-no-debug", "-timings")
APPS = ("testdata/cperf/tiny", "examples/service", "examples/http")
WORK = (
    ("testdata/bench/ints", "-84666393814300467"),
    ("testdata/bench/maps", "500000 -5794037923785278752"),
    ("testdata/bench/values", "23618800 40419920"),
    ("testdata/cperf/calls", "17544715296501992603"),
)


def command(*args):
    return subprocess.check_output(["timeout", "-k", "5", "120", *args], text=True).strip()


def compiler_id(binary):
    return command(binary, "version", "-v").splitlines()[:5]


def source_digest():
    digest = hashlib.sha256()
    for folder in (*APPS, *(path for path, _ in WORK)):
        for path in sorted(Path(folder).rglob("*")):
            if path.suffix == ".vare" or path.name in ("vare.mod", "want.txt"):
                digest.update(str(path).encode() + b"\0" + path.read_bytes() + b"\0")
    return digest.hexdigest()


def read_stats(timing, records):
    stages = {name: float(ms) for name, ms in re.findall(
        r"^(.+?)\s+(\d+\.\d+) ms$", timing, re.M)}
    if not {"write C", "compile C", "total"} <= stages.keys():
        raise ValueError(f"incomplete compiler timings: {timing}")
    compiles, links = [], []
    for tool, dest, elapsed, cpu, rss in csv.reader(records):
        if dest in ("-", "probe.o", "caller.o", "probe"):  # option or LTO probe
            continue
        if tool not in ("clang", "ld") or int(elapsed) < 0:
            raise ValueError(f"unexpected Clang job: {tool} {elapsed}")
        (links if tool == "ld" else compiles).append(int(elapsed) / 1000)
    counts = re.search(r"^C units (\d+) hits (\d+) misses (\d+)$", timing, re.M)
    if counts:
        units, hits, misses = map(int, counts.groups())
        if units != hits + misses or len(compiles) != misses or len(links) != 1:
            raise ValueError(f"inconsistent compilation jobs: {counts[0]}, {len(compiles)} jobs")
        if not {"lookup C", "link"} <= stages.keys():
            raise ValueError("missing lookup or link wall time")
        return dict(write_ms=stages["write C"], lookup_ms=stages["lookup C"],
                    driver_ms=stages["compile C"], link_wall_ms=stages["link"],
                    units=units, hits=hits, objects=misses,
                    compile_ms=round(sum(compiles), 3), link_ms=links[0])
    if not compiles or len(links) != 1:
        raise ValueError("expected compilation jobs and one link")
    return dict(write_ms=stages["write C"], driver_ms=stages["compile C"],
                compile_ms=round(sum(compiles), 3), link_ms=links[0], objects=len(compiles))


def family_rss(root, rows):
    """Sum current resident KiB for the command and its descendants."""
    children = {}
    for line in rows:
        pid, parent, rss = map(int, line.split())
        children.setdefault(parent, []).append((pid, rss))
    todo = [root]
    total = sum(int(line.split()[2]) for line in rows if int(line.split()[0]) == root)
    while todo:
        for pid, rss in children.get(todo.pop(), ()):
            todo.append(pid)
            total += rss
    return total


def measure_build(compiler, source, work, release, uncached=False, lto=False):
    stats = work / "clang.csv"
    exe = work / "app"
    stats.unlink(missing_ok=True)
    env = dict(os.environ, XDG_CACHE_HOME=str(work / "cache"), TMPDIR=str(work),
               CC_PRINT_PROC_STAT="1", CC_PRINT_PROC_STAT_FILE=str(stats))
    args = ["timeout", "-k", "5", "120", compiler, *FLAGS]
    if uncached:
        args.append("-no-cache")
    if release:
        args.append("-release")
    if lto:
        args.append("-lto")
    args.extend(["-o", exe, source])
    with tempfile.TemporaryFile(dir=work) as log:
        # Sample in parallel so the final ps/wait interval is not billed to the build.
        done = threading.Event()
        begin = time.monotonic_ns()
        with subprocess.Popen(args, env=env, stdout=log, stderr=log) as process:

            def monitor():
                peak = 0
                while not done.is_set():
                    rows = subprocess.check_output(["ps", "-axo", "pid=,ppid=,rss="]).splitlines()
                    peak = max(peak, family_rss(process.pid, rows))
                    done.wait(0.025)
                return peak

            with ThreadPoolExecutor(max_workers=1) as pool:
                watcher = pool.submit(monitor)
                try:
                    process.wait()
                    elapsed = (time.monotonic_ns() - begin) / 1e6
                finally:
                    done.set()
                peak = watcher.result()
        log.seek(0)
        text = log.read().decode()
    if process.returncode:
        raise RuntimeError(f"build failed ({process.returncode}): {text}")
    if not peak:
        raise ValueError("no process memory sample")
    with stats.open() as records:
        extra = read_stats(text, records)
    return dict(wall_ms=round(elapsed, 3), peak_kib=peak, size=exe.stat().st_size, **extra)


def run(exe, stdout, stderr):
    start = time.monotonic_ns()
    result = subprocess.run(["timeout", "-k", "5", "30", exe], capture_output=True, check=True)
    elapsed = (time.monotonic_ns() - start) / 1e6
    if (result.stdout, result.stderr) != (stdout, stderr):
        raise ValueError(f"incorrect result from {exe}: {result.stdout!r} {result.stderr!r}")
    return round(elapsed, 3)


def replace_once(path, old, new):
    text = path.read_text()
    if text.count(old) != 1:
        raise ValueError(f"fixture changed at {path}: {old}")
    path.write_text(text.replace(old, new))


def prepare(source, dest, case):
    # Recreate from the frozen source, never cumulatively apply the two edits.
    if dest.exists():
        shutil.rmtree(dest)
    shutil.copytree(source, dest)
    if source.name == "tiny":
        return b"", b"42\n"
    want = (dest / "want.txt").read_bytes()
    if case == "body":
        if source.name == "service":
            replace_once(dest / "main.vare", '"created"', '"CREATED"')
            want = want.replace(b"created", b"CREATED")
        else:
            replace_once(dest / "server.vare", '"ok"', '"OK"')
            want = want.replace(b"200 ok", b"200 OK")
    if case == "type":
        filename, typename = ("service.vare", "User") if source.name == "service" else ("server.vare", "Stand")
        header = "type " + typename + " struct {"
        replace_once(dest / filename, header, header + "\n\tRevision uint64")
    return want, b""


def cases(name, development=False):
    if development:
        return (*cases(name)[:-1], "uncached")
    if name == "tiny":
        return ("cold", "warm", "release")
    return ("cold", "warm", "body", "type", "release")


def reset_cache(work):
    cache = work / "cache"
    if cache.exists():
        shutil.rmtree(cache)
    cache.mkdir()


def sample(compiler, root, development=False, lto=False):
    rows = {}
    for app in APPS:
        path = Path(app)
        with tempfile.TemporaryDirectory(dir=root) as folder:
            work = Path(folder).resolve()
            source = work / path.name
            for case in (("release",) if lto else cases(path.name, development)):
                if case in ("cold", "release"):
                    reset_cache(work)
                if case == "type":
                    # Return to the warm original before measuring the independent layout edit.
                    expected = prepare(path, source, "cold")
                    measure_build(compiler, source, work, False)
                    run(work / "app", *expected)
                if case != "warm":
                    expected = prepare(path, source, case)
                row = measure_build(compiler, source, work, case == "release", case == "uncached", lto)
                run(work / "app", *expected)
                rows[path.name + "/" + case] = row
    return rows


def development_report(samples):
    """Report each M69.5 decision, retaining every original target."""
    ref, new = (samples[key] for key in ("reference", "candidate"))
    if len(ref) < 7 or len(ref) != len(new):
        raise ValueError("need at least seven complete pairs")
    decisions = {}
    for app in ("tiny", "service", "http"):
        for case, fraction in (("cold", .90), ("warm", .25), ("body", .50)):
            if app == "tiny" and case != "cold":
                continue
            key = app + "/" + case
            base, trial = (statistics.median(s[key]["wall_ms"] for s in rows) for rows in (ref, new))
            if min(base, trial) <= 0:
                raise ValueError("nonpositive build time")
            limit = base + 100 if app == "tiny" else base * fraction
            decisions[key] = trial <= limit
            print(f"{key:15} {trial:8.2f} ms  limit {limit:8.2f} ms  "
                  f"{trial/base:6.1%}  {'PASS' if decisions[key] else 'MISS'}")
    return decisions


def release_report(samples, mode):
    """Treat every threshold independently, including worst-case runtime."""
    ref, new = samples["reference"], samples[mode]
    if len(ref) < 7 or len(ref) != len(new):
        raise ValueError("need at least seven complete pairs")
    decisions = {}
    ratios = []

    def compare(key, ratio, limit):
        decisions[key] = ratio <= limit
        print(f"{key:16} {ratio:7.2%}  limit {limit:7.2%}  "
              f"{'PASS' if decisions[key] else 'MISS'}")

    for key in ["run/" + Path(p).name for p, _ in WORK] + ["service/release", "http/release"]:
        times = [[row.get(key, {}).get("wall_ms", 0) for row in group] for group in (ref, new)]
        if any(not math.isfinite(t) or t <= 0 for group in times for t in group):
            raise ValueError(f"missing or invalid measurement for {key}")
        ratio = statistics.median(times[1]) / statistics.median(times[0])
        if key.startswith("run/"):
            ratios.append(ratio)
            compare(key, ratio, 1.05)
        else:
            compare(key, ratio, 1.10)
    compare("run/geomean", math.prod(ratios) ** (1 / len(ratios)), .95)
    return decisions


def summary(data):
    if data["sources"] != source_digest():
        raise ValueError("fixture digest differs from the measured input")
    if data["compilers"]["reference"][1] != "commit: " + REFERENCE + " (no changes)":
        raise ValueError("wrong reference revision")
    print("reference", REFERENCE)
    for key in ("host", "clang", "flags", "sources"):
        print(key, data[key])
    for name, identity in data["compilers"].items():
        print(name, *identity, sep="\n")
        samples = data["samples"][name]
        if len(samples) < 7:
            raise ValueError("at least seven samples required")
        dev = data.get("development", False)
        expected = {Path(p).name + "/" + c for p in APPS for c in cases(Path(p).name, dev)}
        if name == "lto":
            expected = {Path(p).name + "/release" for p in APPS}
        if not dev:
            expected.update("run/" + Path(p).name for p, _ in WORK)
        if any(set(sample) != expected for sample in samples):
            raise ValueError("incomplete sample")
        print(len(samples), "samples after warm-up, medians in ms, MAD of wall time")
        print("case              wall     MAD   write  compile    link   objs  peak MiB   bytes")
        for case in samples[0]:
            def values(field):
                return [sample[case][field] for sample in samples]
            wall = statistics.median(values("wall_ms"))
            mad = statistics.median(abs(t - wall) for t in values("wall_ms"))
            row = f"{case:15} {wall:7.2f} {mad:7.2f}"
            if not case.startswith("run/"):
                write, compile_ms, link, count, peak, size = [
                    statistics.median(values(f)) for f in
                    ("write_ms", "compile_ms", "link_ms", "objects", "peak_kib", "size")]
                row += f" {write:7.1f} {compile_ms:8.1f} {link:7.1f} {count:6g} {peak/1024:9.1f} {size:8.0f}"
            print(row)
    if "candidate" in data["samples"]:
        print("Development targets (candidate / reference)")
        development_report(data["samples"])
        peak = max(row["peak_kib"] for sample in data["samples"]["candidate"]
                   for case, row in sample.items() if not case.endswith("/release") and not case.startswith("run/"))
        print(f"Maximum sampled development RSS {peak / 1024:.1f} MiB")

        if not data.get("development"):
            for name in ("candidate", "lto"):
                if name in data["samples"]:
                    print("Release ratios against reference for", name, "-release -lto" if name == "lto" else "-release")
                    release_report(data["samples"], name)
                    peak = max(row["peak_kib"] for sample in data["samples"][name]
                               for key, row in sample.items() if key.endswith("/release"))
                    print(f"Maximum sampled release RSS {peak / 1024:.1f} MiB")


def collect(compilers, count, raw, development=False):
    ids = {k: compiler_id(c) for k, c in compilers.items()}
    if ids["reference"][1] != "commit: " + REFERENCE + " (no changes)":
        raise ValueError("build the pinned reference with scripts/build.sh on a clean tree")
    data = dict(development=development, host=platform.platform() + f" ({os.cpu_count()} CPUs)",
                clang=command("clang", "--version").splitlines()[0],
                flags=" ".join(FLAGS), sources=source_digest(), compilers=ids,
                samples={name: [] for name in ids})
    with tempfile.TemporaryDirectory(dir="testdata/cperf") as tmp:
        root = Path(tmp).resolve()
        binaries = {}
        for name, compiler in compilers.items():
            binaries[name] = []
            if development:
                continue
            for folder, want in WORK:
                output = root / (name + "-" + Path(folder).name)
                extra = ["-lto"] if name == "lto" else []
                command(compiler, *FLAGS, "-no-cache", "-release", *extra, "-o", output, folder)
                run(output, b"", (want + "\n").encode())
                binaries[name].append((output, (want + "\n").encode()))
        for i in range(count + 1):
            order = list(compilers)
            if i % 2:
                order.reverse()
            for name in order:
                print("warm-up" if not i else f"round {i}/{count}", name, flush=True)
                rows = sample(compilers[name], root, development, name == "lto")
                for (folder, _), (exe, want) in zip(() if development else WORK, binaries[name], strict=True):
                    rows["run/" + Path(folder).name] = dict(wall_ms=run(exe, b"", want))
                if i:
                    data["samples"][name].append(rows)
    if source_digest() != data["sources"]:
        raise ValueError("source changed during measurement")
    with raw.open("x") as f:
        json.dump(data, f, indent=2)
        f.write("\n")
    summary(data)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--reference", type=Path)
    parser.add_argument("--candidate", type=Path)
    parser.add_argument("--development", action="store_true", help="measure development cases including -no-cache")
    parser.add_argument("--with-lto", action="store_true", help="also measure candidate -release -lto")
    parser.add_argument("--runs", type=int, default=7)
    parser.add_argument("raw", type=Path)
    args = parser.parse_args()
    if args.with_lto and (args.development or not args.candidate):
        parser.error("--with-lto requires a release comparison with --candidate")
    if not args.reference:
        if args.candidate:
            parser.error("--candidate requires --reference")
        summary(json.loads(args.raw.read_text()))
        return
    if args.runs < 7 or args.raw.exists():
        parser.error("use at least seven rounds and a new output file")
    compilers = {"reference": args.reference.resolve()}
    if args.candidate:
        compilers["candidate"] = args.candidate.resolve()
    if args.with_lto:
        compilers["lto"] = compilers["candidate"]
    collect(compilers, args.runs, args.raw, args.development)


if __name__ == "__main__":
    main()
