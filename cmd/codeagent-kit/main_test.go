package main

import (
	"bufio"
	"bytes"
	"io"
	"os"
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
