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
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sametbrr/codeagent-kit/internal/discover"
	"github.com/sametbrr/codeagent-kit/internal/doctor"
	"github.com/sametbrr/codeagent-kit/internal/install"
	"github.com/sametbrr/codeagent-kit/internal/mcp"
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
	// router runs the router program with the given input and returns what
	// it printed and its exit code.
	router func(stdin string, args ...string) (string, int, error)
	// forward hands a command to the router with the terminal attached, for
	// commands that run long and print as they go.
	forward func(args []string) int
}

func (c cli) realForward(args []string) int {
	path := c.routerPath()
	if path == "" {
		fmt.Fprintf(c.err, "%s: CodeAgent Router is not installed. Run %s add router\n", c.name, c.name)
		return 1
	}
	cmd := exec.Command(path, args...)
	// The real stdin file, not the buffered reader: with a reader the child
	// would be waited on until stdin closes.
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, c.out, c.err
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode()
	}
	if err != nil {
		fmt.Fprintf(c.err, "%s: %v\n", c.name, err)
		return 1
	}
	return 0
}

// routerPath finds the router program. Apps start the kit with a short PATH,
// so the usual install folder is checked too.
func (c cli) routerPath() string {
	for _, m := range discover.Modules(c.env) {
		if m.ID == discover.Router && m.Installed && m.Source != discover.SourceSkill {
			return m.Path
		}
	}
	if p := filepath.Join(c.env.Home, ".local", "bin", "codeagent-router"); fileExists(p) {
		return p
	}
	return ""
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func (c cli) realRouter(stdin string, args ...string) (string, int, error) {
	path := c.routerPath()
	if path == "" {
		return "", 1, fmt.Errorf("CodeAgent Router is not installed. Run %s add router", c.name)
	}
	cmd := exec.Command(path, args...)
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return string(out), exit.ExitCode(), nil
	}
	return string(out), 0, err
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
	c.router = c.realRouter
	c.forward = c.realForward
	os.Exit(c.run(os.Args[1:]))
}

type options struct {
	json, yes, dryRun bool
	bundle, modules   string
	mode              string
	work, only        string
	sensitive         bool
	skip              []string
	args              []string
}

func (c cli) fail(format string, a ...any) int {
	fmt.Fprintf(c.err, c.name+": "+format+"\n", a...)
	return 2
}

func (c cli) run(args []string) int {
	// The router owns running tasks and their options; the kit passes them on.
	if len(args) > 0 && (args[0] == "run" || args[0] == "tasks" || args[0] == "catalog" || args[0] == "prefs") {
		return c.forward(args)
	}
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
		case a == "--sensitive":
			o.sensitive = true
		case a == "--dry-run":
			o.dryRun = true
		case flag == "--bundle" || flag == "--modules" || flag == "--mode" || flag == "--work" || flag == "--only" || flag == "--skip":
			if !inline {
				if i+1 >= len(args) {
					return c.fail("%s needs a value", flag)
				}
				i++
				value = args[i]
			}
			switch flag {
			case "--bundle":
				o.bundle = value
			case "--modules":
				o.modules = value
			case "--mode":
				if !slices.Contains(install.Modes, value) {
					return c.fail("unknown mode %q. Modes: %s", value, strings.Join(install.Modes, ", "))
				}
				o.mode = value
			case "--work":
				o.work = value
			case "--only":
				o.only = value
			case "--skip":
				o.skip = append(o.skip, value)
			}
		case a != "-" && strings.HasPrefix(a, "-"):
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
	case "connect", "disconnect":
		if len(rest) != 1 {
			return c.fail("name one app: claude-code, codex, antigravity, t3-code")
		}
		if command == "connect" {
			return c.connect(rest[0], o)
		}
		return c.disconnect(rest[0], o)
	case "status":
		if len(rest) > 0 {
			return c.fail("unexpected argument %q", rest[0])
		}
		return c.status(o)
	case "plan":
		if len(rest) != 1 {
			return c.fail("give the task in quotes, or - to read it from stdin")
		}
		return c.plan(rest[0], o)
	case "mode":
		if len(rest) > 1 {
			return c.fail("give one mode: %s", strings.Join(install.Modes, ", "))
		}
		return c.mode(rest, o)
	case "mcp":
		return c.mcp()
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
	if code := c.add(ids, o); code != 0 {
		return code
	}
	if o.dryRun {
		fmt.Fprintf(c.out, "Then it connects the agent apps it finds, in %s mode.\n", c.modeOr(o.mode))
		return 0
	}
	return c.connectAll(o)
}

