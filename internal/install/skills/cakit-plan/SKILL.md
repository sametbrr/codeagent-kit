---
name: cakit-plan
description: Plans which provider, model and effort (Claude, Codex or Antigravity) should do a task, from quota and risk, without starting it. Use when the user calls cakit-plan, asks who or which model should do a job, or when the CodeAgent routing section of the user's instructions asks for a plan.
---
# Plan who does a task

Skip this if you are a subagent, or if your prompt says CodeAgent Router assigned the step to you. Do the work yourself.

1. Write the task in one or two sentences. Leave out secrets, customer data and tokens.
2. Judge the risk: `critical` for money, live data, permissions, releases and deletion; `small` for a contained edit; otherwise `standard`.
3. Call the `plan` tool of the `codeagent-kit` MCP server with `task` and `risk`, and `only` if the user named a provider. Without the tool, run this (`~/.local/bin/cakit` if it is not on PATH) and keep the quoted delimiter, so the shell does not read the task text:

   ```bash
   cakit plan - --json --risk standard <<'CAKIT_TASK'
   the task
   CAKIT_TASK
   ```

4. Report the first route in the user's language, in one or two lines: provider, model, effort, quota left and the reason. Name the fallback if there is one.
5. If `decision` is `wait`, say which quota is out and when it resets.

Planning starts nothing. If the user wants the plan carried out, continue with the `cakit-run` skill, which writes the prompt for the chosen model and sends it.
