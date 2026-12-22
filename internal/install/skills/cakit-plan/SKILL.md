---
name: cakit-plan
description: Plans which provider, model and effort (Claude, Codex or Antigravity) should do a task, from the kind of work and the quota left, without starting it. Use when the user calls cakit-plan, asks who or which model should do a job, or when the CodeAgent routing section of the user's instructions asks for a plan.
---
# Plan who does a task

Skip this if you are a subagent, or if your prompt says CodeAgent Router assigned the step to you. Do the work yourself.

1. Write the task in one or two sentences. Leave out secrets, customer data and tokens.
2. Judge the work by how open it is and how much checking it needs, not by its size alone:
   - `light`: a change with nothing to decide, such as a typo, a rename, a text or a one-line edit.
   - `routine`: the cause or the change is clear, such as a small bug or a small feature.
   - `large`: a big feature whose boundaries are clear. A strong model splits it into parts for smaller models and checks the result.
   - `hard`: the root cause is unknown, or the design is still open. The strongest model designs it and splits it into parts.
   Set `sensitive` when it touches money, live data, permissions, a release or deletion. It adds a review and changes no model.
3. Call the `plan` tool of the `codeagent-kit` MCP server with `task`, `work` and `sensitive`, and `only` if the user named a provider. Without the tool, run this (`~/.local/bin/cakit` if it is not on PATH) and keep the quoted delimiter, so the shell does not read the task text:

   ```bash
   cakit plan - --json --work routine <<'CAKIT_TASK'
   the task
   CAKIT_TASK
   ```

   Add `--sensitive` when it applies.

4. Report the first route in the user's language, in one or two lines: provider, model, effort, quota left and the reason. Mention `pace` or `learned` when the route has one, since it changed a model. Name the fallback if there is one.
5. If `decision` is `wait`, say which quota is out and when it resets.

Planning starts nothing. If the user wants the plan carried out, continue with the `cakit-run` skill, which writes the prompt for the chosen model and sends it.
