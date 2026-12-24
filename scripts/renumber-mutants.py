#!/usr/bin/env python3
"""renumber-mutants.py: the numbers of the reviewed mutants after a change.

  python3 scripts/renumber-mutants.py [--check] [<commit>]

docs/qualification/MUTATION.md names a change that is taken out of the count by its
number among those of its file, so an edit above it moves it, and cmd/mutants refuses the
table. The script lists the changes of the files of the table at the commit where a number
was right (cmd/mutants -list, in a clone) and here, lines them up, and writes the new
number. That is for each row the commit that wrote it (git blame), so it is right after a
merge too, where the rows of the two sides have the numbers of two trees, before the merge
is committed as well as after. A row that is not committed has the number of the tree as it
is. With <commit> all the numbers are those of that commit. Two changes are the same one
when both the change and its line of code are, in the same order among their neighbours.

A reviewed change whose line is another one now, or is gone, is printed and stays as it
is: a person looks at its reason again. Rows that say the same but for the number are looked
at together: the new number of one may be the old one of the next, and git blame then takes
the new row for the old one, before a commit and in one of a merge. The exit code is then 1, as with --check when a
number would change, for which nothing is written; and 2 when the changes cannot be listed.
"""
import concurrent.futures
import difflib
import os
import re
import subprocess
import sys
import tempfile

TABLE = "docs/qualification/MUTATION.md"
HEAD = "\n## Taken out of the count\n"
ROW = re.compile(r"^\| `([^`#]+)#(\d+)` \|(?= `(.*?)` \|)?", re.M)
BLAME = re.compile(r"^([0-9a-f]{40,64}) \d+ (\d+)")
ENTRY = re.compile(r"^(\S+)#(\d+):\d+: (.*)$")
TOGETHER = 4  # how many commits are listed at once: each builds and runs cmd/mutants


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


def changes_at(top, commit, packages, tree):
    """The changes of each file at a commit, listed in a clone in the directory tree that has
    only cmd/mutants, the packages and the files above them, not the whole repository."""
    output(["git", "clone", "--quiet", "--shared", "--no-checkout", top, tree], top)
    output(["git", "sparse-checkout", "set", "--cone", "cmd/mutants"] + packages, tree)
    output(["git", "-c", "advice.detachedHead=false", "checkout", "--quiet", commit], tree)
    return changes(tree, packages)


def moved(old, new):
    """The new number of each old one that is still there."""
    numbers = {}
    for a, b, size in difflib.SequenceMatcher(None, old, new, autojunk=False).get_matching_blocks():
        for i in range(size):
            numbers[a + i + 1] = b + i + 1
    return numbers


def writers(top):
    """The commit that wrote each line of the table, by its number; None for one that is not committed."""
    commits = {}
    for line in output(["git", "blame", "--line-porcelain", "--", TABLE], top).splitlines():
        m = BLAME.match(line)
        if m:
            commits[int(m.group(2))] = m.group(1) if m.group(1).strip("0") else None
    return commits


def groups(text, at):
    """The numbers of the rows of a table that say the same but for them, in their order."""
    found = {}
    for m in ROW.finditer(text, at):
        end = text.find("\n", m.end())
        found.setdefault((m.group(1), text[m.end():end if end >= 0 else len(text)]), []).append(int(m.group(2)))
    return found


def together(top, text, at, sources, lines):
    """The new numbers of the rows that say the same as another one, by the row and its number."""
    numbers, tables = {}, {}
    for key, here in groups(text, at).items():
        commits = {source for number in here for source in sources[key + (number,)]} - {None}
        for commit in commits if len(here) > 1 else ():
            if commit not in tables:
                old = output(["git", "show", commit + ":" + TABLE], top)
                tables[commit] = groups(old, max(old.find(HEAD), 0))
            to = [lines[commit].get(key[0], {}).get(number) for number in tables[commit].get(key, [])]
            # Of several commits, as in a merge, one can only say that all of them are right.
            if len(to) == len(here) and None not in to and (len(commits) == 1 or to == here):
                numbers.update({key + (number,): new for number, new in zip(here, to)})
    return numbers


def main():
    args = sys.argv[1:]
    check = args[:1] == ["--check"]
    if check:
        args = args[1:]
    if len(args) > 1 or (args and args[0].startswith("-")):
        print("usage: python3 scripts/renumber-mutants.py [--check] [<commit>]", file=sys.stderr)
        sys.exit(2)
    top = output(["git", "rev-parse", "--show-toplevel"], None).strip()
    commit = output(["git", "rev-parse", "--verify", args[0] + "^{commit}"], top).strip() if args else None
    with open(os.path.join(top, TABLE), encoding="utf-8") as f:
        text = f.read()
    at = text.find(HEAD)
    if at < 0:
        fail(TABLE + " has no table of the reviewed mutants")
    written = {} if commit else writers(top)

    def source(m):
        """The commit at which the number of a row was right, None for the tree as it is."""
        return commit or written.get(text.count("\n", 0, m.start()) + 1)

    def name_of(m):
        """What tells a row: its file, what it says behind the number, and the number."""
        end = text.find("\n", m.end())
        return m.group(1), text[m.end():end if end >= 0 else len(text)], int(m.group(2))

    packages = {}  # of each commit
    for m in ROW.finditer(text, at):
        packages.setdefault(source(m), set()).add(os.path.dirname(m.group(1)))
    if not packages:
        fail(TABLE + " has no reviewed mutant")
    with tempfile.TemporaryDirectory() as work, concurrent.futures.ThreadPoolExecutor(TOGETHER) as pool:
        here = pool.submit(changes, top, sorted(set().union(*packages.values())))
        before = {at_commit: pool.submit(changes_at, top, at_commit, sorted(names), os.path.join(work, at_commit))
                  for at_commit, names in packages.items() if at_commit is not None}
        now = here.result()
        lines = {None: {name: moved(new, new) for name, new in now.items()}}
        for at_commit, listed in before.items():
            lines[at_commit] = {name: moved(old, now.get(name, [])) for name, old in listed.result().items()}

    sources = {}
    for m in ROW.finditer(text, at):
        sources.setdefault(name_of(m), []).append(source(m))
    same = {} if commit else together(top, text, at, sources, lines)
    count, lost = 0, []

    def row(m):
        nonlocal count
        name, number = m.group(1), int(m.group(2))
        to = same.get(name_of(m)) or lines[source(m)].get(name, {}).get(number)
        # A number that was not right at its commit either is no change of the row's kind.
        if to is None or not now[name][to - 1].startswith((m.group(3) or "").replace("\\|", "|")):
            lost.append("%s#%d" % (name, number))
            return m.group(0)
        count += to != number
        return "| `%s#%d` |" % (name, to)

    last, parts = at, [text[:at]]
    for m in ROW.finditer(text, at):  # not sub, whose places would begin at the table
        parts += [text[last:m.start()], row(m)]
        last = m.end()
    changed = "".join(parts) + text[last:]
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
