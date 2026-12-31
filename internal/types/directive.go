package types

import (
	"strconv"
	"strings"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/source"
)

// directive returns the directive with the name given among those above
// a declaration, or nil.
func directive(list []*ast.Directive, name string) *ast.Directive {
	for _, d := range list {
		if d.Name == name {
			return d
		}
	}
	return nil
}

// externDecl checks the declaration of obj, a function with the directive
// dir, "//vare:extern [name]": a function of C or of an assembly file
// (SPEC §14.1). It has no body.
func (check *Checker) externDecl(obj *Func, fdecl *ast.FuncDecl, sig *Signature, dir *ast.Directive) {
	obj.extern = check.cName(obj, fdecl, dir)
	if fdecl.Recv != nil {
		check.errorf(fdecl.Name.Pos(), "the method %s cannot have //vare:extern: a function of C is no method", obj.name)
	}
	if fdecl.Body != nil {
		check.errorf(fdecl.Name.Pos(), "the function %s has //vare:extern and a body: a function of C or of assembly is written there, not here", obj.name)
	}
	if sig.cant {
		check.errorf(fdecl.Name.Pos(), "the //vare:extern function %s cannot fail: the function that calls it turns what C reports into fail (SPEC §14.1)", obj.name)
	}
	if sig.variadic {
		check.errorf(fdecl.Name.Pos(), "the //vare:extern function %s has a ... parameter, which is a slice here: declare the arguments that a call gives, and //vare:variadic <n> (SPEC §14.1)", obj.name)
	}
	check.cSignature(obj, fdecl, sig, "extern")
	check.variadicDecl(obj, fdecl, sig)
}

// variadicDecl checks "//vare:variadic <n>" above the declaration of obj, a
// function of C (SPEC §14.1): the "..." of the C function begins behind its
// first n parameters. C has a parameter before every "...", and passes no
// number behind it that is smaller than an int, and no float: it makes an int
// or a double of them, so the declaration has the type that C passes.
func (check *Checker) variadicDecl(obj *Func, fdecl *ast.FuncDecl, sig *Signature) {
	dir := directive(fdecl.Directives, "variadic")
	if dir == nil {
		return
	}
	at := fdecl.Name.Pos()
	for _, d := range fdecl.Directives {
		if d.Name == "variadic" && d != dir {
			check.errorf(at, "the function %s has //vare:variadic twice", obj.name)
			break
		}
	}
	if sig.params.Len() == 0 {
		check.errorf(at, "the function %s has //vare:variadic and no parameter: a function of C has one before its ...", obj.name)
		return
	}
	n, ok := smallNumber(dir.Args)
	if !ok || n < 1 || n > sig.params.Len() {
		check.errorf(at, "//vare:variadic takes the number of the parameters before the ... of the C function, 1 to %d here (found %q)", sig.params.Len(), dir.Args)
		return
	}
	obj.variadic = n
	if sig.variadic {
		return // reported by externDecl
	}
	for _, v := range sig.params.vars[n:] {
		b, isBasic := v.typ.Underlying().(*Basic)
		if !isBasic {
			continue
		}
		switch b.kind {
		case Int8, Int16, Uint8, Uint16:
			check.errorf(v.pos, "a parameter behind the ... of the C function %s has the type %s: C passes an int there, so declare it as int32", obj.name, v.typ)
		case Float32:
			check.errorf(v.pos, "a parameter behind the ... of the C function %s has the type %s: C passes a double there, so declare it as float64", obj.name, v.typ)
		}
	}
}

