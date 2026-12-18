#!/usr/bin/env python3
"""Writes golden.prof and heap.prof, the files that main_test.vare reads (steps
43.4 and 43.5).

The file is a profile in the format of the tool pprof (profile.proto, packed
with gzip) that is written here, with the few lines of an encoder of
protocol buffers below, and not by the library of Varemara that it tests: the
two are written apart, so that the test of the tool is not a test of the
library against itself. "go tool pprof -top golden.prof" reads it, and gives the
numbers of want.txt. The time is 10 ms for a sample, so 442 samples are 4.42 s.

heap.prof is a memory profile with the sample types that Go's WriteHeapProfile
has (alloc_objects, alloc_space, inuse_objects, inuse_space): the table counts
the last, the bytes that are held, and the numbers of want-heap.txt are those of
"go tool pprof -top -unit=B heap.prof".

    python3 gen_golden.py
"""
import gzip


def varint(x):
    out = bytearray()
    while x >= 128:
        out.append((x & 0x7F) | 0x80)
        x >>= 7
    out.append(x)
    return bytes(out)


def field(num, wire, payload):
    return varint(num << 3 | wire) + payload


def number(num, x):
    return field(num, 0, varint(x))


def message(num, body):
    return field(num, 2, varint(len(body)) + body)


def packed(num, xs):
    return message(num, b"".join(varint(x) for x in xs))


strings = [""]


def s(text):
    if text not in strings:
        strings.append(text)
    return strings.index(text)


# name, file, line, address
funcs = [
    ("bytes.IndexByte", "bytes/bytes.vare", 122, 0x401100),
    ("parse.Reader.next", "parse/reader.vare", 40, 0x401200),
    ("parse.Parse", "parse/parse.vare", 12, 0x401300),
    ("runtime.memmove", "runtime/mem.vare", 8, 0x401400),
    ("main.main", "main.vare", 5, 0x401500),
    ("io.ReadAll", "io/io.vare", 77, 0x401600),
]

# the stacks, the innermost first (indexes of funcs, or an address), and their samples
stacks = [
    ([0, 1, 2, 4], 182),
    ([1, 2, 4], 95),
    ([2, 4], 90),
    ([3, 5, 4], 50),
    ([4], 17),
    ([0x401f00, 2, 4], 3),
    ([5, 4], 5),
]

out = bytearray()
# sample types: samples/count and cpu/nanoseconds
out += message(1, number(1, s("samples")) + number(2, s("count")))
out += message(1, number(1, s("cpu")) + number(2, s("nanoseconds")))

# locations: one for each function (id = index + 1), and one with no function
loc_of = {}
locations = bytearray()
for i, (name, file, line, addr) in enumerate(funcs):
    loc_of[i] = i + 1
    locations += message(4, number(1, i + 1) + number(2, 1) + number(3, addr) + message(4, number(1, i + 1) + number(2, line)))
loc_of[0x401F00] = len(funcs) + 1
locations += message(4, number(1, len(funcs) + 1) + number(2, 1) + number(3, 0x401F00))

# the samples: the locations are packed in some, one by one in the others
samples = bytearray()
for k, (stack, count) in enumerate(stacks):
    ids = [loc_of[x] for x in stack]
    body = bytearray()
    if k % 2 == 0:
        body += packed(1, ids)
    else:
        for i in ids:
            body += number(1, i)
    body += packed(2, [count, count * 10000000])
    samples += message(2, bytes(body))
out += samples

out += message(3, number(1, 1) + number(2, 0x401000) + number(3, 0x402000) + number(7, 1))
out += locations
for i, (name, file, line, addr) in enumerate(funcs):
    out += message(5, number(1, i + 1) + number(2, s(name)) + number(3, s(name)) + number(4, s(file)) + number(5, line))
out += number(9, 1700000000000000000) + number(10, 4420000000)
out += message(11, number(1, s("cpu")) + number(2, s("nanoseconds"))) + number(12, 10000000)
for text in strings:
    out += field(6, 2, varint(len(text.encode())) + text.encode())

with open("golden.prof", "wb") as f:
    f.write(gzip.compress(bytes(out), mtime=0))


# ---- heap.prof: the memory that is held, as Go writes it ----
strings[:] = [""]
hfuncs = [
    ("parse.Reader.next", "parse/reader.vare", 40, 0x401200),
    ("parse.Parse", "parse/parse.vare", 12, 0x401300),
    ("main.main", "main.vare", 5, 0x401500),
    ("bytes.Buffer.grow", "bytes/buffer.vare", 98, 0x401700),
]
# the stacks, the innermost first, and (inuse objects, inuse bytes)
hstacks = [
    ([0, 1, 2], 3, 1500000),
    ([1, 2], 2, 2048),
    ([2], 1, 300),
    ([3, 1, 2], 5, 3 << 20),
    ([0x401f00, 2], 1, 0),
]
out = bytearray()
for kind, unit in (("alloc_objects", "count"), ("alloc_space", "bytes"), ("inuse_objects", "count"), ("inuse_space", "bytes")):
    out += message(1, number(1, s(kind)) + number(2, s(unit)))
loc_of = {}
locations = bytearray()
for i, (name, file, line, addr) in enumerate(hfuncs):
    loc_of[i] = i + 1
    locations += message(4, number(1, i + 1) + number(2, 1) + number(3, addr) + message(4, number(1, i + 1) + number(2, line)))
loc_of[0x401F00] = len(hfuncs) + 1
locations += message(4, number(1, len(hfuncs) + 1) + number(2, 1) + number(3, 0x401F00))
for k, (stack, objects, size) in enumerate(hstacks):
    ids = [loc_of[x] for x in stack]
    # the allocations of all time are ten times what is held now
    out += message(2, packed(1, ids) + packed(2, [objects * 10, size * 10, objects, size]))
out += message(3, number(1, 1) + number(2, 0x401000) + number(3, 0x402000) + number(7, 1))
out += locations
for i, (name, file, line, addr) in enumerate(hfuncs):
    out += message(5, number(1, i + 1) + number(2, s(name)) + number(3, s(name)) + number(4, s(file)) + number(5, line))
out += number(9, 1700000000000000000)
out += message(11, number(1, s("space")) + number(2, s("bytes"))) + number(12, 524288)
for text in strings:
    out += field(6, 2, varint(len(text.encode())) + text.encode())

with open("heap.prof", "wb") as f:
    f.write(gzip.compress(bytes(out), mtime=0))
