[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

# codeagent-kit

Finds, installs and connects the CodeAgent tools on a machine: CodeAgent Sync, CodeAgent Router and Prompt Architect.

> 🇹🇷 Türkçe için [README.tr.md](README.tr.md)

---

## Quick Start

```bash
curl -fsSL https://raw.githubusercontent.com/sametbrr/codeagent-kit/main/install.sh | sh   # codeagent-kit and cakit into ~/.local/bin
cakit doctor        # what is installed
cakit setup         # choose what to add
cakit connect claude-code
cakit plan "Add a search filter"
```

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
- **App connection** — `connect` adds the router skill and the kit's MCP server to Claude Code, Codex or Antigravity. It never replaces a skill or server that is already there, and `disconnect` removes only what it added.
- **Read-only MCP server** — apps can call `status`, `providers` and `plan`. None of them starts a task or sends anything to a provider.
- **Planning** — `plan` asks CodeAgent Router which provider, model and effort should run a task.
- **Each module works alone** — the kit reports whatever combination it finds; no module requires another.
- **Module contract** — a small manifest and a JSON request and response format that any module can implement. See [docs/contract.md](docs/contract.md).
- **JSON report** — `doctor --json` prints the same report for other programs.

---

## Requirements

- macOS or Linux for the install script; Windows binaries are on the releases page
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
cakit setup                       # pick a bundle or modules, then install
cakit setup --bundle developer    # router + prompt-architect (full adds sync)
cakit add router                  # install one module
cakit remove router               # undo an install the kit made
cakit connect codex               # router skill + MCP server in an app
cakit disconnect codex            # remove only what connect added
cakit status                      # modules, apps and quota per provider
cakit plan "Add a search filter"  # who should run it; nothing is sent
echo "task" | cakit plan - --json # task from stdin, JSON plan
cakit run "Explain api/client.go" # run the plan; read-only unless --write
cakit tasks                       # recorded tasks
cakit catalog show                # the router's models per role
cakit version
```

`setup`, `add`, `remove`, `connect` and `disconnect` print the commands they will run and ask before running them. `--dry-run` only prints them; `--yes` skips the question, which is required when there is no terminal. A module that is already installed is left as it is, and a failed install is rolled back.


Apps are `claude-code`, `codex`, `antigravity` and `t3-code`. T3 Code runs the other three and uses what they have, so there is nothing to connect in it. `run`, `tasks` and `catalog` are handed to CodeAgent Router unchanged; see its README for their options. `plan` passes `--risk`, `--only` and `--skip` to the router and exits with 2 when no provider can take the task.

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