// sameVariadic reports the functions of the package that are declared with the
// name of one function of C and differ about its "..." (SPEC §14.1): it begins
// at one place in C, so one of the two would be called wrongly where a system
// passes what is behind it elsewhere. In a package with //vare:include the
// header says where it is, and a declaration may say nothing.
func (check *Checker) sameVariadic() {
	said := make(map[string]*Func) // by the name in C, the first declaration that says where the "..." is
	for _, obj := range check.objList {
		if f, ok := obj.(*Func); ok && f.variadic > 0 && said[f.extern] == nil {
			said[f.extern] = f
		}
	}
	for _, obj := range check.objList {
		f, ok := obj.(*Func)
		if !ok || f.extern == "" {
			continue
		}
		first := said[f.extern]
		if first == nil || f.variadic == first.variadic {
			continue
		}
		if f.variadic > 0 {
			check.errorf(f.pos, "the C function %s has its ... behind %d of the parameters of %s, and behind %d of those of %s: it begins at one place", f.extern, first.variadic, first.name, f.variadic, f.name)
		} else if len(check.pkg.includes) == 0 && directive(check.objMap[obj].directives, "variadic") == nil {
			check.errorf(f.pos, "the function %s needs //vare:variadic %d: %s says so of the C function %s", f.name, first.variadic, first.name, f.extern)
		}
	}
}

// smallNumber reads a whole number of at most three digits, and reports
// whether s is one, written without a sign and without a zero in front.
func smallNumber(s string) (int, bool) {
	if s == "" || len(s) > 3 || s[0] == '0' && len(s) > 1 {
		return 0, false
	}
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		n = n*10 + int(s[i]-'0')
	}
	return n, true
}

// importedDecl checks the declaration of obj, a function with the directive
// dir, "//vare:import <module> <name>": a function that the host gives a module
// of WebAssembly, or one of a library of Windows (SPEC §14.6). It has the rules
// of a function of C, and is for those targets alone.
func (check *Checker) importedDecl(obj *Func, fdecl *ast.FuncDecl, sig *Signature, dir *ast.Directive) {
	at := fdecl.Name.Pos()
	obj.extern = obj.name // it is declared somewhere else, whatever is wrong with the line
	library := strings.HasPrefix(check.conf.Target, "windows/")
	if !library && !strings.HasPrefix(check.conf.Target, "wasip1/") && !strings.HasPrefix(check.conf.Target, "js/") {
		check.errorf(at, "the function %s has //vare:import, which is for a target of WebAssembly or of Windows: a function of C has //vare:extern (SPEC §14.6)", obj.name)
		return
	}
	switch words := strings.Fields(dir.Args); {
	case len(words) != 2:
		check.errorf(at, "//vare:import takes a module and the name of the function in it; found %d words", len(words))
	case library && !isLibraryName(words[0]):
		check.errorf(at, "//vare:import %s: a library of Windows has the name of its file, in small letters and with .dll, as in kernel32.dll", words[0])
	case !isCName(words[1]):
		check.errorf(at, "//vare:import %s %s: %s is not a name of C", words[0], words[1], words[1])
	default:
		obj.module, obj.extern = words[0], words[1]
	}
	if fdecl.Recv != nil {
		check.errorf(at, "the method %s cannot have //vare:import: a function of a module is no method", obj.name)
	}
	if fdecl.Body != nil {
		check.errorf(at, "the function %s has //vare:import and a body: a function of a module is written there, not here", obj.name)
	}
	if sig.cant {
		check.errorf(at, "the //vare:import function %s cannot fail: the function that calls it turns what the system reports into fail (SPEC §14.6)", obj.name)
	}
	if sig.variadic {
		check.errorf(at, "the //vare:import function %s has a ... parameter: a function of a module has a fixed number of them (SPEC §14.6)", obj.name)
	}
	check.cSignature(obj, fdecl, sig, "import")
}

// isLibraryName reports whether s is the name of the file of a library of
// Windows as //vare:import takes it: small letters, so that one library has one
// name.
func isLibraryName(s string) bool {
	base, ok := strings.CutSuffix(s, ".dll")
	for _, r := range base {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_', r == '-', r == '.':
		default:
			return false
		}
	}
	return ok && base != ""
}

