package install

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sametbrr/codeagent-kit/internal/discover"
)

// connectFake runs file steps for real and records commands. The router's
// install-skill command is imitated by creating the skill folder.
func connectFake(t *testing.T) (*fake, Machine) {
	f := newFake(t, "claude", "codex", "agy")
	m := f.machine()
	m.KitPath = "/opt/cakit"
	registered := map[string]bool{}
	m.Output = func(name string, args ...string) (string, error) {
		if registered[name] {
			return MCPName + " ok", nil
		}
		return "other-server", nil
	}
	m.Exec = func(s Step, out io.Writer) error {
		f.ran = append(f.ran, s.String())
		if len(s.Command) == 0 {
			return execStep(s, out)
		}
		switch {
		case s.Command[1] == "install-skill":
			dir := filepath.Join(s.Command[2], "codeagent-router")
			os.MkdirAll(dir, 0o755)
			return os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("x"), 0o644)
		case s.Command[1] == "mcp":
			registered[s.Command[0]] = s.Command[2] == "add"
		}
		return nil
	}
	return f, m
}

func mods(home string) []discover.Module {
	plugin := filepath.Join(home, ".claude/plugins/cache/hub/prompt-architect/4.1.0")
	os.MkdirAll(filepath.Join(plugin, "skills/prompt-architect"), 0o755)
	os.WriteFile(filepath.Join(plugin, "skills/prompt-architect/SKILL.md"), []byte("x"), 0o644)
	return []discover.Module{
		{ID: discover.Router, Installed: true, Source: discover.SourceBinary, Path: "/bin/codeagent-router"},
		{ID: discover.Architect, Installed: true, Source: discover.SourcePlugin, Path: plugin},
	}
}

func app(id string) discover.App { return discover.App{ID: id, Name: id, Visible: true} }

func connect(t *testing.T, m Machine, id string, mods []discover.Module) Plan {
	t.Helper()
	p, err := ConnectPlan(m, app(id), mods)
	if err != nil {
		t.Fatalf("%s: %v", id, err)
	}
	if err := Apply(m, p, io.Discard); err != nil {
		t.Fatalf("%s: %v", id, err)
	}
	return p
}

func TestConnectAndDisconnect(t *testing.T) {
	f, m := connectFake(t)
	mods := mods(f.home)
	hub := filepath.Join(f.home, SharedSkills, "codeagent-router")
	link := filepath.Join(f.home, ".claude/skills/codeagent-router")
	copied := filepath.Join(f.home, ".gemini/config/skills/prompt-architect/SKILL.md")

	connect(t, m, "claude-code", mods)
	if _, err := os.Stat(filepath.Join(link, "SKILL.md")); err != nil {
		t.Fatalf("claude link does not reach the skill: %v", err)
	}
	if _, err := ConnectPlan(m, app("claude-code"), mods); !errors.Is(err, ErrConnected) {
		t.Errorf("second connect: %v", err)
	}
	p := connect(t, m, "antigravity", mods)
	for _, a := range p.Actions {
		if strings.Contains(a.Do.String(), "install-skill") {
			t.Errorf("shared skill installed twice: %s", a.Do)
		}
	}
	if !exists(copied) {
		t.Error("Prompt Architect was not copied into Antigravity")
	}
	if got := Connected(f.home); len(got) != 2 {
		t.Errorf("connected %v", got)
	}

	// Claude Code created the shared skill; Antigravity still needs it.
	if err := Disconnect(m, "claude-code", io.Discard); err != nil {
		t.Fatal(err)
	}
	if exists(link) || !exists(hub) {
		t.Errorf("after first disconnect: link %v hub %v", exists(link), exists(hub))
	}
	if err := Disconnect(m, "antigravity", io.Discard); err != nil {
		t.Fatal(err)
	}
	if exists(hub) || exists(copied) {
		t.Errorf("after last disconnect: hub %v copy %v", exists(hub), exists(copied))
	}
	if err := Disconnect(m, "antigravity", io.Discard); !errors.Is(err, ErrNotOurs) {
		t.Errorf("second disconnect: %v", err)
	}
}

func TestConnectLeavesExistingThingsAlone(t *testing.T) {
	f, m := connectFake(t)
	mods := mods(f.home)
	hub := filepath.Join(f.home, SharedSkills, "codeagent-router")
	os.MkdirAll(hub, 0o755)
	os.WriteFile(filepath.Join(hub, "SKILL.md"), []byte("mine"), 0o644)
	m.Output = func(string, ...string) (string, error) { return MCPName, nil }

	if _, err := ConnectPlan(m, app("codex"), mods); !errors.Is(err, ErrConnected) {
		t.Fatalf("codex with skill and server already there: %v", err)
	}
	connect(t, m, "claude-code", mods) // only the link is missing
	if err := Disconnect(m, "claude-code", io.Discard); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(hub, "SKILL.md")); string(data) != "mine" {
		t.Error("a skill the kit did not install was touched")
	}
	for _, cmd := range f.ran {
		if strings.Contains(cmd, "mcp") {
			t.Errorf("ran %q although the server was registered", cmd)
		}
	}
}

func TestConnectDiagnostics(t *testing.T) {
	f, m := connectFake(t)
	if _, err := ConnectPlan(m, discover.App{ID: "codex", Name: "Codex"}, mods(f.home)); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("missing app: %v", err)
	}
	if _, err := ConnectPlan(m, app("t3-code"), mods(f.home)); !errors.Is(err, ErrNothingToConnect) {
		t.Errorf("t3-code: %v", err)
	}
	if err := execStep(Step{RemoveDir: f.home}, io.Discard); err == nil {
		t.Error("RemoveDir deleted a folder it does not manage")
	}
}
