// codeagent-kit is the shared entry point for CodeAgent Sync, CodeAgent
// Router and Prompt Architect. It is also installed as cakit.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sametbrr/codeagent-kit/internal/discover"
	"github.com/sametbrr/codeagent-kit/internal/doctor"
	"github.com/sametbrr/codeagent-kit/internal/install"
)

// version is set at build time.
var version = "dev"

// bundles are the module sets setup offers.
var bundles = map[string][]string{
	"developer": {discover.Router, discover.Architect},
	"full":      {discover.Sync, discover.Router, discover.Architect},
}

type cli struct {
	name     string
	env      discover.Env
	machine  install.Machine
	in       *bufio.Reader
	out, err io.Writer
	terminal bool // a person can answer questions on in
}

func main() {
	name := filepath.Base(os.Args[0])
	env, err := discover.RealEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// A person can answer only on a real terminal; /dev/null is a character
	// device too.
	info, _ := os.Stdin.Stat()
	null, _ := os.Stat(os.DevNull)
	terminal := info != nil && info.Mode()&os.ModeCharDevice != 0 && !os.SameFile(info, null)
	c := cli{
		name: name, env: env, machine: install.RealMachine(env),
		in: bufio.NewReader(os.Stdin), out: os.Stdout, err: os.Stderr,
		terminal: terminal,
	}
	os.Exit(c.run(os.Args[1:]))
}

type options struct {
	json, yes, dryRun bool
	bundle, modules   string
	args              []string
}

func (c cli) fail(format string, a ...any) int {
	fmt.Fprintf(c.err, c.name+": "+format+"\n", a...)
	return 2
}

func (c cli) run(args []string) int {
	var o options
	for i := 0; i < len(args); i++ {
		a := args[i]
		flag, value, inline := strings.Cut(a, "=")
		switch {
		case a == "-h" || a == "--help" || a == "help":
			c.usage()
			return 0
		case a == "-v" || a == "--version" || a == "version":
			fmt.Fprintf(c.out, "%s version %s\n", c.name, version)
			return 0
		case a == "--json":
			o.json = true
		case a == "--yes" || a == "-y":
			o.yes = true
		case a == "--dry-run":
			o.dryRun = true
		case flag == "--bundle" || flag == "--modules":
			if !inline {
				if i+1 >= len(args) {
					return c.fail("%s needs a value", flag)
				}
				i++
				value = args[i]
			}
			if flag == "--bundle" {
				o.bundle = value
			} else {
				o.modules = value
			}
		case strings.HasPrefix(a, "-"):
			return c.fail("unknown option %q", a)
		default:
			o.args = append(o.args, a)
		}
	}
	if len(o.args) == 0 {
		c.usage()
		return 0
	}
	command, rest := o.args[0], o.args[1:]
	switch command {
	case "doctor":
		if len(rest) > 0 {
			return c.fail("unexpected argument %q", rest[0])
		}
		return c.doctor(o.json)
	case "add":
		if len(rest) == 0 {
			return c.fail("name the modules to add: %s", strings.Join(discover.Known, ", "))
		}
		return c.add(rest, o)
	case "remove":
		if len(rest) != 1 {
			return c.fail("name one module to remove: %s", strings.Join(discover.Known, ", "))
		}
		return c.remove(rest[0], o)
	case "setup":
		if len(rest) > 0 {
			return c.fail("unexpected argument %q", rest[0])
		}
		return c.setup(o)
	}
	return c.fail("unknown command %q. Run %s help.", command, c.name)
}

func (c cli) doctor(asJSON bool) int {
	report := doctor.Build(c.env, version)
	if asJSON {
		enc := json.NewEncoder(c.out)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		if err := enc.Encode(report); err != nil {
			fmt.Fprintln(c.err, err)
			return 1
		}
	} else {
		report.Text(c.out)
	}
	if !report.OK {
		return 1
	}
	return 0
}

// confirm asks before changing the machine. Without a terminal the answer
// must come from --yes.
func (c cli) confirm(o options, question string) (bool, int) {
	if o.yes {
		return true, 0
	}
	if !c.terminal {
		fmt.Fprintf(c.out, "\nNothing was changed. Run again with --yes to apply.\n")
		return false, 2
	}
	fmt.Fprintf(c.out, "\n%s [y/N] ", question)
	line, _ := c.in.ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes", "e", "evet":
		return true, 0
	}
	fmt.Fprintln(c.out, "Nothing was changed.")
	return false, 0
}

