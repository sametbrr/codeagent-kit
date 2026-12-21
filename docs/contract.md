# Module contract · version 1

How a module tells codeagent-kit about itself, and how the two talk. The Go
types are in [`internal/contract`](../internal/contract/contract.go).

A module works on its own. The contract only adds a way for the kit to find it
and call it. Removing the kit leaves every module as it was.

## Manifest

A module registers by placing a JSON file at
`~/.codeagent-kit/modules/<id>.json`.

```json
{
  "schemaVersion": 1,
  "id": "router",
  "name": "CodeAgent Router",
  "version": "0.1.0",
  "contract": 1,
  "capabilities": ["router.status", "router.plan"],
  "apps": ["claude-code", "codex", "antigravity", "t3-code"],
  "permissions": [],
  "invoke": { "type": "cli", "command": ["codeagent-router", "--json"] }
}
```

| Field | Rule |
|---|---|
| `id` | Lowercase letters, digits and dashes. Equals the file name |
| `name` | Shown to people |
| `version` | The module's own version. Optional |
| `contract` | The contract's major version. A module built for another one is reported and not loaded |
| `capabilities` | At least one, each written `<id>.<name>` |
| `apps` | Agent apps the module supports: `claude-code`, `codex`, `antigravity`, `t3-code` |
| `permissions` | What the module needs beyond reading its own files. Reserved, not enforced yet |
| `invoke.type` | `cli`: the kit starts `invoke.command`. `skill`: the module runs inside an agent app and the kit cannot start it |

A file that cannot be loaded is listed under `problems`. It never hides the
other modules.

### Modules without a manifest

CodeAgent Sync, CodeAgent Router and Prompt Architect do not ship a manifest
yet, so the kit carries one for each and finds them by their install:

| Module | Found by |
|---|---|
| `sync` | `codeagent-sync` on `PATH`, `~/.local/bin` or `~/.codeagent-sync/bin` |
| `router` | `codeagent-router` on `PATH`, or a `codeagent-router` skill folder |
| `prompt-architect` | The `prompt-architect` plugin in Claude Code or Codex, or a `prompt-architect` skill folder |

Skill folders are looked up in XX`~/.agents/skills`. The capabilities in these built-in manifests are the
contract's targets. The modules do not serve all of them today.

## Envelope

The kit starts a `cli` module, writes one request to its stdin as JSON and
reads one response from its stdout. Stderr is for people and must not carry
secrets.

```json
{ "schemaVersion": 1, "requestId": "r-1", "taskId": "t-1",
  "capability": "router.plan", "input": { "task": "Add a search filter" } }
```

```json
{ "schemaVersion": 1, "requestId": "r-1", "taskId": "t-1",
  "capability": "router.plan", "ok": true, "result": { } }
```

```json
{ "schemaVersion": 1, "requestId": "r-1", "taskId": "t-1",
  "capability": "router.plan", "ok": false,
  "error": { "code": "unavailable", "message": "No provider is signed in" } }
```

- The response repeats `requestId`, `taskId` and `capability`.
- `taskId` stays the same across every request of one task, so a module called
  from inside an agent app does not start the same orchestration twice.
- Exactly one of `result` and `error` is set.
- Error codes: `unsupported`, `invalid_input`, `unavailable`, `internal`.

## Capabilities planned for version 1

| Capability | Module | Does |
|---|---|---|
| `sync.inventory` | sync | Lists installed agents, skills, plugins and MCP servers |
| `sync.status` | sync | Reports what a sync would change |
| `router.status` | router | Reports providers, models and remaining quota |
| `router.plan` | router | Chooses provider, model and effort for a task, without running it |
| `prompt-architect.render` | prompt-architect | Writes the prompt for a chosen model |
| `memory.recall` | memory | Returns stored context for a task. Later |

The kit does not call these yet. `doctor` only reads manifests and installs.

## Doctor report

`codeagent-kit doctor --json` prints the report in
[`internal/doctor`](../internal/doctor/doctor.go): the modules, the agent apps,
`combination` (the installed built-in modules, such as `sync+prompt-architect`),
`problems` and `ok`. A module that is not installed is not a problem. The exit
code is 1 only when `problems` is not empty.

Each app carries three separate levels. `visible` means it is installed.
`connected` and `runnable` stay `unchecked` until the kit can verify a tool
call and a sample task.
