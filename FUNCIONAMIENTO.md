# How mrydex-ai works

The detail of what the installer does. To install and use it, the [README](./README.md) is enough.

## Where it installs

- **Skills**: `~/.claude/skills`, `~/.agents/skills` (Codex) and `~/.gemini/config/skills` (Antigravity: with
  all agents only if `~/.gemini` exists; with `--agent antigravity` it is created). With all agents, also the skill
  folder of each agent present: Gemini CLI, Cursor, Copilot CLI, OpenCode, Kilo Code, Qwen Code, Windsurf and Kiro.
  If a third-party tool creates the folder of an agent during the run, its skills are installed in that same run.
- **Subagents**: the `agents/` folder of Claude Code, Codex, Cursor, Gemini CLI, Antigravity and Copilot, only if
  the agent is there. Claude Code also gets its own `Explore` on Haiku.
- **Global instructions**: a block between `<!-- mrydex-ai:start -->` and `<!-- mrydex-ai:end -->` in
  `~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md`, `~/.gemini/GEMINI.md`, `~/.config/opencode/AGENTS.md`,
  `~/.config/kilo/AGENTS.md`, `~/.qwen/QWEN.md` and `~/.copilot/copilot-instructions.md`. The rest of the file is
  not touched.
- **Binary**: `~/.mrydex-ai/bin/mrydex-ai` (`.exe` on Windows). `install` and `sync` leave there a copy of the one
  that ran.
- **Hooks**: registered in `~/.claude/settings.json` as `<binary> hook <name>` and
  `<binary> review hook-start|hook-stop`. The path goes without quotes if it does not need them, so the line runs
  the same in sh, Git Bash and PowerShell; with spaces it goes between single quotes and, on Windows without Git
  Bash, as `& '<binary>' …` with `"shell": "powershell"`.
  The Node scripts that versions up to 4.2.9 left (`~/.claude/hooks/mrydex-ai/` and `~/.mrydex-ai/review.js`)
  are removed in the first `install` or `sync`.
- **In the repo**: `.agents/skills/<skill>`, `skills/<skill>`, `AGENTS.md`, `CLAUDE.md`, `.cursorrules`, the AI
  entries in `.gitignore`, the graphify graph with a git hook (post-commit) that keeps it current, and the caveman
  rules (except with `--no-external`). Only the stack the repo uses. A bridge file that is not ours is not
  overwritten.
- **`mrydex-ai` command**: through `npx`, in the global npm prefix (a launcher that runs the binary; it is removed
  with `npm uninstall -g mrydex-ai`) and the binary it downloaded or compiled, in `~/.mrydex-ai/cache/`. With
  `install.ps1`, `install.sh` or `mrydex-ai update`, in `~/.mrydex-ai/bin`.
- **State and copies**: `~/.mrydex-ai/state.json` and `~/.mrydex-ai/backups/`. The folder of each skill is replaced
  whole in `install` and `sync` and deleted in `uninstall`. If you changed it after installing with 2.1.12 or
  newer, a copy is left first in `~/.mrydex-ai/editadas/` (that folder is not pruned by itself). If the copy fails,
  the skill is not touched. Review receipts: `~/.mrydex-ai/reviews/`.

`CODEX_HOME`, `COPILOT_HOME` and `XDG_CONFIG_HOME` (OpenCode) are respected. `MRYDEX_AI_HOME` changes the state
folder. `MRYDEX_AI_NO_UPDATE_CHECK` with any value turns off the check of `mrydex-ai version` (and with it `update`
with the binary alone). `MRYDEX_AI_RELEASE_URL` and `MRYDEX_AI_VERSION_URL` change where the binary and its
version are downloaded from (the npx launcher, `update`, `install.sh` and `install.ps1`); they accept `file://`, to
install without network from a release copied to a folder (`<folder>/vX.Y.Z/` with the binaries and
`checksums.txt`, and `<folder>/package.json`); `install.sh` does it with curl.

## Which third-party tools it downloads

caveman, graphify (with uv or Python if missing), the external skills of each stack (security, ponytail,
agent-skills and, for frontend, animation, UI and browser; for games, only `security-audit`, ponytail, architecture
and part of agent-skills), the `claude-code-setup` and `claude-security` plugins, the `context7` MCP, the Claude
Code CLI, the `agent-browser` CLI (frontend) and Engram.

