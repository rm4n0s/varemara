package cgen

import (
	"fmt"
	"slices"
	"strings"
)

// CheckedHead is the text that every C file of the checked mode starts with
// (SPEC §22.4): the headers, and all helper functions, whatever the program
// calls. It is the last part of docs/qualification/SHAPES-c.md.
func CheckedHead() string {
	var b strings.Builder
	b.WriteString(`/*
 * Written by the Varemara compiler with -checked. Do not edit.
 *
 * C11 that keeps the rules SC-1 to SC-12 of the Varemara specification
 * (section 22.11), in the shapes of SHAPES-c.md. A line that does not keep a
 * rule ends with the number of the reason in EXCEPTIONS.md. So do the flags
 * that say what C11 leaves open or to the compiler:
 */
`)
	b.WriteString(flagLines(append(slices.Clone(strictFlags), checkedFlags...)))
	b.WriteString("#include <stdbool.h>\n#include <stddef.h>\n#include <stdint.h>\n#include <stdatomic.h>\n")
	b.WriteString("\n/* An atomic object is like any other of its type. */\n")
	for _, name := range []string{"int8_t", "int16_t", "int32_t", "int64_t", "uint8_t", "uint16_t", "uint32_t", "uint64_t", "void *"} {
		b.WriteString(atomicLayout(name))
	}
	b.WriteString(helperText(checkedHelpers()))
	return b.String()
}

// checkedFlags are the flags of the checked mode besides those of strict C, with
// their entries in EXCEPTIONS.md: the file has what nothing uses, and does what
// the lowered form says also where that is nothing ("x = x").
var checkedFlags = []strictFlag{{"-Wno-unused -Wno-unused-parameter -Wno-self-assign", 20}}

// CheckedWarnings returns the flags that turn off the warnings of checkedFlags.
func CheckedWarnings() []string { return strings.Fields(checkedFlags[0].flag) }

// checkedNames are the names of the helper functions of the checked mode.
var checkedNames = func() []string {
	var names []string
	for _, f := range checkedHelpers() {
		names = append(names, f.name)
	}
	return names
}()

// checkedHelpers returns the helper functions of the checked mode: those of
// strict C, and one for each operation on numbers that strict C writes with an
// operator of C.
func checkedHelpers() []strictFunction {
	list := strictHelpers()
	add := func(note, name, result, params, value string) {
		list = append(list, strictFunction{name: name, note: note,
			text: fmt.Sprintf("static inline %s %s(%s) {\n    return %s;\n}\n", result, name, params, value)})
	}
	widths := []int{8, 16, 32, 64}
	const wrap = "Arithmetic on numbers without a sign, with 32 bits when they have fewer."
	for _, op := range []struct{ name, sign string }{{"add", "+"}, {"sub", "-"}, {"mul", "*"}, {"div", "/"}, {"rem", "%"}} {
		for _, n := range widths {
			u, w := intName(false, n), workName(n)
			x, y := castTo(w, u, "x"), castTo(w, u, "y")
			add(wrap, fmt.Sprintf("vr_%s_u%d", op.name, n), u, u+" x, "+u+" y", castTo(u, w, inParentheses(u != w, x+" "+op.sign+" "+y)))
		}
	}
	for _, n := range widths {
		u, w := intName(false, n), workName(n)
		add("", fmt.Sprintf("vr_neg_u%d", n), u, u+" x", castTo(u, w, inParentheses(u != w, "("+w+")0 - "+castTo(w, u, "x"))))
	}
	const bits = "Operations on the bits of a number."
	for _, op := range []struct{ name, body string }{{"and", "x & y"}, {"or", "x | y"}, {"xor", "x ^ y"}, {"andnot", "x & ~y"}, {"compl", "~x"}} {
		for _, signed := range []bool{true, false} {
			for _, n := range widths {
				t, kind := intName(signed, n), "u"
				if signed {
					kind = "s"
				}
				params := t + " x, " + t + " y"
				if op.name == "compl" {
					params = t + " x"
				}
				value := op.body
				if n < 32 {
					if signed {
						value = strings.Replace(value, "& ~y", "& ("+t+")~y", 1) // "~y" is an int
					} else {
						value = strings.NewReplacer("x", "(uint32_t)x", "y", "(uint32_t)y").Replace(value)
					}
					value = "(" + t + ")(" + value + ")"
				}
				add(bits, fmt.Sprintf("vr_%s_%s%d", op.name, kind, n), t, params, value)
			}
		}
	}
	for _, op := range []struct{ name, body string }{{"and", "x && y"}, {"or", "x || y"}, {"xor", "x != y"}, {"eq", "x == y"}, {"ne", "x != y"}} {
		add("Truth values.", "vr_"+op.name+"_bool", "bool", "bool x, bool y", op.body)
	}
	add("", "vr_not_bool", "bool", "bool x", "!x")
	for _, t := range []struct{ kind, name string }{{"f32", "float"}, {"f64", "double"}} {
		for _, op := range []struct{ name, sign string }{{"add", "+"}, {"sub", "-"}, {"mul", "*"}, {"div", "/"}} {
			add("Arithmetic on floats, each operation rounded by itself.", "vr_"+op.name+"_"+t.kind, t.name, t.name+" x, "+t.name+" y", "x "+op.sign+" y")
		}
		add("", "vr_neg_"+t.kind, t.name, t.name+" x", "-x")
	}
	compared := []struct{ kind, name string }{{"f32", "float"}, {"f64", "double"}, {"ptr", "uintptr_t"}}
	for _, n := range widths {
		compared = append(compared, struct{ kind, name string }{fmt.Sprintf("s%d", n), intName(true, n)}, struct{ kind, name string }{fmt.Sprintf("u%d", n), intName(false, n)})
	}
	for _, t := range compared {
		for _, op := range []struct{ name, sign string }{{"eq", "=="}, {"ne", "!="}, {"lt", "<"}, {"le", "<="}, {"gt", ">"}, {"ge", ">="}} {
			add("Comparisons. An address is compared as a number.", "vr_"+op.name+"_"+t.kind, "bool", t.name+" x, "+t.name+" y", "x "+op.sign+" y")
		}
	}
	return list
}

func inParentheses(needed bool, x string) string {
	if needed {
		return "(" + x + ")"
	}
	return x
}