func (c cli) add(ids []string, o options) int {
	mods := discover.Modules(c.env)
	var plans []install.Plan
	for _, id := range ids {
		i := slices.IndexFunc(mods, func(m discover.Module) bool { return m.ID == id })
		if i < 0 || !slices.Contains(discover.Known, id) {
			return c.fail("unknown module %q. Modules: %s", id, strings.Join(discover.Known, ", "))
		}
		p, err := install.NewPlan(c.machine, mods[i])
		if errors.Is(err, install.ErrInstalled) {
			fmt.Fprintf(c.out, "%s is already installed.\n", mods[i].Name)
			continue
		}
		if err != nil {
			fmt.Fprintf(c.err, "%s: %v\n", c.name, err)
			return 1
		}
		plans = append(plans, p)
	}
	if len(plans) == 0 {
		return 0
	}
	fmt.Fprintln(c.out, "This will run:")
	for _, p := range plans {
		for _, a := range p.Actions {
			fmt.Fprintf(c.out, "  %s\n", a.Do)
		}
	}
	if o.dryRun {
		return 0
	}
	if ok, code := c.confirm(o, "Proceed?"); !ok {
		return code
	}
	for _, p := range plans {
		if err := install.Apply(c.machine, p, c.out); err != nil {
			fmt.Fprintf(c.err, "%s: %v. Its completed steps were undone.\n", c.name, err)
			return 1
		}
	}
	// Report what is there now: a binary outside PATH would not be found.
	after := discover.Modules(c.env)
	code := 0
	for _, p := range plans {
		i := slices.IndexFunc(after, func(m discover.Module) bool { return m.ID == p.Module })
		if after[i].Installed {
			fmt.Fprintf(c.out, "✓ %s %s\n", after[i].Name, after[i].Version)
			continue
		}
		fmt.Fprintf(c.out, "! %s was installed but is not found. Check that %s is on PATH.\n",
			p.Name, filepath.Join(c.env.Home, ".local", "bin"))
		code = 1
	}
	if slices.ContainsFunc(plans, func(p install.Plan) bool { return p.Module == discover.Architect }) {
		fmt.Fprintln(c.out, "Restart the agent app session to load the new plugin.")
	}
	return code
}

func (c cli) remove(id string, o options) int {
	if !slices.Contains(discover.Known, id) {
		return c.fail("unknown module %q. Modules: %s", id, strings.Join(discover.Known, ", "))
	}
	steps, err := install.Undo(c.machine, id)
	if errors.Is(err, install.ErrNotOurs) {
		fmt.Fprintf(c.out, "%s did not install %s, so it leaves it in place. Remove it with its own uninstaller.\n", c.name, id)
		return 1
	}
	if err != nil {
		fmt.Fprintf(c.err, "%s: %v\n", c.name, err)
		return 1
	}
	fmt.Fprintln(c.out, "This will run:")
	for _, s := range steps {
		fmt.Fprintf(c.out, "  %s\n", s)
	}
	fmt.Fprintln(c.out, "The module's own configuration and data are kept.")
	if o.dryRun {
		return 0
	}
	if ok, code := c.confirm(o, "Proceed?"); !ok {
		return code
	}
	if err := install.Remove(c.machine, id, c.out); err != nil {
		fmt.Fprintf(c.err, "%s: %v\n", c.name, err)
		return 1
	}
	fmt.Fprintf(c.out, "✓ %s removed\n", id)
	return 0
}

func (c cli) setup(o options) int {
	var ids []string
	switch {
	case o.bundle != "" && o.modules != "":
		return c.fail("use --bundle or --modules, not both")
	case o.bundle != "":
		b, ok := bundles[o.bundle]
		if !ok {
			return c.fail("unknown bundle %q. Bundles: developer, full", o.bundle)
		}
		ids = b
	case o.modules != "":
		ids = strings.Split(o.modules, ",")
	default:
		doctor.Build(c.env, version).Text(c.out)
		fmt.Fprintf(c.out, `
What to install:
  1  developer   CodeAgent Router + Prompt Architect
  2  full        CodeAgent Sync + CodeAgent Router + Prompt Architect
  or module names separated by commas (%s)
`, strings.Join(discover.Known, ", "))
		if !c.terminal {
			fmt.Fprintf(c.out, "\nRun %[1]s setup --bundle developer, or %[1]s setup --modules <names>.\n", c.name)
			return 2
		}
		fmt.Fprint(c.out, "\nChoice (empty to leave): ")
		line, _ := c.in.ReadString('\n')
		switch choice := strings.TrimSpace(line); choice {
		case "":
			fmt.Fprintln(c.out, "Nothing was changed.")
			return 0
		case "1", "developer":
			ids = bundles["developer"]
		case "2", "full":
			ids = bundles["full"]
		default:
			ids = strings.Split(choice, ",")
		}
	}
	for i := range ids {
		ids[i] = strings.TrimSpace(ids[i])
	}
	return c.add(ids, o)
}

func (c cli) usage() {
	fmt.Fprintf(c.out, `%[1]s connects CodeAgent Sync, CodeAgent Router and Prompt Architect.
Each one works on its own; the kit finds the ones you have.

Usage:
  %[1]s doctor [--json]            Show installed modules and agent apps
  %[1]s setup [--bundle developer|full] [--modules a,b]
                                   Choose and install modules
  %[1]s add <module>...            Install modules, leaving the others as they are
  %[1]s remove <module>            Undo an install the kit made; settings and data are kept
  %[1]s version                    Show the version

Modules: %[2]s
add, remove and setup show what they will run and ask first.
--yes answers yes, --dry-run only shows the steps.
`, c.name, strings.Join(discover.Known, ", "))
}
