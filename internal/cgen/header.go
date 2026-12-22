package cgen

import (
	"fmt"
	"strings"
)

// A Prototype is a function of a library as its header declares it (SPEC §23.3).
type Prototype struct {
	Name   string // the name in C
	Result string // the C type of the result, with "*" for a pointer; "" for none
	Params []Param
}

// A Param is a parameter of a Prototype.
type Param struct {
	Type string // the C type: "int32_t", "void *"
	Name string // its name in the source; "" or "_" for none
}

// Header returns the header of C of a library that was built from the package
// with the import path from: a prototype for each function, in the order
// given, and before them the flags that a program needs to link the library
// besides its name, when there are some.
func Header(from string, funcs []Prototype, link []string) string {
	var b strings.Builder
	// A comment of C ends with the first "*/", whatever the directory is called.
	fmt.Fprintf(&b, "/* Written by the Varemara compiler from %s. Do not edit. */\n", strings.ReplaceAll(from, "*/", "*\\/"))
	if len(link) > 0 {
		fmt.Fprintf(&b, "/* Link with: %s */\n", strings.Join(link, " "))
	}
	b.WriteString("#include <stdint.h>\n")
	for _, f := range funcs {
		b.WriteString(f.declaration() + ";\n")
	}
	return b.String()
}

// declaration returns the prototype without its ";". A parameter keeps the name
// that it has in the source, but for one that C does not take: a keyword gets
// "_" behind it, and a name with a letter outside of ASCII is left out.
func (f Prototype) declaration() string {
	names := newNames()
	params := make([]string, len(f.Params))
	for i, p := range f.Params {
		name := p.Name
		if name == "_" || strings.ContainsFunc(name, func(r rune) bool { return r >= 0x80 }) {
			name = ""
		}
		if name != "" {
			name = names.add(name)
		}
		params[i] = declare(p.Type, name)
	}
	list := strings.Join(params, ", ")
	if list == "" {
		list = "void" // "()" of C11 says nothing about the parameters
	}
	result := f.Result
	if result == "" {
		result = "void"
	}
	return declare(result, f.Name) + "(" + list + ")"
}

// declare writes the name behind its type, with no space after a "*".
func declare(typ, name string) string {
	if name == "" || strings.HasSuffix(typ, "*") {
		return typ + name
	}
	return typ + " " + name
}
