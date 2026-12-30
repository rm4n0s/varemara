#!/usr/bin/env python3
"""Local validation planner and checkpoint runner. See docs/VALIDATION.md."""
import argparse
from collections import defaultdict
from dataclasses import dataclass
import fcntl
import hashlib
import json
import os
from pathlib import Path
import platform
import re
import shutil
import signal
import subprocess
import sys
import tempfile
import time
import uuid


HERE = Path(__file__).resolve().parent
MODULE = "github.com/rm4n0s/varemara"
E2E = "internal/e2e"
MATRIX = {"program": "TestRun/programs/", "package": "TestVaremaraTests/packages/"}
CROSS = {"windows": "windows/amd64", "arm64": "linux/arm64",
         "riscv64": "linux/riscv64", "wasm": "wasip1/wasm32"}
MODES = ("quick", "affected", "milestone", "release", "resume", "failed", "status")


def digest(obj):
    return hashlib.sha256(json.dumps(obj, sort_keys=True).encode()).hexdigest()


def file_hash(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def read(path, default=None):
    return json.loads(path.read_text()) if path.is_file() else default


def save(path, data):
    path.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.NamedTemporaryFile(dir=path.parent, mode="w", delete=False) as out:
        json.dump(data, out, sort_keys=True)
    os.replace(out.name, path)


def query(*args):
    return subprocess.check_output(["timeout", "-k", "5", "120", *args], text=True).strip()


def git(*args):
    return query("git", *args)


def inputs():
    files = {}
    paths = git("ls-files", "-z", "-co", "--exclude-standard").split("\0")
    for name in paths + ["reference/VERSION"]:
        if name and Path(name).is_file():
            p = Path(name)
            files[name] = [p.stat().st_mode, file_hash(p)]
    return files


def toolchain():
    env = {k: v for k, v in os.environ.items()
           if k.startswith(("VAREMARA_", "CGO_", "QEMU_", "GO", "LC_"))
           or k in ("PATH", "CC", "CFLAGS", "LANG", "TZ", "CPATH", "LIBRARY_PATH",
                    "ASAN_OPTIONS", "TSAN_OPTIONS", "UBSAN_OPTIONS", "SOURCE_DATE_EPOCH")}
    tools = {}
    for tool in ["go", "gcc", "clang", "clang-tidy", "wasm-ld", "node", "wasmtime",
                 "wine", "x86_64-w64-mingw32-gcc", "qemu-riscv64-static",
                 "qemu-aarch64-static", "golangci-lint", "gdb", "llvm-dwarfdump",
                 "qemu-system-x86_64", "ld", "as", "python3",
                 *[v for k, v in env.items() if k.startswith("VAREMARA_CC_") or k == "CC"]]:
        path = shutil.which(tool)
        if path:
            ver = subprocess.run(["timeout", "-k", "2", "10", path,
                                  "version" if tool == "go" else "--version"],
                                 capture_output=True, text=True)
            st = os.stat(path)
            tools[tool] = [path, st.st_size, st.st_mtime_ns, ver.stdout.splitlines()[:1]]
    return dict(tools=tools, env=digest(env), system=platform.platform(),
                target=query("go", "env", "GOOS", "GOARCH", "GOAMD64", "GOFLAGS", "CGO_ENABLED"),
                runner=hashlib.sha256(Path(__file__).read_bytes()).hexdigest())


def inventory():
    groups = {}
    for root, prefix, kind in [("testdata/run", "", "program"), ("examples", "examples/", "program"),
                               ("testdata/vtest", "", "package")]:
        for d in Path(root).iterdir():
            if not d.is_dir() or (kind == "program" and (d / "run.sh").exists()):
                continue
            # Match TestRun and testutil.IsProgram. Libraries can have package
            # tests below even when the example has no standalone program.
            if root == "examples" and not any(
                    b"\nfunc main()" in p.read_bytes() for p in d.glob("*.vare")
                    if not p.name.endswith("_test.vare")):
                continue
            groups[kind, prefix + d.name] = str(d)
    for root in ("std", "tools", "examples"):
        for p in Path(root).rglob("*_test.vare"):
            if "testdata" not in p.parts:
                groups["package", str(p.parent)] = str(p.parent)
    return groups


def graph():
    # Include imports of both internal and external tests. Follow local imports
    # transitively, even when a test only reaches the change through a helper.
    def relative(name):
        return "." if name == MODULE else name.removeprefix(MODULE + "/")

    deps = {}
    fmt = '{{.ImportPath}} {{join .Imports " "}} {{join .TestImports " "}} {{join .XTestImports " "}}'
    for row in query("go", "list", "-f", fmt, "./...").splitlines():
        pkg, *imports = row.split()
        deps[relative(pkg)] = {relative(x) for x in imports if x == MODULE or x.startswith(MODULE + "/")}
    return deps


def reverse(deps, changed):
    affected = set(changed)
    while True:
        more = {p for p, imports in deps.items() if imports & affected} - affected
        if not more:
            return affected
        affected |= more


def targets(changes):
    # A shared implementation change can affect every backend.
    found = set()
    for path in changes:
        if path.endswith(".md"):
            continue
        names = {k for k in CROSS if k in path.lower()}
        if not names:
            return set(CROSS)
        found |= names
    return found


@dataclass
class Job:
    name: str
    cmd: list
    key: str
    group: str = ""
    variants: tuple = ()
    exclude: tuple = ()
    priority: int = 2


def plan(mode, batch, files, changed, tools, rev):
    jobs = []
    machine = digest(tools)
    tree = digest(files)
    # Test data of individual programs and test-only Vare sources are not
    # compiler inputs. A shared file, an embed or an unknown input invalidates all.
    groups = inventory()
    private = defaultdict(dict)
    shared = {}
    for path, value in files.items():
        p = Path(path)
        if path.startswith(("testdata/run/", "testdata/vtest/")):
            private["/".join(p.parts[:3])][path] = value
        elif path.endswith("_test.vare") and ("package", str(p.parent)) in groups:
            private[str(p.parent)][path] = value
        else:
            shared[path] = value
    # Administrative records cannot change the program or its expected output.
    common = digest({p: value for p, value in shared.items() if p not in
                     {"docs/IMPLEMENTED.md", "docs/QUESTIONS.md", "docs/RELEASES.md",
                      "AGENTS.md", "CLAUDE.md"}})
    locked = rev if mode == "release" or batch else ""
    deps = graph()
    owners = {str(Path(x).parent) for x in changed if x.endswith(".go")}
    affected = reverse(deps, owners)
    broad = any(p in shared or p not in files for p in changed if not p.endswith(".md"))
    broad_go = any(not p.endswith((".go", ".md")) for p in changed if p in shared or p not in files)
    required = targets(changed)
    exclude = tuple(sorted(CROSS[k] for k in set(CROSS) - required)) if mode == "milestone" else ()

    def add(name, cmd, scope=tree, **kw):
        development = mode in ("quick", "affected") and bool(kw.get("group"))
        key = digest([machine, locked, development, scope, name, cmd,
                      kw.get("variants"), kw.get("exclude")])
        jobs.append(Job(name, cmd, key, **kw))

    add("format", ["bash", "-ec", "set -o pipefail; files=$(git ls-files -z -co --exclude-standard '*.go' | xargs -0 -r gofmt -l); echo \"$files\"; test -z \"$files\""])
    if mode == "quick" and not batch:
        # Match TestFmtOfTheRepository's roots. Diagnostic fixtures can be invalid.
        roots = ("std/", "tools/", "examples/", "testdata/run/", "testdata/vtest/")
        sources = sorted(p for p in changed if p in files and p.startswith(roots) and p.endswith(".vare"))
        if sources:
            add("format-vare", ["go", "run", "./cmd/varemara", "fmt", "-l", *sources], priority=0)
    add("vet", ["go", "vet", "./..."])
    add("lint", ["golangci-lint", "run"])
    add("build", ["go", "build", "./..."])
    if not batch and (HERE / "validate_test.py").exists():
        add("runner", ["python3", "-B", "scripts/validate_test.py"], priority=1)

    def test(name, package, *flags, **kwargs):
        add(name, ["go", "test", "-race", "-count=1", "-json", "-timeout", "0",
                   "." if package == "." else "./" + package, *flags], **kwargs)

    if batch:
        if batch == "47":
            test("riscv-backend", "internal/native/riscv64")
            test("riscv-programs", E2E, "-run", "^TestRun$", "-args", "-riscv64-only")
            test("riscv-packages", E2E, "-run", "^TestVaremaraTests$", "-args", "-riscv64-only")
            test("riscv-interop", E2E, "-run", "RISCV64")
        else:
            test("windows-programs", E2E, "-run", "^TestRun$/^programs$/./^cc-windows")
            test("windows-examples", E2E, "-run", "^TestRun$/^programs$/^examples$/./^cc-windows")
            test("windows-packages", E2E, "-run", "Windows")
        return jobs

    if mode == "quick":
        chosen = owners | {"internal/source", "internal/token", "cmd/reqtrace"}
    elif mode == "affected" and not broad_go:
        chosen = affected | {"internal/source"}
        if any(x.endswith(".md") for x in changed):
            chosen.add("docs")
        if any(x.startswith("testdata/run/") for x in changed):
            chosen.add("check")
    else:
        chosen = set(deps)
    for pkg in sorted(chosen & deps.keys() - {E2E}):
        flags = []
        if mode == "quick":
            names = {name for p in changed if str(Path(p).parent) == pkg and p.endswith("_test.go")
                     and Path(p).is_file() for name in re.findall(r"^func (Test\w+)\(", Path(p).read_text(), re.M)}
            if pkg == "cmd/reqtrace" and (names or pkg not in owners):
                names.update(("TestTraceDeclarations", "TestTheList", "TestProgramsNameTheirRules"))
            if names:
                flags = ["-run", "^(" + "|".join(sorted(names)) + ")$"]
                # These two tests enumerate the entire qualification corpus.
                # Exercise the validator on real projects in quick mode only.
                if pkg == "check" and names <= {"TestEveryC", "TestEveryProgram"}:
                    flags[1] += "/^(3[.]4-hello|6[.]1-packages|10[.]3-threads)$"
        if mode == "milestone" and pkg in affected:
            flags.extend(["-cover", "-covermode=atomic"])
        test("go/" + pkg, pkg, *flags, priority=1 if pkg in owners else 2)

    if mode == "quick" or (mode == "affected" and not broad):
        test("harness", E2E, "-run", "^Test(CompilerCoverageFloors|MatrixSelection|MatrixQueue|ThreadPackages|ThreadsHaveTsan|PassingPackages|LibraryVariants)$")
    else:
        skip = ["TestRun", "TestVaremaraTests"]
        if mode == "milestone":
            if "windows" not in required:
                skip += ["Test.*Windows.*", "Test.*MinGW.*"]
            if "riscv64" not in required:
                skip += ["Test.*RISCV64.*"]
            if "arm64" not in required:
                skip += ["Test.*ARM64.*", "TestArm64"]
            if "wasm" not in required:
                skip += ["Test.*Wasm.*", "TestPage.*", "TestWebExample.*"]
        # Keep the long-running checks independently resumable. The catch-all
        # invocation still includes new tests added to this package later.
        expensive = ["TestStrictC", "TestStrictTidy", "TestCheckedC", "TestAsanRoutes",
                     "TestTypesOutOfMemory", "TestSmith", "TestWindowsPackages"]
        for name in expensive:
            if not any(re.fullmatch(pattern, name) for pattern in skip):
                test("e2e/" + name, E2E, "-run", "^" + name + "$")
                skip.append(name)
        test("harness", E2E, "-skip", "^(" + "|".join(skip) + ")$")

    for (kind, name), directory in sorted(groups.items()):
        direct = any(x.startswith(directory + "/") for x in changed)
        smoke = name in ("3.4-hello", "std/time")
        if not (smoke or direct or mode in ("milestone", "release") or mode == "affected" and broad):
            continue
        variants = ()
        if mode == "quick":
            host = tools["target"].splitlines()[:2]
            if host[:1] == ["darwin"]:
                variants = ("wasm", "clang") if name == "std/time" else ("clang", "clang-sanitize")
                if host == ["darwin", "arm64"]:
                    variants = ("native",) + variants
            else:
                variants = ("wasm", "native") if name == "std/time" else ("native", "gcc", "clang", "gcc-sanitize")
        priority = 0 if smoke or direct else 3
        test(kind + "/" + name, E2E, "-run", "^" + MATRIX[kind].split("/")[0] + "$",
             scope=digest([common, private[directory]]), group=kind, priority=priority,
             variants=variants, exclude=exclude)

    if mode == "milestone":
        for path in sorted({str(Path(p).parent) for p in changed if p.startswith("std/") and p.endswith(".vare")}):
            if ("package", path) in groups:
                cmd = ["scripts/coverage-std.sh", "-root", path]
                # The library and its tests select files by both OS and CPU.
                if tools["target"].splitlines()[:2] == ["darwin", "arm64"]:
                    cmd.extend(["-floor", "docs/qualification/coverage-floor-darwin-arm64.tsv"])
                add("coverage/" + path, cmd)
        samples = ["mutants-" + name for name in ("native", "asm", "obj", "cgen", "check")]
        samples += ["mutants-" + name for name in sorted(required & {"arm64", "riscv64"})]
        add("mutations", ["scripts/evidence.sh", "-quick", "-only", " ".join(samples)], priority=4)
    if mode == "release":
        # Identical tests in these rows are supplied by the race run. Keep
        # extra random, instrumented, cross and reproducibility work distinct.
        covered = {"format", "vet", "lint", "tests", "rewrites", "checked", "validation",
                   "strict-c", "strict-rules", "windows", "wasm", "stack", "flow", "repro", "anomalies"}
        rows = query("scripts/evidence.sh", "-full", "-list").splitlines()
        for row in rows:
            name = row.split("\t")[0]
            if name in covered or name == "trace":
                continue
            cmd = ["scripts/evidence.sh", "-full", "-only", name]
            if name == "coverage":
                cmd = ["scripts/validate-coverage.sh"]
            if name == "coverage-runtime" and row.split("\t")[2] == "ready":
                cmd = ["scripts/coverage-runtime.sh", "-keep"]
            add("evidence/" + name, cmd, priority=4)
    return jobs


def worker_count(cpus, jobs, memory_gb):
    # This is a planning allowance. The OS does not enforce it.
    budget = 24 if memory_gb is None else memory_gb
    requested = min(8, max(1, cpus // 2)) if jobs is None else jobs
    return min(requested, budget // 3)


def queues(jobs):
    """One bounded Go worker pool per matrix priority, independent of its length."""
    start = 0
    while start < len(jobs):
        first = jobs[start]
        end = start + 1
        if first.group:
            while end < len(jobs) and jobs[end].group and jobs[end].priority == first.priority:
                end += 1
        yield jobs[start:end]
        start = end


def selections(batch, prior, history):
    # Keep package and program names separate, including identical example paths.
    suites = {}
    for j in batch:
        suite = MATRIX[j.group].split("/")[0]
        s = suites.setdefault(suite, dict(Groups={}, Retry={}, Order=[], Only={},
                                          Variants=j.variants, Exclude=j.exclude))
        if j.exclude != s["Exclude"]:
            raise RuntimeError("incompatible variants in " + suite)
        name = j.name.split("/", 1)[1]
        if j.variants != s["Variants"]:
            s["Only"][name] = j.variants
        s["Order"].append(name)
        s["Groups"][name] = list(prior.get(j.name, {}).get("partial", {}))
        s["Retry"][name] = history.get(j.name, {}).get("retry", [])
    return suites


def command(cmd, log, env, limit):
    log.parent.mkdir(parents=True, exist_ok=True)
    with log.open("wb") as stream:
        child = subprocess.Popen(["timeout", "-k", "30", limit, *cmd], stdout=stream,
                                 stderr=subprocess.STDOUT, env=env)
        try:
            return child.wait()
        finally:
            if child.poll() is None:
                child.terminate()
                child.wait()


def events(log):
    with log.open("rb") as stream:
        for line in stream:
            if line.startswith(b"{"):
                try:
                    yield json.loads(line)
                except (ValueError, UnicodeError):
                    continue  # An interruption may leave a partial last line.


def matrix_results(log, groups):
    """Match exact group names, even when a package also has subpackages."""
    groups = set(groups)
    parents, variants, active = {}, defaultdict(dict), set()
    for event in events(log):
        name = event.get("Test", "")
        action = event.get("Action")
        # test2json can emit a completion frame well before its final
        # action. Stop displaying that worker, but give no credit yet.
        if (action == "output" and event.get("OutputType") == "frame"
                and event.get("Output", "").lstrip().startswith(("--- PASS:", "--- FAIL:", "--- SKIP:"))):
            action = "pause"
        if action not in ("run", "pause", "cont", "pass", "fail", "skip"):
            continue
        for kind, prefix in MATRIX.items():
            if name.startswith(prefix):
                break
        else:
            continue
        case = kind + "/" + name[len(prefix):]
        if case in groups:
            if action in ("pass", "fail", "skip"):
                parents[case] = action
            continue
        group, _, variant = case.rpartition("/")
        if group not in groups:
            continue
        if action in ("run", "cont"):
            active.add(case)
        else:
            active.discard(case)
            if action != "pause":
                variants[group][variant] = (action, event.get("Elapsed", 0))
    return parents, variants, sorted(active)


def prepare(work, env, db, tools, objects):
    out = work / "tools"
    out.mkdir()
    for name in ("varemara", "varecheck"):
        cmd = ["go", "build", "-o", str(out / name), "./cmd/" + name]
        if command(cmd, work / (name + ".log"), env, "10m"):
            raise RuntimeError((work / (name + ".log")).read_text())
    env["VAREMARA_TEST_TOOLS"] = str(out)
    env["VAREMARA_TEST_STRICT"] = str(work / "strict")
    if objects:
        cache = db / "objects" / digest(tools)
        cache.mkdir(parents=True, exist_ok=True)
        wrappers = work / "cc"
        wrappers.mkdir()
        for cc in ("gcc", "clang"):
            if shutil.which(cc):
                (wrappers / cc).symlink_to(HERE / "validate_cc.py")
        env.update(VAREMARA_TEST_CC=str(wrappers), VAREMARA_TEST_OBJECTS=str(cache))


def shard(jobs, index, count):
    return [j for i, j in enumerate(jobs) if i % count == index-1]


def verify_reports(reports, jobs, identity, count):
    missing = {}
    for i in range(1, count+1):
        report = read(reports / f"{i}-of-{count}.json", {})
        expected = {j.name: j.key for j in shard(jobs, i, count)}
        if not expected or report.get("identity") != identity or report.get("passed") != expected:
            raise RuntimeError(f"missing, incomplete or incompatible shard {i}/{count}")
        missing.update(report.get("omissions", {}))
    return missing


def omissions(cmd, log):
    if cmd[:2] == ["go", "test"]:
        skipped = sum(1 for e in events(log) if e.get("Action") == "skip")
        return [f"{skipped} skips, see {log.name}"] if skipped else []
    if cmd[0] in ("scripts/evidence.sh", "scripts/validate-coverage.sh"):
        with log.open(errors="replace") as stream:
            return [line.strip() for line in stream
                    if "not done:" in line and "left out with -only" not in line]
    return []


def run_jobs(db, jobs, config, tools, index, count, opts, original):
    mode = config["mode"]
    env = os.environ.copy()
    workers = config["jobs"]
    # Each outer worker already owns a slot. Do not start a second pool per compiler.
    env.update(VAREMARA_C_JOBS="1", GOMAXPROCS=str(workers), GOFLAGS=f"-p={min(workers, 3)} -parallel={workers}")
    all_keys = {j.name: j.key for j in jobs}
    identity = digest([git("rev-parse", "HEAD"), all_keys, config, count])
    reports = Path(opts.exchange) if opts.exchange else db / "reports"
    if mode in ("milestone", "release") and not opts.plan and git("status", "--porcelain"):
        raise RuntimeError("commit changes before qualification")
    if opts.collect:
        missing = verify_reports(reports, jobs, identity, count)
        if missing:
            print("Omissions:", json.dumps(missing, indent=2))
        print(f"Verified all {count} shards of {mode}, {len(jobs)} checks")
        return 0
    selected = shard(jobs, index, count)
    if not selected:
        raise RuntimeError("empty shard")
    if opts.plan:
        for job in selected:
            print(job.name, *job.cmd, *job.variants, "exclude", *job.exclude)
        print(f"{mode}: {len(selected)} checks, {workers} workers, shard {index}/{count}")
        return 0
    report = reports / f"{index}-of-{count}.json"
    db.mkdir(parents=True, exist_ok=True)
    history = read(db / "history.json", {})
    last = db / "last.json"
    previous = read(last, {})
    continuing = opts.mode in ("resume", "failed")
    if opts.mode == "failed":
        failed = set(previous.get("failed", []))
        if not failed:
            print("No failed checks in the last run")
            return 0
        if failed - set(j.name for j in selected):
            raise RuntimeError("the plan changed, use -resume")
    else:
        failed = set()
    # Full releases never borrow results from other runs or earlier commits.
    report.unlink(missing_ok=True)
    session = previous["session"] if continuing and not opts.fresh else uuid.uuid4().hex
    state = dict(config=config, identity=identity, index=index, count=count,
                 exchange=opts.exchange,
                 session=session, total=len(selected), completed=0, failed=[], omissions={},
                 status="running", head=git("rev-parse", "HEAD"))
    reusable = mode != "release" and not config["batch"]
    pending = []
    valid_logs = {}
    def intact(rec):
        if not rec.get("logs"):
            return False
        for log in rec["logs"]:
            if log not in valid_logs:
                p = db / log
                valid_logs[log] = file_hash(p) if p.is_file() else None
            if not valid_logs[log] or rec.get("checksums", {}).get(log) != valid_logs[log]:
                return False
        return True

    for j in selected:
        rec = read(db / "results" / j.key, {})
        valid = (rec.get("status") == "passed" and rec.get("key") == j.key
                 and (reusable or rec.get("session") == session)
                 and intact(rec)
                 and not history.get(j.name, {}).get("failed"))
        if valid and not opts.fresh and not failed:
            if rec.get("omissions"):
                state["omissions"][j.name] = rec["omissions"]
            state["completed"] += 1
        elif not failed or j.name in failed:
            pending.append(j)
    if failed:
        state["total"] = len(pending)
    pending.sort(key=lambda j: (not history.get(j.name, {}).get("failed", False),
                                j.priority, j.group, -history.get(j.name, {}).get("seconds", 0)))
    save(last, state)
    print(f"{mode}: {len(pending)} to run, {state['completed']} reused, {workers} workers", flush=True)
    try:
        with tempfile.TemporaryDirectory(dir=db) as tmp:
            work = Path(tmp)
            for batch in queues(pending):
                first = batch[0]
                cmd = first.cmd.copy()
                state["running"] = [j.name for j in batch]
                log = Path("logs") / (uuid.uuid4().hex + ".log")
                state["log"] = str(log)
                save(last, state)
                print(f"[{state['completed']}/{state['total']}] {first.name} (+{len(batch)-1}) {db/log}", flush=True)
                if cmd[:2] == ["go", "test"] and "VAREMARA_TEST_TOOLS" not in env and not config["batch"]:
                    prepare(work, env, db, tools, not opts.fresh and mode in ("quick", "affected"))
                prior = {}
                if first.group:
                    for j in batch:
                        rec = read(db / "results" / j.key, {})
                        if (continuing and rec.get("session") == session and not opts.fresh
                                and rec.get("partial") and intact(rec)):
                            prior[j.name] = rec
                    suites = selections(batch, prior, history)
                    if len(suites) > 1:
                        cmd[cmd.index("-run")+1] = "^(" + "|".join(sorted(suites)) + ")$"
                        save(work/"matrix", dict(Suites=suites))
                    else:
                        save(work/"matrix", next(iter(suites.values())))
                    cmd.extend(["-args", "-matrix-file", str(work/"matrix")])
                evidence = cmd[0] == "scripts/evidence.sh"
                if evidence:
                    cmd.extend(["-o", str(db / "evidence" / log.stem)])
                if cmd[0] in ("scripts/validate-coverage.sh", "scripts/coverage-runtime.sh"):
                    folder = db / "evidence" / session / first.key
                    cmd.append(str(folder))
                    if cmd[0] == "scripts/coverage-runtime.sh":
                        cmd.extend(["-jobs", str(min(4, workers))])
                started = time.monotonic()
                interrupted = False
                try:
                    run_env = env if cmd[:2] == ["go", "test"] else {
                        k: v for k, v in env.items() if not k.startswith("VAREMARA_TEST_")}
                    if first.name.startswith("evidence/"):
                        run_env["VAREMARA_EVIDENCE"] = "1"
                    code = command(cmd, db/log, run_env, "168h" if first.name.startswith("evidence/") else "32h")
                except KeyboardInterrupt:
                    interrupted = True
                    code = 130
                elapsed = time.monotonic() - started
                checksum = file_hash(db/log)
                missing = omissions(cmd, db/log) if not first.group else []
                if first.group:
                    parents, outcomes, _ = matrix_results(db/log, state["running"])
                    failed_variant = any(a == "fail" for row in outcomes.values() for a, _ in row.values())
                elif config["batch"] and first.name in ("riscv-programs", "riscv-packages",
                                                         "windows-programs", "windows-examples", "windows-packages"):
                    suffix = "native-riscv64" if config["batch"] == "47" else "cc-windows"
                    if not any(e.get("Action") == "pass" and
                               (e.get("Test", "").endswith("/" + suffix) if first.name != "windows-packages"
                                else e.get("Test", "").startswith("TestWindowsPackages/packages/"))
                               for e in events(db/log)):
                        code = 1
                for j in batch:
                    status = "passed" if not code else "interrupted" if interrupted else "failed"
                    seconds = elapsed
                    old = prior.get(j.name, {})
                    partial = old.get("partial", {})
                    retry = []
                    if j.group:
                        row = outcomes[j.name]
                        retry = [v for v, (a, _) in row.items() if a == "fail"]
                        missing = [v for v, (a, _) in row.items() if a == "skip"]
                        seconds = sum(t for _, t in row.values())
                        partial.update({v: t for v, (a, t) in row.items() if a == "pass"})
                        group_pass = parents.get(j.name) == "pass"
                        if group_pass and partial and (not code or interrupted or failed_variant):
                            status = "passed"
                        if not group_pass or not partial or any(a == "fail" for a, _ in row.values()):
                            status = "interrupted" if interrupted else "failed"
                        if code and not interrupted and not failed_variant:
                            partial = {}  # package failure outside individual tests
                    if missing:
                        state["omissions"][j.name] = missing
                    rec = dict(omissions=missing, key=j.key, session=session, name=j.name, head=state["head"],
                               status=status, seconds=seconds, cmd=j.cmd, variants=j.variants,
                               exclude=j.exclude, tools=digest(tools), logs=old.get("logs", [])+[str(log)],
                               checksums={**old.get("checksums", {}), str(log): checksum},
                               partial=partial if status != "passed" else {})
                    save(db/"results"/j.key, rec)
                    history[j.name] = dict(seconds=seconds, failed=status == "failed", retry=retry)
                    if status == "passed":
                        state["completed"] += 1
                    elif status == "failed":
                        state["failed"].append(j.name)
                save(db / "history.json", history)
                if interrupted:
                    raise KeyboardInterrupt
                if code and not state["failed"]:
                    state["failed"].append(first.name)
                    (db/"results"/first.key).unlink(missing_ok=True)
                if code or state["failed"]:
                    print("Failure in", db/log, file=sys.stderr)
                    break
        if inputs() != original or git("rev-parse", "HEAD") != state["head"]:
            for j in selected:
                path = db / "results" / j.key
                if read(path, {}).get("session") == session:
                    path.unlink()
            raise RuntimeError("sources changed during validation, discard this run and use -fresh")
        if state["failed"]:
            state["status"] = "failed"
            return 1
        if failed:
            state["status"] = "failed checks rerun, use -resume for the remaining checks"
        else:
            passed = {j.name: j.key for j in selected}
            save(report, dict(identity=identity, passed=passed, head=state["head"], config=config,
                              omissions=state["omissions"]))
            state["status"] = "passed" if count == 1 else f"shard {index}/{count} passed, collection required"
        if state["omissions"]:
            state["status"] += f' ({len(state["omissions"])} checks with omissions, see -status)'
        print(state["status"], flush=True)
        return 0
    finally:
        if state["status"] == "running":
            state["status"] = "interrupted"
        state.pop("running", None)
        save(last, state)


def main():
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    modes = parser.add_mutually_exclusive_group(required=True)
    for name in MODES:
        modes.add_argument("-" + name, dest="mode", action="store_const", const=name)
    parser.add_argument("-base", help="compare against this Git revision")
    parser.add_argument("-jobs", type=int, help="maximum parallel test cases")
    parser.add_argument("-memory-gb", type=int, help="budget in GiB (default 24, 3 per test slot)")
    parser.add_argument("-batch", choices=["47", "48"], help="focused historical milestone")
    parser.add_argument("-plan", action="store_true", help="print selection without starting tests")
    parser.add_argument("-fresh", action="store_true", help="ignore saved results")
    parser.add_argument("-shard", metavar="I/N")
    parser.add_argument("-collect", type=int, metavar="N")
    parser.add_argument("-exchange", help="trusted directory for shard reports")
    opts = parser.parse_args()
    if not Path("go.mod").is_file() or git("rev-parse", "--show-prefix"):
        parser.error("run from the repository root")
    db = Path(git("rev-parse", "--absolute-git-dir")) / "validation"
    last = read(db/"last.json", {})
    if opts.mode == "status":
        if last.get("status") == "running":
            with (Path(git("rev-parse", "--git-common-dir")) / "validation.lock").open("a") as lock:
                try:
                    fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
                    last["status"] = "interrupted"
                except BlockingIOError:
                    pass
        running = last.get("running", [])
        if running and running[0].partition("/")[0] in MATRIX and (db / last["log"]).is_file():
            parents, outcomes, active = matrix_results(db / last["log"], running)
            last["matrix"] = dict(groups=len(running), finished=len(parents),
                                  variants_finished=sum(map(len, outcomes.values())), active=active)
            last.pop("running")
        print(json.dumps(last or {"status": "no validation yet"}, indent=2))
        return 0
    if opts.mode in ("resume", "failed"):
        if not last:
            parser.error("no previous run")
        config = last["config"]
        opts.exchange = opts.exchange or last.get("exchange")
        index, count = last["index"], last["count"]
    else:
        if opts.batch and opts.mode != "milestone":
            parser.error("-batch requires -milestone")
        if opts.shard and opts.collect is not None:
            parser.error("choose -shard or -collect")
        index, count = (map(int, opts.shard.split("/")) if opts.shard else
                        (1, opts.collect if opts.collect is not None else 1))
        if not 1 <= index <= count:
            parser.error("expected 1 <= I <= N")
        cpus = len(os.sched_getaffinity(0)) if hasattr(os, "sched_getaffinity") else os.cpu_count() or 1
        workers = worker_count(cpus, opts.jobs, opts.memory_gb)
        if workers < 1:
            parser.error("need at least one worker and 3 GiB")
        base = opts.base or ("main" if opts.mode == "milestone" else "HEAD")
        config = dict(mode=opts.mode, jobs=workers, batch=opts.batch,
                      base=git("rev-parse", "--verify", "--end-of-options", base+"^{commit}"))
    if config["batch"]:
        expected = {"47": "0.16.1", "48": "0.16.2"}[config["batch"]]
        if f'const version = "{expected}"' not in Path("cmd/varemara/run.go").read_text():
            parser.error("run focused qualification on the corresponding version " + expected)
    if opts.exchange and not Path(opts.exchange).resolve().is_relative_to(Path.cwd().resolve()):
        parser.error("keep shard reports in the repository, for example evidence/workers")
    if opts.collect and opts.mode not in ("release", "milestone", "affected", "quick"):
        parser.error("collect with the original mode")
    if query("go", "env", "GOFLAGS") or any(k.startswith(("EVIDENCE_TEST_", "VAREMARA_TEST_")) for k in os.environ):
        parser.error("unset GOFLAGS and test overrides before validation")
    db.mkdir(exist_ok=True)
    common = Path(git("rev-parse", "--git-common-dir"))
    with (common / "validation.lock").open("a") as lock:
        if not opts.plan and not opts.collect:
            try:
                fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
            except BlockingIOError:
                parser.error("another validation is running in this checkout or a linked worktree")
        files = inputs()
        changed = set(filter(None, git("diff", "--name-only", "-z", config["base"]).split("\0")))
        changed.update(filter(None, git("ls-files", "-o", "--exclude-standard", "-z").split("\0")))
        tools = toolchain()
        tools["workers"] = config["jobs"]
        rev = git("rev-parse", "HEAD")
        jobs = plan(config["mode"], config["batch"], files, changed, tools, rev)
        if count > len(jobs):
            parser.error("more shards than checks")
        if not opts.plan and not opts.collect:
            save(db/"tools"/digest(tools), tools)
        return run_jobs(db, jobs, config, tools, index, count, opts, files)


def stop(signum, frame):
    raise KeyboardInterrupt


if __name__ == "__main__":
    signal.signal(signal.SIGTERM, stop)
    try:
        sys.exit(main())
    except KeyboardInterrupt:
        print("Validation interrupted", file=sys.stderr)
        sys.exit(130)
    except (OSError, RuntimeError, subprocess.CalledProcessError, ValueError) as err:
        print("validate:", err, file=sys.stderr)
        sys.exit(2)
