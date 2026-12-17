"""Printers of gdb for the values of a Varemara program (SPEC §25.5, §21).

A program that was built with debug information (`varemara build`, without
-no-debug) has its types described as the structs that SPEC §21 gives them: a
string is {data, len}, a slice {data, len, cap}, a dynamic array {data, len,
cap, alloc}, a map one pointer to its header, an interface {tab, data} and an
error one pointer to a record. Without a printer gdb shows those as they are;
with this file, loaded by

    (gdb) source scripts/gdb/varemara.py

it shows a string as its text, a slice and a dynamic array as their elements
with the length, a map as its entries, an interface as the type of the value
that it holds, and an error as its tag and its message.

The file reads memory only through the types of the debug information, and
knows no layout that SPEC §21 does not give.
"""

import gdb
import gdb.printing


def _word(value):
    """Returns a value of any integer type or pointer as a Python int."""
    return int(value.cast(gdb.lookup_type("unsigned long")))


def _text(string, limit=200):
    """Returns the text of a Varemara string value, as gdb shows a string."""
    data, length = string["data"], int(string["len"])
    if length == 0:
        return '""'
    shown = min(length, limit)
    raw = gdb.selected_inferior().read_memory(_word(data), shown).tobytes()
    text = raw.decode("utf-8", errors="replace")
    out = ['"']
    for ch in text:
        if ch in '"\\':
            out.append("\\" + ch)
        elif ch == "\n":
            out.append("\\n")
        elif ch == "\t":
            out.append("\\t")
        elif ch < " " or ch == "\x7f":
            out.append("\\x%02x" % ord(ch))
        else:
            out.append(ch)
    out.append('"')
    if shown < length:
        out.append("...")
    return "".join(out)


class StringPrinter:
    """A string: its text."""

    def __init__(self, val):
        self.val = val

    def to_string(self):
        return _text(self.val)


class SequencePrinter:
    """A slice and a dynamic array: the length, the capacity and the elements."""

    def __init__(self, val):
        self.val = val

    def to_string(self):
        return "len %d, cap %d" % (int(self.val["len"]), int(self.val["cap"]))

    def display_hint(self):
        return "array"

    def children(self):
        data, length = self.val["data"], int(self.val["len"])
        for i in range(length):
            yield "[%d]" % i, (data + i).dereference()


class MapPrinter:
    """A map: its entries, in the order in which their keys were added."""

    DELETED = 1 << 63

    def __init__(self, val):
        self.val = val

    def _header(self):
        pointer = self.val["m"]
        if _word(pointer) == 0:
            return None
        return pointer.dereference()

    def to_string(self):
        header = self._header()
        if header is None:
            return "nil"
        return "len %d" % int(header["live"])

    def display_hint(self):
        return "map"

    def children(self):
        header = self._header()
        if header is None:
            return
        first = header["entries"]
        n = 0
        for i in range(int(header["used"])):
            entry = (first + i).dereference()
            if int(entry["seq"]) & self.DELETED:
                continue
            yield "[%d]" % n, entry["key"]
            yield "[%d]" % n, entry["value"]
            n += 1


class InterfacePrinter:
    """An interface value: nil, or the type that it holds and its data."""

    def __init__(self, val):
        self.val = val

    def _type_name(self):
        tab = self.val["tab"]
        if _word(tab) == 0:
            return None
        typ = tab.dereference()["Typ"].dereference()
        return _text(typ["Name"]).strip('"')

    def to_string(self):
        name = self._type_name()
        if name is None:
            return "nil"
        data = self.val["data"]
        try:
            # gdb names a struct with a dot in its name only as "struct name".
            held = gdb.lookup_type("struct " + name)
            return "(%s) %s" % (name, data.cast(held.pointer()).dereference())
        except gdb.error:
            pass
        return "(%s) %s" % (name, data)


class ErrorPrinter:
    """An error: nil, or its tag and its message."""

    def __init__(self, val):
        self.val = val

    def to_string(self):
        word = _word(self.val["rec"])
        if word == 0:
            return "nil"
        record_type = self.val["rec"].type.target()
        site_type = record_type["Site"].type
        if word & 1:
            # The reduced error: the address of the Site, with its lowest bit
            # set (SPEC §9.4).
            site = gdb.Value(word & ~1).cast(site_type)
        else:
            site = self.val["rec"].dereference()["Site"]
        site = site.dereference()
        tag = site["Tag"].dereference()
        name = _text(tag["Name"]).strip('"')
        func = _text(tag["Func"]).strip('"')
        if func:
            name = func + "." + name
        return "%s: %s" % (name, _text(site["Message"]))


def _lookup(val):
    """Finds the printer for the value, by the type that the debug information
    gives it (SPEC §21)."""
    typ = val.type.strip_typedefs()
    if typ.code != gdb.TYPE_CODE_STRUCT:
        return None
    name = typ.name or ""
    members = [f.name for f in typ.fields()]
    if name == "string":
        return StringPrinter(val)
    if name == "error":
        return ErrorPrinter(val)
    if name.startswith("[dynamic]") or name.startswith("[]"):
        return SequencePrinter(val)
    if name.startswith("map[") and not name.endswith((".header", ".entry")):
        return MapPrinter(val)
    if members == ["tab", "data"]:
        return InterfacePrinter(val)
    return None


def register(objfile=None):
    """Adds the printers to gdb, or to the objfile."""
    target = objfile if objfile is not None else gdb
    target.pretty_printers.append(_lookup)


register()
