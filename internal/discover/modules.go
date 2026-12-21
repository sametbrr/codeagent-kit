package discover

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/sametbrr/codeagent-kit/internal/contract"
)

// The modules the kit knows without being told.
const (
	Sync      = "sync"
	Router    = "router"
	Architect = "prompt-architect"
)

// Known lists the built-in module ids in display order.
var Known = []string{Sync, Router, Architect}

// How a module was found.
const (
	SourceManifest = "manifest" // registered under ~/.codeagent-kit/modules
	SourceBinary   = "binary"
	SourcePlugin   = "plugin"
	SourceSkill    = "skill"
)

// ManifestDir is where a module registers its manifest, under the home directory.
const ManifestDir = ".codeagent-kit/modules"

// Module is one module's state on this machine.
type Module struct {
	ID        string             `json:"id"`
	Name      string             `json:"name"`
	Installed bool               `json:"installed"`
	Version   string             `json:"version,omitempty"`
	Source    string             `json:"source,omitempty"`
	Path      string             `json:"path,omitempty"`
	Hosts     []string           `json:"hosts,omitempty"` // apps a skill or plugin module is installed in
	Manifest  *contract.Manifest `json:"manifest,omitempty"`
	Problems  []string           `json:"problems,omitempty"`
}

// builtin holds the manifests of modules that do not ship one yet. The
// capabilities are the contract's targets, the modules do not serve them all today.
var builtin = map[string]contract.Manifest{
	Sync: {
		SchemaVersion: contract.SchemaVersion, ID: Sync, Name: "CodeAgent Sync", Contract: contract.Version,
		Capabilities: []string{"sync.inventory", "sync.status"},
		Apps:         []string{"claude-code", "codex", "antigravity", "grok-build"},
		Invoke:       contract.Invoke{Type: contract.InvokeCLI, Command: []string{"codeagent-sync", "--json"}},
	},
	Router: {
		SchemaVersion: contract.SchemaVersion, ID: Router, Name: "CodeAgent Router", Contract: contract.Version,
		Capabilities: []string{"router.status", "router.plan"},
		Apps:         []string{"claude-code", "codex", "antigravity", "t3-code"},
		Invoke:       contract.Invoke{Type: contract.InvokeCLI, Command: []string{"codeagent-router", "--json"}},
	},
	Architect: {
		SchemaVersion: contract.SchemaVersion, ID: Architect, Name: "Prompt Architect", Contract: contract.Version,
		Capabilities: []string{"prompt-architect.render"},
		Apps:         []string{"claude-code", "codex"},
		Invoke:       contract.Invoke{Type: contract.InvokeSkill},
	},
}

// skillHosts maps a folder under home that holds skills to the app it belongs to.
var skillHosts = []struct{ dir, host string }{
	{".claude", "claude-code"},
	{".codex", "codex"},
	{".agents", "shared"},
	{".gemini/config", "antigravity"},
}

// Modules reports every built-in module, then any other registered one. A
// module that is missing or broken never hides the others.
func Modules(e Env) []Module {
	registered, broken := e.registered()
	var out []Module
	for _, id := range Known {
		m := Module{ID: id, Name: builtin[id].Name}
		switch id {
		case Sync:
			e.detectSync(&m)
		case Router:
			e.detectRouter(&m)
		case Architect:
			e.detectArchitect(&m)
		}
		if man, ok := registered[id]; ok {
			e.applyManifest(&m, man)
		} else {
			man := builtin[id]
			m.Manifest = &man
		}
		if p, ok := broken[id]; ok {
			m.Problems = append(m.Problems, p)
		}
		out = append(out, m)
	}
	var extra []string
	for id := range registered {
		if !slices.Contains(Known, id) {
			extra = append(extra, id)
		}
	}
	for id := range broken {
		if !slices.Contains(Known, id) && !slices.Contains(extra, id) {
			extra = append(extra, id)
		}
	}
	sort.Strings(extra)
	for _, id := range extra {
		m := Module{ID: id, Name: id}
		if man, ok := registered[id]; ok {
			m.Name = man.Name
			e.applyManifest(&m, man)
		}
		if p, ok := broken[id]; ok {
			m.Problems = append(m.Problems, p)
		}
		out = append(out, m)
	}
	return out
}

