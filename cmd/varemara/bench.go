package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
)

// benchPackages is the number of packages that the functions of a program of
// "dev gen-bench" are divided into.
const benchPackages = 10

// devGenBench runs "varemara dev gen-bench -funcs N -o dir": it writes a
// program with N functions in ten packages into the directory dir, for
// scripts/bench-compile.sh. The functions are of five kinds: a loop with
// arithmetic, a struct, an array, an error that is made and handled, and a
// closure. They call each other in chains of ten. main calls every chain and
// prints one number, which depends on what all of them do, so two programs
// that print the same were compiled to the same.
func devGenBench(args []string) (int, error) {
	fs := flag.NewFlagSet("gen-bench", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	funcs := fs.Int("funcs", 1000, "")
	dir := fs.String("o", "", "")
	if err := fs.Parse(args); err != nil {
		return exitError, errors.NewErr(tagDevUsage, err).SetMetadata("subcommand", "gen-bench")
	}
	if fs.NArg() > 0 || *dir == "" || *funcs < 10*benchPackages {
		return exitError, errors.New(tagDevUsage, "usage: varemara dev gen-bench -funcs <100 or more> -o <directory>", "subcommand", "gen-bench")
	}
	files := map[string]string{
		build.ModFile: "module example.com/bench\n",
		"main.vare":   benchMain(),
	}
	for p := range benchPackages {
		files[fmt.Sprintf("p%d/p.vare", p)] = benchPackage(p, *funcs/benchPackages)
	}
	for name, content := range files {
		path := filepath.Join(*dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return exitError, errors.NewErr(tagBenchWriteFailed, err).SetMetadata("file", path)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return exitError, errors.NewErr(tagBenchWriteFailed, err).SetMetadata("file", path)
		}
	}
	return exitOK, nil
}

// benchMain is the package main of the program.
func benchMain() string {
	var b strings.Builder
	b.WriteString("package main\n\nimport (\n")
	for p := range benchPackages {
		fmt.Fprintf(&b, "\t\"example.com/bench/p%d\"\n", p)
	}
	b.WriteString(")\n\nfunc main() {\n\tsum := 0\n")
	for p := range benchPackages {
		fmt.Fprintf(&b, "\tsum = sum*31 + p%d.Run(%d)\n", p, p+3)
	}
	b.WriteString("\tprintln(sum)\n}\n")
	return b.String()
}

// benchPackage is the package p of the program, with n functions.
func benchPackage(p, n int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "package p%d\n\ntype pair struct {\n\ta, b int\n}\n", p)
	for i := range n {
		// The function before this one, but for the first of a chain.
		next := "x"
		if i%10 != 0 {
			next = fmt.Sprintf("f%d(x - 1)", i-1)
		}
		switch i % 5 {
		case 0:
			fmt.Fprintf(&b, "\nfunc f%d(x int) int {\n\ts := %d\n\tfor i := 0; i < (x & 7); i++ {\n\t\ts += i*x ^ %d\n\t\tif s > 100000 {\n\t\t\ts %%= 1000\n\t\t}\n\t}\n\treturn s + %s\n}\n", i, i, i, next)
		case 1:
			fmt.Fprintf(&b, "\nfunc f%d(x int) int {\n\tp := pair{a: x, b: %d}\n\tp.a += p.b\n\tif p.a%%2 == 0 {\n\t\tp.b = p.a - x\n\t}\n\treturn p.a*3 + p.b + %s\n}\n", i, i, next)
		case 2:
			fmt.Fprintf(&b, "\nfunc f%d(x int) int {\n\tvar a [8]int\n\tfor i := range a {\n\t\ta[i] = x + i*%d\n\t}\n\treturn a[x&7] + %s\n}\n", i, i, next)
		case 3:
			fmt.Fprintf(&b, "\nfunc e%d(x int) int cant Odd%d {\n\tif x%%2 != 0 {\n\t\tfail Odd%d(\"an odd number\", x: x)\n\t}\n\treturn x + %d\n}\n", i, p, p, i)
			fmt.Fprintf(&b, "\nfunc f%d(x int) int {\n\tv, err := e%d(x)\n\tif err != nil {\n\t\tv = -%d\n\t}\n\treturn v + %s\n}\n", i, i, i, next)
		default:
			fmt.Fprintf(&b, "\nfunc f%d(x int) int {\n\tadd := func(y int) int { return x*y + %d }\n\treturn add(3) + %s\n}\n", i, i, next)
		}
	}
	b.WriteString("\n// Run calls every function of the package.\nfunc Run(x int) int {\n\tsum := 0\n")
	for i := 9; i < n; i += 10 {
		fmt.Fprintf(&b, "\tsum = sum*7 + f%d(x)\n", i)
	}
	if n%10 != 0 {
		fmt.Fprintf(&b, "\tsum = sum*7 + f%d(x)\n", n-1)
	}
	b.WriteString("\treturn sum\n}\n")
	return b.String()
}

const tagBenchWriteFailed = "BenchWriteFailed"
