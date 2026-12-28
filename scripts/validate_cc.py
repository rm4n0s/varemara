#!/usr/bin/env python3
"""Development-only cache for the C backend's host executable link line."""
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
    # Leave flag probes, assembly, user C, compile-only and unusual links alone.
    if "-o" in args and "-c" not in args and "./program.c" in args:
        idx = args.index("-o")
        flags, inputs = args[:idx], args[idx+2:]
        generated = {"./program.c", "./threads.c", "./crypto.c"}
        if (all(x in generated or x.endswith(".o") or x.startswith(("-l", "-L"))
                for x in inputs) and all(f.startswith("-") for f in flags)
                and any(maps_workdir(f) for f in flags)):
            cache = Path(os.environ["VAREMARA_TEST_OBJECTS"])
            with tempfile.TemporaryDirectory(dir=".") as tmp:
                for i, src in enumerate(inputs):
                    if src in generated:
                        obj = Path(tmp) / (str(i) + ".o")
                        if not cache_object(cc, flags, src, obj, cache):
                            break
                        inputs[i] = str(obj)
                else:
                    # Always link and run again, including sanitizer runtimes.
                    return subprocess.call([cc, *args[:idx+2], *inputs])
    os.execv(cc, [cc, *args])


if __name__ == "__main__":
    sys.exit(main())
