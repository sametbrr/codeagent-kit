// Package contract defines what a module tells the kit about itself (the
// manifest) and the JSON messages the kit and a module exchange over
// stdin/stdout (the envelope). See docs/contract.md.
package contract

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Version is the contract's major version. A module built for another major
// version is reported and left unloaded.
const Version = 1

// SchemaVersion is the version of the JSON shapes in this package.
const SchemaVersion = 1

const (
	InvokeCLI   = "cli"   // the kit starts a local program
	InvokeSkill = "skill" // the module runs inside an agent app, the kit cannot start it
)

var (
	idRe         = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	capabilityRe = regexp.MustCompile(`^[a-z][a-z0-9-]*\.[a-z][a-zA-Z0-9.-]*$`)
)

// Invoke says how a module is run.
type Invoke struct {
	Type    string   `json:"type"`
	Command []string `json:"command,omitempty"`
}

// Manifest is a module's self-description.
type Manifest struct {
	SchemaVersion int      `json:"schemaVersion"`
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Version       string   `json:"version,omitempty"`
	Contract      int      `json:"contract"`
	Capabilities  []string `json:"capabilities"`
	Apps          []string `json:"apps,omitempty"`
	Permissions   []string `json:"permissions,omitempty"`
	Invoke        Invoke   `json:"invoke"`
}

// Validate reports the first reason a manifest cannot be loaded.
func (m Manifest) Validate() error {
	if !idRe.MatchString(m.ID) {
		return fmt.Errorf("id %q must be lowercase letters, digits and dashes", m.ID)
	}
	if m.Name == "" {
		return errors.New("name is empty")
	}
	if m.Contract != Version {
		return fmt.Errorf("contract %d is not supported, this kit speaks contract %d", m.Contract, Version)
	}
	if len(m.Capabilities) == 0 {
		return errors.New("capabilities is empty")
	}
	for _, c := range m.Capabilities {
		if !capabilityRe.MatchString(c) {
			return fmt.Errorf("capability %q must look like %s.<name>", c, m.ID)
		}
		if !strings.HasPrefix(c, m.ID+".") {
			return fmt.Errorf("capability %q must start with %q", c, m.ID+".")
		}
	}
	switch m.Invoke.Type {
	case InvokeCLI:
		if len(m.Invoke.Command) == 0 || m.Invoke.Command[0] == "" {
			return errors.New("invoke.command is empty for a cli module")
		}
	case InvokeSkill:
	default:
		return fmt.Errorf("invoke.type %q must be %q or %q", m.Invoke.Type, InvokeCLI, InvokeSkill)
	}
	return nil
}

// Request is one message from the kit to a module.
type Request struct {
	SchemaVersion int            `json:"schemaVersion"`
	RequestID     string         `json:"requestId"`
	TaskID        string         `json:"taskId,omitempty"`
	Capability    string         `json:"capability"`
	Input         map[string]any `json:"input,omitempty"`
}

// Validate reports the first reason a request cannot be handled.
func (r Request) Validate() error {
	if r.SchemaVersion != SchemaVersion {
		return fmt.Errorf("schemaVersion %d is not supported", r.SchemaVersion)
	}
	if r.RequestID == "" {
		return errors.New("requestId is empty")
	}
	if !capabilityRe.MatchString(r.Capability) {
		return fmt.Errorf("capability %q is not valid", r.Capability)
	}
	return nil
}

// Error is why a request failed. Message must not carry secrets.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error codes every module shares.
const (
	ErrUnsupported = "unsupported" // the module does not offer this capability
	ErrInvalid     = "invalid_input"
	ErrUnavailable = "unavailable" // a needed app, session or quota is missing
	ErrInternal    = "internal"
)

// Response is a module's answer. RequestID, TaskID and Capability repeat the
// request's. Exactly one of Result and Error is set.
type Response struct {
	SchemaVersion int            `json:"schemaVersion"`
	RequestID     string         `json:"requestId"`
	TaskID        string         `json:"taskId,omitempty"`
	Capability    string         `json:"capability"`
	OK            bool           `json:"ok"`
	Result        map[string]any `json:"result,omitempty"`
	Error         *Error         `json:"error,omitempty"`
}

// Fail builds the error answer to a request.
func Fail(r Request, code, message string) Response {
	return Response{
		SchemaVersion: SchemaVersion, RequestID: r.RequestID, TaskID: r.TaskID,
		Capability: r.Capability, Error: &Error{Code: code, Message: message},
	}
}
