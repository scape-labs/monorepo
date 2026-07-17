// Command dsl is the scape-labs deployment DSL CLI.
//
// TODO: move real subcommands (apply, diff, render) from scape-labs/dsl/cmd/dsl.
package main

import (
	"fmt"
	"os"

	"github.com/scape-labs/monorepo/libraries/dsl/internal/parser"
	"github.com/scape-labs/monorepo/libraries/dsl/internal/validate"
)

const usage = `dsl — compile and validate scape-labs service.yaml files

Usage:
  dsl validate [--strict] <service.yaml> [<service.yaml>...]

TODO: add subcommands: render, diff, apply.`

func main() {
	args := os.Args[1:]
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}

	switch args[0] {
	case "validate":
		os.Exit(runValidate(args[1:]))
	default:
		fmt.Fprintf(os.Stderr, "dsl: unknown command %q\n\n%s\n", args[0], usage)
		os.Exit(2)
	}
}

// runValidate parses and validates each given service.yaml, printing every
// violation. Returns 0 when all files pass, 1 otherwise.
func runValidate(args []string) int {
	files := make([]string, 0, len(args))
	for _, a := range args {
		if a == "--strict" {
			// TODO: strict mode — reject unknown fields once the parser
			// switches to yaml.v3 strict decoding.
			continue
		}
		files = append(files, a)
	}
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "dsl validate: no service.yaml given")
		return 2
	}

	failed := false
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "dsl validate: %v\n", err)
			failed = true
			continue
		}
		svc, err := parser.Parse(b)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: parse error: %v\n", f, err)
			failed = true
			continue
		}
		violations := validate.Validate(svc)
		for _, v := range violations {
			fmt.Fprintf(os.Stderr, "%s: %s: %s\n", f, v.Path, v.Message)
		}
		if len(violations) > 0 {
			failed = true
			continue
		}
		fmt.Printf("%s: OK\n", f)
	}
	if failed {
		return 1
	}
	return 0
}
