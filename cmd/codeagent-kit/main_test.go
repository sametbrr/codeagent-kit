package main

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sametbrr/codeagent-kit/internal/discover"
	"github.com/sametbrr/codeagent-kit/internal/install"
)

type result struct {
	code int
	out  string
	ran  []string
}

// try runs the cli on an empty machine that has every installer tool.
func try(t *testing.T, home, stdin string, terminal bool, args ...string) result {
	t.Helper()
	var ran []string
	look := func(name string) (string, error) {
		switch name {
		case "npm", "go", "claude", "codex":
			return "/bin/" + name, nil
		}
		return "", os.ErrNotExist
	}
	env := discover.Env{Home: home, LookPath: look, Run: func(string, ...string) (string, error) { return "", os.ErrNotExist }}
	var out bytes.Buffer
	c := cli{
		name: "cakit", env: env,
		machine: install.Machine{Home: home, LookPath: look, Exec: func(s install.Step, _ io.Writer) error {
			ran = append(ran, s.String())
			return nil
		}},
		in: bufio.NewReader(strings.NewReader(stdin)), out: &out, err: &out, terminal: terminal,
	}
	return result{c.run(args), out.String(), ran}
}

func TestAddAsksBeforeRunning(t *testing.T) {
	if r := try(t, t.TempDir(), "", false, "add", "sync"); r.code != 2 || len(r.ran) != 0 || !strings.Contains(r.out, "npm install -g codeagent-sync") {
		t.Errorf("no terminal: %+v", r)
	}
	if r := try(t, t.TempDir(), "n\n", true, "add", "sync"); r.code != 0 || len(r.ran) != 0 {
		t.Errorf("answered no: %+v", r)
	}
	if r := try(t, t.TempDir(), "", false, "add", "sync", "--dry-run"); r.code != 0 || len(r.ran) != 0 {
		t.Errorf("dry run: %+v", r)
	}
	if r := try(t, t.TempDir(), "y\n", true, "add", "sync"); len(r.ran) != 1 {
		t.Errorf("answered yes: %+v", r)
	}
}

func TestSetupBundlesAndRemove(t *testing.T) {
	home := t.TempDir()
	r := try(t, home, "", false, "setup", "--bundle", "developer", "--yes")
	if len(r.ran) != 5 || strings.Contains(r.out, "npm") {
		t.Fatalf("developer bundle: %+v", r)
	}
	if r := try(t, home, "", false, "remove", "router", "--yes"); r.code != 0 || len(r.ran) != 1 {
		t.Errorf("remove router: %+v", r)
	}
	if r := try(t, home, "", false, "remove", "sync", "--yes"); r.code != 1 || len(r.ran) != 0 {
		t.Errorf("remove a module the kit did not install: %+v", r)
	}
	if r := try(t, t.TempDir(), "2\ny\n", true, "setup"); len(r.ran) != 6 {
		t.Errorf("interactive full: %+v", r)
	}
	if r := try(t, t.TempDir(), "", false, "setup"); r.code != 2 || len(r.ran) != 0 {
		t.Errorf("setup without a terminal: %+v", r)
	}
}

func TestBadInput(t *testing.T) {
	for _, args := range [][]string{{"add"}, {"add", "nope"}, {"remove"}, {"setup", "--bundle", "nope"}, {"frobnicate"}, {"doctor", "--nope"}} {
		if r := try(t, t.TempDir(), "", false, args...); r.code != 2 || len(r.ran) != 0 {
			t.Errorf("%v: %+v", args, r)
		}
	}
}