// exportDecl checks the declaration of obj, a function with the directive
// dir, "//vare:export [name]": one that C, assembly or the start of a machine
// calls by that name (SPEC §13.2).
func (check *Checker) exportDecl(obj *Func, fdecl *ast.FuncDecl, sig *Signature, dir *ast.Directive) {
	obj.export = check.cName(obj, fdecl, dir)
	if obj.export == "main" {
		check.errorf(fdecl.Name.Pos(), "//vare:export %s: the function main of C is the start of the program, which the compiler writes", obj.export)
	}
	if fdecl.Recv != nil {
		check.errorf(fdecl.Name.Pos(), "the method %s cannot have //vare:export: C knows no methods", obj.name)
	}
	if sig.cant {
		check.errorf(fdecl.Name.Pos(), "the //vare:export function %s cannot have cant: whoever calls it knows nothing of errors, so it handles them (SPEC §13.2)", obj.name)
	}
	if sig.variadic {
		check.errorf(fdecl.Name.Pos(), "the //vare:export function %s has a ... parameter: C passes those in another way", obj.name)
	}
	check.cSignature(obj, fdecl, sig, "export")
}

// cName returns the name in C that the directive dir gives the function obj,
// or the function's own.
func (check *Checker) cName(obj *Func, fdecl *ast.FuncDecl, dir *ast.Directive) string {
	// The mistakes of the directive are reported at the name of the
	// function: the line of a directive is a comment as a whole.
	at := fdecl.Name.Pos()
	switch words := strings.Fields(dir.Args); {
	case len(words) > 1:
		check.errorf(at, "//vare:%s takes one name, the name of the function in C; found %d", dir.Name, len(words))
	case len(words) == 1 && !isCName(words[0]) && (dir.Name != "extern" || !isLinkName(words[0])):
		check.errorf(at, "//vare:%s %s: %s is not a name of C", dir.Name, words[0], words[0])
	case len(words) == 1:
		return words[0]
	case !isCName(obj.name):
		check.errorf(at, "//vare:%s needs the name of the function in C: %s is not a name of C", dir.Name, obj.name)
	}
	return obj.name
}

// cSignature checks what a function that C calls, or that is one of C, takes
// and returns: numbers and pointers alone (SPEC P23), since how C passes
// anything else differs from system to system.
func (check *Checker) cSignature(obj *Func, fdecl *ast.FuncDecl, sig *Signature, name string) {
	if len(sig.grows) > 0 {
		check.errorf(fdecl.Name.Pos(), "the //vare:%s function %s cannot grow an outcome", name, obj.name)
	}
	if sig.defaults > 0 {
		check.errorf(fdecl.Name.Pos(), "the //vare:%s function %s has a parameter with a default value", name, obj.name)
	}
	if sig.results.Len() > 1 {
		check.errorf(sig.results.vars[1].pos, "the //vare:%s function %s has %d results: a function of C returns one value", name, obj.name, sig.results.Len())
	}

	for i, list := range []*Tuple{sig.params, sig.results} {
		what := "parameter"
		if i == 1 {
			what = "result"
		}
		if list == nil {
			continue
		}
		for _, v := range list.vars {
			if sig.variadic && i == 0 && v == list.vars[len(list.vars)-1] {
				continue // reported by the caller
			}
			switch {
			case !isValid(v.typ) || isCValue(v.typ):
				// fine, or reported
			case isStruct(v.typ):
				check.errorf(v.pos, "a %s of the //vare:%s function %s has the struct type %s: a struct is given to C by a pointer to it (SPEC P23)", what, name, obj.name, v.typ)
			case isVectorOrMask(v.typ):
				check.errorf(v.pos, "a %s of the //vare:%s function %s has the vector type %s: a vector is given to C by a pointer to it (SPEC P23)", what, name, obj.name, v.typ)
			case isFunc(v.typ):
				check.errorf(v.pos, "a %s of the //vare:%s function %s has the type %s: C has no closures; a function with //vare:export is given to it as an unsafe.Pointer, unsafe.FuncAddr(f)", what, name, obj.name, v.typ)
			default:
				check.errorf(v.pos, "a %s of the //vare:%s function %s has the type %s: a function of C takes and returns only numbers and pointers (SPEC P23)", what, name, obj.name, v.typ)
			}
		}
	}
}

