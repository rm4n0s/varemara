#!/usr/bin/env python3
"""Small, offline checks of the validation scheduler."""
from contextlib import chdir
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

    def test_example_inventory(self):
        with chdir(self.root):
            for d in ("testdata/run", "testdata/vtest", "examples/app",
                      "examples/lib", "examples/android", "examples/page"):
                Path(d).mkdir(parents=True)
            main = "package main\nfunc main() {}\n"
            Path("examples/app/start.vare").write_text(main)
            Path("examples/lib/lib.vare").write_text("package main\n")
            Path("examples/lib/lib_test.vare").write_text(main)
            Path("examples/page/main.vare").write_text(main)
            Path("examples/page/run.sh").touch()
            self.assertEqual(v.inventory(), {
                ("program", "examples/app"): "examples/app",
                ("package", "examples/lib"): "examples/lib",
            })

    def test_visible_skips(self):
        log = self.root / "job"
        log.write_text('{"Action":"skip","Test":"missing"}\n')
        self.assertEqual(len(v.omissions(["go", "test"], log)), 1)
        log.write_text("a: not done: left out with -only\nb: not done: missing compiler\n")
        self.assertEqual(v.omissions(["scripts/evidence.sh"], log), ["b: not done: missing compiler"])

    def test_importers(self):
        self.assertEqual(v.reverse({"a": {"b"}, "b": {"c"}, "d": set()}, {"c"}), {"a", "b", "c"})
        self.assertEqual(set(v.CROSS), {"arm64", "windows", "wasm"})
        self.assertEqual(v.targets(["internal/native/arm64/add.go"]), {"arm64"})
        self.assertEqual(v.targets(["internal/lower/add.go"]), set(v.CROSS))

    def test_module_root(self):
        module = "github.com/rm4n0s/varemara"
        listing = f"{module} embed\n{module}/internal/build {module} {module}extra/other\n"
        with patch.object(v, "query", return_value=listing):
            deps = v.graph()
        self.assertEqual(deps, {".": set(), "internal/build": {"."}})
        self.assertEqual(v.reverse(deps, {"."}), {".", "internal/build"})
        with patch.object(v, "graph", return_value=deps), patch.object(v, "inventory", return_value={}), \
                patch.object(v, "query", return_value=""):
            jobs = v.plan("release", {"licenses.go": 1}, set(), {"target": "linux\namd64"}, "rev")
        commands = {job.name: job.cmd for job in jobs}
        self.assertEqual(commands["go/."][-1], ".")
        self.assertEqual(commands["go/internal/build"][-1], "./internal/build")

    def test_mac_smoke(self):
        groups = {("program", "3.4-hello"): "testdata/run/3.4-hello", ("package", "std/time"): "std/time"}
        files = {path + "/main.vare": 1 for path in groups.values()}
        for host, native in [("arm64", ("native",)), ("amd64", ())]:
            with self.subTest(host=host), patch.object(v, "graph", return_value={}), \
                    patch.object(v, "inventory", return_value=groups), patch.object(v, "query", return_value=""):
                jobs = v.plan("quick", files, set(files), {"target": "darwin\n" + host}, "rev")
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
                jobs = v.plan("milestone", files, set(files), {"target": target + "\nother"}, "rev")
                self.assertEqual([j.cmd for j in jobs if j.name == "coverage/std/time"], [base + extra])

    def test_batch_selection(self):
        same = ("native", "clang", "clang-sanitize")
        jobs = [v.Job("package/"+name, ["go", "test"], name, group="package", variants=variants)
                for name, variants in [("time", ("native", "wasm", "clang")),
                                       ("play", same), ("routes", same)]]
        suite = v.selections(jobs, {}, {})["TestVaremaraTests"]
        self.assertEqual(suite["Only"], {"play": same, "routes": same})
        jobs.append(v.Job("package/other", [], "other", group="package", exclude=("linux/arm64",)))
        with self.assertRaisesRegex(RuntimeError, "incompatible variants"):
            v.selections(jobs, {}, {})

    def test_scope(self):
        groups = {("package", n): n for n in ("std/time", "std/net/http")}
        files = {"std/time/time_test.vare": 1, "std/net/http/fs_test.vare": 1, "go.mod": 1}

        def keys(mode="milestone", tool="gcc", rev="r1"):
            with patch.object(v, "graph", return_value={}), patch.object(v, "inventory", return_value=groups), patch.object(v, "query", return_value=""):
                return {j.name: j.key for j in v.plan(mode, files, set(files), {"target": tool}, rev)}
        before = keys()
        files["std/time/time_test.vare"] = 2
        after = keys()
        self.assertEqual(before["package/std/net/http"], after["package/std/net/http"])
        self.assertNotEqual(before["package/std/time"], after["package/std/time"])
        self.assertNotEqual(keys(tool="clang"), after)
        self.assertNotEqual(keys("release"), keys("release", rev="r2"))
        files["go.mod"] = 2
        self.assertNotEqual(after["package/std/net/http"], keys()["package/std/net/http"])

    def test_validator_selection(self):
        files = {"check/every_test.go": 1}
        with patch.object(v, "graph", return_value={"check": set()}), patch.object(v, "inventory", return_value={}):
            for mode in ("quick", "release"):
                jobs = v.plan(mode, files, set(files), {}, "r1")
                cmd = next(j.cmd for j in jobs if j.name == "go/check")
                self.assertEqual("-run" in cmd, mode == "quick")
                if mode == "quick":
                    self.assertIn("6[.]1-packages", cmd[cmd.index("-run")+1])

    def test_quick_requirement_checks(self):
        files = {"docs/SPEC.md": 1, "testdata/run/a/main.vare": 1}
        with patch.object(v, "graph", return_value={"cmd/reqtrace": set()}), patch.object(v, "inventory", return_value={}):
            jobs = v.plan("quick", files, set(files), {}, "r1")
        cmd = next(j.cmd for j in jobs if j.name == "go/cmd/reqtrace")
        for test in ("TestTheList", "TestProgramsNameTheirRules", "TestTraceDeclarations"):
            self.assertRegex(test, cmd[cmd.index("-run") + 1])

    def test_quick_vare_format(self):
        names = ["std/os/filemode_test.vare", "tools/fmt/main.vare", "examples/a/main.vare",
                 "testdata/run/a/main.vare", "testdata/vtest/b/test.vare"]
        files = dict.fromkeys(names + ["testdata/errors/bad.vare", "std/time/time.vare", "go.mod"], 1)

        def checks(changed):
            with patch.object(v, "graph", return_value={}), patch.object(v, "inventory", return_value={}):
                return [j.cmd for j in v.plan("quick", files, changed, {}, "r1")
                        if j.name == "format-vare"]

        excluded = {"std/time/deleted.vare", "testdata/errors/bad.vare", "go.mod"}
        self.assertEqual(checks(excluded), [])
        self.assertEqual(checks(set(names) | excluded),
                         [["go", "run", "./cmd/varemara", "fmt", "-l", *sorted(names)]])

    def test_live_matrix(self):
        log = self.root / "job"
        names = ["package/std/net", "package/std/net/http", "program/a"]
        events = [("run", "std/net/gcc"), ("pause", "std/net/gcc"),
                  ("pass", "std/net/http/native"), ("pass", "std/net/http"),
                  ("cont", "std/net/clang"), ("cont", "std/net/native")]
        frame = dict(Action="output", Test=v.MATRIX["package"]+"std/net/native",
                     OutputType="frame", Output="--- PASS: TestVaremaraTests/packages/std/net/native (3.0s)")
        log.write_text("".join(json.dumps(dict(Action=a, Test=v.MATRIX["package"] + n)) + "\n"
                               for a, n in events) + json.dumps(frame) + '\n{"Action":')
        parents, results, active = v.matrix_results(log, names)
        self.assertEqual(parents, {names[1]: "pass"})
        self.assertEqual(results, {names[1]: {"native": ("pass", 0)}})
        self.assertEqual(active, ["package/std/net/clang"])

    def test_host_smoke_queue(self):
        groups = {("program", "3.4-hello"): "testdata/run/3.4-hello",
                  ("package", "std/time"): "std/time", ("package", "std/a"): "std/a"}
        for host, compiler, timer in [("darwin", ("clang", "clang-sanitize"), ("wasm", "clang")),
                                      ("linux", ("native", "gcc", "clang", "gcc-sanitize"), ("wasm", "native"))]:
            with self.subTest(host=host), patch.object(v, "graph", return_value={}), \
                    patch.object(v, "inventory", return_value=groups), patch.object(v.sys, "platform", host):
                jobs = v.plan("quick", {}, {"std/a/a_test.vare"}, {"target": host + "\namd64"}, "rev")
                suites = v.selections([j for j in jobs if j.group], {}, {})
                self.assertEqual(suites["TestRun"]["Variants"], compiler)
                pkg = suites["TestVaremaraTests"]
                for name, expected in [("std/time", timer), ("std/a", compiler)]:
                    self.assertEqual(pkg["Only"].get(name, pkg["Variants"]), expected)

    def test_retired_batches(self):
        for number in ("47", "48"):
            with self.subTest(number=number), patch.object(v.sys, "argv", ["validate", "-quick", "-batch", number]), \
                    patch.object(v.sys, "stderr") as stderr, self.assertRaises(SystemExit) as exc:
                v.main()
            self.assertEqual(exc.exception.code, 2)
            self.assertIn("unrecognized arguments: -batch", str(stderr.write.call_args))
        with patch.object(v, "graph", return_value={}), patch.object(v, "inventory", return_value={}), \
                patch.object(v, "query", return_value=""):
            jobs = v.plan("release", {}, set(), {}, "rev")
        self.assertIn("e2e/TestWindowsPackages", {job.name for job in jobs})

    def test_cannot_resume_retired_batch(self):
        for mode in ("-failed", "-resume"):
            last = {"config": {"batch": "48"}}
            with self.subTest(mode=mode), patch.object(v.sys, "argv", ["validate", mode]), \
                    patch.object(v, "git", return_value=""), patch.object(v, "read", return_value=last), \
                    patch.object(v.sys, "stderr") as stderr, self.assertRaises(SystemExit) as exc:
                v.main()
            self.assertEqual(exc.exception.code, 2)
            self.assertIn("historical validation plan has been retired", str(stderr.write.call_args))

    def test_quick_arm64_program(self):
        folder = self.root / "example"
        folder.mkdir()
        skip = folder / "skip-targets"
        skip.write_text("amd64: requires arm64 instructions\n")
        groups = {("program", "example"): str(folder)}
        with patch.object(v, "graph", return_value={}), patch.object(v, "inventory", return_value=groups):
            jobs = v.plan("quick", {}, {str(skip)}, {"target": "linux\namd64"}, "rev")
        self.assertEqual(next(j.variants for j in jobs if j.name == "program/example"), ("native-arm64",))

    def test_worker_budget(self):
        for cpus, jobs, budget, expected in ((16, None, None, 8), (64, 16, None, 8),
                                             (6, None, 24, 3), (16, 8, 11, 3),
                                             (16, 8, 2, 0), (32, 12, 36, 12)):
            self.assertEqual(v.worker_count(cpus, jobs, budget), expected)

    def test_no_fixed_batch_barrier(self):
        jobs = [v.Job("package/"+str(i), [], str(i), group="package") for i in range(129)]
        jobs.append(v.Job("program/hello", [], "hello", group="program"))
        jobs.append(v.Job("build", [], "build"))
        self.assertEqual([len(q) for q in v.queues(jobs)], [130, 1])
        jobs[0].priority = 0
        self.assertEqual([len(q) for q in v.queues(jobs)], [1, 129, 1])

    def test_mixed_queue(self):
        jobs = [v.Job(kind+"/"+name, ["fake", "-run", "old"], key, group=kind, variants=(variant,))
                for kind, name, key, variant in [
                    ("package", "std/time", "a", "wasm"),
                    ("package", "examples/a", "b", "clang"),
                    ("program", "examples/a", "c", "native")]]
        opts = SimpleNamespace(exchange=None, collect=False, plan=False, mode="quick", fresh=False)
        config = dict(mode="quick", jobs=4)
        calls = []

        def stub(cmd, log, env, limit):
            calls.append(v.read(Path(cmd[-1])))
            log.parent.mkdir(exist_ok=True)
            with log.open("w") as out:
                for j in jobs:
                    if len(calls) == 1 and j.group == "program":
                        continue
                    test = v.MATRIX[j.group] + j.name.split("/", 1)[1]
                    for name in (test+"/"+j.variants[0], test):
                        print(json.dumps(dict(Action="pass", Test=name)), file=out)
            if len(calls) == 1:
                self.assertIn("^(TestRun|TestVaremaraTests)$", cmd)
                self.assertIn("-parallel=4", env["GOFLAGS"])
                raise KeyboardInterrupt
            return 0

        with patch.object(v, "inputs", return_value={}), patch.object(v, "git", return_value="abc"), patch.object(v, "command", side_effect=stub):
            with self.assertRaises(KeyboardInterrupt):
                v.run_jobs(self.root, jobs, config, {}, 1, 1, opts, {})
            opts.mode = "resume"
            self.assertEqual(v.run_jobs(self.root, jobs, config, {}, 1, 1, opts, {}), 0)
        suites = calls[0]["Suites"]
        self.assertEqual(suites["TestVaremaraTests"]["Only"], {"examples/a": ["clang"]})
        self.assertEqual(suites["TestRun"]["Variants"], ["native"])
        self.assertEqual(calls[1]["Groups"], {"examples/a": []})
        self.assertEqual(calls[1]["Variants"], ["native"])
        self.assertEqual(len(calls), 2)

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
        config = dict(mode="quick", jobs=2)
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
        config = dict(mode="quick", jobs=2)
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
        config = dict(mode="quick", jobs=2)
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
                (d / "main").mkdir()
                (d / "main/value.c").write_text('#include "value.h"\nint main(void){return VALUE;}\n')
                for i, result in enumerate((0, 0, 7, 7)):
                    (d / "main/value.h").write_text("#define VALUE %d\n" % result)
                    subprocess.run([wrapper, "-ffile-prefix-map="+str(d.resolve() if i % 2 else alias)+"=.", "-c", "-o", "value.o", "./main/value.c"],
                                   cwd=d, env=dict(os.environ, VAREMARA_TEST_OBJECTS=str(cache)), check=True)
                    subprocess.run([cc, "value.o", "-o", "exe"], cwd=d, check=True)
                    self.assertEqual(subprocess.call([d/"exe"]), result)
                    self.assertEqual(len(list(cache.iterdir())), 1 if i < 2 else 2)
                    if i==2:
                        for item in cache.iterdir():
                            item.write_bytes(b"damaged")


if __name__ == "__main__":
    unittest.main()
