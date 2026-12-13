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

// cmdGrows runs "varemara grows [-routes] [-backend native|c] [dir]
// <Func>" (SPEC §16.1): it draws what grows below the function, as a tree: its own outcomes,
// and under each function that may stand below it in a route, by any
// call, what grows there. A function that leads to no outcome is left
// out, and one that was drawn before is drawn again as its name and
// "(drawn above)". With -routes it prints every route from the function
// to an outcome, one a line, as a route literal that a test can ask a
// tree for: not more than -limit of them (10000 when left out), since
// the number of routes doubles with each layer of calls that two
// functions share. More are an error, and nothing is printed.
//
// The function is named as for "varemara cant": as a route names it,
// with its package in front when several packages have one with that
// name. The program is the package in dir, the current directory when
// left out, with everything that it imports. Its mistakes go to stderr,
// as those of a build. -backend is accepted and changes nothing, as for
// "varemara cant".
func cmdGrows(args []string, stdout, stderr io.Writer) (int, error) {
	fs := flag.NewFlagSet("grows", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	asRoutes := fs.Bool("routes", false, "")
	limit := fs.Int("limit", defaultRoutesLimit, "")
	backend := fs.String("backend", "", "")
	if err := fs.Parse(args); err != nil {
		return exitError, errors.NewErr(tagGrowsUsage, err).SetMetadata("command", "grows")
	}
	if !build.HasBackend(*backend) {
		return exitError, errors.New(tagGrowsUsage, growsUsage, "command", "grows", "backend", *backend)
	}
	if *limit < 1 {
		return exitError, errors.New(tagGrowsUsage, growsUsage, "command", "grows", "limit", *limit)
	}
	dir, name := ".", fs.Arg(0)
	switch fs.NArg() {
	case 1:
	case 2:
		dir, name = fs.Arg(0), fs.Arg(1)
	default:
		return exitError, errors.New(tagGrowsUsage, growsUsage, "command", "grows")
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
		return exitError, errors.New(tagGrowsNoFunction, "the program has no function with that name (a function is named as a route names it: Func, Type.Method)", "function", name)
	case 1:
	default:
		return exitError, errors.New(tagGrowsSeveral, "several packages have a function with that name: name it with its package", "function", name, "functions", strings.Join(withPackages(found), ", "))
	}

	out := ""
	if *asRoutes {
		list, end := g.GrowsRoutes(found[0], *limit)
		switch end {
		case routes.RoutesTooMany:
			return exitError, errors.New(tagGrowsTooManyRoutes, "the function has more routes to an outcome than the limit (name a function lower down, or draw the tree, which shows each function once, or raise -limit)", "function", name, "limit", *limit)
		case routes.RoutesTooLong:
			return exitError, errors.New(tagGrowsSearchTooLong, "the search for the routes of the function took more steps than the limit allows, which a function whose calls come back to each other needs also when it has few routes (name a function lower down, or raise -limit)", "function", name, "limit", *limit)
		}
		out = strings.Join(list, "\n")
	} else {
		out = g.GrowsTree(found[0])
	}
	if out != "" {
		out += "\n"
	}
	if _, err := fmt.Fprint(stdout, out); err != nil {
		return exitError, errors.NewErr(tagOutputWriteFailed, err)
	}
	return exitOK, nil
}

// ownFirst returns, of several functions with one name, the one of the
// package that was asked for, the last of pkgs, before those of the
// packages that it imports: its Copy, and not the one of a package of
// the library. Otherwise it returns found as it is.
func ownFirst(found []*routes.Node, pkgs []*build.Package) []*routes.Node {
	if len(found) < 2 || len(pkgs) == 0 {
		return found
	}
	root := pkgs[len(pkgs)-1].Path
	var own []*routes.Node
	for _, n := range found {
		if n.Pkg == root {
			own = append(own, n)
		}
	}
	if len(own) == 1 {
		return own
	}
	return found
}

// withPackages names each function with the last part of the import
// path of its package in front, as a message lists them.
func withPackages(found []*routes.Node) []string {
	which := make([]string, 0, len(found))
	for _, n := range found {
		which = append(which, n.Pkg[strings.LastIndex(n.Pkg, "/")+1:]+"."+n.Name)
	}
	return which
}

const growsUsage = "usage: varemara grows [-routes [-limit n]] [-backend native|c] [dir] <Func>"

// defaultRoutesLimit is the most routes that "cant -routes" and "grows
// -routes" print when -limit does not say.
const defaultRoutesLimit = 10000

const (
	tagGrowsUsage      = "GrowsUsage"
	tagGrowsNoFunction = "GrowsNoFunction"
	tagGrowsSeveral    = "GrowsSeveral"

	tagGrowsTooManyRoutes = "GrowsTooManyRoutes"
	tagGrowsSearchTooLong = "GrowsSearchTooLong"
)
