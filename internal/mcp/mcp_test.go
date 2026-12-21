package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestServe(t *testing.T) {
	s := Server{Name: "kit", Version: "1", Tools: []Tool{
		{Name: "echo", Schema: map[string]any{"type": "object"}, Call: func(a map[string]any) (string, error) {
			return a["text"].(string), nil
		}},
		{Name: "broken", Call: func(map[string]any) (string, error) { return "", errors.New("no router") }},
	}}
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":"a","method":"tools/call","params":{"name":"echo","arguments":{"text":"merhaba"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"broken"}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"nope"}}`,
		`{"jsonrpc":"2.0","id":6,"method":"resources/list"}`,
		`not json`,
	}, "\n")
	var out bytes.Buffer
	if err := s.Serve(strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 7 {
		t.Fatalf("%d responses, want 7 (the notification gets none):\n%s", len(lines), out.String())
	}
	var res []map[string]any
	for _, l := range lines {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("%s: %v", l, err)
		}
		res = append(res, m)
	}
	if v := res[0]["result"].(map[string]any)["protocolVersion"]; v != "2025-03-26" {
		t.Errorf("protocol %v", v)
	}
	if n := len(res[1]["result"].(map[string]any)["tools"].([]any)); n != 2 {
		t.Errorf("%d tools", n)
	}
	if !strings.Contains(lines[2], "merhaba") || res[2]["id"] != "a" {
		t.Errorf("echo: %s", lines[2])
	}
	if res[3]["result"].(map[string]any)["isError"] != true {
		t.Errorf("failed call: %s", lines[3])
	}
	for _, i := range []int{4, 5, 6} {
		if res[i]["error"] == nil {
			t.Errorf("want a protocol error: %s", lines[i])
		}
	}
}
