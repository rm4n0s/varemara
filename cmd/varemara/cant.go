package main

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/routes"
	"github.com/rm4n0s/varemara/internal/source"
)

// cmdCant runs "varemara cant [-routes] [dir] <Func>" (SPEC §16.1): it
// draws what the function can't do, as a tree: its own tags, and under
// each function that it passes an error on from, what that one can't do.
// With -routes it prints every route from the function to a tag, one a
// line, as a route literal that a test can ask for.
//
// The function is named as a route names it, "Copy" or
// "UserService.CreateUser"; when several packages have one with that
// name, with its package in front, "ledger.Open"; without it the
// function of the package in dir is meant. The program is the
// package in dir, the current directory when left out, with everything
// that it imports. Its mistakes go to stderr, as those of a build.
func cmdCant(args []string, stdout, stderr io.Writer) (int, error) {
	fs := flag.NewFlagSet("cant", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	asRoutes := fs.Bool("routes", false, "")
	if err := fs.Parse(args); err != nil {
		return exitError, errors.NewErr(tagCantUsage, err).SetMetadata("command", "cant")
	}
	dir, name := ".", fs.Arg(0)
	switch fs.NArg() {
	case 1:
	case 2:
		dir, name = fs.Arg(0), fs.Arg(1)
	default:
		return exitError, errors.New(tagCantUsage, cantUsage, "command", "cant")
	}

	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := build.Load(dir, set, &diags)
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

	g := build.CallGraph(pkgs)
	found := g.Find(name)
	if len(found) > 1 && len(pkgs) > 0 {
		// The package that was asked for before those it imports: its
		// Copy, and not the one of a package of the library.
		root := pkgs[len(pkgs)-1].Path
		var own []*routes.Node
		for _, n := range found {
			if n.Pkg == root {
				own = append(own, n)
			}
		}
		if len(own) == 1 {
			found = own
		}
	}
	switch len(found) {
	case 0:
		return exitError, errors.New(tagCantNoFunction, "the program has no function with that name (a function is named as a route names it: Func, Type.Method)", "function", name)
	case 1:
	default:
		var which []string
		for _, n := range found {
			which = append(which, n.Pkg[strings.LastIndex(n.Pkg, "/")+1:]+"."+n.Name)
		}
		return exitError, errors.New(tagCantSeveral, "several packages have a function with that name: name it with its package", "function", name, "functions", strings.Join(which, ", "))
	}

	out := g.Tree(found[0])
	if *asRoutes {
		out = strings.Join(g.Routes(found[0]), "\n")
	}
	if out != "" {
		out += "\n"
	}
	if _, err := fmt.Fprint(stdout, out); err != nil {
		return exitError, errors.NewErr(tagOutputWriteFailed, err)
	}
	return exitOK, nil
}

const cantUsage = "usage: varemara cant [-routes] [dir] <Func>"

const (
	tagCantUsage      = "CantUsage"
	tagCantNoFunction = "CantNoFunction"
	tagCantSeveral    = "CantSeveral"
)
