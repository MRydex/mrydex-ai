# 10. Workflow

## 10.1 Before editing

1. Engine, version and active project (§7, §8 or §9). Read only the reference of that engine.
2. Look for how the repo already solves something similar and follow that pattern.
3. Read the system's design document, if it exists (§1.8), and `tasks/lessons.md`.
4. Ask all at once what changes the result: platform, controller, networked players, languages, published saves
   that must be respected. With a recommended option. Do not ask what is in the repo.

## 10.2 Task size

- **Small** (can be resumed with the request and `git diff`): go straight in.
- **Large**: `odd/tasks/<feature>.md` with L1 (literal request), Specs, Tasks with risk and Log; one task at a time; copy
  in Engram with `topic_key: odd/<feature>/tasks`. Commits of ~400 lines, not counting assets.
- **New mechanic**: playable first with simple shapes and no art. If it is not fun, little work was thrown away. Art,
  audio and menu come after.
- Do not widen the scope: a mechanic, an effect or a system nobody asked for is proposed in one line.

## 10.3 Verification by risk

| Risk | Examples | What to run |
| --- | --- | --- |
| Trivial | Text, color, a number of an effect | Import and look at the diff |
| Medium | Mechanic, panel, new content | The above, tests, on-screen test and `ponytail-review` |
| High | Saves, migration, economy of a published game, networking, purchases, engine version, deleting assets | The above, independent reviewer and a prior copy or commit |

- Define before starting the check that says "done".
- Report: what was tested, what was not, and what a person has to look at while playing.
- Rereading your own code is not verifying: run the check against the request.
- After 3 failed attempts with the same error: stop and report it exactly. The same if the error changes but the same
  file keeps being edited with no check advancing: reread the request and change approach.
- A user correction that is useful for another session goes to `tasks/lessons.md`.
- Long or cloud session (Claude Code): what cannot be undone (discarding uncommitted changes, deleting assets, merging,
  publishing a build) goes to a `deny` rule or a CI check, not only to `CLAUDE.md`. A `Stop` hook that runs the
  tests sends the agent back with exit 2; with 1, Claude Code takes it as a broken hook and the agent ends anyway.

## 10.4 Care with the person's work

- With the editor open, warn before touching scenes, prefabs or assets. Do not close their process.
- Never delete or overwrite the person's saved game: tests use their own (§5.2).
- Deleting an asset: first search its references by path, by name and by id (`uid://`, GUID). Loads built from
  text do not show up in the search.
- Generated code or assets: change the generator and run it again, not the result.
- Commit, push and publishing: only on request.
- AI files (`.claude/`, `CLAUDE.md`, `AGENTS.md`, `odd/tasks/`, `graphify-out/`) in `.gitignore`.

## 10.5 Audit

"Auditá" or "optimizá": go through [checklists.md](./checklists.md), security (§6) and measured performance (§4.1). One
line per finding: `file:line: [HIGH|MEDIUM|LOW] problem. fix.` Unused code: also check scenes, prefabs,
animations and Blueprints, which call functions by name.
