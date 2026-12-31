---
name: develop-game
description: >
  Team conventions for developing games with Godot 4, Unity 6 or Unreal Engine 5 (simulation separated from the view, content as data, saves with version and migration, economy and balance, performance, 3D visual quality, UI, audio, languages, headless tests, export and security) and the agent's way of working. Use always, before the first tool, in any repo with project.godot, ProjectSettings/ProjectVersion.txt or *.uproject, at the root or in a subfolder, for any request: questions, explanations, review, debugging, refactor or changes. Includes GDScript, Unity C#, C++ and Blueprints; scenes, prefabs, nodes, actors and shaders; mechanics, levels, enemies, shops, prestige, offline progress, dialogues and quests; multiplayer; design (GDD) and balance. Do not use in .NET APIs or Angular webs.
metadata:
  version: 5.0.15
  triggers:
    files:
      - "**/project.godot"
      - "**/ProjectSettings/ProjectVersion.txt"
      - "**/*.uproject"
      - "**/*.gd"
      - "**/*.tscn"
    keywords:
      - godot
      - unity
      - unreal
      - gdscript
      - blueprint
      - juego
      - game
      - escena
      - scene
      - prefab
      - guardado
      - save
      - balance
      - pbr
      - bloom
      - gdd
---

# Game Development — Team Best Practices

Conventions for Godot, Unity and Unreal. This file is enough to get oriented; the detail lives in `references/`.

## First: which engine

| File | Engine | Read |
| :--- | :--- | :--- |
| `project.godot` | Godot 4 | [07-godot.md](./references/07-godot.md) |
| `ProjectSettings/ProjectVersion.txt` | Unity 6 | [08-unity.md](./references/08-unity.md) |
| `*.uproject` | Unreal 5 | [09-unreal.md](./references/09-unreal.md) |

**Only the one for the repo's engine**, never all three. If there is more than one project, ask which one is active. New
project with no engine chosen: propose one based on platform, 2D or 3D, the language the team knows and license; the
user decides.

> **Scope**:
>
> - `develop-back` and `develop-front` do not govern the game's files, even if there is a `.csproj` or `.sln` (the
>   engine generates them). A .NET server or a website in the same repo does have its skill, only in its own folder.
> - The examples are not the project's code. Answer with what exists in the repo (`file:line`).
> - If the repo already solves something another way, new code follows its pattern. These never give way: not losing
>   saved games (rules 3 and 4), security and code in English.
> - Read-only ("question", "review", "just report"): do not edit, do not install, do not write files.
> - Neither the code nor its comments cite this skill.
> - **Code in English, always.** Variables, functions, classes, nodes, signals, files, folders, content ids and code
>   comments are written in English, also in a repo that already has Spanish names: no programming in Spanish. Only the
>   texts the player sees go in the game's language (§4.5). Spanish in the code only if the user explicitly asks for it
>   for something specific. What already exists is not renamed without a request; an id that is already in a saved game
>   never changes (§2.3).

## The most violated rules (always read)

1. **The simulation does not know the view.** Rules and state in classes without nodes; the scene displays and requests.
   §1.1
2. **Content as data** with a stable id, validated on load. A new enemy is not a new `match`. §1.2
3. **Saves that do not break**: temporary file and rename, version number, copy before migrating, checked types. §2.2 to
   §2.4
4. **Tests and the agent never touch the person's real saved game.** §5.2
5. **Nothing depends on FPS**: `delta` or fixed step. Nothing per frame that could go per event. §1.4, §4.2
6. **After a wait, the object may no longer exist** (scene change, restart): check it. §5.2
7. **Exit code 0 proves nothing**: read the engine output and look for errors. §5.3
8. **Editor files with care**: `.uid` and `.import`, `.meta`, `.uasset`. Ids never invented; warn if the editor is open.
   §5.3 and the engine reference
9. **Never open third-party data with a format that executes code** (`.tres`, `BinaryFormatter`). On the network, the
   server decides. §6.1, §6.2
10. **Measure before optimizing, playable before pretty, no "just in case" systems.** §4.1, §10.2

## Agent operating mode

- **Caveman**: short answers (what changed, what failed, what the user decides), with exact terms, code and errors.
  Audits, reviews, findings, security and prior questions take what they need. Normal prose in security, irreversible
  actions, code, commits and docs.
- **Ask everything first** in non-trivial tasks, all at once and with a recommended option. §10.1
- **Verify**: import, headless tests and an on-screen check. What was not tested is said so. What is fun, hard or
  pretty is judged by a person playing. §10.3
- **Delegate only if it saves**: exploration of 3+ files, mechanical changes in 8+, review of a large diff. §14.3
- **Engine documentation**: APIs change between minor versions. When in doubt, context7 or the docs of **that** version,
  not memory. §14.2
- **Search**: `grep` / Glob by name, also inside `.tscn`, `.tres`, `.prefab` and `.unity`. Exclude `.godot/`,
  `Library/`, `Intermediate/` and `Saved/`.
- **Commit, push and publishing**: only on request.

## Reference index

Read only the one for the task.

| File | When to read it |
| :--- | :--- |
| [01-arquitectura.md](./references/01-arquitectura.md) | New system, folders, events, states, singletons, GDD. |
| [02-guardado.md](./references/02-guardado.md) | Everything that writes or reads the saved game. |
| [03-economia-balance.md](./references/03-economia-balance.md) | **Only** with currencies, upgrades, prestige or offline earnings. |
| [04-rendimiento-ui-audio.md](./references/04-rendimiento-ui-audio.md) | Stutter, UI, accessibility, options, languages, audio, "más realista" or "mejor calidad". |
| [05-tests-build.md](./references/05-tests-build.md) | Tests, verification, build and delivery. |
| [06-seguridad.md](./references/06-seguridad.md) | Network, mods, external files, purchases, keys, audit. |
| [07-godot.md](./references/07-godot.md) | **Only** in a Godot repo. |
| [08-unity.md](./references/08-unity.md) | **Only** in a Unity repo. |
| [09-unreal.md](./references/09-unreal.md) | **Only** in an Unreal repo. |
| [10-flujo-de-trabajo.md](./references/10-flujo-de-trabajo.md) | Large task, risk, audit. |
| [14-agent-efficiency.md](./references/14-agent-efficiency.md) | Subagents, documentation and external skills. |
| [checklists.md](./references/checklists.md) | Before delivering or when reviewing a diff. |