// registered reads the manifests under ManifestDir. A file that cannot be
// loaded is returned as a problem under the id its name gives.
func (e Env) registered() (ok map[string]contract.Manifest, broken map[string]string) {
	ok, broken = map[string]contract.Manifest{}, map[string]string{}
	files, _ := filepath.Glob(e.path(ManifestDir, "*.json"))
	for _, f := range files {
		id := strings.TrimSuffix(filepath.Base(f), ".json")
		data, err := os.ReadFile(f)
		if err != nil {
			broken[id] = fmt.Sprintf("%s: %v", f, err)
			continue
		}
		var m contract.Manifest
		if err := json.Unmarshal(data, &m); err != nil {
			broken[id] = fmt.Sprintf("%s is not valid JSON: %v", f, err)
			continue
		}
		if err := m.Validate(); err != nil {
			broken[id] = fmt.Sprintf("%s: %v", f, err)
			continue
		}
		if m.ID != id {
			broken[id] = fmt.Sprintf("%s: id %q does not match the file name", f, m.ID)
			continue
		}
		ok[id] = m
	}
	return ok, broken
}

// applyManifest makes a registered manifest the module's description. A cli
// module counts as installed when its program is found.
func (e Env) applyManifest(m *Module, man contract.Manifest) {
	m.Manifest = &man
	if man.Invoke.Type != contract.InvokeCLI {
		return
	}
	cmd := man.Invoke.Command[0]
	path := ""
	if filepath.IsAbs(cmd) {
		if exists(cmd) {
			path = cmd
		}
	} else if p, err := e.LookPath(cmd); err == nil {
		path = p
	}
	if path == "" {
		if !m.Installed {
			m.Problems = append(m.Problems, fmt.Sprintf("registered manifest names %q, which is not found", cmd))
		}
		return
	}
	m.Installed, m.Source, m.Path = true, SourceManifest, path
	if man.Version != "" {
		m.Version = man.Version
	}
}

func (e Env) detectSync(m *Module) {
	bin := e.bin([]string{"codeagent-sync"}, ".local/bin/codeagent-sync", ".codeagent-sync/bin/codeagent-sync")
	if bin == "" {
		return
	}
	m.Installed, m.Source, m.Path = true, SourceBinary, bin
	var problem string
	if m.Version, problem = e.version(bin); problem != "" {
		m.Problems = append(m.Problems, problem)
	}
}

func (e Env) detectRouter(m *Module) {
	if bin := e.bin([]string{"codeagent-router"}); bin != "" {
		m.Installed, m.Source, m.Path = true, SourceBinary, bin
		// The version is optional: the prototype has no --version.
		m.Version, _ = e.version(bin)
		return
	}
	e.detectSkill(m, "codeagent-router")
}

func (e Env) detectArchitect(m *Module) {
	// Claude Code and Codex keep an installed plugin at
	// <home>/<app>/plugins/cache/<marketplace>/prompt-architect/<version>.
	for _, h := range skillHosts[:2] {
		dirs, _ := filepath.Glob(e.path(h.dir, "plugins", "cache", "*", "prompt-architect", "*"))
		for _, d := range dirs {
			v := filepath.Base(d)
			if !versionRe.MatchString(v) {
				continue
			}
			if !slices.Contains(m.Hosts, h.host) {
				m.Hosts = append(m.Hosts, h.host)
			}
			if m.Version == "" || newer(v, m.Version) {
				m.Installed, m.Source, m.Path, m.Version = true, SourcePlugin, d, v
			}
		}
	}
	e.detectSkill(m, "prompt-architect")
}

// detectSkill looks for a skill folder with one of the names in every app's
// skill folder.
func (e Env) detectSkill(m *Module, names ...string) {
	for _, h := range skillHosts {
		for _, n := range names {
			d := e.path(h.dir, "skills", n)
			if !exists(filepath.Join(d, "SKILL.md")) {
				continue
			}
			m.Hosts = append(m.Hosts, h.host)
			if !m.Installed {
				m.Installed, m.Source, m.Path = true, SourceSkill, d
			}
			break
		}
	}
}
