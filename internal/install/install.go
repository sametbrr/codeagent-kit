// Package install adds and removes the kit's modules. It runs each module's
// own installer and records what it did, so removing a module undoes only
// what the kit added.
package install

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/sametbrr/codeagent-kit/internal/discover"
)

// Step is one thing the kit does on the machine: run a command or delete a file.
type Step struct {
	Note    string   `json:"note"`
	Command []string `json:"command,omitempty"`
	Env     []string `json:"env,omitempty"`    // added to the command's environment
	Remove  string   `json:"remove,omitempty"` // file or link to delete
	// RemoveDir deletes a skill folder the kit created.
	RemoveDir string `json:"removeDir,omitempty"`
	// Link creates the symbolic link Link pointing at Target.
	Link   string `json:"link,omitempty"`
	Target string `json:"target,omitempty"`
	// CopyFrom copies a folder to CopyTo.
	CopyFrom string `json:"copyFrom,omitempty"`
	CopyTo   string `json:"copyTo,omitempty"`
	// Skill writes the kit's skill of that name into SkillDir.
	Skill    string `json:"skill,omitempty"`
	SkillDir string `json:"skillDir,omitempty"`
	// Block writes the routing section for Mode into an instruction file;
	// Unblock removes it.
	Block   string `json:"block,omitempty"`
	Mode    string `json:"mode,omitempty"`
	Unblock string `json:"unblock,omitempty"`
	// Shared steps undo something several apps use. They run only when the
	// last app that needs it is disconnected.
	Shared bool `json:"shared,omitempty"`
	// Soft steps may fail without stopping the plan, such as adding a
	// marketplace that is already there.
	Soft bool `json:"soft,omitempty"`
}

// String is the step as a person would type it.
func (s Step) String() string {
	switch {
	case s.Remove != "":
		return "rm " + s.Remove
	case s.RemoveDir != "":
		return "rm -r " + s.RemoveDir
	case s.Link != "":
		return "ln -s " + s.Target + " " + s.Link
	case s.CopyFrom != "":
		return "cp -R " + s.CopyFrom + " " + s.CopyTo
	case s.Skill != "":
		return "write the " + s.Skill + " skill to " + s.SkillDir
	case s.Block != "":
		return "write the routing section (" + s.Mode + ") in " + s.Block
	case s.Unblock != "":
		return "remove the routing section from " + s.Unblock
	}
	return strings.Join(append(slices.Clone(s.Env), s.Command...), " ")
}

// Action is a step and the step that undoes it.
type Action struct {
	Do   Step
	Undo *Step
}

// Plan is what adding one module will do.
type Plan struct {
	Module  string
	Name    string
	Actions []Action
}

// Machine is where the steps run. Tests replace Exec and Output.
type Machine struct {
	Home     string
	KitPath  string // the kit's own program, registered with apps as an MCP server
	LookPath func(name string) (string, error)
	Exec     func(s Step, out io.Writer) error
	// Output runs a read-only command and returns what it printed.
	Output func(name string, args ...string) (string, error)
}

// RealMachine runs the steps on this machine.
func RealMachine(e discover.Env) Machine {
	kit, _ := os.Executable()
	if real, err := filepath.EvalSymlinks(kit); err == nil {
		kit = real // register the program itself, not the cakit link
	}
	return Machine{Home: e.Home, KitPath: kit, LookPath: e.LookPath, Exec: execStep, Output: output}
}

func output(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	return string(out), err
}

// managedDirs are the only folder names RemoveDir deletes.
var managedDirs = append([]string{"codeagent-router", "prompt-architect"}, Skills...)

