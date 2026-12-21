// Package discover finds the kit's modules and the agent apps installed on
// this machine. It only reads: nothing is written, started or sent anywhere,
// apart from asking a found program for its version.
package discover

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Env is the machine as discovery sees it. Tests replace it with a fake home.
type Env struct {
	Home     string
	AppDirs  []string // folders that hold desktop app bundles
	LookPath func(name string) (string, error)
	Run      func(name string, args ...string) (string, error)
}

// RealEnv is this machine.
func RealEnv() (Env, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Env{}, err
	}
	e := Env{Home: home, LookPath: exec.LookPath, Run: run}
	if runtime.GOOS == "darwin" {
		e.AppDirs = []string{"/Applications", filepath.Join(home, "Applications")}
	}
	return e, nil
}

func run(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	return string(out), err
}

// path returns a path under the home directory.
func (e Env) path(rel ...string) string {
	return filepath.Join(append([]string{e.Home}, rel...)...)
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// bin finds a program by its names on PATH, then at the given paths under home.
func (e Env) bin(names []string, homeRel ...string) string {
	for _, n := range names {
		if p, err := e.LookPath(n); err == nil {
			return p
		}
	}
	for _, rel := range homeRel {
		if p := e.path(rel); exists(p) {
			return p
		}
	}
	return ""
}

// app finds a desktop app bundle whose name starts with prefix.
func (e Env) app(prefix string) string {
	for _, dir := range e.AppDirs {
		entries, _ := os.ReadDir(dir)
		for _, en := range entries {
			if strings.HasPrefix(en.Name(), prefix) {
				return filepath.Join(dir, en.Name())
			}
		}
	}
	return ""
}

var versionRe = regexp.MustCompile(`\d+\.\d+\.\d+[0-9A-Za-z.+-]*`)

// version asks a program for its version. The problem is empty on success.
func (e Env) version(bin string) (version, problem string) {
	out, err := e.Run(bin, "--version")
	if v := versionRe.FindString(out); v != "" {
		return v, ""
	}
	if err != nil {
		return "", bin + " --version failed: " + err.Error()
	}
	return "", bin + " --version printed no version"
}

// newer reports whether version a is higher than b, comparing the dotted
// numbers and ignoring anything after them.
func newer(a, b string) bool {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) || i < len(bs); i++ {
		var x, y int
		if i < len(as) {
			x = leadingInt(as[i])
		}
		if i < len(bs) {
			y = leadingInt(bs[i])
		}
		if x != y {
			return x > y
		}
	}
	return false
}

func leadingInt(s string) int {
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	n, _ := strconv.Atoi(s[:end])
	return n
}
