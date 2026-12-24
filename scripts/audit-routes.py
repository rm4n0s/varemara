#!/usr/bin/env python3
"""audit-routes.py [-list] [-std <dir>] <dir>...: what the reports of varemara routes say together (step 64.4).

Each directory holds the JSON of some packages, as scripts/audit-std.sh writes it (routes-native/*.json). A package
that is in several of them counts once, with the report of the last one.

A failing statement can be reached by many callers, and each of them is a route. So besides the routes this counts the
ends: the function that fails or grows with its tag. An end is checked when a test checks one route to it, in whatever
package. With -list, every end that no test checks is printed with the number of its routes and the shortest of them.

With -std, the directory of the library, an end whose tag is the one of a function of a test file counts apart: it is
an error that a test makes itself, to see that the library passes it on.

It needs Python 3.9 or later: 3.9 is the one of Xcode.
"""
import collections
import glob
import json
import os
import re
import sys


def reports(dirs):
    """Returns the report of each package by its name."""
    found = {}
    for d in dirs:
        files = sorted(glob.glob(os.path.join(d, "*.json")))
        if not files:
            sys.exit(f"audit-routes: {d} has no report")
        for name in files:
            with open(name, encoding="utf-8") as f:
                report = json.load(f)
            found[" ".join(report["selection"]["packages"])] = report
    return found


def ends(report):
    """Yields the kind, the end, the state and the text of each route, and of each one that ran through an open call."""
    routes = list(report["routes"])
    for call in report["openCalls"]:
        routes += call["through"]
    for r in routes:
        where = r.get("declaredIn") or {}
        end = (where.get("package") or "", where.get("function") or "", r["route"].split("->")[-1])
        yield r["kind"], end, r["status"], r["route"]


def of_tests(std):
    """Returns whether a function of a package, "T.Method" or "name", is one of its test files."""
    known = {}

    def names(package):
        if package not in known:
            known[package] = set()
            for name in glob.glob(os.path.join(std, package.removesuffix("_test"), "*_test.vare")):
                with open(name, encoding="utf-8") as f:
                    for t, n in re.findall(r"^func (?:\(\w* ?\*?(\w+)[^)]*\) )?(\w+)", f.read(), re.M):
                        known[package].add(f"{t}.{n}" if t else n)
        return known[package]

    return lambda end: re.sub(r"(\.func\d+)+$", "", end[1]) in names(end[0])


def main(args):
    show, std = "-list" in args, ""
    dirs = [a for a in args if a != "-list"]
    if "-std" in dirs:
        i = dirs.index("-std")
        std = dirs[i + 1] if i + 1 < len(dirs) else ""
        del dirs[i:i + 2]
    in_test = of_tests(std) if std else lambda end: False
    if not dirs:
        sys.exit(__doc__)
    found = reports(dirs)
    print(f"{len(found)} packages, {sum(not r['status']['complete'] for r in found.values())} of them with partial evidence")

    for kind, name in ("error", "errors"), ("outcome", "outcomes"):
        counts = collections.Counter()
        for r in found.values():
            counts.update({k: r["summary"][name][k] for k in ("checked", "ran", "notRun", "unreached")})
        state, routes, short = {}, collections.Counter(), {}
        for r in found.values():
            for k, end, status, text in ends(r):
                if k != kind:
                    continue
                routes[end] += 1
                if end not in short or len(text) < len(short[end]):
                    short[end] = text
                order = ("not run", "ran", "checked")
                if end not in state or order.index(status) > order.index(state[end]):
                    state[end] = status
        tests = [end for end in state if state[end] != "checked" and in_test(end)]
        for end in tests:
            state[end] = "a test's"
        by = collections.Counter(state.values())
        # A route that no test checks, whose end one does.
        elsewhere = sum(status != "checked" and state[end] == "checked"
                        for r in found.values() for k, end, status, _ in ends(r) if k == kind)
        print(f"\n{name}")
        print(f"  routes: {counts['checked']} checked, {counts['ran']} ran and not checked, "
              f"{counts['notRun']} not run, {counts['unreached']} of functions that no test reaches")
        own = by["a test's"]
        print(f"  ends:   {by['checked']} checked, {by['ran']} ran and not checked, {by['not run']} not run"
              + (f", {own} that a test makes itself" if std else ""))
        print(f"  routes that no test checks and whose end one does: {elsewhere}")
        if show:
            for end in sorted(state):
                if state[end] in ("ran", "not run"):
                    print(f"    {state[end]:8} {routes[end]:5}  {end[0] or '-'}  {short[end]}")

    reasons, repeated = collections.Counter(), 0
    for r in found.values():
        for u in r["unmatched"]:
            steps = u["key"].split(" ", 1)[-1].split(" : ")[0].split(" -> ")
            repeated += len(set(steps)) < len(steps)
            reasons[u["reason"]] += 1
    print(f"\nran and not in the inventory: {sum(reasons.values())}, {repeated} of them repeat a function")
    limits = collections.Counter((x["reason"], x["kind"]) for r in found.values() for x in r["limitations"])
    print("limitations: " + ", ".join(f"{n} {reason} ({kind})" for (reason, kind), n in sorted(limits.items())))


if __name__ == "__main__":
    main(sys.argv[1:])
