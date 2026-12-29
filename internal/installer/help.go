package installer

import "strings"

// Text of `help`. Between braces go the colors ({b} bold, {c} cyan, {g} green, {d} dim, {/} end), the version and the
// state folder.
const helpText = `
{b}{c}mrydex-ai v{version}{/}
{d}Team skills (.NET 10 backend, Angular 22+ frontend and games) for AI agents{/}

{b}USAGE:{/}
  npx -y --allow-git=root github:MRydex/mrydex-ai [command] [options]
  mrydex-ai [command] [options]

{b}COMMANDS:{/}
  {g}install{/}                 Installs or updates (default). Adds to what is already installed: removes nothing
  {g}update{/}                  Downloads the latest version with all stacks and updates this command. Accepts the
                          install options
  {g}sync{/}                    Reapplies what is its own (skills, subagents, global block, hooks) from the saved
                          state. Downloads nothing from third parties. Running it twice changes nothing the
                          second time
  {g}uninstall{/}               Removes what this package installed. With --stack, only that stack
  {g}doctor{/}                  Checks what is installed, without writing anything
  {g}restore{/}                 Gives back the files of a snapshot: --list | latest | <id>
  {g}review{/}                  Review with evidence of the current repo's change: assess | start |
                          run -- <command> | record | approve | status | mode on|off|status
  {g}usage{/}                   Claude Code: plan usage (5 h session, week and Fable week) above the
                          prompt, in all sessions: on | off | status. Off by default
  {g}version{/}                 Shows the version you have and checks whether there is a newer one
  {g}help{/}                    Shows this help: all commands and their options

{b}install OPTIONS:{/}
  {g}-s, --stack <name>{/}      {b}back{/} | {b}front{/} | {b}game{/} | {b}all{/} (default: all). Accepts back,front
  {g}-a, --agent <name>{/}      Target agent (default: what is already installed, or all). Accepts several: claude,codex
                          {b}all{/}         (All: global + current repo if any)
                          {b}antigravity{/} (Antigravity, global in ~/.gemini/config/skills)
                          {b}claude{/}      (Claude Code, global)
                          {b}codex{/}       (Codex, global in ~/.agents/skills)
                          {b}cursor{/}      (Cursor / Windsurf; alias: windsurf)
                          {b}universal{/}   (Codex / Copilot with AGENTS.md; alias: copilot)
  {g}-y, --yes{/}               Without asking: all stacks and agents (global + current repo if any)
  {g}-g, --global{/}            Does not add the current repo (repos where you already installed are updated anyway)
  {g}-w, --workspace{/}         Also in the current repo (git repo root), with bridge files
  {g}-b, --bridge{/}            Same as --workspace: skill + AGENTS.md, CLAUDE.md and .cursorrules in the repo
  {g}-t, --target <path>{/}     Only copies the skills to <path>/<skill>. Configures nothing else
  {g}--no-memory{/}             Do not install the persistent memory across sessions, and remove it if it was there.
                          By default it is installed: downloads Engram (local binary, SQLite), registers it as
                          an MCP and adds its protocol to the global block of the agents that receive it
                          (Claude Code, Codex, Gemini CLI). --memory puts it back
  {g}--no-auto{/}               Claude Code: do not set any permission mode, and remove the one this installer set.
                          By default, if you did not choose a mode, auto is set: a classifier reviews each
                          action and stops the risky ones. --auto puts it back
  {g}--bypass{/}                Claude Code: bypassPermissions mode, tools run without review or
                          approval (only deny rules stop them). Stays until an --auto or a --no-auto
  {g}--no-external{/}           Does not download third-party code: caveman, external skills, plugins or
                          the Claude Code CLI, nor the memory, nor does it install the global mrydex-ai command.
                          The skills, subagents, hooks and graphify stay
  {g}--advisor <model>{/}       Claude Code: advisor (fable | opus | sonnet | off). Without the flag none is
                          configured (measured: it does not improve the executor alone); off removes any
                          existing one. Billed at the advisor's price; Anthropic API only.

{b}uninstall OPTIONS:{/}
  {g}-s, --stack <name>{/}      Removes only that stack and keeps the others
  {g}--all{/}                   Also the external skills, the Claude Code plugins and the context7 MCP
  {g}-y, --yes{/}               Without asking for confirmation

{b}COMMON OPTIONS:{/}
  {g}--dry-run{/}               Shows what it would do, without writing changes
  {g}-v, --version{/}           Shows the package version
  {g}-h, --help{/}              Shows this help

{b}EXAMPLES:{/}
  # Everything, without asking
  {d}npx -y --allow-git=root github:MRydex/mrydex-ai --yes{/}

  # Backend only for Claude Code
  {d}npx -y --allow-git=root github:MRydex/mrydex-ai install --stack back --agent claude --global{/}

  # Update what is already installed
  {d}npx -y --allow-git=root github:MRydex/mrydex-ai install{/}

  # Remove the frontend stack and undo the last change
  {d}mrydex-ai uninstall --stack front{/}
  {d}mrydex-ai restore latest{/}

{d}State and snapshots: {state}{/}
`

func printHelp() {
	banner()
	say("%s", strings.NewReplacer("{b}", bold, "{c}", cyan, "{g}", green, "{d}", dim, "{/}", reset, "{version}", pkgVersion, "{state}", stateDir()).Replace(helpText))
}
