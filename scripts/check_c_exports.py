#!/usr/bin/env python3
"""Check the C performance fixtures after moving each standalone project."""
from pathlib import Path
import statistics
import sys
import tempfile

import bench_c as bench


def check(compiler, source, flags, expected):
    with tempfile.TemporaryDirectory(dir="testdata/cperf") as scratch:
        root = Path(scratch).resolve()
        original, project, build = root / "export", root / "moved", root / "build"
        bench.command(compiler, "transpile", "-o", original, *flags, source)
        original.rename(project)
        bench.command("cmake", "-S", project, "-B", build, "-DCMAKE_C_COMPILER=clang")
        bench.command("cmake", "--build", build, "--parallel", "8")
        exe = build / "program"
        bench.run(exe, *expected)
        result = ""
        if source not in bench.APPS:
            times = [bench.run(exe, *expected) for _ in range(7)]
            median = statistics.median(times)
            mad = statistics.median(abs(t - median) for t in times)
            result = f" median {median:.2f} ms MAD {mad:.2f} ms"
        print(*flags, source, "OK", exe.stat().st_size, "bytes" + result, flush=True)


def main():
    compiler = Path(sys.argv[1]).resolve()
    for flags in (["-release"], ["-release", "-lto"]):
        for source in bench.APPS:
            expected = (b"", b"42\n") if source.endswith("/tiny") else (
                (Path(source) / "want.txt").read_bytes(), b"")
            check(compiler, source, flags, expected)
        for source, want in bench.WORK:
            check(compiler, source, flags, (b"", (want + "\n").encode()))


if __name__ == "__main__":
    main()
