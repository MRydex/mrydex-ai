![mrydex-ai](assets/logo.png)

# mrydex-ai

**One command leaves your AI agents working with the team's rules.**

[![Version](https://img.shields.io/github/v/tag/MRydex/mrydex-ai?label=version&color=2ea44f)](https://github.com/MRydex/mrydex-ai/tags)
[![Go](https://img.shields.io/badge/binary-Go-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Dependencies](https://img.shields.io/badge/dependencies-0-blue)](package.json)
[![License](https://img.shields.io/badge/license-MIT-yellow)](LICENSE)

[Install](#install) · [Update](#update) · [Undo](#undo) · [Uninstall](#uninstall) ·
[Memory](#memory) · [Review](#review-with-evidence) · [Agents](#what-each-agent-gets) ·
[Commands](#commands)

More documents: [How it works](FUNCIONAMIENTO.md) · [Memory](MEMORIA.md) · [Sources](FUENTES.md) ·
[Changelog](CHANGELOG.md)

---

It installs three team skills in Claude Code, Codex, Cursor, Windsurf, GitHub Copilot, Antigravity and Gemini CLI:

| Skill | Stack | Loads by itself in repos with | By hand |
| --- | --- | --- | --- |
| `develop-back` | .NET 10 (ASP.NET Core, Clean Architecture or MVC, Dapper / EF Core, SQL) and NestJS APIs | `*.sln`, `*.csproj`, `Program.cs` or `nest-cli.json` | `/develop-back` |
| `develop-front` | Angular 22+ (signals, zoneless, Signal Forms, SCSS) | `angular.json` or frontend code | `/develop-front` |
| `develop-game` | Games: Godot 4, Unity 6 and Unreal Engine 5 | `project.godot`, `ProjectSettings/ProjectVersion.txt` or `*.uproject` | `/develop-game` |

Each repo loads only the skill of its stack. A game does not load the web ones (even though Unity or Unreal generate
`.sln` and `.csproj`), a web repo does not load the game one, and of the game one only the reference of the repo's
engine is read. With several stacks installed, the only fixed cost of each one in every session is a paragraph in the
global instructions, the name of its skills and a few lines in the delegation ones.

Automatic loading works in the agents with global instructions ([see table](#what-each-agent-gets)); in another
folder, invoke it by hand. There is no `/mrydex-ai`: that is the name of the installer.

**Requirements:** `git` in the `PATH`. The installer is a binary (Go), with no dependencies. Node 22.20+ is needed
only to install it with `npx` and for the third-party tools that are installed with npm (caveman, the external
skills, `agent-browser`): without Node, those are skipped with a notice and the rest is installed anyway.

## Before you install

> [!IMPORTANT]
> The installer changes the configuration of your agents and downloads third-party tools. This is what it does
> and, where there is a way, how to avoid it.

| What it does | How to avoid it |
| --- | --- |
| Downloads third-party tools ([list](FUNCIONAMIENTO.md)): the external skills, each one at a reviewed commit; the rest, at their latest version. You trust their authors. | `--no-external` avoids almost all of them. graphify (with uv or Python if they are missing) is installed anyway. |
| Changes the `settings.json` of Claude Code: hooks that run the `mrydex-ai` binary when the session opens and on edits, `deny` rules, environment variables. | — |
| Registers two MCP servers: `context7` (remote) and the `engram` memory (local). | `--no-memory` avoids the memory. |
| Writes a block of instructions in the global file of each agent (`~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md`, `~/.gemini/GEMINI.md`...). What is yours in those files stays. | — |
| Leaves Claude Code in the `auto` permission mode if you did not choose another: a classifier reviews each action and stops the risky ones. If your account does not have that mode, it keeps asking for approval. | `--no-auto` |
| When run through `npx`, installs the `mrydex-ai` command in your global npm (`npm install -g`). Also the Claude Code CLI if it is missing and, for frontend, `agent-browser`. | `--no-external` |
| Inside a git repo, it also writes in that repo: `AGENTS.md`, `CLAUDE.md`, `.cursorrules`, `.gitignore`, `skills/` and a graphify git hook. | `--global` does not add the current repo. The repos where you already installed are updated anyway. |

> [!WARNING]
> The Claude Code hooks run `git`, `dotnet format` and the prettier of the repo you work in, with its
> configuration: open with Claude Code only repos you trust. A prettier that is not versioned only runs inside a
> git repo (it is the one `npm install` leaves); if git does not answer, nothing is formatted.
>
> `guard-secrets` is a safety net, not a barrier: in files it checks what the agent edits; in terminal commands
> and web requests (`WebFetch`, `WebSearch`), only tokens and keys of a known format.
> [What it does not recognize](FUNCIONAMIENTO.md#claude-code-hooks-when-they-run).

## Install

All stacks, in every agent you have:

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai --yes
```

`npx` downloads the binary of your platform from the GitHub release and verifies its SHA-256; if it cannot get it
or it does not run, it compiles it with Go if Go is installed. Without Node,
[the binary is installed alone](#without-node-the-binary-alone).

Check the installation (all green is fine; a cross says what is missing):

```bash
mrydex-ai doctor
```

See all commands and what each one does:

```bash
mrydex-ai help
```

> [!TIP]
> If the terminal does not recognize `mrydex-ai`, open a new one. If it is still the same (it is not installed
> with `--no-external`, in CI or if npm failed), install it by hand:

```bash
npm install -g --allow-git=root github:MRydex/mrydex-ai
```

### Without Node: the binary alone

It downloads the binary of the latest release, verifies it against its SHA-256 and leaves it in
`~/.mrydex-ai/bin`. Then `install` is run from there.

<details>
<summary>Commands for Windows, Linux, macOS and Go</summary>

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/MRydex/mrydex-ai/main/install.ps1 | iex
& "$HOME\.mrydex-ai\bin\mrydex-ai.exe" install --yes
```

Linux and macOS:

```bash
curl -fsSL https://raw.githubusercontent.com/MRydex/mrydex-ai/main/install.sh | sh
~/.mrydex-ai/bin/mrydex-ai install --yes
```

With Go 1.24+ installed, compiled on your machine:

```bash
go install github.com/MRydex/mrydex-ai/cmd/mrydex-ai@main
mrydex-ai install --yes
```

</details>

> [!WARNING]
> A corporate antivirus can stop or delete a freshly downloaded executable it does not know yet (seen with
> Symantec Endpoint Protection). If the downloaded binary does not run, `npx` compiles it with Go when Go is
> installed; with `install.ps1` or `mrydex-ai update` the message says so and the way out is `go install`, or
> asking for the binary to be allowed.

### Install only a part

One stack, one agent, without third-party tools or without touching the permissions.

<details>
<summary>See the commands</summary>

One stack and one agent, only in your home (it is added to what you already had):

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install --stack back --agent claude --global
```

Several agents at once:

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install --agent claude,codex
```

With a menu to choose stack and agent (it shows only the first time and with a terminal):

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai
```

Without caveman, external skills, plugins, context7 or memory (graphify is installed anyway):

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install --no-external
```

Without touching the permission mode of Claude Code:

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install --no-auto
```

</details>

## Update

Downloads the latest version with all stacks and updates the `mrydex-ai` command:

```bash
mrydex-ai update
```

Installed with `npx`, `update` goes through `npx` again. With the binary alone, it downloads the one of the latest
release, verifies it against its SHA-256 and runs its `install`.

Without the command installed, or with a version older than 2.1.8:

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install
```

`mrydex-ai install` and `mrydex-ai sync` do not bring the new version: they reapply the one you already have.

Nothing tells you about a new version or updates by itself: `mrydex-ai version` checks the latest published one
when you run it.

> [!NOTE]
> In Codex the hook has to be approved once: open Codex and type `/hooks`.

> [!TIP]
> For the whole team to use the same version, pin the tag: `github:MRydex/mrydex-ai#v4.0.0`.

## Undo

Before it changes a file of yours (`settings.json`, `CLAUDE.md`, `AGENTS.md`, `.gitignore`...), it saves a copy.
It keeps the ones of the last 10 runs and the first one, with your files as they were before installing.

See the copies available:

```bash
mrydex-ai restore --list
```

Undo the last run:

```bash
mrydex-ai restore latest
```

Go back to a specific copy (the id comes from `--list`):

```bash
mrydex-ai restore 20261129-121205
```

Put back the skills and subagents of the package:

```bash
mrydex-ai sync
```

`restore` also leaves a copy: repeating `restore latest` goes back to the previous state, it does not go further
back. Restoring an old copy overwrites what you edited since then.

> [!WARNING]
> The copies keep your `settings.json` as it was: if it had tokens, they stay there until you delete
> `~/.mrydex-ai/backups`. `uninstall` does not delete that folder or `~/.mrydex-ai/editadas` (copies of the skills
> you had edited): they are deleted by hand.

## Uninstall

Removes what the package installed and keeps what is yours (it asks for confirmation). It does not touch graphify
(neither its git hook nor `graphify-out/`), caveman, the `.gitignore` entries or what is saved in the memory:

```bash
mrydex-ai uninstall
```

Remove only one stack:

```bash
mrydex-ai uninstall --stack front
```

Remove also the external skills and, if no stack is left, the Claude Code plugins and the context7 MCP:

```bash
mrydex-ai uninstall --all
```

Remove the `mrydex-ai` command (`uninstall` does not remove it): delete `~/.mrydex-ai/bin` and, if you installed
it with npm:

```bash
npm uninstall -g mrydex-ai
```

## Memory

It comes active: the agent remembers decisions across sessions with
[Engram](https://github.com/Gentleman-Programming/engram), a local binary with SQLite, with no account, cloud or
paid service. The installer downloads the binary, verifies its SHA-256 and, in each `install` or `update`, leaves
it at its latest release. In Claude Code, Codex and Gemini CLI there is no need to invoke it: the agent searches
and saves by itself, in all sessions.

See what it saved:

```bash
engram tui
```

Search for a text:

```bash
engram search "<text>"
```

Do not install it, or remove it if it was there:

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install --no-memory
```

Turn it on again:

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install --memory
```

Taking it to another machine, syncing it between several, changing its folder and what to do if `engram` is not in
the `PATH`: [MEMORIA.md](./MEMORIA.md).

## Review with evidence

A control that binds a review to an exact change and leaves a record in a receipt. It does not review the code by
itself. It runs inside a git repo.

> [!IMPORTANT]
> The receipt does not authorize commit, push or PR: that stays yours.

There is no need to type the commands: ask the agent ("run a review", "review this branch against main"). With a
high-risk change it does it by itself. The full flow runs in Claude Code and in Codex.

| Step | Command | What it does |
| :---: | --- | --- |
| 1 | `assess` | Measures the risk of the change (`passive`, `medium` or `high`) from what it touches: data, security, contracts others consume, concurrency, delivery. |
| 2 | `start` | Freezes the change (saves the hash of the diff) and says which reviewers are needed. |
| 3 | `record` | Records the result of each reviewer: a subagent that reads the diff and returns findings. |
| 4 | `run -- <command>` | Runs the build or the tests and binds the result to that same change. |
| 5 | `approve` | Writes the receipt only if every reviewer and the verification are there, and the code did not change after it was frozen. |

If something is edited after `start`, the hash changes and the review starts again. With `passive` or `medium`
risk there is no review, unless you ask for it.
[How it is triggered](FUNCIONAMIENTO.md#review-with-evidence-how-it-is-triggered).

Review what you have uncommitted, new files included (the default):

```bash
mrydex-ai review assess
```

Review one branch against another: stand on the branch to review and pass the other one (branch, tag or hash) with
`--base-ref`. It reviews the commits of your branch that are not in the other:

```bash
mrydex-ai review start --base-ref main
```

See which step it is at:

```bash
mrydex-ai review status
```

Turn the automatic review off or back on (it comes on):

```bash
mrydex-ai review mode off
```

## Plan usage in Claude Code

Shows above the prompt how much of the plan you have used: the 5-hour session, the week and, if your plan reports
it, the Fable week, each one with its percentage and when it renews. It works in the terminal, in the desktop app
and in the VS Code extension. It comes off.

```bash
mrydex-ai usage on
```

It applies to new Claude Code sessions. It does not spend quota: it reads `/usage`, which is a local command, at
most once every 5 minutes per session.

Turn it off, or see how it is:

```bash
mrydex-ai usage off
mrydex-ai usage status
```

## What each agent gets

Only the agents that are already on your machine. Exception: the skill folders `~/.claude/skills` and
`~/.agents/skills` (Codex) are created whenever you choose those agents or all of them.

| Agent | Skills | Subagents | Global instructions | Edit hooks | Memory MCP | Version notice |
| --- | :---: | :---: | :---: | :---: | :---: | :---: |
| Claude Code | ✔ | ✔ | ✔ | ✔ | ✔ | ✔ |
| Codex | ✔ | ✔ | ✔ | — | ✔ | ✔ |
| Gemini CLI | ✔ | ✔ | ✔ | — | ✔ | ✔ |
| Cursor | ✔ | ✔ | — | — | ✔ | ✔ |
| Copilot | ✔ | ✔ | ✔ | — | — | ✔ (CLI) |
| Antigravity | ✔ | ✔ | — | — | — | ✔ |
| OpenCode, Kilo Code, Qwen Code | ✔ | — | ✔ | — | — | — |
| Windsurf, Kiro | ✔ | — | — | — | — | — |

The table holds for `--agent all`. With `--agent claude` or `codex`, subagents and global instructions go only to
that agent; with `--agent antigravity`, only the skill. The hooks and settings of Claude Code and the memory MCP
are applied even if you choose another agent.

## Commands

| Command | What it does |
| --- | --- |
| `install` | Installs or reapplies the version you have. It is the default. |
| `update` | Downloads the latest version with all stacks and updates the `mrydex-ai` command. With `--stack`, it only adds the ones named. |
| `sync` | Puts back the skills and subagents of the package. |
| `doctor` | Checks that the installation is right. |
| `restore` | Takes your files back to an earlier copy. |
| `uninstall` | Removes what this package installed. |
| `review` | Review with evidence of a change. |
| `usage on\|off\|status` | Claude Code: plan usage (5 h session, week and Fable week) above the prompt, in all sessions. Off by default. |
| `version` | Shows the version you have and whether there is a newer one. |
| `help` | Shows all commands and what each one does. |

All of them except `review` accept `--dry-run`: it shows what it would do without writing anything.

The options of each command: `mrydex-ai help` or
[FUNCIONAMIENTO.md](./FUNCIONAMIENTO.md#commands-and-options).

## More detail

Where it installs, what it changes in Claude Code, which third-party tools it downloads, the hooks, the subagents
and how a version is published: [FUNCIONAMIENTO.md](./FUNCIONAMIENTO.md). The memory, step by step:
[MEMORIA.md](./MEMORIA.md).

## License

MIT. See [LICENSE](./LICENSE).