// notExported reports a use of the function obj at pos when it has
// //vare:export: it has the calling convention of C and starts with an empty
// context, so the program does not call it.
func (check *Checker) notExported(obj *Func, pos source.Pos) {
	if obj.export != "" && !check.takesAddr {
		check.errorf(pos, "%s has //vare:export: it is there for C and for assembly, and cannot be called or used as a value here (SPEC §13.2); move what it does into another function, and call that from both", obj.name)
	}
	if obj.handler {
		check.errorf(pos, "%s has //vare:panic: the runtime calls it, and the program neither calls it nor uses it as a value (SPEC §22.10)", obj.name)
	}
}

// funcAddr checks unsafe.FuncAddr(f): the address of the function f as an
// unsafe.Pointer, for C. f is a function with //vare:export, or one of C: any
// other function wants a context, which C does not pass.
func (check *Checker) funcAddr(x *operand, e *ast.CallExpr) {
	arg := unparenExpr(e.Args[0])
	check.takesAddr = true
	check.expr(x, arg)
	check.takesAddr = false
	if x.mode == invalid {
		return
	}
	var name *ast.Ident
	switch a := arg.(type) {
	case *ast.Ident:
		name = a
	case *ast.SelectorExpr:
		name = a.Sel
	}
	var fn *Func
	if name != nil {
		fn, _ = check.info.Uses[name].(*Func)
	}
	if fn == nil || fn.export == "" && fn.extern == "" {
		check.errorf(arg.Pos(), invalidArg+"%s for unsafe.FuncAddr: it takes the name of a function with //vare:export or //vare:extern", x)
		x.mode = invalid
		return
	}
	x.mode = value
	x.typ = Typ[UnsafePointer]
	x.val = nil
	x.expr = e
}

// callerDecl checks the declaration of obj, a function or a method with
// the directive dir, "//vare:caller" (SPEC §4.5): a function with a body
// of its own, which every call by its name tells where the call stands.
func (check *Checker) callerDecl(obj *Func, fdecl *ast.FuncDecl, dir *ast.Directive) {
	at := fdecl.Name.Pos()
	if strings.TrimSpace(dir.Args) != "" {
		check.errorf(at, "//vare:caller takes no argument (found %q)", dir.Args)
	}
	switch {
	case obj.extern != "":
		check.errorf(at, "the function %s has //vare:caller and no body: a function of C is not told where its call stands", obj.name)
	case obj.export != "":
		check.errorf(at, "the function %s has //vare:caller and //vare:export: C does not say where its call stands", obj.name)
	case fdecl.Body != nil:
		obj.caller = true
	}
}

// startupDecl checks the declaration of obj, a function with the directive dir,
// "//vare:startup" (SPEC §22.8): one that runs while the program starts.
func (check *Checker) startupDecl(obj *Func, fdecl *ast.FuncDecl, dir *ast.Directive) {
	at := fdecl.Name.Pos()
	if strings.TrimSpace(dir.Args) != "" {
		check.errorf(at, "//vare:startup takes no argument (found %q)", dir.Args)
	}
	switch {
	case fdecl.Recv != nil:
		check.errorf(at, "the method %s cannot have //vare:startup: a call through an interface does not show that it is one of the start (SPEC §22.8)", obj.name)
	case obj.name == "main" && obj.pkg.name == "main":
		check.errorf(at, "func main cannot have //vare:startup: the start of the program is what its first statements call (SPEC §22.8)")
	default:
		obj.startup = true
	}
}

