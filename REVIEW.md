# Review instructions

A failure in this repo is the installer overwriting, deleting or leaving unrestorable a user file
(`settings.json`, `CLAUDE.md`, `AGENTS.md`, `.gitignore`), or leaving something in the home or in a repo that `uninstall`
cannot find. That is always Important: `main` is what `npx github:MRydex/mrydex-ai` and the binary of each release install, so what gets
merged reaches every machine.

- A claim about behavior comes with file and line as evidence.
- If a bug is part of a pattern, say so, so all the cases get fixed.
- When something that writes to disk changes (`state.go`, `claude.go`, `project.go` and `subagents.go` in `internal/installer`):
  check that every write goes through `writeFileSafe`, `removeFile`, `track` or `writeOwned`, and that `uninstall` and
  `restore` undo it.
- When `internal/hooks` or `internal/review` changes: they import nothing from `internal/installer`, and a hook that fails
  inside exits with 0 (it does not block the session of whoever has it installed).
- An `if` per stack outside `stacks.go`, `roles.go` and `externalskills.go` (`internal/installer`) is Important. A new
  dependency (Go module or npm package) too: the package has none.
- Do not review `CHANGELOG.md` or what `npm test` already checks (links, anchors, `§N.M` references, version).
- Style and naming are Nit. Report five at most.
