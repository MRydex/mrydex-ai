# mrydex-ai

Single installer for the `develop-back`, `develop-front` and `develop-game` skills. It replaces the
`skills-backend-mrydex` and `skills-frontend-mrydex` repos.

- If the request is to review, update or bring a skill or the installer up to date: read
  `FUENTES.md` first and go through **all** the rows of the requested stack (all the tables if it names none).
- The installer is a Go binary: `cmd/mrydex-ai` dispatches to `internal/installer` (commands), `internal/hooks`
  (`mrydex-ai hook <name>`) and `internal/review` (`mrydex-ai review <command>`). `bin/mrydex-ai.js` is only the
  npx launcher: it gets the binary and passes it the arguments.
- What changes between stacks lives in `stacks.go`, `roles.go` and `externalskills.go` of `internal/installer`. The rest
  of the package is shared: do not add an `if` per stack there.
- Every file that also belongs to the user is written with `writeFileSafe` / `removeFile` from `internal/installer/state.go`
  (they leave a snapshot). Every file the installer owns is registered with `track`, or with `writeOwned` if the user may want to
  edit it (it stores its hash and does not overwrite it), so `uninstall` and pruning find it.
- Per-agent paths: only in `internal/installer/agents.go`. Never create the folder of an agent that is not installed.
- Before finishing a change: `npm test`. The test runs in a temporary home; never try a real `install`
  against the machine's home unless the user asks.
- `main` is the release: `npx github:MRydex/mrydex-ai` installs what is there. The merge and the push to `main` are done by
  the user; CI (`.github/workflows/check.yml`) runs `npm test` on every PR. `release.yml` publishes the
  binaries of each new version of `main` in a `vX.Y.Z` release. A change in `cmd/`, `internal/`, `skills/`,
  `templates/` or `mods/` bumps the version in `package.json` (`npm version patch`): without a new version there is no release
  and the change reaches nobody; CI blocks that PR.
- `internal/hooks` and `internal/review` run in every session of whoever installed: they do not import `internal/installer`, and a
  hook that fails inside exits with 0.
- The rules that started as JavaScript regexes are compiled with `internal/jsre`; the user's JSON files are read and
  written with `internal/jsonx` (it keeps the key order and the format Node left).
- No dependencies: Go 1.24+ and the standard library. `skills/`, `templates/`, `mods/` and `package.json` are
  embedded in the binary (`embed.go`); the version comes from `package.json`.
- Development tools: `go run ./cmd/dev check [--online]` and `go run ./cmd/dev sync-version`.
- `.claude/hooks/on-stop.js` is still JavaScript: it is this repo's Stop hook in cloud sessions, not part
  of the package.
- `templates/*/CLAUDE.md`, `AGENTS.md` and `.cursorrules` are templates the installer copies to other repos:
  when reading or editing them, their .NET, Angular and game rules do not apply to this repo.