// handlerDecl checks the declaration of obj, a function with the directive dir,
// "//vare:panic" (SPEC §22.10): the panic handler of the program, which the runtime
// calls. What its body does is checked on the whole program (internal/profile).
func (check *Checker) handlerDecl(obj *Func, fdecl *ast.FuncDecl, sig *Signature, dir *ast.Directive) {
	at := fdecl.Name.Pos()
	if strings.TrimSpace(dir.Args) != "" {
		check.errorf(at, "//vare:panic takes no argument (found %q)", dir.Args)
		return
	}
	switch {
	case obj.pkg.name != "main":
		check.errorf(at, "the function %s has //vare:panic and is not in the package main: the program says what a panic does, and not a package that it uses (SPEC §22.10)", obj.name)
		return
	case fdecl.Recv != nil || obj.name == "main" || obj.extern != "" || obj.export != "" || obj.startup || obj.caller:
		check.errorf(at, "%s cannot have //vare:panic: the panic handler is a function of its own that the runtime calls, no method, not main, and without another directive that says who calls it (SPEC §22.10)", obj.name)
		return
	case sig.params.Len() == 1 && isUnknown(sig.params.vars[0].typ):
		return // the mistake is said
	case sig.params.Len() != 1 || sig.variadic || !isPanicRecord(sig.params.vars[0].typ) || sig.results.Len() > 0 || sig.cant || len(sig.grows) > 0 || sig.defaults > 0:
		check.errorf(at, "the panic handler %s has the wrong type: it is func %s(p *runtime.Panic), without a result and without cant (SPEC §22.10)", obj.name, obj.name)
		return
	}
	obj.handler = true
	first := check.pkg.handler
	switch {
	case first == nil:
		check.pkg.handler = obj
		return
	case obj.pos < first.pos:
		check.pkg.handler = obj
		obj, first = first, obj
	}
	check.errorf(obj.pos, "a program has one panic handler, and %s is one already (SPEC §22.10)", first.name)
}

// isUnknown reports whether t is a type with a mistake, or a pointer to one.
func isUnknown(t Type) bool {
	if p, ok := t.(*Pointer); ok {
		t = p.base
	}
	return !isValid(t)
}

// isPanicRecord reports whether t is *runtime.Panic.
func isPanicRecord(t Type) bool {
	p, ok := t.(*Pointer)
	if !ok {
		return false
	}
	named, ok := p.base.(*Named)
	return ok && named.obj.name == "Panic" && named.obj.pkg != nil && named.obj.pkg.path == RuntimePath
}

// noReturnDecl checks the declaration of obj, a function with the directive dir,
// "//vare:noreturn" (SPEC §22.10): one that never returns, so that a panic handler can
// end with a call of it. The compiler does not see into a function of C or of assembly,
// and takes the word of the program for it; in the library it stands above what ends the
// program too.
func (check *Checker) noReturnDecl(obj *Func, fdecl *ast.FuncDecl, sig *Signature, dir *ast.Directive) {
	at := fdecl.Name.Pos()
	if strings.TrimSpace(dir.Args) != "" {
		check.errorf(at, "//vare:noreturn takes no argument (found %q)", dir.Args)
	}
	switch {
	case fdecl.Body != nil && !check.conf.Std:
		check.errorf(at, "the function %s has //vare:noreturn and a body: the directive is for a function without a body, into which the compiler does not see (SPEC §22.10)", obj.name)
	case fdecl.Recv != nil:
		check.errorf(at, "the method %s cannot have //vare:noreturn", obj.name)
	case sig.results.Len() > 0 || sig.cant:
		check.errorf(at, "the function %s has //vare:noreturn and a result: it never returns one", obj.name)
	default:
		obj.noReturn = true
	}
}

// stackDecl checks the declaration of obj, a function with the directive dir,
// "//vare:stack <bytes>" (SPEC §22.8): one of C or of assembly, which says how much
// stack it uses.
func (check *Checker) stackDecl(obj *Func, fdecl *ast.FuncDecl, dir *ast.Directive) {
	at := fdecl.Name.Pos()
	n, ok := stackBytes(strings.TrimSpace(dir.Args))
	switch {
	case !ok:
		check.errorf(at, "//vare:stack takes the number of bytes that the function uses, its return address left out (found %q)", dir.Args)
	case fdecl.Body != nil:
		check.errorf(at, "the function %s has //vare:stack and a body: the compiler knows the stack of a function that it compiles (SPEC §22.8)", obj.name)
	default:
		obj.stack, obj.hasStack = n, true
	}
}