func execStep(s Step, out io.Writer) error {
	switch {
	case s.Remove != "":
		err := os.Remove(s.Remove)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	case s.RemoveDir != "":
		if !slices.Contains(managedDirs, filepath.Base(s.RemoveDir)) {
			return fmt.Errorf("refusing to delete %s", s.RemoveDir)
		}
		return os.RemoveAll(s.RemoveDir)
	case s.Link != "":
		if err := os.MkdirAll(filepath.Dir(s.Link), 0o755); err != nil {
			return err
		}
		return os.Symlink(s.Target, s.Link)
	case s.CopyFrom != "":
		return os.CopyFS(s.CopyTo, os.DirFS(s.CopyFrom))
	case s.Skill != "":
		return writeSkill(s.Skill, s.SkillDir)
	case s.Block != "":
		return writeBlock(s.Block, s.Mode)
	case s.Unblock != "":
		return removeBlock(s.Unblock)
	}
	cmd := exec.Command(s.Command[0], s.Command[1:]...)
	cmd.Env = append(os.Environ(), s.Env...)
	cmd.Stdout, cmd.Stderr = out, out
	return cmd.Run()
}

func (m Machine) has(tool string) bool {
	_, err := m.LookPath(tool)
	return err == nil
}

// ErrInstalled means the module is already on the machine.
var ErrInstalled = errors.New("already installed")

// ErrNotOurs means the kit did not install the module, so it will not remove it.
var ErrNotOurs = errors.New("not installed by codeagent-kit")

const (
	marketplace   = "sametbrr/skill-hub"
	architectSpec = "prompt-architect@skill-hub"
	routerPackage = "github.com/sametbrr/codeagent-router/cmd/codeagent-router@latest"
	routerScript  = "https://raw.githubusercontent.com/sametbrr/codeagent-router/main/install.sh"
)

// NewPlan lists the steps that add a module. mod is the module's current
// state from discovery.
func NewPlan(m Machine, mod discover.Module) (Plan, error) {
	p := Plan{Module: mod.ID, Name: mod.Name}
	switch mod.ID {
	case discover.Sync:
		if mod.Installed {
			return p, ErrInstalled
		}
		if !m.has("npm") {
			return p, errors.New("CodeAgent Sync is installed with npm, which was not found. Install Node.js, or see https://github.com/sametbrr/codeagent-sync for other ways")
		}
		p.Actions = []Action{{
			Do:   Step{Note: "Install CodeAgent Sync", Command: []string{"npm", "install", "-g", "codeagent-sync"}},
			Undo: &Step{Note: "Uninstall CodeAgent Sync", Command: []string{"npm", "uninstall", "-g", "codeagent-sync"}},
		}}
	case discover.Router:
		if mod.Installed && mod.Source != discover.SourceSkill {
			return p, ErrInstalled
		}
		// The released binary needs nothing else on the machine; building
		// with Go is the fallback where the install script cannot run.
		bin := filepath.Join(m.Home, ".local", "bin")
		do := Step{Note: "Download CodeAgent Router into " + bin, Command: []string{"sh", "-c", "curl -fsSL " + routerScript + " | sh"}, Env: []string{"INSTALL_DIR=" + bin}}
		if !m.has("curl") || !m.has("sh") {
			if !m.has("go") {
				return p, errors.New("CodeAgent Router is downloaded with curl or built with Go, and neither was found. Download it from https://github.com/sametbrr/codeagent-router/releases")
			}
			do = Step{Note: "Build CodeAgent Router into " + bin, Command: []string{"go", "install", routerPackage}, Env: []string{"GOBIN=" + bin}}
		}
		p.Actions = []Action{{
			Do:   do,
			Undo: &Step{Note: "Delete the CodeAgent Router binary", Remove: filepath.Join(bin, "codeagent-router")},
		}}
	case discover.Architect:
		hosts := []struct{ app, tool, add, remove string }{
			{"claude-code", "claude", "install", "uninstall"},
			{"codex", "codex", "add", "remove"},
		}
		found := false
		for _, h := range hosts {
			if !m.has(h.tool) {
				continue
			}
			found = true
			if slices.Contains(mod.Hosts, h.app) {
				continue
			}
			p.Actions = append(p.Actions,
				Action{Do: Step{Note: "Add the skill-hub marketplace to " + h.app, Command: []string{h.tool, "plugin", "marketplace", "add", marketplace}, Soft: true}},
				Action{
					Do:   Step{Note: "Install Prompt Architect in " + h.app, Command: []string{h.tool, "plugin", h.add, architectSpec}},
					Undo: &Step{Note: "Remove Prompt Architect from " + h.app, Command: []string{h.tool, "plugin", h.remove, architectSpec}},
				})
		}
		if !found {
			return p, errors.New("Prompt Architect is a plugin for Claude Code and Codex, and neither was found")
		}
		if len(p.Actions) == 0 {
			return p, ErrInstalled
		}
	default:
		return p, fmt.Errorf("the kit does not know how to install %q", mod.ID)
	}
	return p, nil
}

