package build

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// The glue file of a package with //vare:include (SPEC §14.5): a file of C
// that includes the headers and has, for each //vare:extern function of
// the package, a function with the parameters and the result of the
// Varemara declaration that calls the one of C, and for each //vare:extern
// variable a constant. The C compiler so compares the declarations with
// the header, and what it finds wrong in a line of the file is a mistake
// of the declaration that the line was written for. The program calls the
// functions of the glue file and reads its constants.

// glueStart is the start of every glue file. A string of C is a pointer to
// bytes for Varemara, which knows neither const nor the two kinds of char.
const glueStart = `#include <stdint.h>
#pragma GCC diagnostic ignored "-Wpointer-sign"
#pragma GCC diagnostic ignored "-Wunused-result"
#ifdef __clang__
#pragma GCC diagnostic ignored "-Wincompatible-pointer-types-discards-qualifiers"
#else
#pragma GCC diagnostic ignored "-Wdiscarded-qualifiers"
#endif
`

// glueFile writes the glue file of the package p, and returns it with the
// position of the declaration that each line stands for, by the number of
// the line.
func glueFile(p *Package) (string, map[int]source.Pos) {
	var b strings.Builder
	lines := map[int]source.Pos{}
	n := 1
	write := func(pos source.Pos, text string) {
		lines[n] = pos
		b.WriteString(text)
		n += strings.Count(text, "\n")
	}
	write(source.NoPos, glueStart)
	for _, inc := range p.Result.Pkg.Includes() {
		write(inc.Pos, "#include "+inc.Args+"\n")
	}
	scope, assembled := p.Result.Pkg.Scope(), p.Assembled()
	for _, name := range scope.Names() {
		switch obj := scope.Lookup(name).(type) {
		case *types.Func:
			if obj.Extern() != "" && obj.Module() == "" && !assembled[obj.Extern()] {
				write(obj.Pos(), glueFunc(p.Path, obj))
			}
		case *types.Var:
			if obj.Extern() != "" {
				write(obj.Pos(), glueVar(p.Path, obj))
			}
		}
	}
	return b.String(), lines
}

// glueFunc writes the function of the glue file for fn, on one line.
func glueFunc(path string, fn *types.Func) string {
	sig := fn.Signature()
	params := make([]string, sig.Params().Len())
	args := make([]string, len(params))
	for i := range params {
		args[i] = "a" + strconv.Itoa(i)
		params[i] = cType(sig.Params().At(i).Type(), args[i])
	}
	list := strings.Join(params, ", ")
	if list == "" {
		list = "void"
	}
	head := lower.GlueFunc(path, fn.Name()) + "(" + list + ")"
	call := fn.Extern() + "(" + strings.Join(args, ", ") + ");"
	if sig.Results().Len() == 0 {
		head = "void " + head
	} else {
		head = cType(sig.Results().At(0).Type(), head)
		call = "return " + call
	}
	return head + " { " + call + " }\n"
}

// glueVar writes the constant of the glue file for v, on one line. A whole
// number must be in the range of the type of v.
func glueVar(path string, v *types.Var) string {
	name := lower.GlueVar(path, v.Name())
	line := ""
	if b, ok := v.Type().Underlying().(*types.Basic); ok && b.Info()&types.IsInteger != 0 {
		line = "_Static_assert((" + cType(v.Type(), "") + ")(" + v.Extern() + ") == (" + v.Extern() + "), \"" + v.Extern() + " does not fit\"); "
	}
	return line + cType(v.Type(), "const "+name) + " = " + v.Extern() + ";\n"
}

// cType writes the declaration of name with the type that C has for t, a
// number or a pointer. A pointer to a number is one in C too; any other is
// a void pointer, which fits every one.
func cType(t types.Type, name string) string {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		elem := "void"
		if b, ok := p.Elem().Underlying().(*types.Basic); ok && cNumbers[b.Kind()] != "" {
			elem = cNumbers[b.Kind()]
		}
		return strings.TrimSpace(elem + " *" + name)
	}
	b, _ := t.Underlying().(*types.Basic)
	if b == nil || cNumbers[b.Kind()] == "" {
		return strings.TrimSpace("void *" + name) // unsafe.Pointer
	}
	return strings.TrimSpace(cNumbers[b.Kind()] + " " + name)
}

// cNumbers has the types of C for the numbers of Varemara.
var cNumbers = map[types.BasicKind]string{
	types.Int: "int64_t", types.Int8: "int8_t", types.Int16: "int16_t", types.Int32: "int32_t", types.Int64: "int64_t",
	types.Uint: "uint64_t", types.Uint8: "uint8_t", types.Uint16: "uint16_t", types.Uint32: "uint32_t", types.Uint64: "uint64_t",
	types.Uintptr: "uintptr_t", types.Float32: "float", types.Float64: "double",
}

