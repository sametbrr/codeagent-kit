package discover

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fake is a machine with nothing installed. Tests add to it.
type fake struct {
	t    *testing.T
	home string
	bins map[string]string // program name → version output
}

func newFake(t *testing.T) *fake {
	return &fake{t: t, home: t.TempDir(), bins: map[string]string{}}
}

func (f *fake) env() Env {
	return Env{
		Home: f.home,
		LookPath: func(name string) (string, error) {
			if _, ok := f.bins[name]; ok {
				return "/fake/bin/" + name, nil
			}
			return "", errors.New("not found")
		},
		Run: func(name string, args ...string) (string, error) {
			out := f.bins[filepath.Base(name)]
			if out == "" {
				return "", errors.New("exit status 2")
			}
			return out, nil
		},
	}
}

func (f *fake) write(rel, content string) {
	f.t.Helper()
	p := filepath.Join(f.home, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fake) install(id string) {
	switch id {
	case Sync:
		f.bins["codeagent-sync"] = "codeagent-sync version 0.3.0+gateway.local"
	case Router:
		f.write(".claude/skills/codeagent-router/SKILL.md", "---\nname: codeagent-router\n---\n")
	case Architect:
		f.write(".claude/plugins/cache/skill-hub/prompt-architect/3.9.0/README.md", "")
		f.write(".claude/plugins/cache/skill-hub/prompt-architect/4.0.1/README.md", "")
		f.write(".codex/plugins/cache/skill-hub/prompt-architect/4.0.1/README.md", "")
	}
}

func byID(mods []Module, id string) Module {
	for _, m := range mods {
		if m.ID == id {
			return m
		}
	}
	return Module{}
}

// Every one of the seven installs, and the empty machine, is recognised
// exactly: what is installed is found and nothing else is.
func TestModuleCombinations(t *testing.T) {
	for mask := 0; mask < 8; mask++ {
		var want []string
		for i, id := range Known {
			if mask&(1<<i) != 0 {
				want = append(want, id)
			}
		}
		t.Run(strings.Join(want, "+"), func(t *testing.T) {
			f := newFake(t)
			for _, id := range want {
				f.install(id)
			}
			mods := Modules(f.env())
			if len(mods) != len(Known) {
				t.Fatalf("got %d modules, want %d", len(mods), len(Known))
			}
			for _, m := range mods {
				if m.Installed != slices.Contains(want, m.ID) {
					t.Errorf("%s: installed = %v", m.ID, m.Installed)
				}
				if len(m.Problems) != 0 {
					t.Errorf("%s: unexpected problems %v", m.ID, m.Problems)
				}
				if m.Manifest == nil || m.Manifest.Validate() != nil {
					t.Errorf("%s: manifest missing or invalid", m.ID)
				}
			}
		})
	}
}

func TestModuleDetails(t *testing.T) {
	f := newFake(t)
	for _, id := range Known {
		f.install(id)
	}
	mods := Modules(f.env())

	if m := byID(mods, Sync); m.Version != "0.3.0+gateway.local" || m.Source != SourceBinary {
		t.Errorf("sync: %+v", m)
	}
	if m := byID(mods, Router); m.Source != SourceSkill || !slices.Equal(m.Hosts, []string{"claude-code"}) {
		t.Errorf("router: %+v", m)
	}
	m := byID(mods, Architect)
	if m.Version != "4.0.1" || m.Source != SourcePlugin || !slices.Equal(m.Hosts, []string{"claude-code", "codex"}) {
		t.Errorf("prompt-architect: %+v", m)
	}
}

func TestRouterBinaryWithoutVersionIsNotAProblem(t *testing.T) {
	f := newFake(t)
	f.bins["codeagent-router"] = ""
	m := byID(Modules(f.env()), Router)
	if !m.Installed || m.Source != SourceBinary || len(m.Problems) != 0 {
		t.Errorf("router: %+v", m)
	}
}

func TestBrokenManifestDoesNotHideOtherModules(t *testing.T) {
	f := newFake(t)
	f.install(Sync)
	f.install(Architect)
	f.write(ManifestDir+"/router.json", "{not json")
	mods := Modules(f.env())

	if m := byID(mods, Router); m.Installed || len(m.Problems) != 1 {
		t.Errorf("router: %+v", m)
	}
	for _, id := range []string{Sync, Architect} {
		if m := byID(mods, id); !m.Installed || len(m.Problems) != 0 {
			t.Errorf("%s: %+v", id, m)
		}
	}
}

func TestRegisteredManifest(t *testing.T) {
	const memory = `{"schemaVersion":1,"id":"memory","name":"Membrary","version":"0.1.0","contract":1,
		"capabilities":["memory.recall"],"invoke":{"type":"cli","command":["membrary","--json"]}}`

	t.Run("a new module is listed after the built-in ones", func(t *testing.T) {
		f := newFake(t)
		f.bins["membrary"] = ""
		f.write(ManifestDir+"/memory.json", memory)
		mods := Modules(f.env())
		if len(mods) != 4 {
			t.Fatalf("got %d modules", len(mods))
		}
		if m := mods[3]; m.ID != "memory" || !m.Installed || m.Version != "0.1.0" || m.Source != SourceManifest {
			t.Errorf("memory: %+v", m)
		}
	})

	t.Run("a manifest whose program is missing is a problem", func(t *testing.T) {
		f := newFake(t)
		f.write(ManifestDir+"/memory.json", memory)
		if m := byID(Modules(f.env()), "memory"); m.Installed || len(m.Problems) != 1 {
			t.Errorf("memory: %+v", m)
		}
	})

	t.Run("a manifest built for another contract is refused", func(t *testing.T) {
		f := newFake(t)
		f.bins["membrary"] = ""
		f.write(ManifestDir+"/memory.json", strings.Replace(memory, `"contract":1`, `"contract":2`, 1))
		if m := byID(Modules(f.env()), "memory"); m.Installed || len(m.Problems) != 1 {
			t.Errorf("memory: %+v", m)
		}
	})
}

func TestApps(t *testing.T) {
	f := newFake(t)
	f.bins["claude"] = "2.1.353 (Claude Code)"
	f.write(".t3/userdata/settings.json", "{}")
	e := f.env()
	e.AppDirs = []string{filepath.Join(f.home, "Applications")}
	f.write("Applications/Antigravity.app/Info.plist", "")

	want := map[string]bool{"claude-code": true, "codex": false, "antigravity": true, "t3-code": true}
	for _, a := range Apps(e) {
		if a.Visible != want[a.ID] {
			t.Errorf("%s: visible = %v", a.ID, a.Visible)
		}
		if a.Connected != Unchecked || a.Runnable != Unchecked {
			t.Errorf("%s: discovery must not claim a connection", a.ID)
		}
	}
	if a := Apps(e)[0]; a.Version != "2.1.353" {
		t.Errorf("claude-code version = %q", a.Version)
	}
}

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"4.0.1", "3.9.0", true}, {"4.0.10", "4.0.9", true}, {"4.0.1", "4.0.1", false}, {"3.9.0", "4.0.1", false}} {
		if got := newer(c.a, c.b); got != c.want {
			t.Errorf("newer(%s, %s) = %v", c.a, c.b, got)
		}
	}
}

func TestArchitectSkillAndPlugin(t *testing.T) {
	f := newFake(t)
	f.write(".claude/plugins/cache/skill-hub/prompt-architect/4.0.1/README.md", "")
	f.write(".gemini/config/skills/prompt-architect/SKILL.md", "")
	m := byID(Modules(f.env()), Architect)
	if m.Source != SourcePlugin || !slices.Equal(m.Hosts, []string{"claude-code", "antigravity"}) {
		t.Errorf("plugin and skill: %+v", m)
	}

	f = newFake(t)
	f.write(".agents/skills/prompt-architect/SKILL.md", "")
	m = byID(Modules(f.env()), Architect)
	if m.Source != SourceSkill || !slices.Equal(m.Hosts, []string{"shared"}) {
		t.Errorf("skill only: %+v", m)
	}
}
