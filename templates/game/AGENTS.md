# Agent Guidelines (AGENTS.md)

This is a **game project** (Godot, Unity or Unreal). It follows the team conventions in
[`skills/develop-game/SKILL.md`](./skills/develop-game/SKILL.md) (or [`.agents/skills/develop-game/SKILL.md`](./.agents/skills/develop-game/SKILL.md)).

**How to load it (any agent):** at the start of every session, read `SKILL.md` fully. Then read only the reference of this
repo's engine (`07-godot.md`, `08-unity.md` or `09-unreal.md`) and the one that matches the task. Never load all of them.
The web skills (`develop-back`, `develop-front`) do not apply to the game's files, even if there is a `.csproj` or `.sln`.

**Code in English, always**: every identifier (variables, functions, classes, types, files, folders, tables, columns) and every code comment is written in English, also in a repo that already has Spanish names. Only user-facing text (messages, labels, translations) follows the product's language. Spanish in code only when the user asks for it explicitly. Never rename what already exists without a request; a name that must match an existing one (column, stored procedure, JSON field, published route, saved-game id or key) keeps it.

## Golden Rules

1. **Simulation does not know the view**: rules and state live in classes without nodes; scenes show and request (§1.1).
2. **Content as data**, with stable ids validated at load time (§1.2).
3. **Saves never break**: temp file plus rename, version number, backup before migrating, checked types (§2).
4. **Never touch the person's real save file**: tests use their own slot (§5.2).
5. **Nothing depends on FPS**; nothing per frame that can be an event (§1.4, §4.2).
6. **After an await, timer or deferred call the object may be gone**: check it (§5.2).
7. **Exit code 0 proves nothing**: read the engine output and look for errors (§5.3).
8. **Editor files**: commit `.uid` / `.import` (Godot) and `.meta` (Unity), never invent ids, never edit `.uasset` / `.umap` as text, warn if the editor is open (§5.3).
9. **Security**: never load external data with a format that runs code; in multiplayer the server decides; no keys in the build (§6).
10. **Simple first**: playable before pretty, measure before optimizing, no systems "just in case" (§4.1, §10.2).

## Working loop

- Terse replies; code, errors and terms exact. Normal prose for security, irreversible actions, code, commits and docs.
- Ask everything that changes the result at once, with a recommended option. Read-only requests stay read-only; in a read-only request do not install it, only say so, when a tool is missing.
- Large task: `odd/tasks/<feature>.md` (verbatim request, Specs, Tasks with risk, Log), one task at a time (§10.2).
- Verify with headless import, the repo tests and the game on screen. Say what was not tested and what a person has to judge by playing (§10.3).
- Run `ponytail-review` on every non-trivial diff. Saves, economy of a released game, networking and engine upgrades are high risk: independent review.
- Delegate only when it saves tokens (§14.3). Commit, push and publish only when asked.
