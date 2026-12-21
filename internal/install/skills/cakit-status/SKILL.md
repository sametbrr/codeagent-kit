---
name: cakit-status
description: Shows the quota left for Claude, Codex and Antigravity and which CodeAgent modules are installed. Use when the user calls cakit-status or asks how much quota, limit or usage is left on their coding agents.
---
# Quota and modules

1. Call the `providers` tool of the `codeagent-kit` MCP server. Without it, run `cakit status` (`~/.local/bin/cakit` if it is not on PATH).
2. Answer in the user's language with one line per provider: the percentage left in each window and when it resets.
3. `unknown`, `offline` and `stale` mean the quota are not known right now. Never report them as empty.

This only reads. Do not start a task from here.
