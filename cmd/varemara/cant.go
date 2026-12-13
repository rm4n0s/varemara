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

// cmdCant runs "varemara cant [-routes] [-backend native|c] [dir] <Func>"
// (SPEC §16.1): it draws what the function can't do, as a tree: its own
// tags, and under each function that it passes an error on from, what
// that one can't do. With -routes it prints every route from the function
// to a tag, one a line, as a route literal that a test can ask for: not
// more than -limit of them (10000 when left out), as for "grows". More
// are an error, and nothing is printed. A function that was drawn before
// is drawn again as its name and "(drawn above)".
//
// The function is named as a route names it, "Copy" or
// "UserService.CreateUser"; when several packages have one with that
// name, with its package in front, "ledger.Open"; without it the
// function of the package in dir is meant. The program is the
// package in dir, the current directory when left out, with everything
// that it imports. Its mistakes go to stderr, as those of a build.
//
// The flag -backend of a build is accepted, so that the same flags can be
// given to every command, and changes nothing: the tree is drawn from the
// checked program, before any backend.
func cmdCant(args []string, stdout, stderr io.Writer) (int, error) {
	fs := flag.NewFlagSet("cant", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	asRoutes := fs.Bool("routes", false, "")
	limit := fs.Int("limit", defaultRoutesLimit, "")
	backend := fs.String("backend", "", "")
	if err := fs.Parse(args); err != nil {
		return exitError, errors.NewErr(tagCantUsage, err).SetMetadata("command", "cant")
	}
	if !build.HasBackend(*backend) {
		return exitError, errors.New(tagCantUsage, cantUsage, "command", "cant", "backend", *backend)
	}
	if *limit < 1 {
		return exitError, errors.New(tagCantUsage, cantUsage, "command", "cant", "limit", *limit)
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
	found := ownFirst(g.Find(name), pkgs)
	switch len(found) {
	case 0:
		return exitError, errors.New(tagCantNoFunction, "the program has no function with that name (a function is named as a route names it: Func, Type.Method)", "function", name)
	case 1:
	default:
		return exitError, errors.New(tagCantSeveral, "several packages have a function with that name: name it with its package", "function", name, "functions", strings.Join(withPackages(found), ", "))
	}

	out := ""
	if *asRoutes {
		list, end := g.Routes(found[0], *limit)
		switch end {
		case routes.RoutesTooMany:
			return exitError, errors.New(tagCantTooManyRoutes, "the function has more routes to a tag than the limit (name a function lower down, or draw the tree, which shows each function once, or raise -limit)", "function", name, "limit", *limit)
		case routes.RoutesTooLong:
			return exitError, errors.New(tagCantSearchTooLong, "the search for the routes of the function took more steps than the limit allows, which a function whose calls come back to each other needs also when it has few routes (name a function lower down, or raise -limit)", "function", name, "limit", *limit)
		}
		out = strings.Join(list, "\n")
	} else {
		out = g.Tree(found[0])
	}
	if out != "" {
		out += "\n"
	}
	if _, err := fmt.Fprint(stdout, out); err != nil {
		return exitError, errors.NewErr(tagOutputWriteFailed, err)
	}
	return exitOK, nil
}

const cantUsage = "usage: varemara cant [-routes [-limit n]] [-backend native|c] [dir] <Func>"

const (
	tagCantUsage      = "CantUsage"
	tagCantNoFunction = "CantNoFunction"
	tagCantSeveral    = "CantSeveral"

	tagCantTooManyRoutes = "CantTooManyRoutes"
	tagCantSearchTooLong = "CantSearchTooLong"
)