// stackBytes returns the number that s is, up to 2^30.
func stackBytes(s string) (int, bool) {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' || n > 1<<30/10 {
			return 0, false
		}
		n = n*10 + int(s[i]-'0')
	}
	return n, s != ""
}

// CPUFeatures returns the features that //vare:cpu above the declaration of a
// function names (SPEC §5.4): the function, and the literals in it, may use
// their instructions. d may be nil.
func CPUFeatures(d *ast.FuncDecl) cpu.Features {
	if d == nil {
		return 0
	}
	dir := directive(d.Directives, "cpu")
	if dir == nil {
		return 0
	}
	f, _ := cpu.Parse(dir.Args)
	return f.All()
}

// cpuDecl checks the directive dir, "//vare:cpu", above the function or the
// method of fdecl. It is the first one there, and the only one that counts,
// so a second one is a mistake.
func (check *Checker) cpuDecl(fdecl *ast.FuncDecl, dir *ast.Directive) {
	at := fdecl.Name.Pos()
	for _, d := range fdecl.Directives {
		if d.Name == "cpu" && d != dir {
			check.errorf(at, "the function %s has //vare:cpu twice: name the features in one, with commas between them", fdecl.Name.Name)
			break
		}
	}
	if strings.TrimSpace(dir.Args) == "" {
		check.errorf(at, "//vare:cpu needs the features that the function may use: %s", cpu.Known())
		return
	}
	if _, unknown := cpu.Parse(dir.Args); len(unknown) > 0 {
		check.errorf(at, "//vare:cpu %s: there is no feature %s (%s)", dir.Args, strconv.Quote(unknown[0]), cpu.Known())
	}
	if fdecl.Body == nil {
		check.errorf(at, "the function %s has //vare:cpu and no body: how a function of C is compiled is said there", fdecl.Name.Name)
	}
}

// isCValue reports whether a value of type t can be passed to a function
// of C and returned by one (SPEC P23): a number that is no complex number,
// or a pointer.
func isCValue(t Type) bool {
	switch u := t.Underlying().(type) {
	case *Basic:
		return u.info&IsNumeric != 0 && u.info&(IsComplex|IsUntyped) == 0 || u.kind == UnsafePointer
	case *Pointer:
		return true
	}
	return false
}

func isStruct(t Type) bool {
	_, ok := t.Underlying().(*Struct)
	return ok
}

func isFunc(t Type) bool {
	_, ok := t.Underlying().(*Signature)
	return ok
}

// isCName reports whether s is an identifier of C.
func isCName(s string) bool {
	for i, r := range s {
		switch {
		case r == '_', r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9' && i > 0:
		default:
			return false
		}
	}
	return s != ""
}

// isLinkName reports whether s is the name of a function that a system has for
// the linker alone: a name of C with a "$" in it, which does not stand first.
// The headers of macOS give some functions such a name (SPEC §14.1).
func isLinkName(s string) bool {
	return !strings.HasPrefix(s, "$") && isCName(strings.ReplaceAll(s, "$", "_"))
}

// packageDirectives looks at the directives above the package clauses of
// the files. "//vare:nostep" (SPEC §4.5, P30) makes every function of the
// package no step of a route: it is for the packages of the standard
// library that stand between a program and its own functions, thread and
// sync, and for no other package.
func (check *Checker) packageDirectives() {
	for _, file := range check.files {
		if dir := directive(file.Directives, "union"); dir != nil {
			check.errorf(dir.Pos(), "//vare:union is for a struct type")
		}
	}
	for _, f := range check.files {
		dir := directive(f.Directives, "nostep")
		if dir == nil {
			continue
		}
		switch {
		case !check.conf.Std:
			check.errorf(dir.Pos(), "//vare:nostep is for the packages of the standard library: every function of a program is a step of its routes (SPEC §4.5)")
		case dir.Args != "":
			check.errorf(dir.Pos(), "//vare:nostep takes no argument (found %q)", dir.Args)
		default:
			check.pkg.noStep = true
		}
	}
}