func (c cli) modeOr(mode string) string {
	if mode == "" {
		return install.Mode(c.env.Home)
	}
	return mode
}

// connectAll connects every agent app on the machine, asking once how far
// they may go on their own.
func (c cli) connectAll(o options) int {
	mode := c.modeOr(o.mode)
	if o.mode == "" && !o.yes && c.terminal {
		fmt.Fprintf(c.out, `
When should your agent apps plan who does a task?
  1  off       only when you call /cakit-plan or /cakit-run
  2  suggest   they plan large or risky work and ask before handing it over
  3  auto      they decide on every task: model, prompt and handover, without asking
Choice (empty for %s): `, mode)
		line, _ := c.in.ReadString('\n')
		switch choice := strings.TrimSpace(line); choice {
		case "":
		case "1", "2", "3":
			mode = install.Modes[choice[0]-'1']
		default:
			if !slices.Contains(install.Modes, choice) {
				return c.fail("unknown mode %q. Modes: %s", choice, strings.Join(install.Modes, ", "))
			}
			mode = choice
		}
	}
	mods := discover.Modules(c.env)
	var plans []install.Plan
	for _, app := range discover.Apps(c.env) {
		if !app.Visible {
			continue
		}
		p, err := install.ConnectPlan(c.machine, app, mods, mode)
		if errors.Is(err, install.ErrConnected) || errors.Is(err, install.ErrNothingToConnect) {
			continue
		}
		if err != nil {
			fmt.Fprintf(c.err, "%s: %v\n", c.name, err)
			return 1
		}
		plans = append(plans, p)
	}
	if len(plans) == 0 && mode == install.Mode(c.env.Home) {
		fmt.Fprintln(c.out, "Your agent apps are connected.")
		return 0
	}
	fmt.Fprintf(c.out, "\nConnecting your apps in %s mode will run:\n", mode)
	// The first app also writes what they share, so later plans list it again.
	seen := map[string]bool{}
	for _, p := range plans {
		for _, a := range p.Actions {
			if text := a.Do.String(); !seen[text] {
				seen[text] = true
				fmt.Fprintf(c.out, "  %s\n", text)
			}
		}
	}
	fmt.Fprintln(c.out, "Your own skills, servers and settings are not changed.")
	if ok, code := c.confirm(o, "Proceed?"); !ok {
		return code
	}
	if err := install.SetMode(c.machine, mode, c.out); err != nil {
		fmt.Fprintf(c.err, "%s: %v\n", c.name, err)
		return 1
	}
	code := 0
	for _, p := range plans {
		app, _ := c.app(strings.TrimPrefix(p.Module, "connect/"))
		// Planned again: the apps before this one changed the machine.
		p, err := install.ConnectPlan(c.machine, app, mods, mode)
		if err == nil {
			err = install.Apply(c.machine, p, c.out)
		}
		if err != nil && !errors.Is(err, install.ErrConnected) {
			fmt.Fprintf(c.err, "%s: %s: %v\n", c.name, app.Name, err)
			code = 1
			continue
		}
		fmt.Fprintf(c.out, "✓ %s connected\n", app.Name)
	}
	fmt.Fprintln(c.out, "Restart your agent apps, then call /cakit-plan (in Codex: $cakit-plan).")
	return code
}

// mode shows or changes how far connected apps go on their own.
func (c cli) mode(rest []string, o options) int {
	current := install.Mode(c.env.Home)
	if len(rest) == 0 {
		fmt.Fprintf(c.out, "%s (connected: %s)\nModes: %s\n", current, strings.Join(install.Connected(c.env.Home), ", "), strings.Join(install.Modes, ", "))
		return 0
	}
	mode := rest[0]
	if !slices.Contains(install.Modes, mode) {
		return c.fail("unknown mode %q. Modes: %s", mode, strings.Join(install.Modes, ", "))
	}
	fmt.Fprintf(c.out, "Mode %s → %s. This rewrites only the codeagent-kit section in the instruction files of connected apps.\n", current, mode)
	if o.dryRun {
		return 0
	}
	if ok, code := c.confirm(o, "Proceed?"); !ok {
		return code
	}
	if err := install.SetMode(c.machine, mode, c.out); err != nil {
		fmt.Fprintf(c.err, "%s: %v\n", c.name, err)
		return 1
	}
	fmt.Fprintf(c.out, "✓ mode %s. New sessions use it.\n", mode)
	return 0
}

func (c cli) app(id string) (discover.App, bool) {
	for _, a := range discover.Apps(c.env) {
		if a.ID == id {
			return a, true
		}
	}
	return discover.App{}, false
}

