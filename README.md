[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

# codeagent-kit

Finds, installs and connects the CodeAgent tools on a machine: CodeAgent Sync, CodeAgent Router and Prompt Architect.

> 🇹🇷 Türkçe için [README.tr.md](README.tr.md)

---

## Quick Start

```bash
curl -fsSL https://raw.githubusercontent.com/sametbrr/codeagent-kit/main/install.sh | sh   # codeagent-kit and cakit into ~/.local/bin
cakit setup         # once: installs modules, connects your apps, asks for a mode
```

Restart your agent apps. From then on you work inside them: call `/cakit-plan`, `/cakit-run` or `/cakit-status` (in Codex `$cakit-plan` and so on), or let them plan large work by themselves. `cakit doctor` shows what is there:

```text
Modules
  ✓ sync             CodeAgent Sync    0.3.1     binary
  - router           CodeAgent Router  not installed
  ✓ prompt-architect Prompt Architect  4.1.0     plugin · in claude-code, codex

Apps
  ✓ claude-code  Claude Code  2.1.353   installed
  ...
```

This is an early version. Running tasks and the model catalog are CodeAgent Router features; the kit passes those commands on.

---

## Features

- **Module discovery** — finds [CodeAgent Sync](https://github.com/sametbrr/codeagent-sync), CodeAgent Router and [Prompt Architect](https://github.com/sametbrr/prompt-architect), with version and how each one is installed (binary, plugin or skill).
- **App discovery** — reports whether Claude Code, Codex, Antigravity and T3 Code are installed.
- **Module install** — `setup` and `add` run each module's own installer after showing the commands and asking. `remove` undoes only what the kit installed and keeps the module's settings and data.
- **App connection** — `setup` and `connect` add three skills (`cakit-plan`, `cakit-run`, `cakit-status`) and the kit's MCP server to Claude Code, Codex and Antigravity. Your own skills and servers are never replaced, and `disconnect` removes only what was added.
- **Prompts tuned for the model** — `/cakit-run` picks the model and effort, rewrites your request for that model with Prompt Architect, then sends it.
- **Works by itself** — a short marked section in `~/.claude/CLAUDE.md` and `~/.codex/AGENTS.md` tells the agent when to plan. See [Modes](#modes).
- **Read-only MCP server** — apps can call `status`, `providers` and `plan`. None of them starts a task or sends anything to a provider.
- **Planning** — `plan` asks CodeAgent Router which provider, model and effort should run a task.
- **Each module works alone** — the kit reports whatever combination it finds; no module requires another.
- **Module contract** — a small manifest and a JSON request and response format that any module can implement. See [docs/contract.md](docs/contract.md).
- **JSON report** — `doctor --json` prints the same report for other programs.

---

## Requirements

- macOS or Linux for `install.sh`. On Windows run `irm https://raw.githubusercontent.com/sametbrr/codeagent-kit/main/install.ps1 | iex` in PowerShell; it has not been tested on a Windows machine yet
- To install modules: npm for CodeAgent Sync, curl (or Go) for CodeAgent Router, Claude Code or Codex for Prompt Architect
- Go 1.26 or newer only to build from source (standard library only)

---

## Installation

```bash
curl -fsSL https://raw.githubusercontent.com/sametbrr/codeagent-kit/main/install.sh | sh
```

Downloads the binary for your system from the latest [release](https://github.com/sametbrr/codeagent-kit/releases), checks it against the release checksums, puts `codeagent-kit` into `~/.local/bin` and links the short name `cakit` next to it. Run it again to update. Set `INSTALL_DIR` to install elsewhere, or `VERSION=0.1.0` for a specific release.

To build from source instead:

```bash
git clone https://github.com/sametbrr/codeagent-kit && cd codeagent-kit
make install
```

### Uninstall

```bash
rm ~/.local/bin/codeagent-kit ~/.local/bin/cakit
```

`~/.codeagent-kit/` (the record of what the kit installed, and registered module manifests) is left in place. Modules stay installed; remove them first with `cakit remove` if you want them gone.

---

## Usage

```bash
cakit doctor                      # modules and apps found on this machine
cakit doctor --json               # the same report as JSON
cakit setup                       # install modules, connect the apps, choose a mode
cakit setup --bundle developer    # router + prompt-architect (full adds sync)
cakit add router                  # install one module
cakit remove router               # undo an install the kit made
cakit connect codex               # skills, routing section and MCP server in one app
cakit disconnect codex            # remove only what connect added
cakit mode auto                   # off, suggest or auto; no value shows the current one
cakit status                      # modules, apps and quota per provider
cakit plan "Add a search filter"  # who should run it; nothing is sent
cakit plan "Orders vanish at times" --work hard   # light, routine, large or hard
echo "task" | cakit plan - --json # task from stdin, JSON plan
cakit run "Explain api/client.go" # run the plan; read-only unless --write
cakit tasks                       # recorded tasks
cakit catalog show                # the router's models per tier
cakit prefs                       # the router's preferences (order, efforts, splitting)
cakit version
```

`setup`, `add`, `remove`, `connect`, `disconnect` and `mode` print the commands they will run and ask before running them. `--dry-run` only prints them; `--yes` skips the question, which is required when there is no terminal. A module that is already installed is left as it is, and a failed install is rolled back.

### Modes

| Mode | What a connected app does |
|---|---|
| `off` | Nothing by itself; only when you call a skill |
| `suggest` (default) | Plans large or risky work, proposes another provider in one line and asks before handing over |
| `auto` | Decides on every task: plans it, and when another model should do it, hands it over without asking. Questions are answered directly |

In `suggest` small work is done directly. In `auto` most tasks go to the planned model, which starts without this conversation's context, so the handover prompt carries it. In every mode commits, pushes, deployments and changes to live data still need your approval. The agent reads the section and decides, so `suggest` and `auto` are not guaranteed to trigger every time; calling the skill is. The section is written for Claude Code and Codex. In Antigravity, call the skills. `setup --yes` uses `suggest` unless you pass `--mode`.

Apps are `claude-code`, `codex`, `antigravity` and `t3-code`. T3 Code runs the other three and uses what they have, so there is nothing to connect in it. `run`, `tasks` and `catalog` are handed to CodeAgent Router unchanged; see its README for their options. `plan` passes `--work`, `--sensitive`, `--only` and `--skip` to the router and exits with 2 when no provider can take the task.

`doctor` exits with 0 when no problem is found and 1 when it reports one, such as a broken module manifest. An unknown command or argument exits with 2.

---

## Contributing

```bash
git clone https://github.com/sametbrr/codeagent-kit
cd codeagent-kit
make test
make build          # bin/codeagent-kit
```

---

## License

MIT — see [LICENSE](LICENSE).
