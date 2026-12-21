// codeagent-kit is the shared entry point for CodeAgent Sync, CodeAgent
// Router and Prompt Architect. It is also installed as cakit.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sametbrr/codeagent-kit/internal/discover"
	"github.com/sametbrr/codeagent-kit/internal/doctor"
)

// version is set at build time.
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	name := filepath.Base(os.Args[0])
	var command string
	var asJSON bool
	for _, a := range args {
		switch a {
		case "--json":
			asJSON = true
		case "-h", "--help", "help":
			usage(name)
			return 0
		case "-v", "--version", "version":
			fmt.Printf("%s version %s\n", name, version)
			return 0
		default:
			if command != "" || a == "" || a[0] == '-' {
				fmt.Fprintf(os.Stderr, "%s: unexpected argument %q\n", name, a)
				return 2
			}
			command = a
		}
	}
	switch command {
	case "":
		usage(name)
		return 0
	case "doctor":
		return runDoctor(asJSON)
	}
	fmt.Fprintf(os.Stderr, "%s: unknown command %q. Run %s help.\n", name, command, name)
	return 2
}

func runDoctor(asJSON bool) int {
	env, err := discover.RealEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	report := doctor.Build(env, version)
	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		if err := enc.Encode(report); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	} else {
		report.Text(os.Stdout)
	}
	if !report.OK {
		return 1
	}
	return 0
}

func usage(name string) {
	fmt.Printf(`%[1]s connects CodeAgent Sync, CodeAgent Router and Prompt Architect.
Each one works on its own; the kit finds the ones you have.

Usage:
  %[1]s doctor [--json]   Show installed modules and agent apps
  %[1]s version           Show the version
`, name)
}
