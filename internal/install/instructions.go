package install

import (
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

//go:embed skills
var skillFS embed.FS

// Skills are the skills the kit adds to an app. People call them by name;
// agents load them when the routing section asks for it.
var Skills = []string{"cakit-plan", "cakit-run", "cakit-status"}

func skillText(name string) []byte {
	data, err := skillFS.ReadFile(path.Join("skills", name, "SKILL.md"))
	if err != nil {
		panic(err) // the name is not in the binary
	}
	return data
}

func writeSkill(name, dir string) error {
	root := path.Join("skills", name)
	return fs.WalkDir(skillFS, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		dest := filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(p, root)))
		if d.IsDir() {
			return os.MkdirAll(dest, 0o755)
		}
		data, err := skillFS.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dest, data, 0o644)
	})
}

// Modes say how far an app goes on its own.
const (
	ModeOff     = "off"     // only when the user calls a skill
	ModeSuggest = "suggest" // plans large or risky work and asks before handing it over
	ModeAuto    = "auto"    // decides on every request and hands over without asking
)

// Modes lists the modes in the order setup offers them.
var Modes = []string{ModeOff, ModeSuggest, ModeAuto}

// instructionFiles are the files an app reads in every session, under the
// home directory.
var instructionFiles = map[string]string{
	"claude-code": ".claude/CLAUDE.md",
	"codex":       ".codex/AGENTS.md",
}

const (
	blockStart = "<!-- codeagent-kit:start -->"
	blockEnd   = "<!-- codeagent-kit:end -->"
)

func block(mode string) string {
	rules := `- Small, contained work: do it yourself and do not mention routing.
- Before large, hard or sensitive work (a change across several modules, an unknown cause, an open design, money, permissions, live data, a release or a migration), use the ` + "`cakit-plan`" + ` skill once.
- Always tell the user the outcome of the plan in one line, even when they asked for a short answer.
- If it picks the provider you are running on, continue yourself. If it picks another provider, end your answer with one line that proposes it (provider, model, effort, quota left) and wait before changing files. Hand the task over with the ` + "`cakit-run`" + ` skill only after the user agrees.
- If planning fails, continue without it.`
	if mode == ModeAuto {
		rules = `- Decide on every request. Questions, explanations and talk about this conversation: answer yourself and do not mention routing.
- Every request that changes files or needs several steps of work, however small it looks: use the ` + "`cakit-plan`" + ` skill once before you read further or edit anything.
- Tell the user the outcome in one line: provider, model, effort and quota left.
- If the step that does the work names the model you are running on, continue yourself. Otherwise hand the task over with the ` + "`cakit-run`" + ` skill without asking. That skill decides whether the request must be rewritten for the model.
- If planning or the handover fails, say so in one line and do the task yourself.`
	}
	return blockStart + `
## CodeAgent routing (` + mode + `)

Managed by codeagent-kit; change it with ` + "`cakit mode`" + `.

` + rules + `
- Subagents, and prompts that say CodeAgent Router assigned the step, skip this section.
- A plan does not permit commits, pushes, deployments or changes to live data.
` + blockEnd + "\n"
}

// splitBlock returns the text before, inside and after the kit's section.
func splitBlock(text string) (before, inside, after string, found bool, err error) {
	i := strings.Index(text, blockStart)
	if i < 0 {
		if strings.Contains(text, blockEnd) {
			return "", "", "", false, errors.New("the codeagent-kit section has an end but no start; fix it by hand")
		}
		return text, "", "", false, nil
	}
	n := strings.Index(text[i:], blockEnd)
	if n < 0 {
		return "", "", "", false, errors.New("the codeagent-kit section has a start but no end; fix it by hand")
	}
	end := i + n + len(blockEnd)
	if strings.HasPrefix(text[end:], "\n") {
		end++
	}
	return text[:i], text[i:end], text[end:], true, nil
}

func readOptional(file string) (string, error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	return string(data), err
}

// writeBlock puts the section at the end of the file, or replaces the one
// that is there. Everything else in the file stays as it is.
func writeBlock(file, mode string) error {
	text, err := readOptional(file)
	if err != nil {
		return err
	}
	before, _, after, found, err := splitBlock(text)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	if !found && before != "" {
		if !strings.HasSuffix(before, "\n") {
			before += "\n"
		}
		before += "\n"
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(before+block(mode)+after), 0o644)
}

// removeBlock takes the section out. A file that held nothing else is deleted.
func removeBlock(file string) error {
	text, err := readOptional(file)
	if err != nil {
		return err
	}
	before, _, after, found, err := splitBlock(text)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	if !found {
		return nil
	}
	if strings.HasSuffix(before, "\n\n") {
		before = before[:len(before)-1]
	}
	if before+after == "" {
		return os.Remove(file)
	}
	return os.WriteFile(file, []byte(before+after), 0o644)
}

// Mode is the mode the user chose; suggest until they choose one.
func Mode(home string) string {
	if st, err := load(home); err == nil && slices.Contains(Modes, st.Mode) {
		return st.Mode
	}
	return ModeSuggest
}

// SetMode records the mode and rewrites the section in every connected app.
func SetMode(m Machine, mode string, out io.Writer) error {
	if !slices.Contains(Modes, mode) {
		return fmt.Errorf("unknown mode %q. Modes: %s", mode, strings.Join(Modes, ", "))
	}
	st, err := load(m.Home)
	if err != nil {
		return err
	}
	for id, rel := range instructionFiles {
		key := connectPrefix + id
		rec, ok := st.Modules[key]
		if !ok {
			continue
		}
		file := filepath.Join(m.Home, rel)
		s := Step{Note: "Write the routing section", Block: file, Mode: mode}
		if mode == ModeOff {
			s = Step{Note: "Remove the routing section", Unblock: file}
		}
		fmt.Fprintf(out, "→ %s\n  %s\n", s.Note, s)
		if err := m.Exec(s, out); err != nil {
			return err
		}
		rec.Undo = slices.DeleteFunc(rec.Undo, func(s Step) bool { return s.Unblock == file })
		if mode != ModeOff {
			rec.Undo = append(rec.Undo, unblockStep(file))
		}
		st.Modules[key] = rec
	}
	st.Mode = mode
	return st.save(m.Home)
}

func unblockStep(file string) Step {
	return Step{Note: "Remove the routing section", Unblock: file}
}