func TestPlanAndStatusNeedTheRouter(t *testing.T) {
	home := t.TempDir()
	look := func(string) (string, error) { return "", os.ErrNotExist }
	var out bytes.Buffer
	c := cli{
		name: "cakit", env: discover.Env{Home: home, LookPath: look, Run: func(string, ...string) (string, error) { return "", os.ErrNotExist }},
		machine: install.Machine{Home: home, LookPath: look},
		in:      bufio.NewReader(strings.NewReader("")), out: &out, err: &out,
	}
	c.router = c.realRouter
	if code := c.run([]string{"plan", "Arama filtresi"}); code != 1 || !strings.Contains(out.String(), "add router") {
		t.Errorf("plan without router: %d %s", code, out.String())
	}
	out.Reset()
	if code := c.run([]string{"status"}); code != 0 || !strings.Contains(out.String(), "add router") {
		t.Errorf("status without router: %d %s", code, out.String())
	}
	var got []string
	c.router = func(stdin string, args ...string) (string, int, error) {
		got = append([]string{stdin}, args...)
		return "hard wait\n", 2, nil
	}
	out.Reset()
	if code := c.run([]string{"plan", "Rapor", "--only", "codex", "--work", "hard", "--sensitive", "--json"}); code != 2 {
		t.Errorf("plan exit %d", code)
	}
	if strings.Join(got, " ") != "Rapor plan - --work hard --sensitive --only codex --json" {
		t.Errorf("router called with %v", got)
	}
}

func TestMCPPlanTool(t *testing.T) {
	var out bytes.Buffer
	c := cli{name: "cakit", env: discover.Env{Home: t.TempDir(), LookPath: func(string) (string, error) { return "", os.ErrNotExist }},
		in:  bufio.NewReader(strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"plan","arguments":{"task":"Rapor","only":"codex"}}}` + "\n")),
		out: &out, err: &out}
	c.router = func(stdin string, args ...string) (string, int, error) {
		return `{"decision":"ready","task":"` + stdin + `","args":"` + strings.Join(args, " ") + `"}`, 0, nil
	}
	if code := c.run([]string{"mcp"}); code != 0 {
		t.Fatal(out.String())
	}
	if !strings.Contains(out.String(), `plan - --only codex --json`) || !strings.Contains(out.String(), "Rapor") {
		t.Errorf("unexpected response: %s", out.String())
	}
}

func TestRunIsForwardedUntouched(t *testing.T) {
	var got []string
	c := cli{name: "cakit", forward: func(args []string) int { got = args; return 7 }}
	if code := c.run([]string{"run", "-", "--write", "--fallback", "--only", "codex"}); code != 7 {
		t.Errorf("exit %d", code)
	}
	if strings.Join(got, " ") != "run - --write --fallback --only codex" {
		t.Errorf("forwarded %v", got)
	}
}

func TestSetupConnectsAppsOnce(t *testing.T) {
	home := t.TempDir()
	bin := filepath.Join(home, "bin")
	os.MkdirAll(bin, 0o755)
	for _, name := range []string{"codeagent-router", "claude", "codex"} {
		os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\necho "+name+" version 1.0.0\n"), 0o755)
	}
	t.Setenv("HOME", home)
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	env, err := discover.RealEnv()
	if err != nil {
		t.Fatal(err)
	}
	do := func(stdin string, args ...string) (int, string) {
		m := install.RealMachine(env)
		m.Output = func(string, ...string) (string, error) { return install.MCPName, nil }
		var out bytes.Buffer
		c := cli{name: "cakit", env: env, machine: m, in: bufio.NewReader(strings.NewReader(stdin)), out: &out, err: &out, terminal: true}
		return c.run(args), out.String()
	}
	read := func(p string) string { data, _ := os.ReadFile(filepath.Join(home, p)); return string(data) }

	if code, out := do("\nn\n", "setup", "--modules", "router"); code != 0 || read(".claude/CLAUDE.md") != "" {
		t.Fatalf("answered no: %d %s", code, out)
	}
	code, out := do("\ny\n", "setup", "--modules", "router")
	if code != 0 || strings.Count(out, "write the cakit-run skill") != 2 { // once planned, once done
		t.Fatalf("%d %s", code, out)
	}
	for _, p := range []string{".claude/CLAUDE.md", ".codex/AGENTS.md"} {
		if !strings.Contains(read(p), "routing (suggest)") {
			t.Errorf("%s: %q", p, read(p))
		}
	}
	if read(".claude/skills/cakit-status/SKILL.md") == "" {
		t.Error("skill is not linked into Claude Code")
	}
	if code, out := do("", "setup", "--modules", "router", "--mode", "auto", "--yes"); code != 0 || !strings.Contains(read(".codex/AGENTS.md"), "routing (auto)") {
		t.Errorf("change mode: %d %s", code, out)
	}
	if code, _ := do("", "mode", "always"); code != 2 {
		t.Errorf("unknown mode: %d", code)
	}
}