In each `install`, except with `--no-external`, it removes the `task-observer` skills and the Caveman Cloud ones
(`caveman-setup`, `caveman-discover`, `caveman-evidence-review`, `caveman-manage`, `caveman-optimize`,
`caveman-learn`), which are not used. The leftovers of Headroom are removed in every `install`.

The external skills are downloaded from the reviewed commit of each repo (`pinned` in
`internal/installer/externalskills.go`): a later change in those repos does not arrive until a version of
mrydex-ai raises the commit. The rest (caveman, graphify, the plugins, `context7`, the Claude Code CLI,
`agent-browser` and Engram) is downloaded at its latest version, not pinned: whoever controls one of those repos or
packages can run code on your machine. Engram, uv and the mrydex-ai binary are verified against the SHA-256 that
their own release publishes. The third-party skills that their author marked only for `/name` are also left
available for the agent to load by itself.

It does not install dynamic pentest tools. Before a release, optional: Shannon (`KeygraphHQ/shannon`) or ARTEX
(`BaaRai/ARTEX`) against staging, never production, and only with written authorization: they launch real attacks,
modify data and consume the LLM's API.

## What it changes in Claude Code

In `~/.claude/settings.json`: autocompaction at 40%, subagents with no model of their own on Sonnet, the package's
skills listed only by name (the listing budget goes up to 2.5%), `deny` rules for secrets and for deletions of
root or home, and permission for `graphify query`, `update`, `explain` and `path`. A value you already had is not
overwritten.

Permission mode: it sets `permissions.defaultMode: auto` only if you had no mode. In that mode a Claude Code
classifier reviews each action and stops the risky ones; the `deny` rules still apply. Claude Code asks you to
accept it the first time; if your account, model or version does not have it, it starts in the normal mode, with
no error. `--no-auto` removes the mode the installer set and sets none; `--bypass` sets `bypassPermissions` (no
review or approval, meant for containers or isolated machines); `--auto` goes back to the default mode. The choice
is remembered in the following runs. A `bypassPermissions` set by a version up to 2.1.6 becomes `auto` on update.
`uninstall` removes the mode the installer set.

Plan usage (`mrydex-ai usage on`, off by default): it copies a mod to `~/.mrydex-ai/mods/uso-plan` and adds that
folder to `env.CLAUDE_CODE_PLUGIN_DIRS`, without removing the ones you already had there. Claude Code loads it in
each new session and draws above the prompt the usage of the 5-hour session, of the week and, if your plan reports
it, of the Fable week. To read it, it runs `claude -p "/usage"` from your home, at most once every 5 minutes per
session and only while you use it: it is a local command, not a request to the model. `usage off` and `uninstall`
remove the folder and the variable; `sync` and `install` keep it current.

## New version

No command or hook tells you about a new version: `mrydex-ai version` checks the latest published one when you
run it. Of the version number read from GitHub only the form `X.Y.Z` is accepted.

Up to 4.0.37 a session-start hook was registered for that notice in Codex (`~/.codex/hooks.json`), Gemini CLI
(`~/.gemini/settings.json`), Cursor (`~/.cursor/hooks.json`), Copilot CLI (`~/.copilot/hooks/mrydex-ai.json`) and
Antigravity (`~/.gemini/config/hooks.json`). `install`, `sync` and `uninstall` remove that entry and delete the
file if it was left empty; your other hooks are not touched. If the file cannot be edited (broken JSON or another
shape), it tells you to remove it by hand and leaves `~/.mrydex-ai/update-notice.js` as a script that neither
checks nor notifies, so the hook does not fail.

## Claude Code hooks: when they run

