package main

import (
	"fmt"
	"io"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/lexer"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/parser"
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
//	varemara dev lower <path>    the lowered form of that package
//
// The diagnostics of the file go to stderr, and the exit code is then
// exitDiagnostics.
func cmdDev(args []string, stdout, stderr io.Writer) (int, error) {
	if len(args) != 2 {
		return exitError, errors.New(tagDevUsage, devUsage)
	}
	switch args[0] {
	case "check":
		return devCheck(args[1], nil, stderr)
	case "lower":
		return devCheck(args[1], stdout, stderr)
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

// devCheck parses the package at path, a source file or a directory, and
// checks it when it has no syntax error. It writes the diagnostics, sorted,
// to stderr, and nothing when there is none. With lowered set, a package
// without a mistake is lowered too and its lowered form written there.
func devCheck(path string, lowered, stderr io.Writer) (int, error) {
	set := source.NewSet()
	var diags source.Diagnostics
	files, err := build.ParsePackage(path, set, &diags)
	if err != nil {
		return exitError, err
	}
	var res *types.Result
	if diags.Len() == 0 {
		res = types.Check(files, set, &diags)
	}
	if diags.Len() == 0 && lowered != nil {
		prog, err := lower.Lower([]lower.Package{{Path: res.Pkg.Name(), Result: res}}, set, &diags, lower.Options{})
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

const devUsage = "usage: varemara dev tokens|ast <file>, or varemara dev check|lower <file or directory>"

const tagDevUsage = "DevUsage"
