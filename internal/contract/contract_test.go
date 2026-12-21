package contract

import (
	"strings"
	"testing"
)

func valid() Manifest {
	return Manifest{
		SchemaVersion: SchemaVersion, ID: "router", Name: "CodeAgent Router", Contract: Version,
		Capabilities: []string{"router.plan"},
		Invoke:       Invoke{Type: InvokeCLI, Command: []string{"codeagent-router"}},
	}
}

func TestManifestValidate(t *testing.T) {
	if err := valid().Validate(); err != nil {
		t.Fatalf("valid manifest refused: %v", err)
	}
	cases := map[string]func(*Manifest){
		"id":           func(m *Manifest) { m.ID = "Router" },
		"name":         func(m *Manifest) { m.Name = "" },
		"contract":     func(m *Manifest) { m.Contract = Version + 1 },
		"capabilities": func(m *Manifest) { m.Capabilities = nil },
		"must start":   func(m *Manifest) { m.Capabilities = []string{"sync.inventory"} },
		"must look":    func(m *Manifest) { m.Capabilities = []string{"plan"} },
		"invoke.type":  func(m *Manifest) { m.Invoke.Type = "http" },
		"command":      func(m *Manifest) { m.Invoke.Command = nil },
	}
	for want, breakIt := range cases {
		m := valid()
		breakIt(&m)
		if err := m.Validate(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v", want, err)
		}
	}
}

func TestSkillModuleNeedsNoCommand(t *testing.T) {
	m := valid()
	m.Invoke = Invoke{Type: InvokeSkill}
	if err := m.Validate(); err != nil {
		t.Error(err)
	}
}

func TestRequestAndFail(t *testing.T) {
	r := Request{SchemaVersion: SchemaVersion, RequestID: "r1", TaskID: "t1", Capability: "router.plan"}
	if err := r.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []Request{
		{SchemaVersion: 2, RequestID: "r1", Capability: "router.plan"},
		{SchemaVersion: SchemaVersion, Capability: "router.plan"},
		{SchemaVersion: SchemaVersion, RequestID: "r1", Capability: "plan"},
	} {
		if bad.Validate() == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
	resp := Fail(r, ErrUnsupported, "no such capability")
	if resp.OK || resp.Error == nil || resp.RequestID != "r1" || resp.TaskID != "t1" || resp.Capability != r.Capability {
		t.Errorf("fail response: %+v", resp)
	}
}