| When | What it does |
| --- | --- |
| When the session opens | Loads the repo's `tasks/lessons.md` (if it is not versioned in git and is not a link) and deletes old graphify snapshots. |
| Before an edit | `guard-secrets` stops secrets in what the agent edits and, in terminal commands and web requests (`WebFetch`, `WebSearch`), tokens and keys of a known format. In Angular, `guard-spec` asks for confirmation to create `*.spec.ts` or `*.test.ts`. |
| After an edit | Formats: `dotnet format` if there is an `.editorconfig`, prettier if the repo already uses it (it runs the prettier that `npm install` left in a git repo, with the repo's configuration; one that is versioned, outside a git repo, or when git does not answer, is not run). |
| When the turn ends | In Angular, `guard-rules` checks the added lines. If there was a high-risk change without a receipt, it reminds about the review with evidence. |

`guard-secrets` is a safety net, not a barrier. The receipt of `review run` saves the command without the values
it recognizes as a secret; `-p value` outside `docker login`, `az login`, `mysql`, `mysqldump` and `mysqladmin`
(attached), `sqlcmd`, `osql` and `bcp` (these three, `-P`) is not recognized (of `dotnet user-secrets set` the key
and the value are covered), and a value without quotes ends at the first space. Two commands that differ only in
that value count as the same verification: the last run is the one that counts.

## Review with evidence: how it is triggered

The global instructions that `install` leaves tell the agent to follow the steps of the review when you ask for
it, and also by itself when the change is high risk. In Claude Code, in addition, a hook reminds it if it ends a
high-risk change without a receipt.

The reviewers are subagents: the full flow runs in Claude Code and in Codex. Without `mrydex-ai`, the agent can
still review, but in its own way: without measuring the risk, without fixed reviewers and without a receipt.

If after two corrections the reviewers still confirm findings, the agent stops correcting and tells you what is
still open: you decide.

## Commands and options

The list of commands is in the [README](./README.md#commands); `mrydex-ai help` shows the same as these tables.

| `install` option | What it does |
| --- | --- |
| `-s, --stack back\|front\|game\|all` | Stack to install. Accepts several with a comma: `back,front`. Without this option all of them go, also in `update`. With `--stack` only the ones named are added; to remove one, `uninstall --stack`. |
| `-a, --agent <name>` | `all`, `claude`, `codex`, `antigravity`, `cursor` (or `windsurf`), `universal` (or `copilot`). Accepts several with a comma. `cursor`, `windsurf`, `universal` and `copilot` are the same as `all`. |
| `-y, --yes` | Without asking: all stacks and agents. In `uninstall`, without asking for confirmation. |
| `-g, --global` | Only the home, even inside a repo. |
| `-w, --workspace` (or `-b, --bridge`) | Also in the current repo, with bridge files (`AGENTS.md`, `CLAUDE.md`, `.cursorrules`). Inside a git repo it is already so with `--agent all`, `codex`, `cursor`, `windsurf`, `universal` or `copilot`. |
| `-t, --target <path>` | Only copies the skills to `<path>/<skill>`. Configures nothing else. |
| `--no-memory` / `--memory` | Without persistent memory / with memory. |
| `--no-auto` / `--auto` | Without a permission mode in Claude Code / with the `auto` mode (default). |
| `--bypass` | Claude Code in `bypassPermissions`: tools run without review or approval. |
| `--no-external` | Does not download caveman, external skills, plugins, context7, the Claude Code CLI, `agent-browser` or the memory. Graphify is installed anyway. |
| `--advisor <model>` | Claude Code: advisor (`fable`, `opus`, `sonnet`, `off`). Without the flag none is configured. |

| `uninstall` option | What it does |
| --- | --- |
| `-s, --stack <name>` | Removes only that stack and keeps the others. |
| `--all` | Also the external skills, the Claude Code plugins and the context7 MCP. |
| `-y, --yes` | Without asking for confirmation. |

| Common option | What it does |
| --- | --- |
| `--dry-run` | Shows what it would do, without writing changes. All commands accept it except `review`. |
| `-v, --version` | Shows the package version. |
| `-h, --help` | Shows the help. |

## Subagents

They are asked for by name in the message, for example "review this change with `auditor-sql`". In Codex the names
use an underscore: `auditor_sql`.

- For any stack: `investigador`, `ejecutor`, `revisor-checklist`, `auditor-contrato-api`, `revisor-auth`.
  `ejecutor` and `revisor-checklist` bring the rules of the installed stacks. Migrating (.NET or Angular), writing
  the missing tests and creating or fixing a pipeline are also asked of `ejecutor`: the request says what kind of
  work it is.
- Backend: `auditor-sql`.
- Review with evidence: `revisor-confiabilidad`, `revisor-riesgo`, `refutador`.

## Memory, doctor, state and review: the fine print

- **Memory**: the Engram binary goes to `%LOCALAPPDATA%\engram\bin` or `~/.local/bin`; each `install` or `update`
  takes it to the latest release if it was old. The `engram` MCP is registered in Claude Code, Codex, Cursor and
  Gemini CLI, in the ones that are there. The usage protocol goes in the global instructions of Claude Code, Codex
  and Gemini CLI: there the agent searches and saves by itself. Cursor has the tools, without the protocol. `sync`
  and `--no-external` do not download it. A full `uninstall` removes the MCP, not the binary or what is saved;
  with `--stack` and another stack installed, the memory stays.
- **`doctor`** checks: state and version, skills per agent, subagents and global block of Claude Code, hooks,
  `deny` rules, `context7`, graphify, memory (binary and MCP in Claude Code, Cursor and Gemini CLI), the plan usage
  mod if it is on and the repo's graph.
- **State**: `state.json` keeps stacks, agents, repos, the package's files and what it added to `settings.json`. A
  run that changes nothing leaves no copy. If a run fails halfway, your files go back by themselves.
- **`uninstall`** does not touch graphify, caveman, the Engram binary, the review receipts, the backup copies
  (`backups/`) or the copies of skills you had edited (`editadas/`).
- **Menu**: it shows only the first time, with no options and with a terminal. After that, `install` repeats what
  is already installed.
- **Review**: a change is high risk when it touches authentication or permissions, SQL or migrations, API
  contracts, delivery or environment, concurrency, or has more than 400 lines. To approve, an `ok` from each
  reviewer and a `run -- <command>` that passes are needed.
- **Earlier packages**: `install` replaces what `skills-backend-mrydex` and `skills-frontend-mrydex` left.

## For whoever maintains the repo

Go 1.24+ is needed (and Node only to test the npx launcher). Before finishing a change: it runs `go vet`, the
package check (`go run ./cmd/dev check`) and the tests, with the full cycle in a temporary home.

```bash
npm test
```

Publishing a version: raise `version` in `package.json`, copy it to the skills, make the commit and create the
annotated tag `vX.Y.Z`. The `mrydex-ai` command is installed from that tag; `mrydex-ai version` reads the
`package.json` of `main` (through `npx`) or the one of the latest release (binary alone) and, if it cannot, those
tags. Every change in what the binary carries (`cmd/`, `internal/`, `skills/`, `templates/`, `mods/`) raises the
version: the launcher and `update` choose the binary by version, and the CI stops the PR that does not raise it.
With `npm version` the steps go together.

The binaries are published by the CI: on each push to `main`, `.github/workflows/release.yml` looks at the version
in `package.json` and, if it has no release yet, compiles the six platforms (Windows, Linux and macOS, on amd64
and arm64) and publishes the release `vX.Y.Z` with `checksums.txt`. Until that release exists (a few minutes after
the push), `npx` compiles with Go if it is installed and, if not, says so.

```bash
npm version minor
```

Push the commit and the tag.

```bash
git push --follow-tags
```

If you raised the version by hand, copy it to the skills.

```bash
npm run sync-version
```

And create the annotated tag (`--follow-tags` does not push lightweight ones).

```bash
git tag -a vX.Y.Z -m "X.Y.Z"
```

## If the `mrydex-ai` command is missing

`install` leaves it installed in the global npm when it runs through `npx`. With the binary alone, the command is
`~/.mrydex-ai/bin/mrydex-ai`: `install` warns if that folder is not in the `PATH`. It does not install it with
`--no-external`, with `--dry-run`, on a CI server or if npm fails (it says why). In that case each command is run
with `npx -y --allow-git=root github:MRydex/mrydex-ai <command>`. With `--no-external`, `doctor` marks `context7`,
the memory and, for frontend, `agent-browser` as missing: that is expected. `doctor` exits with code 1 if
something is missing.
