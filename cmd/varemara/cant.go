package main

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/routes"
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
// "varemara cant -lock [dir] <Func>" writes the tree into the file
// cant.lock of dir (the part of that function is added or replaced), and
// "-lock -all [dir]" writes every part of the file again; "-check [dir]"
// compares the file with the program and exits with 1 when a tree
// changed (cantlock.go, SPEC §15, §26.10). They use the tree that the
// command draws, which has a line for each function that passes errors
// on and for each tag below it, once, so that it is as long as the call
// graph and has no limit to run into, as "-routes" has.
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
	lock := fs.Bool("lock", false, "")
	check := fs.Bool("check", false, "")
	all := fs.Bool("all", false, "")
	if err := fs.Parse(args); err != nil {
		return exitError, errors.NewErr(tagCantUsage, err).SetMetadata("command", "cant")
	}
	if !build.HasBackend(*backend) {
		return exitError, errors.New(tagCantUsage, cantUsage, "command", "cant", "backend", *backend)
	}
	if *limit < 1 {
		return exitError, errors.New(tagCantUsage, cantUsage, "command", "cant", "limit", *limit)
	}
	if (*lock && *check) || ((*lock || *check) && *asRoutes) || (*all && !*lock) {
		return exitError, errors.New(tagCantUsage, cantUsage, "command", "cant")
	}
	// What the arguments are: [dir] <Func>, and [dir] for -check and
	// -lock -all.
	dir, name := ".", fs.Arg(0)
	switch n := fs.NArg(); {
	case *check || (*lock && *all):
		if n > 1 {
			return exitError, errors.New(tagCantUsage, cantUsage, "command", "cant")
		}
		if n == 1 {
			dir = fs.Arg(0)
		}
	case n == 1:
	case n == 2:
		dir, name = fs.Arg(0), fs.Arg(1)
	default:
		return exitError, errors.New(tagCantUsage, cantUsage, "command", "cant")
	}
	switch {
	case *check:
		return cantCheck(dir, stdout, stderr)
	case *lock:
		return lockCant(dir, name, *all, stderr)
	}

	g, pkgs, code, err := loadCant(dir, stderr)
	if err != nil || code != exitOK {
		return code, err
	}
	node, err := findCant(g, pkgs, name)
	if err != nil {
		return exitError, err
	}

	out := ""
	if *asRoutes {
		list, end := g.Routes(node, *limit)
		switch end {
		case routes.TooMany:
			return exitError, errors.New(tagCantTooManyRoutes, "the function has more routes to a tag than the limit (name a function lower down, or draw the tree, which shows each function once, or raise -limit)", "function", name, "limit", *limit)
		case routes.TooLong:
			return exitError, errors.New(tagCantSearchTooLong, "the search for the routes of the function took more steps than the limit allows, which a function whose calls come back to each other needs also when it has few routes (name a function lower down, or raise -limit)", "function", name, "limit", *limit)
		}
		out = strings.Join(list, "\n")
	} else {
		out = g.Tree(node)
	}
	if out != "" {
		out += "\n"
	}
	if _, err := fmt.Fprint(stdout, out); err != nil {
		return exitError, errors.NewErr(tagOutputWriteFailed, err)
	}
	return exitOK, nil
}

const cantUsage = "usage: varemara cant [-routes [-limit n]] [-backend native|c] [dir] <Func> | -lock [dir] <Func> | -lock -all [dir] | -check [dir]"

const (
	tagCantUsage      = "CantUsage"
	tagCantNoFunction = "CantNoFunction"
	tagCantSeveral    = "CantSeveral"

	tagCantTooManyRoutes = "CantTooManyRoutes"
	tagCantSearchTooLong = "CantSearchTooLong"
)
