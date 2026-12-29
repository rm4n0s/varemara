#!/usr/bin/env python3
"""Small, offline checks of the validation scheduler."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest
from unittest.mock import patch
from types import SimpleNamespace

import validate as v


class Validation(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)

    def test_visible_skips(self):
        log = self.root / "job"
        log.write_text('{"Action":"skip","Test":"missing"}\n')
        self.assertEqual(len(v.omissions(["go", "test"], log)), 1)
        log.write_text("a: not done: left out with -only\nb: not done: missing compiler\n")
        self.assertEqual(v.omissions(["scripts/evidence.sh"], log), ["b: not done: missing compiler"])

    def test_importers(self):
        self.assertEqual(v.reverse({"a": {"b"}, "b": {"c"}, "d": set()}, {"c"}), {"a", "b", "c"})
        self.assertEqual(v.targets(["internal/native/riscv64/add.go"]), {"riscv64"})
        self.assertEqual(v.targets(["internal/lower/add.go"]), set(v.CROSS))

    def test_mac_smoke(self):
        groups = {("program", "3.4-hello"): "testdata/run/3.4-hello", ("package", "std/time"): "std/time"}
        files = {path + "/main.vare": 1 for path in groups.values()}
        for host, native in [("arm64", ("native",)), ("amd64", ())]:
            with self.subTest(host=host), patch.object(v, "graph", return_value={}), \
                    patch.object(v, "inventory", return_value=groups), patch.object(v, "query", return_value=""):
                jobs = v.plan("quick", None, files, set(files), {"target": "darwin\n" + host}, "rev")
                selected = {j.name: j.variants for j in jobs if j.group}
                self.assertEqual(selected, {"program/3.4-hello": native + ("clang", "clang-sanitize"),
                                            "package/std/time": native + ("wasm", "clang")})

    def test_library_floors(self):
        groups = {("package", "std/time"): "std/time"}
        files = {"std/time/time.vare": 1}
        base = ["scripts/coverage-std.sh", "-root", "std/time"]
        apple = ["-floor", "docs/qualification/coverage-floor-darwin-arm64.tsv"]
        for target, extra in [("darwin\narm64", apple), ("darwin\namd64", []),
                              ("linux\narm64", []), ("linux\namd64", [])]:
            with self.subTest(target=target), patch.object(v, "graph", return_value={}), \
                    patch.object(v, "inventory", return_value=groups):
                jobs = v.plan("milestone", None, files, set(files), {"target": target + "\nother"}, "rev")
                self.assertEqual([j.cmd for j in jobs if j.name == "coverage/std/time"], [base + extra])

    def test_batch_selection(self):
        # The matrix file has one list of variants and exclusions for a batch.
        same = ("native", "clang", "clang-sanitize")
        jobs = [v.Job(name, ["go", "test"], name, "package", variants, exclude)
                for name, variants, exclude in [
                    ("time", ("native", "wasm", "clang"), ()),
                    ("play", same, ()), ("routes", same, ()),
                    ("other", same, ("linux/arm64",))]]
        batches = [[j.name for j in batch] for batch in v.chunks(jobs, 80)]
        self.assertEqual(batches, [["time"], ["play", "routes"], ["other"]])

    def test_scope(self):
        groups = {("package", n): n for n in ("std/time", "std/net/http")}
        files = {"std/time/time_test.vare": 1, "std/net/http/fs_test.vare": 1, "go.mod": 1}

        def keys(mode="milestone", tool="gcc", rev="r1"):
            with patch.object(v, "graph", return_value={}), patch.object(v, "inventory", return_value=groups), patch.object(v, "query", return_value=""):
                return {j.name: j.key for j in v.plan(mode, None, files, set(files), {"target": tool}, rev)}
        before = keys()
        files["std/time/time_test.vare"] = 2
        after = keys()
        self.assertEqual(before["package/std/net/http"], after["package/std/net/http"])
        self.assertNotEqual(before["package/std/time"], after["package/std/time"])
        self.assertNotEqual(keys(tool="clang"), after)
        self.assertNotEqual(keys("release"), keys("release", rev="r2"))
        files["go.mod"] = 2
        self.assertNotEqual(after["package/std/net/http"], keys()["package/std/net/http"])

    def test_shards(self):
        jobs = [v.Job(str(i), [], str(i)) for i in range(7)]
        for i in (1, 2):
            with self.assertRaises(RuntimeError):
                v.verify_reports(self.root, jobs, "one", 2)
            v.save(self.root / f"{i}-of-2.json", dict(identity="one", passed={j.name:j.key for j in v.shard(jobs, i, 2)}))
        v.verify_reports(self.root, jobs, "one", 2)
        with self.assertRaises(RuntimeError):
            v.verify_reports(self.root, jobs, "other", 2)

    def test_interruption(self):
        jobs = [v.Job("package/std/a", ["fake"], "akey", group="package")]
        opts = SimpleNamespace(exchange=None, collect=False, plan=False, mode="quick", fresh=False)
        config = dict(mode="quick", jobs=2, batch=None)
        calls = []

        def stub(cmd, log, env, limit):
            calls.append(v.read(Path(cmd[-1])))
            log.parent.mkdir(exist_ok=True)
            with log.open("w") as out:
                for suffix in (["/gcc"] if len(calls)==1 else ["/clang", ""]):
                    print(json.dumps(dict(Action="pass", Test="TestVaremaraTests/packages/std/a"+suffix)), file=out)
            if len(calls)==1:
                raise KeyboardInterrupt
            return 0
        with patch.object(v, "inputs", return_value={}), patch.object(v, "git", return_value="abc"), patch.object(v, "command", side_effect=stub):
            with self.assertRaises(KeyboardInterrupt):
                v.run_jobs(self.root, jobs, config, {}, 1, 1, opts, {})
            opts.mode="resume"
            for _ in range(2):
                self.assertEqual(v.run_jobs(self.root, jobs, config, {}, 1, 1, opts, {}), 0)
        self.assertEqual(len(calls), 2)
        self.assertEqual(calls[1]["Groups"], {"std/a":["gcc"]})

    def test_failed_first(self):
        jobs = [v.Job(i, ["fake", i], i) for i in ("a", "b", "c")]
        opts = SimpleNamespace(exchange=None, collect=False, plan=False, mode="quick", fresh=False)
        config = dict(mode="quick", jobs=2, batch=None)
        calls = []

        def stub(cmd, log, env, limit):
            calls.append(cmd[-1])
            log.parent.mkdir(exist_ok=True)
            log.write_text("test")
            return int(len(calls)==2)
        with patch.object(v, "inputs", return_value={}), patch.object(v, "git", return_value="abc"), patch.object(v, "command", side_effect=stub):
            for mode, expected in (("quick", 1), ("failed", 0), ("resume", 0)):
                opts.mode=mode
                self.assertEqual(v.run_jobs(self.root, jobs, config, {}, 1, 1, opts, {}),expected)
        self.assertEqual(calls, ["a", "b", "b", "c"])

    def test_damaged_log(self):
        opts = SimpleNamespace(exchange=None, collect=False, plan=False, mode="quick", fresh=False)
        config = dict(mode="quick", jobs=2, batch=None)
        job = v.Job("format", ["fake"], "x")
        def stub(cmd, log, env, limit):
            log.parent.mkdir(exist_ok=True)
            log.write_text("ok")
            return 0
        with patch.object(v, "inputs", return_value={}), patch.object(v, "git", return_value="abc"), patch.object(v, "command", side_effect=stub) as run:
            for i in range(3):
                if i == 2:
                    log = v.read(self.root / "results/x")["logs"][0]
                    (self.root / log).write_text("truncated")
                self.assertEqual(v.run_jobs(self.root, [job], config, {}, 1, 1, opts, {}), 0)
                self.assertEqual(run.call_count, (1, 1, 2)[i])

    def test_runtime_failure_has_no_marker(self):
        (self.root / "native").mkdir()
        env = dict(os.environ, keep=str(self.root), short=str(self.root), VAREMARA="false")
        for _ in range(2):
            out = subprocess.check_output(["bash", "scripts/coverage-runtime.sh",
                                           "-one", "native", "run", "3.4-hello"], env=env)
            self.assertIn(b"FAILED native run", out)
            self.assertFalse((self.root / "native/run-3.4-hello.done").exists())

    def test_real_cache(self):
        for cc in ("gcc", "clang"):
            if not shutil.which(cc):
                continue
            with self.subTest(cc=cc):
                d = self.root / cc
                d.mkdir()
                alias = self.root / (cc + "-link")
                alias.symlink_to(d.resolve(), target_is_directory=True)
                wrapper = d / cc
                wrapper.symlink_to(v.HERE / "validate_cc.py")
                cache = d / "objects"
                cache.mkdir()
                (d / "program.c").write_text('#include "value.h"\nint main(void){return VALUE;}\n')
                for i, result in enumerate((0, 0, 7, 7)):
                    (d / "value.h").write_text("#define VALUE %d\n" % result)
                    subprocess.run([wrapper, "-ffile-prefix-map="+str(d.resolve() if i % 2 else alias)+"=.", "-o", "exe", "./program.c"],
                                   cwd=d, env=dict(os.environ, VAREMARA_TEST_OBJECTS=str(cache)), check=True)
                    self.assertEqual(subprocess.call([d/"exe"]), result)
                    self.assertEqual(len(list(cache.iterdir())), 1 if i < 2 else 2)
                    if i==2:
                        for item in cache.iterdir():
                            item.write_bytes(b"damaged")


if __name__ == "__main__":
    unittest.main()
