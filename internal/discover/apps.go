package discover

// Unchecked marks a level that discovery alone cannot tell. The connect and
// run checks set it in a later phase.
const Unchecked = "unchecked"

// App is an agent app's state on this machine. The three levels are separate
// on purpose: an app being installed says nothing about whether a tool call
// reaches it or a task runs on the chosen model.
type App struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Visible   bool   `json:"visible"` // the app is installed
	Version   string `json:"version,omitempty"`
	Path      string `json:"path,omitempty"`
	Connected string `json:"connected"` // a tool call was verified
	Runnable  string `json:"runnable"`  // a sample task ran on the chosen model and effort
}

var apps = []struct {
	id, name string
	bins     []string // command-line program names
	dir      string   // state folder under home
	bundle   string   // desktop app name prefix
}{
	{"claude-code", "Claude Code", []string{"claude"}, ".claude", ""},
	{"codex", "Codex", []string{"codex"}, ".codex", ""},
	{"antigravity", "Antigravity", []string{"agy"}, "", "Antigravity"},
	{"t3-code", "T3 Code", nil, ".t3", "T3 Code"},
}

// Apps reports every supported agent app.
func Apps(e Env) []App {
	var out []App
	for _, a := range apps {
		app := App{ID: a.id, Name: a.name, Connected: Unchecked, Runnable: Unchecked}
		if bin := e.bin(a.bins); bin != "" {
			app.Visible, app.Path = true, bin
			app.Version, _ = e.version(bin)
		}
		if !app.Visible && a.bundle != "" {
			if p := e.app(a.bundle); p != "" {
				app.Visible, app.Path = true, p
			}
		}
		if !app.Visible && a.dir != "" {
			if p := e.path(a.dir); exists(p) {
				app.Visible, app.Path = true, p
			}
		}
		out = append(out, app)
	}
	return out
}
