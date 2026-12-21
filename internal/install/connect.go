package install

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sametbrr/codeagent-kit/internal/discover"
)

// MCPName is the name the kit registers itself under in an app.
const MCPName = "codeagent-kit"

const connectPrefix = "connect/"

// ErrConnected means the app already has everything the kit would add.
var ErrConnected = errors.New("already connected")

// ErrNothingToConnect means the app takes no connection of its own.
var ErrNothingToConnect = errors.New("nothing to connect")

var appTools = map[string]string{"claude-code": "claude", "codex": "codex", "antigravity": "agy"}

func exists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

// SharedSkills is the folder Codex, Antigravity and other Agent Skills
// clients read, under the home directory.
const SharedSkills = ".agents/skills"

// ConnectPlan lists the steps that make the installed modules usable inside
// an app: the kit's skills, the routing section for mode, the read-only MCP
// server, and Prompt Architect where the app has no plugin for it. Only what
// the kit wrote itself is ever replaced.
func ConnectPlan(m Machine, app discover.App, mods []discover.Module, mode string) (Plan, error) {
	p := Plan{Module: connectPrefix + app.ID, Name: app.Name}
	if !app.Visible {
		return p, fmt.Errorf("%s was not found on this machine", app.Name)
	}
	tool, ok := appTools[app.ID]
	if !ok {
		return p, ErrNothingToConnect
	}
	st, err := load(m.Home)
	if err != nil {
		return p, err
	}
	mod := func(id string) discover.Module {
		i := slices.IndexFunc(mods, func(x discover.Module) bool { return x.ID == id })
		if i < 0 {
			return discover.Module{}
		}
		return mods[i]
	}

	if r := mod(discover.Router); r.Installed && r.Source != discover.SourceSkill {
		hub := filepath.Join(m.Home, SharedSkills)
		for _, name := range Skills {
			dir := filepath.Join(hub, name)
			current, _ := os.ReadFile(filepath.Join(dir, "SKILL.md"))
			do := Step{Note: "Install the " + name + " skill", Skill: name, SkillDir: dir}
			switch {
			case !exists(dir):
				p.Actions = append(p.Actions, Action{
					Do:   do,
					Undo: &Step{Note: "Delete the " + name + " skill", RemoveDir: dir, Shared: true},
				})
			case string(current) != string(skillText(name)) && st.undoes(func(s Step) bool { return s.RemoveDir == dir }):
				// Written by an older kit: refresh it. Its undo is already recorded.
				do.Note = "Update the " + name + " skill"
				p.Actions = append(p.Actions, Action{Do: do})
			}
			link := filepath.Join(m.Home, ".claude", "skills", name)
			if app.ID == "claude-code" && !exists(link) {
				p.Actions = append(p.Actions, Action{
					Do:   Step{Note: "Link " + name + " into Claude Code", Link: link, Target: filepath.Join("..", "..", SharedSkills, name)},
					Undo: &Step{Note: "Remove the " + name + " link from Claude Code", Remove: link},
				})
			}
		}
		if rel, ok := instructionFiles[app.ID]; ok && mode != ModeOff {
			file := filepath.Join(m.Home, rel)
			text, err := readOptional(file)
			if err != nil {
				return p, err
			}
			_, inside, _, _, err := splitBlock(text)
			if err != nil {
				return p, fmt.Errorf("%s: %w", file, err)
			}
			if inside != block(mode) {
				a := Action{Do: Step{Note: "Tell " + app.Name + " when to plan by itself", Block: file, Mode: mode}}
				if !st.undoes(func(s Step) bool { return s.Unblock == file }) {
					undo := unblockStep(file)
					a.Undo = &undo
				}
				p.Actions = append(p.Actions, a)
			}
		}
	}

	if a := mod(discover.Architect); app.ID == "antigravity" && a.Source == discover.SourcePlugin {
		dest := filepath.Join(m.Home, ".gemini", "config", "skills", "prompt-architect")
		if src := filepath.Join(a.Path, "skills", "prompt-architect"); !exists(dest) && exists(src) {
			p.Actions = append(p.Actions, Action{
				Do:   Step{Note: "Copy the Prompt Architect skill into Antigravity", CopyFrom: src, CopyTo: dest},
				Undo: &Step{Note: "Delete the Prompt Architect skill from Antigravity", RemoveDir: dest},
			})
		}
	}

	if m.KitPath != "" && m.has(tool) {
		listed, err := m.Output(tool, "mcp", "list")
		if err != nil && listed == "" {
			return p, fmt.Errorf("%s mcp list failed: %w", tool, err)
		}
		if !strings.Contains(listed, MCPName) {
			add := []string{tool, "mcp", "add", MCPName, "--", m.KitPath, "mcp"}
			remove := []string{tool, "mcp", "remove", MCPName}
			switch app.ID {
			case "claude-code":
				add = []string{tool, "mcp", "add", "--scope", "user", MCPName, "--", m.KitPath, "mcp"}
				remove = []string{tool, "mcp", "remove", "--scope", "user", MCPName}
			case "antigravity":
				add = []string{tool, "mcp", "add", MCPName, m.KitPath, "mcp"}
			}
			p.Actions = append(p.Actions, Action{
				Do:   Step{Note: "Register the kit's read-only MCP server in " + app.Name, Command: add},
				Undo: &Step{Note: "Remove the kit's MCP server from " + app.Name, Command: remove},
			})
		}
	}

	if len(p.Actions) == 0 {
		return p, ErrConnected
	}
	return p, nil
}

