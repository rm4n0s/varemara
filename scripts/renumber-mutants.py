#!/usr/bin/env python3
"""renumber-mutants.py: the numbers of the reviewed mutants after a change.

  python3 scripts/renumber-mutants.py [--check] <commit>

docs/qualification/MUTATION.md names a change that is taken out of the count by its
number among those of its file, so an edit above it moves it, and cmd/mutants refuses the
table. The commit is one at which the numbers were right: the script lists the changes of
the files of the table there (cmd/mutants -list, in a clone) and here, lines them up, and
writes the new numbers. Two changes are the same one when both the change and its line of
code are, in the same order among their neighbours.

A reviewed change whose line is another one now, or is gone, is printed and stays as it
is: a person looks at its reason again. The exit code is then 1, as with --check when a
number would change, for which nothing is written; and 2 when the changes cannot be listed.
"""
import difflib
import os
import re
import subprocess
import sys
import tempfile

TABLE = "docs/qualification/MUTATION.md"
HEAD = "\n## Taken out of the count\n"
ROW = re.compile(r"^\| `([^`#]+)#(\d+)` \|", re.M)
ENTRY = re.compile(r"^(\S+)#(\d+):\d+: (.*)$")


def fail(text):
    print("renumber-mutants.py: " + text, file=sys.stderr)
    sys.exit(2)


def output(args, cwd):
    try:
        done = subprocess.run(args, cwd=cwd, stdout=subprocess.PIPE, universal_newlines=True, timeout=600)
    except (OSError, subprocess.TimeoutExpired) as err:
        fail(str(err))
    if done.returncode != 0:
        fail("%s ends with %d" % (" ".join(args), done.returncode))
    return done.stdout


def changes(root, packages):
    """The changes of each file, in the order of their numbers, which start at 1."""
    files = {}
    present = [p for p in packages if os.path.isdir(os.path.join(root, p))]
    for line in output(["go", "run", "./cmd/mutants", "-list"] + present, root).splitlines():
        m = ENTRY.match(line)
        if m:
            files.setdefault(m.group(1), []).append(m.group(3))
            if len(files[m.group(1)]) != int(m.group(2)):
                fail("the numbers of %s do not go up one by one" % m.group(1))
    return files


def moved(old, new):
    """The new number of each old one that is still there."""
    numbers = {}
    for a, b, size in difflib.SequenceMatcher(None, old, new, autojunk=False).get_matching_blocks():
        for i in range(size):
            numbers[a + i + 1] = b + i + 1
    return numbers


def main():
    args = sys.argv[1:]
    check = args[:1] == ["--check"]
    if check:
        args = args[1:]
    if len(args) != 1 or args[0].startswith("-"):
        print("usage: python3 scripts/renumber-mutants.py [--check] <commit>", file=sys.stderr)
        sys.exit(2)
    top = output(["git", "rev-parse", "--show-toplevel"], None).strip()
    commit = output(["git", "rev-parse", "--verify", args[0] + "^{commit}"], top).strip()
    with open(os.path.join(top, TABLE), encoding="utf-8") as f:
        text = f.read()
    at = text.find(HEAD)
    if at < 0:
        fail(TABLE + " has no table of the reviewed mutants")
    packages = sorted({os.path.dirname(m.group(1)) for m in ROW.finditer(text, at)})
    if not packages:
        fail(TABLE + " has no reviewed mutant")
    with tempfile.TemporaryDirectory() as work:
        tree = os.path.join(work, "tree")
        output(["git", "clone", "--quiet", "--shared", "--no-checkout", top, tree], top)
        output(["git", "-c", "advice.detachedHead=false", "checkout", "--quiet", commit], tree)
        before = changes(tree, packages)
    now = changes(top, packages)

    lines = {name: moved(old, now.get(name, [])) for name, old in before.items() if old != now.get(name)}
    count, lost = 0, []

    def row(m):
        nonlocal count
        name, number = m.group(1), int(m.group(2))
        if name in before and name not in lines:
            return m.group(0)
        to = lines.get(name, {}).get(number)
        if to is None:
            lost.append("%s#%d" % (name, number))
            return m.group(0)
        count += to != number
        return "| `%s#%d` |" % (name, to)

    changed = text[:at] + ROW.sub(row, text[at:])
    for name in lost:
        print(name + ": its line is another one now, or is gone: look at it again")
    if check:
        print("%d numbers to change" % count)
    else:
        if changed != text:
            with open(os.path.join(top, TABLE), "w", encoding="utf-8") as f:
                f.write(changed)
        print("%d numbers changed" % count)
    sys.exit(1 if lost or (check and count) else 0)


if __name__ == "__main__":
    main()