func (c cli) connect(id string, o options) int {
	app, ok := c.app(id)
	if !ok {
		return c.fail("unknown app %q. Apps: claude-code, codex, antigravity, t3-code", id)
	}
	p, err := install.ConnectPlan(c.machine, app, discover.Modules(c.env), install.Mode(c.env.Home))
	switch {
	case errors.Is(err, install.ErrConnected):
		fmt.Fprintf(c.out, "%s is already connected.\n", app.Name)
		return 0
	case errors.Is(err, install.ErrNothingToConnect):
		fmt.Fprintf(c.out, "%s runs Claude Code, Codex and Antigravity and uses what they have. Connect those apps instead.\n", app.Name)
		return 0
	case err != nil:
		fmt.Fprintf(c.err, "%s: %v\n", c.name, err)
		return 1
	}
	fmt.Fprintf(c.out, "Connecting %s will run:\n", app.Name)
	for _, a := range p.Actions {
		fmt.Fprintf(c.out, "  %s\n", a.Do)
	}
	fmt.Fprintln(c.out, "Your own skills, servers and settings are not changed.")
	if o.dryRun {
		return 0
	}
	if ok, code := c.confirm(o, "Proceed?"); !ok {
		return code
	}
	if err := install.Apply(c.machine, p, c.out); err != nil {
		fmt.Fprintf(c.err, "%s: %v. Its completed steps were undone.\n", c.name, err)
		return 1
	}
	fmt.Fprintf(c.out, "✓ %s connected. Restart its session to load the changes.\n", app.Name)
	return 0
}

func (c cli) disconnect(id string, o options) int {
	app, ok := c.app(id)
	if !ok {
		return c.fail("unknown app %q. Apps: claude-code, codex, antigravity, t3-code", id)
	}
	steps, err := install.DisconnectSteps(c.machine, id)
	if errors.Is(err, install.ErrNotOurs) {
		fmt.Fprintf(c.out, "%s did not connect %s, so there is nothing to remove.\n", c.name, app.Name)
		return 1
	}
	if err != nil {
		fmt.Fprintf(c.err, "%s: %v\n", c.name, err)
		return 1
	}
	fmt.Fprintf(c.out, "Disconnecting %s will run:\n", app.Name)
	for _, s := range steps {
		fmt.Fprintf(c.out, "  %s\n", s)
	}
	if len(steps) == 0 {
		fmt.Fprintln(c.out, "  (nothing to undo; other connected apps still use the shared skill)")
	}
	if o.dryRun {
		return 0
	}
	if ok, code := c.confirm(o, "Proceed?"); !ok {
		return code
	}
	if err := install.Disconnect(c.machine, id, c.out); err != nil {
		fmt.Fprintf(c.err, "%s: %v\n", c.name, err)
		return 1
	}
	fmt.Fprintf(c.out, "✓ %s disconnected\n", app.Name)
	return 0
}

// status shows the modules and apps, then the quota the router reads.
func (c cli) status(o options) int {
	report := doctor.Build(c.env, version)
	if o.json {
		out := struct {
			doctor.Report
			Providers json.RawMessage `json:"providers,omitempty"`
		}{Report: report}
		if text, _, err := c.router("", "status", "--json"); err == nil {
			var r struct {
				Providers json.RawMessage `json:"providers"`
			}
			if json.Unmarshal([]byte(text), &r) == nil {
				out.Providers = r.Providers
			}
		}
		enc := json.NewEncoder(c.out)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		enc.Encode(out)
		return 0
	}
	report.Text(c.out)
	fmt.Fprintln(c.out, "\nQuota")
	text, _, err := c.router("", "status")
	if err != nil {
		fmt.Fprintf(c.out, "  %v\n", err)
		return 0
	}
	for _, line := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
		fmt.Fprintf(c.out, "  %s\n", line)
	}
	return 0
}

func (c cli) routerArgs(o options) []string {
	args := []string{"plan", "-"}
	if o.work != "" {
		args = append(args, "--work", o.work)
	}
	if o.sensitive {
		args = append(args, "--sensitive")
	}
	if o.only != "" {
		args = append(args, "--only", o.only)
	}
	for _, s := range o.skip {
		args = append(args, "--skip", s)
	}
	if o.json {
		args = append(args, "--json")
	}
	return args
}

// plan asks the router who should run a task. Nothing is sent to a provider.
func (c cli) plan(task string, o options) int {
	if task == "-" {
		data, _ := io.ReadAll(c.in)
		task = string(data)
	}
	text, code, err := c.router(task, c.routerArgs(o)...)
	if err != nil {
		fmt.Fprintf(c.err, "%s: %v\n", c.name, err)
		return 1
	}
	fmt.Fprint(c.out, text)
	return code
}

