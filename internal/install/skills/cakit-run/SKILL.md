---
name: cakit-run
description: Picks the provider, model and effort for a task (Claude, Codex or Antigravity), rewrites the request as a prompt tuned for that model with Prompt Architect, sends it and reports the result. Use when the user calls cakit-run, accepts a proposed plan, or asks to have another provider do a job. In auto mode the CodeAgent routing section of the user's instructions may also ask for it.
---
# Run a task with the planned provider

Skip this if you are a subagent, or if your prompt says CodeAgent Router assigned the step to you. Do the work yourself.

1. **Choose the model and effort.** If this conversation has no plan for the task yet, make one with the `cakit-plan` skill. Stop if it says `wait`. The target is the model and effort of the step that does the work: `implement` or `implement_and_test`.
2. **Decide whether the request needs rewriting.** Send the user's words as they are, without `--prompt`, when they already say what to change, where, and how to tell it is done, and this conversation holds nothing more the provider needs. Otherwise write the prompt for the target: use the `prompt-architect` skill in `prompt_only` mode, with the model and effort named as its explicit target. Take only the body of its refined prompt and do not show its full report.
   - Put in what this conversation already knows: files, decisions, constraints and acceptance checks. The provider sees nothing else.
   - Keep names, paths, quoted text and the scope exactly as the user gave them. Add no requirement they did not ask for, and leave out secrets.
   - Ask for the final report in the user's language.
   - Size it to the work: a one-line fix gets the compact form, a few lines.
   - Without the `prompt-architect` skill, write goal, context, constraints, done when and output yourself.
3. **Decide on write access.** Use `--write` only when the user asked for the change itself; questions, reviews and explanations stay read-only.
4. **Tell the user** in one line which provider, model and effort gets the task and whether the request was rewritten or sent as it is. Then send it:
   - **An orchestrator with a delegation tool** (such as T3 Code's `delegate_task`): follow its own rules, pass each `step.target` of the first route as the target, and write each step's prompt for its own model.
   - **Otherwise** run this in the project folder, in the background if your shell tool has a time limit. In a sandbox, ask to run it outside: it needs the network and the provider's sign-in.

     ```bash
     prompt=$(mktemp)
     cat > "$prompt" <<'CAKIT_PROMPT'
     the refined prompt
     CAKIT_PROMPT
     cakit run - --prompt "$prompt" --write --work routine <<'CAKIT_TASK'
     the short task text, the same as in the plan
     CAKIT_TASK
     rm -f "$prompt"
     ```

     Leave out the prompt file and `--prompt` when the request goes as it is. Pass the same task text, `--work`, `--sensitive` and `--only` as the plan, so the same model is chosen. Add `--fallback` only if the user agreed to move to another provider when the quota runs out.
5. While it runs, do not edit the same files.
6. Afterwards read the diff and run the project's checks yourself. Report the provider and model that really ran, what changed, the check results and what is open. If another model ran than the prompt was written for, say so.

If it stops midway, `cakit tasks` shows the task id and `cakit run --resume <id>` continues it. Do not add `--retry-uncertain` without looking at the working tree first.

This does not permit commits, pushes, deployments or changes to live data. Ask for those separately.