// undoes reports whether an app connection recorded a matching undo step.
func (st state) undoes(match func(Step) bool) bool {
	for _, rec := range st.Modules {
		if slices.ContainsFunc(rec.Undo, match) {
			return true
		}
	}
	return false
}

// Connected lists the apps the kit has connected.
func Connected(home string) []string {
	st, err := load(home)
	if err != nil {
		return nil
	}
	var out []string
	for key := range st.Modules {
		if id, ok := strings.CutPrefix(key, connectPrefix); ok {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

// DisconnectSteps returns what disconnecting an app will undo. A shared step
// is left out while another connected app still needs it.
func DisconnectSteps(m Machine, appID string) ([]Step, error) {
	steps, err := Undo(m, connectPrefix+appID)
	if err != nil {
		return nil, err
	}
	if len(Connected(m.Home)) > 1 {
		steps = slices.DeleteFunc(steps, func(s Step) bool { return s.Shared })
	}
	return steps, nil
}

// Disconnect removes only what the kit added to an app.
func Disconnect(m Machine, appID string, out io.Writer) error {
	key := connectPrefix + appID
	st, err := load(m.Home)
	if err != nil {
		return err
	}
	rec, ok := st.Modules[key]
	if !ok {
		return ErrNotOurs
	}
	others := slices.DeleteFunc(Connected(m.Home), func(id string) bool { return id == appID })
	var failed []string
	var handOver []Step
	for i := len(rec.Undo) - 1; i >= 0; i-- {
		s := rec.Undo[i]
		if s.Shared && len(others) > 0 {
			handOver = append(handOver, s)
			continue
		}
		fmt.Fprintf(out, "→ %s\n  %s\n", s.Note, s)
		if err := m.Exec(s, out); err != nil {
			failed = append(failed, fmt.Sprintf("%s: %v", s.Note, err))
		}
	}
	if len(failed) > 0 {
		return errors.New(strings.Join(failed, "; "))
	}
	delete(st.Modules, key)
	if len(handOver) > 0 {
		// Another app still uses the shared parts; it now owns undoing them.
		next := st.Modules[connectPrefix+others[0]]
		next.Undo = append(handOver, next.Undo...)
		st.Modules[connectPrefix+others[0]] = next
	}
	return st.save(m.Home)
}
