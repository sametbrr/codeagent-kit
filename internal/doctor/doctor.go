// Package doctor turns discovery into one report, as JSON or as text.
package doctor

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/sametbrr/codeagent-kit/internal/contract"
	"github.com/sametbrr/codeagent-kit/internal/discover"
	"github.com/sametbrr/codeagent-kit/internal/install"
)

// Report is what doctor prints. OK is false only when something is broken:
// a module that is simply not installed is not a problem.
type Report struct {
	SchemaVersion int               `json:"schemaVersion"`
	Kit           string            `json:"kit"`
	Contract      int               `json:"contract"`
	Combination   string            `json:"combination"` // installed built-in modules, "sync+prompt-architect", or "none"
	Modules       []discover.Module `json:"modules"`
	Apps          []discover.App    `json:"apps"`
	Problems      []string          `json:"problems"`
	OK            bool              `json:"ok"`
}

// Build inspects the machine.
func Build(e discover.Env, kitVersion string) Report {
	r := Report{
		SchemaVersion: contract.SchemaVersion, Kit: kitVersion, Contract: contract.Version,
		Modules: discover.Modules(e), Apps: discover.Apps(e), Problems: []string{},
	}
	// Connected means the kit connected the app. An app set up by hand
	// stays unchecked: the kit cannot tell without starting it.
	connected := install.Connected(e.Home)
	for i, a := range r.Apps {
		if slices.Contains(connected, a.ID) {
			r.Apps[i].Connected = "yes"
		}
	}
	var installed []string
	for _, m := range r.Modules {
		if m.Installed && slices.Contains(discover.Known, m.ID) {
			installed = append(installed, m.ID)
		}
		for _, p := range m.Problems {
			r.Problems = append(r.Problems, m.ID+": "+p)
		}
	}
	r.Combination = "none"
	if len(installed) > 0 {
		r.Combination = strings.Join(installed, "+")
	}
	r.OK = len(r.Problems) == 0
	return r
}

// Text prints the report for a person.
func (r Report) Text(w io.Writer) {
	fmt.Fprintf(w, "codeagent-kit %s · contract v%d\n\nModules\n", r.Kit, r.Contract)
	for _, m := range r.Modules {
		if !m.Installed {
			fmt.Fprintf(w, "  - %-16s %-17s not installed\n", m.ID, m.Name)
			continue
		}
		detail := []string{m.Source}
		if len(m.Hosts) > 0 {
			detail = append(detail, "in "+strings.Join(m.Hosts, ", "))
		}
		fmt.Fprintf(w, "  ✓ %-16s %-17s %-22s %s\n", m.ID, m.Name, orDash(m.Version), strings.Join(detail, " · "))
	}
	fmt.Fprint(w, "\nApps\n")
	for _, a := range r.Apps {
		if !a.Visible {
			fmt.Fprintf(w, "  - %-12s %-12s not found\n", a.ID, a.Name)
			continue
		}
		state := "installed"
		if a.Connected == "yes" {
			state = "installed · connected"
		}
		fmt.Fprintf(w, "  ✓ %-12s %-12s %-22s %s\n", a.ID, a.Name, orDash(a.Version), state)
	}

	fmt.Fprintf(w, "\nInstalled modules: %s\n", strings.ReplaceAll(r.Combination, "+", " + "))
	if r.OK {
		fmt.Fprintln(w, "No problems found.")
		return
	}
	fmt.Fprintln(w, "Problems")
	for _, p := range r.Problems {
		fmt.Fprintf(w, "  ! %s\n", p)
	}
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
