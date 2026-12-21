[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

# codeagent-kit

Finds, installs and reports the CodeAgent tools on a machine: CodeAgent Sync, CodeAgent Router and Prompt Architect.

> 🇹🇷 Türkçe için [README.tr.md](README.tr.md)

---

## Quick Start

```bash
git clone https://github.com/sametbrr/codeagent-kit && cd codeagent-kit
make install        # builds into ~/.local/bin as codeagent-kit and cakit
cakit doctor        # what is installed
cakit setup         # choose what to add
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

This is an early version: it inspects the machine and installs modules. Connecting agent apps and running tasks are not built yet.

---

## Features

- **Module discovery** — finds [CodeAgent Sync](https://github.com/sametbrr/codeagent-sync), CodeAgent Router and [Prompt Architect](https://github.com/sametbrr/prompt-architect), with version and how each one is installed (binary, plugin or skill).
- **App discovery** — reports whether Claude Code, Codex, Antigravity and T3 Code are installed.
- **Module install** — `setup` and `add` run each module's own installer after showing the commands and asking. `remove` undoes only what the kit installed and keeps the module's settings and data.
- **Each module works alone** — the kit reports whatever combination it finds; no module requires another.
- **Module contract** — a small manifest and a JSON request and response format that any module can implement. See [docs/contract.md](docs/contract.md).
- **JSON report** — `doctor --json` prints the same report for other programs.

---

## Requirements

- Go 1.26 or newer to build (standard library only)
- To install modules: npm for CodeAgent Sync, Go for CodeAgent Router, Claude Code or Codex for Prompt Architect

---

## Installation

```bash
make install
```

Builds `codeagent-kit` into `~/.local/bin` and links the short name `cakit` next to it. Set `INSTALL_DIR` to install elsewhere.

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
cakit version
```

`setup`, `add` and `remove` print the commands they will run and ask before running them. `--dry-run` only prints them; `--yes` skips the question, which is required when there is no terminal. A module that is already installed is left as it is, and a failed install is rolled back.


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
