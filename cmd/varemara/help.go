package main

import (
	"io"

	"github.com/rm4n0s/errors"
)

// printHelp is independent of the current directory and installed toolchains.
func printHelp(args []string, out io.Writer) error {
	if len(args) != 0 {
		return errors.New(tagHelpUsage, "usage: varemara --help")
	}
	if _, err := io.WriteString(out, commandHelp); err != nil {
		return errors.NewErr(tagOutputWriteFailed, err)
	}
	return nil
}

const tagHelpUsage = "HelpUsage"

const commandHelp = `Usage: varemara <command> [options] [arguments]

Build and run
  build       Compile a program (native by default)
  run         Build and run a program, passing arguments after --
  test        Run package tests
  transpile   Write a standalone C project

Inspect and verify
  cant        Show the errors a function can return
  grows       Show the outcomes a function can record
  routes      Check error and outcome route coverage
  destiny     Read a recording
  cover       Summarize coverage files
  prof        Read a profile
  stack       Estimate stack use
  manifest    Check a build manifest

Tools
  fmt         Format source files
  vet         Check for likely mistakes
  doc         Read package documentation
  get         Add a module dependency
  mod         Manage module dependencies
  lsp         Start the language server
  play        Start the local playground
  dev         Run compiler development tools
  version     Show compiler version and supported targets

Examples
  varemara build -o app .
  varemara build -release -lto -cc clang -o app .
  varemara run . -- arg
  varemara test .
  varemara routes .

Use varemara --version for the version alone or varemara --help for this list.
`
