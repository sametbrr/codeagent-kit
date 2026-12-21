package doctor

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sametbrr/codeagent-kit/internal/discover"
)

func env(t *testing.T, bins map[string]string) discover.Env {
	return discover.Env{
		Home: t.TempDir(),
		LookPath: func(name string) (string, error) {
			if _, ok := bins[name]; ok {
				return "/fake/bin/" + name, nil
			}
			return "", errors.New("not found")
		},
		Run: func(name string, args ...string) (string, error) { return bins[filepath.Base(name)], nil },
	}
}

func TestEmptyMachineIsHealthy(t *testing.T) {
	r := Build(env(t, nil), "test")
	if !r.OK || r.Combination != "none" || len(r.Problems) != 0 {
		t.Errorf("%+v", r)
	}
}

func TestCombinationAndProblems(t *testing.T) {
	e := env(t, map[string]string{"codeagent-sync": "codeagent-sync version 0.3.0", "codeagent-router": "0.1.0"})
	if r := Build(e, "test"); !r.OK || r.Combination != "sync+router" {
		t.Errorf("%+v", r)
	}

	dir := filepath.Join(e.Home, discover.ManifestDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "prompt-architect.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := Build(e, "test")
	if r.OK || r.Combination != "sync+router" || len(r.Problems) != 1 || !strings.HasPrefix(r.Problems[0], "prompt-architect: ") {
		t.Errorf("%+v", r)
	}
	var out bytes.Buffer
	r.Text(&out)
	for _, want := range []string{"sync + router", "Problems", "prompt-architect"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("text misses %q:\n%s", want, out.String())
		}
	}
}