// buildGlue writes and compiles the glue file of every package that has
// one, and returns the object files. What the C compiler finds wrong is
// added to diags. With keep, a directory, the files are written there too.
//
// The files are compiled as gnu11: a header of the system shows what
// belongs to POSIX only then. It fails with the tag GlueWriteFailed, and
// with CCFailed when the C compiler fails and says nothing about the file.
func buildGlue(ctx context.Context, cc Compiler, mode, work, keep string, pkgs []*Package, diags *source.Diagnostics, m *made) ([]string, error) {
	var objects []string
	var limit []string // clang stops after 20 errors by itself
	own := ownModule(pkgs)
	for _, p := range pkgs {
		if p.Result == nil || len(p.Result.Pkg.Includes()) == 0 {
			continue
		}
		if limit == nil {
			limit = []string{}
			if takesFlag(cc, "-ferror-limit=0") {
				limit = append(limit, "-ferror-limit=0")
			}
		}
		text, lines := glueFile(p)
		base := lower.GluePrefix(p.Path) + "_glue"
		file := filepath.Join(work, base+".c")
		for _, name := range []string{file, filepath.Join(keep, base+".c")} {
			if keep == "" && name != file {
				continue
			}
			if err := writeText(TagGlueWriteFailed, name, []byte(text)); err != nil {
				return nil, err
			}
			if name != file {
				m.keep(name)
			}
		}
		args := []string{"-std=gnu11", "-O2", "-Wall", "-Wextra", "-Wconversion", "-Werror", "-pthread", prefixMap(work, ".")}
		if dir, ok := sourceDir(p); ok {
			abs, err := filepath.Abs(dir)
			if err != nil {
				return nil, errors.NewErr(TagWorkDirFailed, err).SetMetadata("dir", dir)
			}
			args = append(args, "-I", abs, prefixMap(abs, writtenDir(p, own)))
		}
		args = append(args, limit...)
		object := filepath.Join(work, base+".o")
		if m != nil {
			args = append(args, listHeaders(object)...)
		}
		args = append(append(args, sanitizers(cc, mode)...), "-c", "-o", object, "./"+filepath.Base(file))
		cmd := cc.tool(ctx, args...)
		cmd.Dir = work // as in RunCC
		cmd.Env = append(ccEnv(cmd, work), "LC_ALL=C")
		output, err := toolSaid(ctx, cmd)
		if err == nil {
			if err := m.headers(object, work, work); err != nil {
				return nil, err
			}
			objects = append(objects, object)
			continue
		}
		if err := goOn(ctx); err != nil {
			return nil, err
		}
		if !glueDiagnostics(output, base+".c", lines, p, diags) {
			return nil, errors.NewErr(TagCCFailed, err).SetMetadata("cc", cc.Path, "output", output)
		}
	}
	return objects, nil
}

// CheckHeaders compares the declarations of the packages with the C headers
// that they name, as a build does, and adds what does not fit to diags. It
// is for a program that is checked and not built. It fails with the tags of
// FindCC and of the glue files.
func CheckHeaders(ccName string, pkgs []*Package, diags *source.Diagnostics) error {
	cc, err := FindCC(ccName)
	if err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "varemara-headers-")
	if err != nil {
		return errors.NewErr(TagWorkDirFailed, err)
	}
	defer func() { _ = os.RemoveAll(work) }()
	_, err = buildGlue(context.Background(), Compiler{Path: cc}, ModePlain, work, "", pkgs, diags, nil)
	return err
}

// glueError is a line of the output of gcc and clang about a place.
var glueError = regexp.MustCompile(`^(.+?):(\d+):(?:\d+:)? (fatal error|error|warning|note): (.*)$`)

// glueDiagnostics adds a diagnostic for each declaration of p that the
// output of the C compiler has a line about: its first one, the others
// follow from it. A mistake of a header is told at its //vare:include, or
// at the first one when it is further inside, and nothing else is then. It
// reports whether there was any.
func glueDiagnostics(output, base string, lines map[int]source.Pos, p *Package, diags *source.Diagnostics) bool {
	isInclude := map[source.Pos]bool{}
	for _, inc := range p.Result.Pkg.Includes() {
		isInclude[inc.Pos] = true
	}
	// at returns the declaration or the directive that a line of the glue
	// file stands for.
	at := func(m []string) (source.Pos, bool) {
		if filepath.Base(m[1]) != base {
			return source.NoPos, false
		}
		n, err := strconv.Atoi(m[2])
		pos, ok := lines[n]
		return pos, err == nil && ok && pos.IsValid()
	}

	type mistake struct {
		pos  source.Pos
		text string
	}
	var inHeader, inDecl []mistake
	told := map[source.Pos]bool{}
	tell := func(pos source.Pos, text string) {
		if told[pos] {
			return
		}
		told[pos] = true
		if isInclude[pos] {
			inHeader = append(inHeader, mistake{pos, text})
		} else {
			inDecl = append(inDecl, mistake{pos, text})
		}
	}
	// A mistake in a header waits for the lines behind it: with a macro
	// of the header they say which line of the glue file has it.
	waiting := ""
	flush := func() {
		if waiting != "" {
			tell(p.Result.Pkg.Includes()[0].Pos, waiting)
			waiting = ""
		}
	}
	for _, line := range strings.Split(output, "\n") {
		m := glueError.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		pos, ours := at(m)
		switch {
		case m[3] == "note":
			if ours && waiting != "" && strings.Contains(m[4], "expansion of macro") {
				tell(pos, waiting)
				waiting = ""
			}
		case ours:
			flush()
			tell(pos, m[4])
		default:
			flush()
			waiting = filepath.Base(m[1]) + ":" + m[2] + ": " + m[4]
		}
	}
	flush()
	if len(inHeader) > 0 {
		for _, m := range inHeader {
			diags.Add(m.pos, "the C header cannot be used: %s", m.text)
		}
		return true
	}
	for _, m := range inDecl {
		diags.Add(m.pos, "the declaration does not fit the C header: %s", m.text)
	}
	return len(inDecl) > 0
}

// TagGlueWriteFailed is the tag of the error of a glue file that cannot be
// written.
const TagGlueWriteFailed = "GlueWriteFailed"
