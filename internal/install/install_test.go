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

type fake struct {
	home  string
	tools map[string]bool
	fail  string // a step whose text contains this fails
	ran   []string
}

func newFake(t *testing.T, tools ...string) *fake {
	f := &fake{home: t.TempDir(), tools: map[string]bool{}}
	for _, tool := range tools {
		f.tools[tool] = true
	}
	return f
}

func (f *fake) machine() Machine {
	return Machine{
		Home: f.home,
		LookPath: func(name string) (string, error) {
			if f.tools[name] {
				return "/bin/" + name, nil
			}
			return "", os.ErrNotExist
		},
		Exec: func(s Step, _ io.Writer) error {
			f.ran = append(f.ran, s.String())
			if f.fail != "" && strings.Contains(s.String(), f.fail) {
				return errors.New("boom")
			}
			return nil
		},
	}
}

func module(id string) discover.Module { return discover.Module{ID: id, Name: id} }

func TestAddAndRemoveEachModule(t *testing.T) {
	for _, id := range discover.Known {
		f := newFake(t, "npm", "go", "claude", "codex")
		m := f.machine()
		p, err := NewPlan(m, module(id))
		if err != nil || len(p.Actions) == 0 {
			t.Fatalf("%s: plan %v %v", id, p, err)
		}
		if err := Apply(m, p, io.Discard); err != nil {
			t.Fatalf("%s: apply: %v", id, err)
		}
		done := len(f.ran)
		if err := Remove(m, id, io.Discard); err != nil {
			t.Fatalf("%s: remove: %v", id, err)
		}
		if len(f.ran) == done {
			t.Errorf("%s: remove ran nothing", id)
		}
		if err := Remove(m, id, io.Discard); !errors.Is(err, ErrNotOurs) {
			t.Errorf("%s: second remove: %v", id, err)
		}
	}
}

func TestInstalledModuleIsNotAddedAgain(t *testing.T) {
	m := newFake(t, "npm", "go", "claude", "codex").machine()
	for _, mod := range []discover.Module{
		{ID: discover.Sync, Installed: true},
		{ID: discover.Router, Installed: true, Source: discover.SourceBinary},
		{ID: discover.Architect, Installed: true, Hosts: []string{"claude-code", "codex"}},
	} {
		if _, err := NewPlan(m, mod); !errors.Is(err, ErrInstalled) {
			t.Errorf("%s: %v", mod.ID, err)
		}
	}
}

func TestArchitectCoversOnlyMissingApps(t *testing.T) {
	m := newFake(t, "claude", "codex").machine()
	p, err := NewPlan(m, discover.Module{ID: discover.Architect, Installed: true, Hosts: []string{"claude-code"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range p.Actions {
		if a.Do.Command[0] != "codex" {
			t.Errorf("unexpected step %s", a.Do)
		}
	}
}

func TestMissingToolIsExplained(t *testing.T) {
	m := newFake(t).machine()
	for _, id := range discover.Known {
		if _, err := NewPlan(m, module(id)); err == nil || errors.Is(err, ErrInstalled) {
			t.Errorf("%s: %v", id, err)
		}
	}
}

func TestFailedInstallIsUndoneAndNotRecorded(t *testing.T) {
	f := newFake(t, "claude", "codex")
	f.fail = "codex plugin add"
	m := f.machine()
	p, _ := NewPlan(m, module(discover.Architect))
	if err := Apply(m, p, io.Discard); err == nil {
		t.Fatal("apply succeeded")
	}
	if last := f.ran[len(f.ran)-1]; !strings.HasPrefix(last, "claude plugin uninstall") {
		t.Errorf("last step %q, want the claude install undone", last)
	}
	if _, err := os.Stat(filepath.Join(f.home, StateFile)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("state written after a failed install: %v", err)
	}
	if err := Remove(m, discover.Architect, io.Discard); !errors.Is(err, ErrNotOurs) {
		t.Errorf("remove after failed install: %v", err)
	}
}

func TestSoftStepFailureDoesNotStop(t *testing.T) {
	f := newFake(t, "claude")
	f.fail = "marketplace add"
	m := f.machine()
	p, _ := NewPlan(m, module(discover.Architect))
	if err := Apply(m, p, io.Discard); err != nil {
		t.Fatalf("apply: %v", err)
	}
}

func TestRemoveLeavesModulesTheKitDidNotInstall(t *testing.T) {
	f := newFake(t, "npm")
	if err := Remove(f.machine(), discover.Sync, io.Discard); !errors.Is(err, ErrNotOurs) {
		t.Errorf("got %v", err)
	}
	if len(f.ran) != 0 {
		t.Errorf("ran %v", f.ran)
	}
}

func TestRouterBinaryIsDeletedOnRemove(t *testing.T) {
	f := newFake(t, "go")
	m := f.machine()
	m.Exec = execStep
	bin := filepath.Join(f.home, ".local", "bin", "codeagent-router")
	os.MkdirAll(filepath.Dir(bin), 0o755)
	os.WriteFile(bin, []byte("x"), 0o755)
	st, _ := load(f.home)
	p, _ := NewPlan(f.machine(), module(discover.Router))
	st.Modules[discover.Router] = record{Undo: []Step{*p.Actions[0].Undo}}
	if err := st.save(f.home); err != nil {
		t.Fatal(err)
	}
	if err := Remove(m, discover.Router, io.Discard); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(bin); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("binary still there: %v", err)
	}
}

func TestRouterIsDownloadedWhenCurlIsThere(t *testing.T) {
	p, err := NewPlan(newFake(t, "curl", "sh", "go").machine(), module(discover.Router))
	if err != nil {
		t.Fatal(err)
	}
	if got := p.Actions[0].Do.Command; got[0] != "sh" || !strings.Contains(got[2], "install.sh") {
		t.Errorf("got %v", got)
	}
	p, err = NewPlan(newFake(t, "go").machine(), module(discover.Router))
	if err != nil || p.Actions[0].Do.Command[0] != "go" {
		t.Errorf("without curl: %v %v", p.Actions, err)
	}
	if _, err := NewPlan(newFake(t).machine(), module(discover.Router)); err == nil {
		t.Error("no curl and no go should fail")
	}
}
