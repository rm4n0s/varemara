package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"sort"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/lexer"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/routes"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
	"github.com/rm4n0s/varemara/internal/types"
)

// cmdDev runs the commands for the people who work on the compiler. They
// show what a stage makes of a file:
//
//	varemara dev tokens <file>   the tokens of the lexer
//	varemara dev ast <file>      the syntax tree of the parser
//	varemara dev check <path>    what the checker says of the package that
//	                             the file or the directory holds
//	varemara dev check -types <path>
//	                             the type of every expression of the packages of
//	                             the program's own module, one a line (below)
//	varemara dev lower <path>    the lowered form of that package
//	varemara dev nofail <dir>    the functions of that package that have a
//	                             bare cant and cannot fail, one a line
//	varemara dev tool <name>     build the tool, or the package under tools/internal
//	                             with that name, and write the path of its program
//	                             and "built" or "cached"
//	varemara dev profile [-all] [-target freestanding/amd64] <import path>...
//	                             whether the packages of the library keep the rules of
//	                             the safety profile, one a line (devprofile.go)
//	varemara dev cache clean     remove what the cache of the user holds
//	varemara dev gen-bench -funcs N -o dir
//	                             write a program with N functions into dir
//	varemara dev modgraph [dir]  the modules that a build of the program in
//	                             dir needs, as JSON (SPEC §25.7)
//
// The diagnostics of the file go to stderr, and the exit code is then
// exitDiagnostics.
func cmdDev(args []string, stdout, stderr io.Writer) (int, error) {
	if len(args) > 0 && args[0] == "validate" {
		cmd := exec.Command("python3", append([]string{"-I", "scripts/validate.py"}, args[1:]...)...)
		cmd.Stdout, cmd.Stderr = stdout, stderr
		if err := cmd.Run(); err != nil {
			if stopped, ok := err.(*exec.ExitError); ok && stopped.ExitCode() > 0 {
				return stopped.ExitCode(), nil
			}
			return exitError, errors.NewErr(tagValidationStart, err)
		}
		return exitOK, nil
	}
	if len(args) > 0 && args[0] == "gen-bench" {
		return devGenBench(args[1:])
	}
	if len(args) > 0 && args[0] == "profile" {
		return devProfile(args[1:], stdout, stderr)
	}
	if len(args) == 3 && args[0] == "check" && args[1] == "-types" {
		return devCheckTypes(args[2], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "modgraph" && len(args) <= 2 {
		dir := "."
		if len(args) == 2 {
			dir = args[1]
		}
		return devModGraph(dir, stdout, stderr)
	}
	if len(args) != 2 {
		return exitError, errors.New(tagDevUsage, devUsage)
	}
	switch args[0] {
	case "check":
		return devCheck(args[1], nil, stderr)
	case "lower":
		return devCheck(args[1], stdout, stderr)
	case "cache":
		return devCache(args[1])
	case "nofail":
		return devNoFail(args[1], stdout, stderr)
	case "tool":
		host, err := toolHost()
		if err != nil {
			return exitError, err
		}
		return devTool(host, tools, args[1], stdout)
	}
	var show func(file *source.File, diags *source.Diagnostics, stdout io.Writer) error
	switch args[0] {
	case "tokens":
		show = devTokens
	case "ast":
		show = devAST
	default:
		return exitError, errors.New(tagDevUsage, devUsage, "subcommand", args[0])
	}

	file, err := source.ReadFile(args[1])
	if err != nil {
		return exitError, err
	}
	set := source.NewSet()
	set.Add(file)
	var diags source.Diagnostics
	if err := show(file, &diags, stdout); err != nil {
		return exitError, err
	}
	if diags.Len() == 0 {
		return exitOK, nil
	}
	diags.Sort(set)
	if err := diags.Print(stderr, set); err != nil {
		return exitError, err
	}
	return exitDiagnostics, nil
}

// devModGraph writes the modules of the build of the program in dir as a JSON
// array, one object for each, with the fields path, version, dir, hash and
// missing (build.ModuleInfo): the module of the program first, and then the
// others, by path, each at the version that the build takes (SPEC §25.7). The
// tools of the modules read it (tools/mod, step 44.2). A module that is not on the
// machine has missing true and is no error: its own vare.mod could not be read,
// so the list may lack what it needs. A mistake in the vare.mod of the program or
// in vare.sum goes to stderr as a diagnostic, with the exit code exitDiagnostics.
func devModGraph(dir string, stdout, stderr io.Writer) (int, error) {
	set := source.NewSet()
	var diags source.Diagnostics
	list, err := (&build.Config{}).ModuleList(dir, set, &diags)
	if err != nil {
		return exitError, err
	}
	if diags.Len() > 0 {
		diags.Sort(set)
		if err := diags.Print(stderr, set); err != nil {
			return exitError, err
		}
		return exitDiagnostics, nil
	}
	text, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return exitError, errors.NewErr(tagOutputWriteFailed, err)
	}
	if _, err := fmt.Fprintf(stdout, "%s\n", text); err != nil {
		return exitError, errors.NewErr(tagOutputWriteFailed, err)
	}
	return exitOK, nil
}

// devCache runs "varemara dev cache clean", which removes the programs that
// the cache of the user holds (build.UserCache). One beside a vare.mod is a
// directory that can be removed by hand.
func devCache(action string) (int, error) {
	if action != "clean" {
		return exitError, errors.New(tagDevUsage, devUsage, "subcommand", "cache "+action)
	}
	if dir := build.UserCache(); dir != "" {
		if err := build.CleanCache(dir); err != nil {
			return exitError, err
		}
	}
	return exitOK, nil
}

// devTokens writes the tokens of file, one a line: the line and the column,
// the kind, and the text when the token has one.
func devTokens(file *source.File, diags *source.Diagnostics, stdout io.Writer) error {
	lex := lexer.New(file, diags)
	for {
		pos, kind, lit := lex.Next()
		name := kind.String()
		switch {
		case kind.IsKeyword():
			name = "keyword " + name
		case kind.IsOperator():
			name = "op " + name
		}
		line := fmt.Sprintf("%d:%d\t%s", file.Line(pos), file.Column(pos), name)
		if lit != "" {
			line += fmt.Sprintf("\t%q", lit)
		}
		if _, err := fmt.Fprintln(stdout, line); err != nil {
			return errors.NewErr(tagOutputWriteFailed, err)
		}
		if kind == token.EOF {
			return nil
		}
	}
}

// devAST writes the syntax tree of file as ast.Dump prints it.
func devAST(file *source.File, diags *source.Diagnostics, stdout io.Writer) error {
	return ast.Dump(stdout, parser.ParseFile(file, diags))
}

// devCheck loads the package at path, a source file or a directory, with
// the packages it imports, and checks them when they have no syntax error.
// It writes the diagnostics, sorted, to stderr, and nothing when there is
// none. With lowered set, packages without a mistake are lowered too and
// the lowered form of all of them is written there.
func devCheck(path string, lowered, stderr io.Writer) (int, error) {
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := build.Load(path, set, &diags)
	if err != nil {
		return exitError, err
	}
	if diags.Len() == 0 && lowered != nil {
		list := make([]lower.Package, len(pkgs))
		for i, p := range pkgs {
			list[i] = lower.Package{Path: p.Path, Assets: p.Assets, Result: p.Result}
		}
		prog, err := lower.Lower(list, set, &diags, lower.Options{})
		if err != nil {
			return exitError, err
		}
		if diags.Len() == 0 {
			if err := lower.Dump(lowered, prog); err != nil {
				return exitError, err
			}
		}
	}
	if diags.Len() == 0 {
		return exitOK, nil
	}
	diags.Sort(set)
	if err := diags.Print(stderr, set); err != nil {
		return exitError, err
	}
	return exitDiagnostics, nil
}

// devCheckTypes loads and checks the program at path like devCheck, and when it has no
// mistake writes the type of every expression that the checker recorded in the packages of
// the module that path belongs to (the packages of the standard library and the package
// unsafe are left out): for each package in the order in which they start, each file in the
// order of its name, a line "<file>:<line>:<column>", a tab and the type as
// types.TypeString writes it, the expressions by where they start and, where two start at
// one place, the longer first (SPEC §25: the "dump types" of vare/types writes the same
// text, step 42.7).
func devCheckTypes(path string, stdout, stderr io.Writer) (int, error) {
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := build.Load(path, set, &diags)
	if err != nil {
		return exitError, err
	}
	if diags.Len() > 0 {
		diags.Sort(set)
		if err := diags.Print(stderr, set); err != nil {
			return exitError, err
		}
		return exitDiagnostics, nil
	}
	for _, p := range pkgs {
		if p.Std || p.Result == nil || p.Result.Info == nil {
			continue
		}
		for _, file := range p.Files {
			type entry struct {
				pos, end source.Pos
				text     string
			}
			var list []entry
			ast.Inspect(file, func(n ast.Node) bool {
				if e, ok := n.(ast.Expr); ok {
					if tv, recorded := p.Result.Info.Types[e]; recorded {
						text := "-"
						if tv.Type != nil {
							text = types.TypeString(tv.Type, nil)
						}
						list = append(list, entry{e.Pos(), e.End(), text})
					}
				}
				return true
			})
			sort.SliceStable(list, func(i, j int) bool {
				if list[i].pos != list[j].pos {
					return list[i].pos < list[j].pos
				}
				return list[i].end > list[j].end
			})
			for _, e := range list {
				at := set.Position(e.pos)
				if _, err := fmt.Fprintf(stdout, "%s:%d:%d\t%s\n", at.File, at.Line, at.Col, e.text); err != nil {
					return exitError, errors.NewErr(tagOutputWriteFailed, err)
				}
			}
		}
	}
	return exitOK, nil
}

// devNoFail loads and checks the package at path and writes a line for
// each of its declared functions and methods that has a bare cant and
// cannot fail (routes.Graph.NoFail), sorted by file and line:
// "<file>:<line>: <name> has cant and cannot fail".
func devNoFail(path string, stdout, stderr io.Writer) (int, error) {
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := (&build.Config{}).LoadPackage(path, set, &diags)
	if err != nil {
		return exitError, err
	}
	if diags.Len() > 0 {
		diags.Sort(set)
		if err := diags.Print(stderr, set); err != nil {
			return exitError, err
		}
		return exitDiagnostics, nil
	}
	// The package at path is the last one. The call graph has looked at
	// the copies of its generic functions.
	p := pkgs[len(pkgs)-1]
	found := build.CallGraph(pkgs).NoFail(routes.Package{Path: p.Path, Files: p.Files, Info: p.Result.Info})
	sort.SliceStable(found, func(i, j int) bool {
		a, b := set.Position(found[i].Pos), set.Position(found[j].Pos)
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})
	for _, f := range found {
		at := set.Position(f.Pos)
		if _, err := fmt.Fprintf(stdout, "%s:%d: %s has cant and cannot fail\n", at.File, at.Line, f.Name); err != nil {
			return exitError, errors.NewErr(tagOutputWriteFailed, err)
		}
	}
	return exitOK, nil
}

const tagValidationStart = "ValidationStart"

const devUsage = "usage: varemara dev validate [options], varemara dev tokens|ast <file>, or varemara dev check|lower <file or directory>, varemara dev check -types <file or directory>, varemara dev nofail <directory>, varemara dev tool <name>, varemara dev profile [-all] [-target freestanding/amd64] <import path>..., varemara dev cache clean, varemara dev modgraph [<directory>], or varemara dev gen-bench -funcs N -o <directory>"

const tagDevUsage = "DevUsage"
