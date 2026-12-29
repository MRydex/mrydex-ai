---
name: verify
description: Verifies a mrydex-ai change by running the real installer in a throwaway home. Use before calling a change in cmd/, internal/, bin/, skills/ or templates/ done.
---

# Verify a mrydex-ai change

Nothing to install: Go 1.24+ and git are enough (Node only for the npx launcher test). Everything runs from the repo root, headless.

## 1. The package test

```bash
npm test
```

It takes a few minutes. It runs `go vet`, checks links, anchors, `§N.M`, the version of the `.md` files and code format
(`go run ./cmd/dev check`), and runs the tests: install, sync, uninstall and restore in a temporary home with the
real binary. It exits with 0 if everything passes. The tests for `update`, the npx launcher and
`install.sh` / `install.ps1` read the release from a folder (`file://`), with no network; they are skipped only if
Node is missing or a `PATH` with Node and without Go cannot be built (the launcher one), or if the shell or `curl` of the script is missing (the
`install.sh` / `install.ps1` one).

## 2. The part that changed, with the CLI

In a throwaway home and with `--dry-run`. Without `--dry-run`, `install` on Windows also cleans `HEADROOM_*`
environment variables and a scheduled task of the real machine even if the home is temporary: a real `install` only if the
user asks.

```bash
tmp=$(mktemp -d)
go build -o "$tmp/mrydex-ai" ./cmd/mrydex-ai   # on Windows: "$tmp/mrydex-ai.exe"
run() { HOME="$tmp" USERPROFILE="$tmp" MRYDEX_AI_HOME="$tmp/.mrydex-ai" CODEX_HOME= COPILOT_HOME= XDG_CONFIG_HOME= "$tmp/mrydex-ai" "$@"; }

run install --dry-run --no-external --global --agent claude --stack back   # change stack and agent to the ones touched
run doctor
```

- Change in a skill or template: read in the output that the touched file is among what would be copied.
- Change in a hook of `internal/hooks`: run it on its own with the event JSON on stdin and look at output and code:
  `echo '<event json>' | run hook <name>; echo "exit=$?"`. The JSON shape of each hook is in its cases
  in `internal/hooks/hooks_test.go`. A hook that blocks answers on stdout and exits with 0; with no output, it let it through.

## 3. Something that has to fail

```bash
run install --dry-run --stack no-existe; echo "exit=$?"
```

It has to warn about the invalid stack and exit with non-zero. For a change in a validation, try the input that
validation rejects.

## 4. Report

Show the output of each step and the exit codes. Say what could not be tested (another operating system, an
agent that is not installed, a real `install`).
