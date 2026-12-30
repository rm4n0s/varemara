"""Contract tests for the C performance measurements."""
import contextlib
import io
import subprocess
from pathlib import Path
import tempfile
import unittest

import bench_c as bench


class BenchmarkTests(unittest.TestCase):
    def test_stats(self):
        timing = "write C     20.0 ms\ncompile C  123.0 ms\ntotal      155.0 ms\n"
        records = ['"clang","-",400,230,1200', '"clang","some, output",101000,80,1000',
                   '"clang","app",12000,40,1200', '"ld","app",5000,1350,700']
        self.assertEqual(bench.read_stats(timing, records), dict(
            write_ms=20, driver_ms=123, compile_ms=113, link_ms=5, objects=2))
        for text, jobs in [(timing, []), (timing, records[:-1]), (timing, records * 2),
                           (timing, ["clang,x,-1,2,3"]), ("", records)]:
            with self.subTest(text=text, jobs=jobs), self.assertRaises(ValueError):
                bench.read_stats(text, jobs)

    def test_warm(self):
        timing = ("write C  1.0 ms\nlookup C  2.0 ms\ncompile C  0.0 ms\nlink  4.0 ms\n"
                  "C units 40 hits 40 misses 0\ntotal  7.0 ms\n")
        records = ['"clang","-",400,230,1200', '"ld","app",3000,1350,700']
        self.assertEqual(bench.read_stats(timing, records), dict(
            write_ms=1, lookup_ms=2, driver_ms=0, link_wall_ms=4,
            compile_ms=0, link_ms=3, objects=0, hits=40, units=40))
        for bad in ["hits 39 misses 0", "hits 39 misses 1"]:
            with self.subTest(bad=bad), self.assertRaises(ValueError):
                bench.read_stats(timing.replace("hits 40 misses 0", bad), records)

    def test_family(self):
        rows = [b"6 1 800", b"4 2 80", b"7 4 120", b"2 1 10", b"8 2 20"]
        for pid, total in [(2, 230), (4, 200), (7, 120), (99, 0)]:
            with self.subTest(pid=pid):
                self.assertEqual(bench.family_rss(pid, rows), total)

    def test_reset(self):
        with tempfile.TemporaryDirectory(dir=".") as name:
            work = Path(name)
            other = work / "untouched"
            other.touch()
            bench.reset_cache(work)
            (work / "cache" / "entry").touch()
            bench.reset_cache(work)
            self.assertEqual(list((work / "cache").iterdir()), [])
            self.assertTrue(other.exists())

    def test_edits(self):
        before = bench.source_digest()
        with tempfile.TemporaryDirectory(dir=".") as name:
            for fixture in bench.APPS[1:]:
                app = Path(fixture)
                dest = Path(name) / app.name
                initial = bench.prepare(app, dest, "cold")
                with self.subTest(app=app):
                    self.assertNotEqual(initial, bench.prepare(app, dest, "body"))
                    self.assertEqual(initial, bench.prepare(app, dest, "type"))
                    sources = list(dest.glob("*.vare"))
                    changed = [p for p in sources if p.read_bytes() != (app / p.name).read_bytes()]
                    self.assertEqual(len(changed), 1)
                    self.assertIn("Revision uint64", changed[0].read_text())
                    self.assertEqual(bench.source_digest(), before)
                    with self.assertRaises(ValueError):
                        bench.replace_once(changed[0], "no such fixture text", "")

    def test_execution(self):
        self.assertGreater(bench.run("true", b"", b""), 0)
        for args, error in [(("true", b"bad", b""), ValueError),
                            (("true", b"", b"bad"), ValueError),
                            (("false", b"", b""), subprocess.CalledProcessError)]:
            with self.subTest(args=args), self.assertRaises(error):
                bench.run(*args)

    def test_development(self):
        for name in ("tiny", "service", "http"):
            self.assertEqual(bench.cases(name, True), (*bench.cases(name)[:-1], "uncached"))
        baseline = {app + "/" + case: dict(wall_ms=1000)
                    for app in ("tiny", "service", "http") for case in bench.cases(app, True)}
        for count, value in [(7, 250), (7, 251), (6, 250)]:
            candidate = {key: dict(wall_ms=value) for key in baseline}
            with self.subTest(count=count, value=value), contextlib.redirect_stdout(io.StringIO()):
                samples = dict(reference=[baseline]*count, candidate=[candidate]*count)
                if count < 7:
                    with self.assertRaises(ValueError):
                        bench.development_report(samples)
                    continue
                actual = bench.development_report(samples)
                self.assertEqual(len(actual), 7)
                self.assertTrue(actual["tiny/cold"])
                self.assertEqual(actual["service/warm"], value == 250)

    def test_probe_jobs(self):
        timing = ("write C  1.0 ms\nlookup C  2.0 ms\ncompile C  3.0 ms\nlink  4.0 ms\n"
                  "C units 1 hits 0 misses 1\ntotal  10.0 ms\n")
        records = ['"clang","probe.o",145,21,80', '"clang","caller.o",140,14,90',
                   '"ld","probe",105,3,200', '"clang","./main/probe.o",3000,90,600',
                   '"ld","app",4000,200,700']
        result = bench.read_stats(timing, records)
        self.assertEqual((result["objects"], result["compile_ms"], result["link_ms"]), (1, 3, 4))
        with self.assertRaises(ValueError):
            bench.read_stats(timing, records[:-1])

    def test_release(self):
        keys = ["run/" + Path(p).name for p, _ in bench.WORK] + ["service/release", "http/release"]

        def rounds(base):
            return [{key: {"wall_ms": base} for key in keys} for _ in range(7)]

        with contextlib.redirect_stdout(io.StringIO()):
            samples = dict(reference=rounds(1000), candidate=rounds(950), lto=rounds(850))
            self.assertTrue(all(bench.release_report(samples, "candidate").values()))
            samples["candidate"] = rounds(955)
            self.assertFalse(bench.release_report(samples, "candidate")["run/geomean"])
            samples["candidate"] = rounds(800)
            for row in samples["candidate"]:
                row["http/release"]["wall_ms"] = 1101
                row["service/release"]["wall_ms"] = 1100
                row["run/calls"]["wall_ms"] = 1051
            results = bench.release_report(samples, "candidate")
            self.assertEqual({k for k, v in results.items() if not v}, {"http/release", "run/calls"})
            self.assertTrue(all(bench.release_report(samples, "lto").values()))
            for bad in [0, -1, float("nan"), float("inf")]:
                samples["candidate"][0]["run/ints"]["wall_ms"] = bad
                with self.assertRaises(ValueError):
                    bench.release_report(samples, "candidate")
            del samples["candidate"][0]["run/ints"]
            with self.assertRaises(ValueError):
                bench.release_report(samples, "candidate")
            samples["candidate"] = rounds(800)[:-1]
            with self.assertRaises(ValueError):
                bench.release_report(samples, "candidate")

    def test_partial(self):
        for samples in ([], [{}] * 7):
            with self.subTest(samples=samples), contextlib.redirect_stdout(io.StringIO()), self.assertRaises(ValueError):
                bench.summary(dict(host="host", clang="clang", flags="", sources=bench.source_digest(),
                                   compilers={"reference": ["", f"commit: {bench.REFERENCE} (no changes)"]},
                                   samples={"reference": samples}))


if __name__ == "__main__":
    unittest.main()
