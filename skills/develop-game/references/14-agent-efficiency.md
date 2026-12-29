# 14. Agent efficiency

## 14.2 Engine documentation

1. The repo's code and the installed version.
2. MCP `context7`, with the exact version ("Godot 4.7 DirAccess"). No project data in the query.
3. Official documentation of that version. A tutorial or a forum may be from an earlier version: do not copy without
   checking that the API exists.
4. A minimal test in a temporary folder, when the doc does not say. It is worth more than memory.

## 14.3 Subagents

- Exploration of 3+ files that will not be edited, build or cook logs: `Explore` in Claude Code, `investigador`
  in other agents.
- Mechanical change in 8+ files with a clear pattern, or upgrading the engine version (only on request): `ejecutor`.
- Diff of 3+ files against [checklists.md](./checklists.md): `revisor-checklist`.
- Never two agents on the same scene or prefab: they do not merge well. One engine editor per project.
- The brief carries the rules that apply and the name of the engine, not the whole skill.
- When in doubt, do it yourself.

## 14.4 Context

State in `odd/tasks/<feature>.md` before compacting. Do not read whole `.tscn`, `.unity`, `.prefab`, atlas or log files:
search for the node or the line. Do not open binaries.

## 14.9 External skills by area

First the rule of the repo and of this skill; the external one is method. The web security, web UI and browser skills
are **not loaded** in a game, even if installed.

| Area or moment | External skill | Rules in case of conflict |
| :--- | :--- | :--- |
| Idea with no shape | `idea-refine` | §10.2: playable first |
| Large system: spec and plan | `spec-driven-development`, `planning-and-task-breakdown` | §1.8, §10.2 |
| Implement step by step | `incremental-implementation` | §10.2 |
| Rules, formulas and saves | `test-driven-development` | §5.1: the repo's runner |
| Hard-to-reproduce error | `debugging-and-error-recovery` | §5.2 |
| Stutters | `performance-optimization` (the method; its web metrics do not apply) | §4.1 |
| Minimal code and diff review | `ponytail`, `ponytail-review`, `code-simplification`, `code-review-and-quality` | §10.3 |
| Architecture review, only on request | `improve-codebase-architecture` | §1 |
| Measure whether `/code-review` finds the repo's bugs, only on request | `/eval-builder` (comes with Claude Code; 3 reviews per PR, costs money) | The user approves the cost |
| Security audit | `security-audit` in guide mode | §6 |

**Pinned commits** (those of `pinned` in `internal/installer/externalskills.go`; `go run ./cmd/dev check` compares them):

- `cloudflare/security-audit-skill#c1c8a8c1471069fb0e188eeaff69b8e8db6564a8`
- `DietrichGebert/ponytail#ebd8654c2c627f721eb8f9c0d1bd4090a29f9e10`
- `mattpocock/skills#9169c92c5e536f285f006f878095963b4afc675e`
- `addyosmani/agent-skills#57d90c8b288b6d87787e6451f24af6e095ef4488`

One is missing: warn in one line and install it with `npx -y skills@1.10.1 add <owner/repo>#<commit> --global --yes --skill
<name>` (in read-only mode, only warn). Never from a fork or from a marketplace result.