// mcp serves the read-only tools to an agent app.
func (c cli) mcp() int {
	object := func(props map[string]any, required ...string) map[string]any {
		s := map[string]any{"type": "object", "properties": props}
		if len(required) > 0 {
			s["required"] = required
		}
		return s
	}
	str := func(description string) map[string]any {
		return map[string]any{"type": "string", "description": description}
	}
	server := mcp.Server{Name: "codeagent-kit", Version: version, Tools: []mcp.Tool{
		{
			Name:        "status",
			Description: "Lists the CodeAgent modules and agent apps installed on this machine. Read-only.",
			Schema:      object(map[string]any{}),
			Call: func(map[string]any) (string, error) {
				data, err := json.MarshalIndent(doctor.Build(c.env, version), "", "  ")
				return string(data), err
			},
		},
		{
			Name:        "providers",
			Description: "Shows the quota left per provider (Claude, Codex, Antigravity) and when it was measured. Read-only; unknown, offline and stale are not the same as empty.",
			Schema:      object(map[string]any{}),
			Call: func(map[string]any) (string, error) {
				text, _, err := c.router("", "status", "--json")
				return text, err
			},
		},
		{
			Name:        "plan",
			Description: "Plans which provider, model and effort should run a task, from the kind of work and the quota left. Read-only: it starts nothing and sends nothing to a provider. Leave secrets out of the task text.",
			Schema: object(map[string]any{
				"task":      str("A short description of the task"),
				"work":      map[string]any{"type": "string", "enum": []string{"light", "routine", "large", "hard"}, "description": "light: a typo, a rename or a one-line change. routine: a clear fix or small feature. large: a big feature with clear boundaries. hard: an unknown cause or an open design. Routine when left out"},
				"sensitive": map[string]any{"type": "boolean", "description": "The task touches money, live data, permissions, a release or deletion. Adds a review; such wording is detected as well"},
				"only":      map[string]any{"type": "string", "enum": []string{"claudeAgent", "codex", "antigravity"}, "description": "Limit the plan to one provider"},
			}, "task"),
			Call: func(a map[string]any) (string, error) {
				task, _ := a["task"].(string)
				if strings.TrimSpace(task) == "" {
					return "", errors.New("task is required")
				}
				o := options{json: true}
				o.work, _ = a["work"].(string)
				o.sensitive, _ = a["sensitive"].(bool)
				o.only, _ = a["only"].(string)
				text, _, err := c.router(task, c.routerArgs(o)...)
				return text, err
			},
		},
	}}
	if err := server.Serve(c.in, c.out); err != nil {
		fmt.Fprintln(c.err, err)
		return 1
	}
	return 0
}

func (c cli) usage() {
	fmt.Fprintf(c.out, `%[1]s connects CodeAgent Sync, CodeAgent Router and Prompt Architect.
Each one works on its own; the kit finds the ones you have.

Usage:
  %[1]s doctor [--json]            Show installed modules and agent apps
  %[1]s setup [--bundle developer|full] [--modules a,b] [--mode off|suggest|auto]
                                   Install modules and connect your apps
  %[1]s add <module>...            Install modules, leaving the others as they are
  %[1]s remove <module>            Undo an install the kit made; settings and data are kept
  %[1]s connect <app>              Add the cakit skills, routing section and MCP server to an app
  %[1]s disconnect <app>           Remove only what connect added
  %[1]s mode [off|suggest|auto]    Show or change how far apps go on their own
  %[1]s status [--json]            Modules, apps and the quota left per provider
  %[1]s plan <task | -> [--work w] [--sensitive] [--only p] [--skip p] [--json]
                                   Plan who runs a task; nothing is sent to a provider
  %[1]s run <task | -> [--write] [--fallback] ...
                                   Run the plan in the provider's own program (router options apply)
  %[1]s run --resume <task-id>     Continue a task that stopped
  %[1]s tasks                      List the recorded tasks
  %[1]s catalog ...                Show or update the router's model catalog
  %[1]s prefs ...                  Show or change the router's preferences
  %[1]s mcp                        Serve status, providers and plan to an app (read-only)
  %[1]s version                    Show the version

Modules: %[2]s
Apps: claude-code, codex, antigravity, t3-code
setup, add, remove, connect, disconnect and mode show what they will run and ask first.
--yes answers yes, --dry-run only shows the steps.
`, c.name, strings.Join(discover.Known, ", "))
}