// Apply runs a plan. When a step fails, the steps already done are undone
// and nothing is recorded.
func Apply(m Machine, p Plan, out io.Writer) error {
	var undo []Step
	for _, a := range p.Actions {
		fmt.Fprintf(out, "→ %s\n  %s\n", a.Do.Note, a.Do)
		if err := m.Exec(a.Do, out); err != nil {
			if a.Do.Soft {
				fmt.Fprintf(out, "  skipped: %v\n", err)
				continue
			}
			for i := len(undo) - 1; i >= 0; i-- {
				fmt.Fprintf(out, "← %s\n  %s\n", undo[i].Note, undo[i])
				if uerr := m.Exec(undo[i], out); uerr != nil {
					fmt.Fprintf(out, "  could not undo: %v\n", uerr)
				}
			}
			return fmt.Errorf("%s failed: %w", a.Do.Note, err)
		}
		if a.Undo != nil {
			undo = append(undo, *a.Undo)
		}
	}
	st, err := load(m.Home)
	if err != nil {
		return err
	}
	// Keep earlier undo steps: a second add may cover an app the first one did not.
	rec := st.Modules[p.Module]
	rec.InstalledAt = time.Now().UTC().Format(time.RFC3339)
	rec.Undo = append(rec.Undo, undo...)
	st.Modules[p.Module] = rec
	return st.save(m.Home)
}

// Undo returns the steps that remove a module the kit installed.
func Undo(m Machine, id string) ([]Step, error) {
	st, err := load(m.Home)
	if err != nil {
		return nil, err
	}
	rec, ok := st.Modules[id]
	if !ok {
		return nil, ErrNotOurs
	}
	steps := slices.Clone(rec.Undo)
	slices.Reverse(steps)
	return steps, nil
}

// Remove undoes what the kit did to add a module. The module's own
// configuration and data are left in place.
func Remove(m Machine, id string, out io.Writer) error {
	steps, err := Undo(m, id)
	if err != nil {
		return err
	}
	var failed []string
	for _, s := range steps {
		fmt.Fprintf(out, "→ %s\n  %s\n", s.Note, s)
		if err := m.Exec(s, out); err != nil {
			failed = append(failed, fmt.Sprintf("%s: %v", s.Note, err))
		}
	}
	if len(failed) > 0 {
		return errors.New(strings.Join(failed, "; "))
	}
	st, err := load(m.Home)
	if err != nil {
		return err
	}
	delete(st.Modules, id)
	return st.save(m.Home)
}

// StateFile records what the kit installed, under the home directory.
const StateFile = ".codeagent-kit/state.json"

type record struct {
	InstalledAt string `json:"installedAt"`
	Undo        []Step `json:"undo"`
}

type state struct {
	SchemaVersion int               `json:"schemaVersion"`
	Mode          string            `json:"mode,omitempty"`
	Modules       map[string]record `json:"modules"`
}

func load(home string) (state, error) {
	st := state{SchemaVersion: 1, Modules: map[string]record{}}
	data, err := os.ReadFile(filepath.Join(home, StateFile))
	if errors.Is(err, os.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	if err := json.Unmarshal(data, &st); err != nil {
		return st, fmt.Errorf("%s is not valid JSON: %w", filepath.Join(home, StateFile), err)
	}
	if st.Modules == nil {
		st.Modules = map[string]record{}
	}
	return st, nil
}

func (st state) save(home string) error {
	path := filepath.Join(home, StateFile)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
