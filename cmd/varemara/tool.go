package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
)

// A tool is a command of varemara that is a program in Varemara (SPEC §25): a
// package of the module tools, which the compiler carries inside itself. The
// first call builds it and keeps the program in the cache under the hash of
// the compiler; every call after that only runs it.
type tool struct {
	name string   // the name of the command: "fmt"
	dir  string   // the package of the module tools: "fmt", or "mod" for "get"
	args []string // the arguments that go in front of those of the user

	// internal says that no user can call it: the compiler starts it itself
	// (fuzz, by "test -fuzz"), and "varemara <name>" is an unknown command.
	internal bool

	// group says that the tool starts programs of its own (play runs those
	// of its page): it runs as the leader of a process group, which a signal
	// to the compiler ends whole (runProgramGroup).
	group bool
}

// tools is the table of the tools that the compiler has. Each of the steps that
// write a tool adds its row: fmt (tools/fmt), vet, doc, routes, prof, get (tools/mod,
// with the argument get in front), mod, lsp and play. A name that is not here
// is no command.
var tools = []tool{
	{name: "fmt", dir: "fmt"},
	{name: "vet", dir: "vet"},
	{name: "doc", dir: "doc"},
	{name: "routes", dir: "routes"},
	{name: "prof", dir: "prof"},
	{name: "mod", dir: "mod"},
	{name: "get", dir: "mod", args: []string{"get"}},
	{name: "lsp", dir: "lsp"},
	{name: "play", dir: "play", group: true},
	{name: "fuzz", dir: "fuzz", internal: true},
}

// lookupTool returns the row for a command name in table.
func lookupTool(table []tool, name string) (tool, bool) {
	i := slices.IndexFunc(table, func(t tool) bool { return t.name == name })
	if i < 0 {
		return tool{}, false
	}
	return table[i], true
}

// toolHost returns the host for the compiler that is running: its file, and the
// cache of the user.
func toolHost() (*build.ToolHost, error) {
	compiler, err := os.Executable()
	if err != nil {
		return nil, errors.NewErr(build.TagCompilerUnreadable, err)
	}
	return build.NewToolHost(compiler, build.UserCache())
}

// runTool runs the command name when table has a row of that name, and reports
// whether it has: a name that is not there is no command of the table and the
// caller goes on to say "unknown command".
func runTool(ctx context.Context, table []tool, name string, args []string, stdout, stderr io.Writer) (int, bool, error) {
	t, ok := lookupTool(table, name)
	if !ok || t.internal {
		return 0, false, nil
	}
	host, err := toolHost()
	if err != nil {
		return exitError, true, err
	}
	host.Context = ctx
	code, err := cmdTool(host, t, args, stdout, stderr)
	return code, true, err
}

// cmdTool runs "varemara <tool> [arguments]": it builds the package of the
// tool when the cache has no program of it for this compiler, and runs the
// program with the arguments of the row and then those of the user, in the
// current directory, with the standard input and outputs of the command and
// the variables VAREMARA and VAREMARA_STD (build.EnvCompiler, build.EnvStd).
// The exit code of the command is the exit code of the tool. It fails with the
// tags of ToolHost.Build, Source and Std, and ProgramStartFailed.
func cmdTool(host *build.ToolHost, t tool, args []string, stdout, stderr io.Writer) (int, error) {
	return cmdToolWith(host, t, args, stdout, stderr, t.runner())
}

// A programRunner is runProgram or runProgramGroup.
type programRunner func(ctx context.Context, path, dir string, args, env []string, stdout, stderr io.Writer) (int, error)

// runner is the function that runs the program of the tool: runProgramGroup
// for a tool of the row group, runProgram for the others.
func (t tool) runner() programRunner {
	if t.group {
		return runProgramGroup
	}
	return runProgram
}

// cmdToolWith is cmdTool with the function that runs the program of the tool
// (runProgram, or runProgramGroup for a tool that starts processes of its own).
func cmdToolWith(host *build.ToolHost, t tool, args []string, stdout, stderr io.Writer, run programRunner) (int, error) {
	program, _, err := host.Build(t.dir)
	if err != nil {
		return exitError, err
	}
	stdDir, err := host.Std()
	if err != nil {
		return exitError, err
	}
	ctx := host.Context
	if ctx == nil {
		ctx = context.Background()
	}
	return run(ctx, program, "", append(slices.Clone(t.args), args...), host.Env(stdDir), stdout, stderr)
}

// devTool runs "varemara dev tool <name>": it builds the tool, or the package
// under tools/internal with that name (which is no command), and writes the
// path of its program, and on a second line "built" or "cached". It fails with
// the tag UnknownCommand for a name that is neither.
func devTool(host *build.ToolHost, table []tool, name string, stdout io.Writer) (int, error) {
	pkg := ""
	if t, ok := lookupTool(table, name); ok {
		pkg = t.dir
	} else if host.Has("internal/" + name) {
		pkg = "internal/" + name
	} else {
		return exitError, errors.New(tagUnknownCommand, "unknown command", "command", name)
	}
	program, built, err := host.Build(pkg)
	if err != nil {
		return exitError, err
	}
	state := "cached"
	if built {
		state = "built"
	}
	if _, err := fmt.Fprintf(stdout, "%s\n%s\n", program, state); err != nil {
		return exitError, errors.NewErr(tagOutputWriteFailed, err)
	}
	return exitOK, nil
}
