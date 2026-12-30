#!/usr/bin/env python3
"""Development-only cache for the C backend's generated translation units."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile


def maps_workdir(flag):
    # On macOS a temporary directory under /var may have a physical path
    # under /private/var. The driver passes the name it used to create it.
    prefix = "-ffile-prefix-map="
    if not flag.startswith(prefix) or not flag.endswith("=."):
        return False
    path = flag[len(prefix):-2]
    return os.path.isabs(path) and os.path.realpath(path) == os.getcwd()


def cache_object(cc, flags, src, dest, cache):
    # Preprocess on every lookup so even system headers, macro expansions and
    # compiler builtins participate. Compile the original file on a miss.
    pre = subprocess.run([cc, *flags, "-E", src], stdout=subprocess.PIPE,
                         stderr=subprocess.PIPE)
    if pre.returncode or pre.stderr:
        return False
    mapped = ["-ffile-prefix-map=.=." if maps_workdir(arg) else arg for arg in flags]
    key = hashlib.sha256(json.dumps([cc, mapped, src]).encode())
    key.update(Path(src).read_bytes())
    key.update(pre.stdout)
    item = cache / key.hexdigest()
    try:
        payload = item.read_bytes()
        if hashlib.sha256(payload[32:]).digest() == payload[:32]:
            dest.write_bytes(payload[32:])
            return True
    except FileNotFoundError:
        pass
    made = subprocess.run([cc, *flags, "-c", src, "-o", dest], capture_output=True)
    if made.returncode or made.stdout or made.stderr:
        return False
    obj = dest.read_bytes()
    with tempfile.NamedTemporaryFile(dir=cache, delete=False) as tmp:
        tmp.write(hashlib.sha256(obj).digest() + obj)
    os.replace(tmp.name, item)
    return True


def main():
    cc = shutil.which(Path(sys.argv[0]).name)
    args = sys.argv[1:]
    # Only ordinary single-source driver jobs. Always link again. Leave
    # checked builds (no prefix map), stack reports and instrumentation alone.
    if args[-4:-2] == ["-c", "-o"]:
        flags, dest, src = args[:-4], Path(args[-2]), args[-1]
        excluded = ("-fstack-usage", "-fsanitize", "-flto", "-fprofile", "-fcoverage", "-gsplit-dwarf")
        if (src.startswith(("./main/", "./std/", "./deps/", "./support/"))
                and not src.startswith("./support/adapters/") and src.endswith(".c")
                and all(f.startswith("-") and not f.startswith(excluded) for f in flags)
                and any(maps_workdir(f) for f in flags)):
            cache = Path(os.environ["VAREMARA_TEST_OBJECTS"])
            if cache_object(cc, flags, src, dest, cache):
                return 0
    os.execv(cc, [cc, *args])


if __name__ == "__main__":
    sys.exit(main())
