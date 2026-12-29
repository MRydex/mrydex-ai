## 11. Workflow orchestration

How the agent tackles a task from start to finish: what to look at before touching code, when to plan,
how to verify before saying "done" and how to learn from corrections. It does not repeat
[14-agent-efficiency.md](./14-agent-efficiency.md) (communication mode, consulting other agents,
orchestrator/subagent split): that lives there.

Index: [11.1](#111-explore-before-editing) Explore before editing ·
[11.2](#112-plan-for-non-trivial-tasks) Plan for non-trivial tasks ·
[11.3](#113-verification-before-declaring-done) Verification before "done" ·
[11.4](#114-small-bounded-commits) Small commits ·
[11.5](#115-do-not-expand-the-scope) Do not expand the scope ·
[11.6](#116-ask-everything-needed-once-before-starting) Ask everything before starting ·
[11.7](#117-root-cause-and-simplicity) Root cause, simplicity and no over-engineering ·
[11.8](#118-self-improvement-loop-taskslessonsmd) Self-improvement loop ·
[11.9](#119-quality-audit-readability-scalability-efficiency-duplicates-and-unused-code) Quality audit.

### 11.1 Explore before editing

- A read-only request (question, explanation, review, "¿cómo funciona X?") **stays read-only**: answer it without
  editing files. If the answer suggests a change, propose it in one line and wait for the user to ask for it.
- Before touching a file: read what is being edited with its context (not only the line in the request) and check
  who uses it (callers, related types). Editing blind on a fragment causes regressions that the
  diff does not show.
- Who uses it is found with `grep` for the symbol **and** for the text others use to name it: route, selector,
  i18n key, CSS variable or token, symbol exported in `public-api.ts`. A grep by symbol does not see strings
  or names built at runtime. If what is touched is a contract with the back end or a library used by another
  app, and that project is in the workspace or in a sibling folder, search there too, read-only and only
  for what is touched. If it is not at hand, the report says so ("consumers out of scope: not verified").
- Look for the convention already used in the module/feature (naming, structure, way of solving a similar
  case) before imposing a new pattern of your own.
- If the request is ambiguous about **which** files it touches, locate them first (search by symbol, grep) and
  confirm the real scope before writing a line.
- Heavy exploration (large repos, searching across multiple folders) is delegated to a cheap subagent;
  see [14-agent-efficiency.md](./14-agent-efficiency.md) §14.3.

### 11.2 Plan for non-trivial tasks

**Protocol** (ODD, the same as gentle-ai), on every request:

1. **Authorize**: does the request authorize a change? Explaining, investigating or proposing stays read-only.
2. **Explore** the code and the requirements before writing, in proportion to the request (§11.1).
3. **Resolve doubts**: the ones that change the result are asked together, once (§11.6). With no human decision
   pending, carry on.
4. **Classify** small or large (table below).
5. **Record before writing**: in a large task, the document (and, with memory installed, its copy in Engram) exists
   before the first code change. Announce in one line the path and how many tasks it has.
6. **Implement task by task** (below).
7. **Close**: report the verified result, each failed or pending check and the next step.

**Classify**: the question is whether the task can be **resumed in another session with only the request and `git diff`**.
The number of files, commands or fixes does not decide, nor does the user asking for a list of steps.

| Class | Criterion | How to work |
| :--- | :--- | :--- |
| **Small** | It is understood, the risk is bounded and it can be resumed with the request + `git diff` (a fix, a tweak to a component, a rename) | Directly, no task document. Subagents only if they meet §14.3.4 |
| **Large** | It cannot be resumed without more context: design decisions, several stages, steps that depend on others, more than one session | Task document at `odd/tasks/<feature>.md` before coding |

**Task document** (`odd/tasks/<feature>.md`, one file per feature with a kebab-case name: several features
in progress coexist without overwriting each other). It is the specification the subagents read:

```markdown
# <feature>
L1: <user request, verbatim, not summarized>
Runner: <repo build and lint, e.g. `ng build` + `ng lint`>
Branch: <working branch>

## Specs
- S1: <expected behavior; texts, error messages and examples quoted verbatim>
  - Accepts: <verifiable criterion> — Check: <build, lint or browser check that shows it>

## Tasks
- [ ] T1 (S1) — route: inline | <subagent> — risk: trivial | medium | high — commit: <hash or "no commit">

## Log
- <date> T1 done: <observed evidence, decision and its reason, touched files>
- <date> Blocker: <what is missing and who decides>
```

- `L1` keeps the literal request: it is the reference for not expanding the scope (§11.5). User corrections,
  evidence and reasons are added to the `Log`; `Log` always goes last.
- Each task points to its specs and carries its risk (§11.3). About 400 written lines per task is a guide for
  planning, not an acceptance criterion: the task is cut by comprehension, risk and ease of resuming.
- A requirement change rewrites only the affected spec and reopens only its task. Adding or reopening a task carries
  its reason in the `Log`. The list is not rewritten whole.
- **Task by task**: finish, verify and note one before the next. Each task is defined with its
  done criterion **before** coding it (a check that can be run or looked at), and it is not closed until it
  passes. **Test first, without test files** (§8: no `*.spec.ts` or `*.test.ts` unless the user asks for
  them, but everything is tested): before changing, the spec's check shows the bug or the gap (in the app,
  console or network, §8.3); afterwards, the same check shows the expected result, with build and lint green. It is the RED and GREEN
  of the back end without saving the test. Never invent a runner.
- A task is marked only with observed evidence (the command and its output, or what was seen) and its line keeps the
  commit. The user decides the commit (§11.4): until then, `commit: sin commit`.
- **Delegate a task**: the brief passes the path of the document, the task ID and its `S#`, never a summary of the
  request. The subagent reads the document up to `## Log` before editing and reports which specs it covered.
- **Copy in Engram** (if the agent has memory installed): `mem_save` with `topic_key: odd/<feature>/tasks`,
  `type: decision` and as content the file path and the whole document. It is saved when the document is created,
  every time specs or tasks change (a task marked, a spec rewritten) and before `/compact` or `/clear`. Re-read
  the two writes: they are not atomic. The same `topic_key` updates the same memory and does not count as the request's `mem_save`. When creating or
  reopening the document, the title goes without `[CLOSED]`: a new feature with the name of a closed one is not skipped. It travels with `engram sync` like any memory and stays tied to the project. It follows the rule of
  not saving secrets: in the whole copy, secrets, tokens, personal data, hosts and internal names of customers or
  systems go as `[omitted]`, even if the file has them literally in `L1` or in a spec; the rest stays the same. Without Engram available: carry on with the file and say that
  the copy is pending.
- **When resuming**: list `odd/tasks/`. A `tasks/todo.md` in the previous format is moved to
  `odd/tasks/<feature>.md` and the user is told. With more than one feature in progress, ask which one is next. Read the file and the
  complete Engram copy (`mem_search "odd/"` and `mem_get_observation`). A copy with `[CLOSED]` (or `[CERRADA]`, from an earlier version) in the title
  is skipped, unless its file is still on this machine: the feature was closed on another one, say so and ask before
  deleting it. If the file is missing (another machine, fresh clone, worktree), recreate it from the copy: each `[omitted]`
  is marked as a gap and completed with the user. Reconcile with the code: each task's commit against
  `git log` / `git status`, and the build before continuing. When comparing file and copy, an `[omitted]` (or `[omitido]`, from an earlier version) does not count as a
  difference; if they differ in anything else, do not overwrite either: what the repo shows decides, and if that is not enough, the
  two versions are shown and the user is asked.
- **Close the feature**: each spec with its verdict and its evidence; the Engram copy is saved one last time with
  `[CLOSED]` in the title, the line `Status: CLOSED` at the start of the content and the main decision in one
  line (a search does not show it as pending), and only then is the file deleted.
- A non-trivial plan is re-read critically (or validated with the user when the task warrants it)
  before starting the implementation: changing course after writing code costs more than
  adjusting the plan in time.
- If midway an assumption of the plan turns out false (the API does not behave as thought, the
  real scope is different), **stop and re-plan** right then; do not keep forcing the original plan.

### 11.3 Verification before declaring "done"

- Never mark a task as done without proving it works: `ng build` and lint without errors and, except at trivial
  risk (§11.3), manual test of the flow in the app (see [08-sin-tests.md](./08-sin-tests.md) §8.3). No test files, but always tested.
- Re-reading your own code is not verifying. The most repeated failure in the traces of a coding agent
  ([LangChain, Feb 2026](https://www.langchain.com/blog/improving-deep-agents-with-harness-engineering)): it writes the solution,
  re-reads it, it looks fine and it stops. Before reporting, run the check against what was asked (the literal request and
  the specs of §11.2), not against what was written.
- If the bug or the feature has a reproducible case (console error, production log, steps in the
  UI), show that it now disappears; "it should work" is not enough.
- **Regression: what already worked keeps working.** Testing the new case is not enough. Before editing, note
  who uses what is touched (the callers of §11.1: other screens that use the component, the service, the
  pipe, the model or the shared style; `grep -rl` of the selector or the symbol) and, except at trivial risk, when
  done go through that again in the app, not only the flow of the request. A change in `shared/`, in an interceptor, a guard, a
  route or a global style: test at least one screen of each feature that uses it. Also connecting are a route
  (saved deep links and redirect from the old route), a provider (going from `providedIn: 'root'` to a component's
  `providers`, or the other way round, changes how many instances there are), the shape of a signal or a shared
  service, an i18n key, a design token and the public API of a library (test an app that
  consumes it). A change in a `Request`, a `Response` or a mapper: review all the services and screens that
  use that type and compare with the back end (field, nullability, enum). Without test files, regression is
  manual (§8.3) and is compared against the previous state: before editing, note the steps and the current result
  of a neighboring screen (screenshot, if the agent drives the browser); when done, repeat and compare. The
  report names which screens and consumers were tested again, which were not and why (no access, no
  environment, out of scope).
- **Do not lower the bar to get to green.** A build or lint that fails is fixed in the code, not in the
  check: no new `eslint-disable`, `@ts-ignore` or `@ts-expect-error` to cover the error, no rule
  turned off in `eslint.config.*`, no `strict` or `strictTemplates` loosened in `tsconfig`, no `any` or `as` to
  silence the compiler. If the rule does not apply to that case, say so in the report with the reason.
- **Report what was not verified.** "Build OK" is false if lint or the manual test was skipped: every
  check that was not run or could not be run is stated in the report, with the reason.
- A build that does not run because of the environment (not the code): `npx ngc -p tsconfig.app.json --noEmit`
  checks types and templates; report the blocker with the exact error.
- A green check proves only one thing: the report says what it covered and what it did not (the build does not prove
  the flow in the UI; the manual test of one case does not prove the others). Evidence goes first: the
  command that was run and its output, then the summary.
- Pre-existing errors: the build and lint are judged by the **new** errors of the change. The
  old ones are reported in one line, are not fixed out of scope (§11.5) and are no excuse
  for leaving a new one.
- Retry cap: if the same build or lint error persists after **3 attempts** at a fix, stop,
  note it as `Blocker` in the `Log` (§11.2; with no document, in the report) with the exact error and what was tried, and report it. Do not keep trying
  variants blindly. Going in circles also stops it, even if the error changes: the same file edited several
  times without any check moving forward calls for re-reading the request and the plan and changing approach, not another variant.
- Facing a fix that feels like a patch: ask whether it solves the root cause (§11.7) or only covers the
  symptom.
- **A fix covers all the entries to the state it fixes.** Before writing it, list the ways
  that state is reached: create and edit, initial load and reload, direct URL and internal navigation,
  a value that arrives through `input()` and through a service. When reviewing, read the whole function and its siblings (the
  other branch of the `@switch` or the `if`, the create next to the edit), not only the lines of the diff.
- **Derived or stored state: what invalidates it.** For each cache, `Map` or signal with a
  computed value that the change adds or uses: what happens when the input changes and when it disappears (deleted
  item, logout, route change). A `Map` indexed by something that comes and goes needs its deletion.
- **A silent failure weighs one level more.** If the change can fail with no visible error (empty `catch`,
  default value that covers a missing datum), review it with the risk above. A script or
  an automation fails closed: cut-off output, timeout or failed command is never read as "nothing
  to do".
- Before reporting the change, re-read the whole diff (not only the requested file): dead code,
  unused imports, debug `console.log`, commented-out HTML or code, a type removed or turned
  into `any` to make it compile, or the original error not resolved at its root should not reach review.
- Dead code: delete only what the change itself left unused (imports, variables, methods). Dead
  code that already existed is reported in one line and not touched (§11.5).

**Review according to risk**. The change is frozen before
reviewing it: the review adds no features.

| Risk | When | Review |
| :--- | :--- | :--- |
| **Trivial** | It does not change behavior: visible texts, SCSS styles without new selectors or mixins, static HTML (no bindings or control flow), mechanical rename, comments, formatting | Re-read the diff + build/lint + quick table of §15.2 |
| **Medium** | Everything else: component or service logic, bindings, forms, routes, new SCSS | The above + `ponytail-review` on the diff |
| **High** | Auth, tokens, interceptors, permissions, sensitive data, `package.json`, deleting or migrating data | The above + independent reviewer (`revisor-checklist` or `/code-review`; in auth, also `revisor-auth`) + deep offensive review with the skill of the area (§15.14, skills table) |

- The independent reviewer receives the request (`L1`), the specs and the diff; not the reasoning of whoever
  wrote it. That way it judges against what was asked and does not inherit its assumptions.

- **Double judge**, only at high risk with a lot at stake (auth,
  data migration, token interceptor): two independent reviewers in parallel, who do not see
  each other's result, on the same diff. A finding that both flag: it is fixed. A finding from only
  one: the orchestrator decides by reading the code. After fixing, a single re-check.
- A single round of correction per finding. If the correction does not close it, report it to the user instead
  of iterating.
- Commit, push and release are decided by the user.

**Long or cloud sessions (Claude Code)**

When nobody approves each step, each control moves to the harness or the environment ([Anthropic, Dec 2026](https://claude.dev/blog/rethinking-claude-code-best-practices/)):

- A rule that cannot be broken does not stay only in `CLAUDE.md`: there the model is the one that complies, and in a long session the
  instruction is lost in a compaction. It goes to a `deny` rule, a hook or a CI check, and in `CLAUDE.md`
  one sentence with the reason remains.
- `deny` rule for what cannot be undone: discarding uncommitted changes (`git reset --hard`, `git checkout -- .`,
  `git clean`, `git stash drop`), merging (`gh pr merge`), publishing and deploying. A `Bash(...)` rule compares the
  text of the command: `Bash(git checkout -- *)` does not stop `git checkout .`. Badly written code is reverted: it needs no rule.
- "Done" is a check that passes or fails, defined before starting: `ng build` and lint green, plus the browser test of the touched flow (no test files: §8).
- A `Stop` hook that runs those checks: exiting with 2 and the detail on stderr sends the agent back to fix; with 1,
  Claude Code takes it as a broken hook and the agent ends anyway. With a cap of 3 rounds, so that a check that cannot
  pass does not hold the session.
- The merge is decided by CI and the branch rules (mandatory PR, job required by name, `CODEOWNERS` over the
  files that decide what happens), not the session: a cloud Project thread does not load the repo's `deny` rules or hooks.
- `.claude/` is in `.gitignore` (§10.9): sharing `.claude/settings.json` with the team needs an exception, which the
  user decides. Without it, the rules go in each person's `settings.json`.

### 11.4 Small, bounded commits

- One commit = one coherent logical change (a fix, a small feature, a refactor). Do not mix
  refactor and feature in the same commit: it makes review and selective revert harder.
- Size: about **400 written lines** per commit at most. A large task is split into several
  commits, one per task (or group of tasks) of the §11.2 document.
- A high-risk change (§11.3) goes in its own commit, not mixed with the rest.
- The message describes the **why** of the change; the **what** is already shown by the diff.
- If a task ended up touching modules unrelated to each other, separate them into different commits even if they
  were done in the same work session.

#### 11.4.1 Branch names

Format `type/task-name`, the same in front end and back end:

- `features/task-name`: new functionality.
- `bugs/task-name`: fix for an error found in development or testing.
- `hotfix/task-name`: urgent fix on production.
- There may be other types: they follow the same `type/task-name` format. Before inventing one, look at the
  ones the repo already uses (`git branch -r`).

Lowercase, words separated by hyphens, no spaces or accents, short and descriptive
(`features/login-with-pin`). If the repo already uses another convention, the repo's is followed. If an external skill
(`git-workflow-and-versioning`) proposes another format, this one wins.

### 11.5 Do not expand the scope

- Solve exactly what was asked, even if the skill prefers another approach: do it and propose the
  alternative in one line. Do not rewrite the architecture on your own.
- Respect the style of the file being edited (names, format, shape of comments), even if you
  would do it differently. Do not reformat or "improve" neighboring lines the task does not touch.
- If another problem shows up along the way (a bug unrelated to the task, improvable code, old
  TODO), note it and report it; do not fix it in passing within the same change.
- A "while we're at it" refactor that is not needed for the requested task is proposed separately, not applied
  unless the user asks for it.
- Exception: a minimal change indispensable for the requested task to compile or work (e.g. adjusting a
  type that breaks with the change) does go in the same commit, documented in the message.
- Before reporting, the diff is walked block by block and each change has its reason: the request asks for it,
  a reproduced error demands it (build, lint, console, the bug in the request or a regression seen in the app
  during the test of §11.3), or another rule of this skill demands it for what was asked to work (provider,
  route, contract with the API; the report names the section). A test that already existed also counts; none is created to justify a change
  ([08](./08-sin-tests.md)). A change without a reason does not go in: it is reverted or proposed separately. It applies equally to
  an implementation and to a fix.
### 11.6 Ask everything needed, once, before starting

- Before a non-trivial task (§11.2), identify **everything** that is missing to do it well:
  scope, expected behavior, edge cases, constraints, preferences between valid paths.
- Gather those doubts and ask them **in a single turn**, before writing code. Asking one at a time
  midway interrupts the work several times and forces redoing what was already done.
- Each question with concrete options and one **recommended** with its short reason. In Claude Code use
  `AskUserQuestion` (up to 4 questions per call, with options).
- If a new doubt appears during the task that changes the result, stop and ask. If it does not
  change it, pick the reasonable option, carry on and mention it in the final report.
- Assumptions are stated, not hidden: the ones made without asking go in one line at the
  start (large task: in `Specs`). The final report also lists the decisions the agent made
  that the request did not fix (defaults, what was left out of scope, which requirement it interpreted).
- If two sources contradict each other (the request and the skill, two instruction files, the code and the
  documentation), show both with their location and ask. Never average them or pick one in
  silence.
- Do not ask about something the agent can resolve alone with the repo's information: a convention already
  used in a similar file, a type already defined, a pattern already applied in another module.
- Bug report with evidence (error, log, steps in the UI, failing pipeline): go straight to
  reproducing it and to the root cause (§11.7), without asking for guidance. Ask only if there is no way to
  reproduce it. If the fix turns out large, it still carries the plan of §11.2.
- Ask when: the decision is business or product (what the UI must show, what rule applies),
  there is real ambiguity between two valid technical paths with no team convention to break the tie, or
  the action is irreversible/risky (deleting data, `push --force`, breaking a public API contract).
- When asking, propose a reasoned default option instead of an open question: "Do I use X or
  keep Y? I recommend X because [short reason]" moves faster than "What do I do here?".

### 11.7 Root cause and simplicity

- Look for the root cause of the problem, not the patch that hides it. A temporary fix is accepted only if
  it is documented as such (comment + reason) and is not presented as the definitive solution.
- Minimum necessary change: touch only what the task requires. Rewriting around it "to leave it
  tidy" is scope creep (§11.5), not a free improvement.
- What a command can answer, the command answers: counting, finding usages, validating types,
  formatting and comparing are solved by `grep`, `graphify query`, the compiler or a script; the
  model is left for the judgment decisions.
- File size limits and the anti-monolith rule (componentize instead of piling up
  responsibilities) are already defined in [01-project-structure.md](./01-project-structure.md) §1.4: they are
  not repeated here.

#### 11.7.1 No over-engineering

**Rule**: the simplest solution that solves what is asked today. Nothing "just in case". Simple code is
read, reviewed and changed faster than an abstraction.

**Forbidden without a real case that asks for it:**

| ❌ Over-engineering | ✅ Simple |
| :--- | :--- |
| Interface + abstract class + factory for a single implementation | One class or function |
| `InjectionToken` / `useFactory` for a value that never changes | An exported constant |
| "Generic" service (`BaseCrudService<T>`) for a single endpoint | The concrete service |
| Configurable component with 8 inputs for a single use | The concrete component |
| Splitting a small template, or one used only once, into subcomponents | Leave it in the parent's template (§1.4) |
| Layer of "adapters" or "repositories" over `HttpClient` / `httpResource` | Call directly from the service |
| Own store (NgRx style) for the state of one screen | Signals in the component or its service |
| Utilities, types or helpers "for the future" | Nothing. They are created when the second use appears |
| New library for something Angular or the platform already solves | The native API |

**When to abstract:** when the same code appears **a second time** (§1.5, §7.10), or when the
user asks for it. Never before.

**Check before delivering:**

- Does a new dev understand the change in 5 minutes?
- Does each new file, class, input and parameter have a use today?
- Can something be deleted and it still works? Then it is surplus: delete it.
- Is there a simpler or clearer way, knowing now everything that is known? Only in non-trivial
  changes: an obvious fix is not redesigned.
- Would a staff engineer approve it when reviewing the diff?
- What breaks first (empty or null data, 10x volume, network or service down)? Covered, or
  flagged in one line.
- Was there a user correction that helps future sessions? Then `tasks/lessons.md` updated (§11.8).

If the simple solution has a real limit (performance, security), choose the simple one anyway and flag
the limit in one line. The user decides whether the extra complexity is worth it.

### 11.8 Self-improvement loop: `tasks/lessons.md`

- After a user correction (rejected an approach, pointed out an error, asked to undo something),
  record in `tasks/lessons.md` only what would help future sessions: what was done wrong and the concrete
  rule. A one-off stumble of this session does not become a rule.
- Format of each lesson, 5 short lines (plus an optional one):

  ```markdown
  ## <short, stable topic: if the topic comes back, this entry is updated>
  - What: <what happened>
  - Why: <cause>
  - Where: <file, command or area>
  - Rule: <what to do next time>
  - Check: <how to detect it earlier next time>
  - Skill: <§ where it would go>  ← only if it holds for any project, not only for this repo
  ```

- The `Skill:` line marks candidates to promote to the team skill. Find them with
  `grep -n "^- Skill:" tasks/lessons.md`; the user decides which ones are added.
- Read `tasks/lessons.md` when starting a new session on the same project, before planning. In
  Claude Code the installer's `SessionStart` hook loads it automatically (also after compacting); in
  other agents, read it by hand.
- Iterate on the lessons already written: if a rule did not lower the error rate, rephrase it instead
  of piling up redundant or contradictory rules.
- A failure that repeats: before writing the rule, locate in the conversation what the agent was missing. Another
  instruction only fixes the last row; the rest are fixed outside the text of the rules. "The model
  failed" is not a diagnosis.

  | What is seen | What was missing | Where it is fixed |
  | :--- | :--- | :--- |
  | Explains how it is done and does not do it | The tool, the command or the permission | Provide it; not another instruction |
  | Forgets what it already did or decided | State outside the context | `odd/tasks/<feature>.md` and memory (§11.2, §14.4) |
  | Says "done" and it does not work | A check that does not depend on its opinion | §11.3: command defined before starting, `Stop` hook |
  | Tries variants and makes no progress | A cap | §11.3: 3 attempts and report |
  | Edits the wrong file or ignores a convention | The datum was not in view, or was buried by too much context | Project map in `CLAUDE.md` / `AGENTS.md`, rule in `tasks/lessons.md` |

- A lesson that comes back even though it is already written: propose to the user turning it into a check that fails
  (lint rule or CI step), with the fix written in the error message: the agent reads it right
  when it breaks it
  ([OpenAI, Feb 2026](https://openai.com/index/harness-engineering/)). The instructions file stays as a short
  map of where everything is (that team's: about 100 lines): one that accumulates everything buries the task and
  ages without anyone noticing.

---

### 11.9 Quality audit: readability, scalability, efficiency, duplicates and unused code

Every audit request that is not security-only does this complete pass and fixes what it
finds. It applies to the whole app, a feature, a folder or the diff. With no scope in the request: the
whole app (`src/`; in a library workspace, `projects/<lib>/src` and `tsconfig.lib.json` instead of
`tsconfig.app.json`), without asking.

**What runs according to the request:**

| Request | Runs |
| :--- | :--- |
| Plain audit ("auditá", "auditá la app", "revisá todo") | This complete pass + full security audit red + blue + network (§15.14) |
| Security only ("auditá la seguridad", "¿es segura la app?", "pentest", "hardening") | Only §15.14; with "solo reportá", without editing and with `security-audit` in guide mode (rule 8) |
| Security question about something specific ("¿es seguro X?") | Read-only: `security-audit` in guide mode, without a full audit (§15.14 steps 5 and 7), plus the live CVE lookup (§15.10) |
| Quality only ("optimizá", "limpiá", "qué sobra", "auditá la calidad / performance") | This pass + base security (table of §15.2 and `npm audit`, §15.10) |
| Quality and security together ("auditá la calidad y la seguridad", with or without scope) | This pass + §15.14, over the requested scope (same as a plain audit) |

**Areas.** Each one ends in **OK** (with `file:line` evidence), **finding** or **N/A** (with
reason). None is skipped in silence.

| Area | What to look for | Tool |
| :--- | :--- | :--- |
| Quality | Logic bugs, unhandled errors, skill conventions ([checklists.md](./checklists.md)), over-engineering (§11.7.1) | `code-review-and-quality`, `ponytail-audit`, `revisor-checklist` |
| Readability and maintenance | Names that do not say what they do, long functions or ones with more than 3 levels of nesting, files over the §1.4 limit, `any` and weak types, magic numbers, outdated comments or ones that repeat the code, circular imports, features that import another's internals instead of its public API | `npx madge --circular --extensions ts src`; with ESLint in the project: `npx eslint src --rule "complexity: [warn, 10]" --rule "max-depth: [warn, 3]"`; reading the code |
| Scalability | What breaks when data, users or the team grow: lists or tables that fetch everything without pagination or virtual scroll (§9.9), O(n²) algorithms over growing collections (§9.10), global state for the data of a single screen, polling where push is needed (§16), non-lazy features that enlarge the initial bundle (§9.6), boundaries between microfrontends (§17) | `graphify query` on the flows with the most data, `ng build` budgets (§9.8), reading the code |
| Efficiency | Bundle over budget (§9.8), non-lazy routes (§9.6), missing `@defer` (§9.3), `@for` without a stable `track` (§9.4), expensive `computed` or functions in the template (§9.10), leaks (§9.11), images without `NgOptimizedImage` (§9.5), repeated or cascading requests, searches inside loops on hot paths (§9.10) | `performance-optimization`, `ng build --stats-json`, Lighthouse |
| Duplicate code | Copied components, logic, templates and styles | `npx jscpd src --min-tokens 50 --reporters console` |
| Dependencies | Vulnerabilities (runtime and dev), deprecated or unused packages | `npm audit --omit=dev`, `npm audit`, `npm outdated` (informational), `npx knip` |
| Unused code | Files, exports, components, services, dependencies, standalone imports, variables, parameters, SCSS classes | `npx knip`, `ng build` (`unusedStandaloneImports` diagnostic), `npx tsc --noEmit -p tsconfig.app.json --noUnusedLocals --noUnusedParameters`, `grep` of each `.scss` class in its template |
| Agent instructions | `CLAUDE.md`, `AGENTS.md`, `.claude/` (rules, skills, commands, agents): rules written for old models, references to files or commands that do not exist, instructions that contradict each other (the model picks one at random), a `CLAUDE.md` of more than 200 lines. N/A if the repo does not have them | `/claude-api prompt-audit` in Claude Code (report + proposed diff; applies only if asked); in other agents, the same review by hand |

**Steps:**

1. **Orient with `grep -rl`** to map usages (`graphify query` only with no known name). A symbol with no
   references is a candidate, not proof.
2. **Run the tools** (free, with `npx`, without adding them to `package.json`) and review by hand what
   they do not see: quality and efficiency are read in the code, not only in a tool's report.
   If the project already has them as a script (`"knip": "knip"`, `"jscpd": "jscpd src"`), use
   `npm run knip` and `npm run jscpd`: they run the version pinned in the lockfile and the repo's
   configuration (`knip.json`, `.jscpd.json`).
3. **Verify each candidate** before reporting or deleting it. Dynamic usage the tools do not
   see: lazy routes (`loadComponent`, `loadChildren`), `providers`, selectors in templates, Native Federation
   `exposes` (§17), `environment` keys, a library's public API. A false positive:
   is discarded, not reported.
4. **Report** with the coverage table by area and one row per finding: category, `file:line`,
   evidence, action and risk. Order: bugs, unused dependencies (bundle and supply chain), efficiency
   with measurable impact, duplicated logic, the rest.
5. **Fix**, in small batches (§11.4) and without changing behavior:
   - Vulnerabilities: always fix them, runtime ones first (§15.10). Angular `ng update`
     within its major, `npm audit fix` and `overrides` for what remains; `--force`, an Angular
     major change, an override that jumps a major or replacing the package is asked about first. Afterwards:
     `npm ci`, build, manual test of what the package is used for and `npm audit` again until nothing
     fixable remains. What has no fix is reported with the proposed way out.
   - Verified unused code: delete it, do not comment it out. Unused dependency: `npm uninstall` and
     `npm audit`.
   - Duplicates: unify with the form of §1.5 (component, directive, pipe, service or ITCSS layer),
     replace all the copies and delete the old ones.
   - Efficiency: apply the rule of §9 that corresponds, the simplest solution (§11.7.1). Measure before
     and after when possible (bundle size, Lighthouse). Prioritize by measured impact
     (hot path, size, frequency); a micro-optimization that worsens readability with no
     measurable gain is not applied.
   - Readability and maintenance: rename, flatten nesting (early return) and split only what
     exceeds the §1.4 limit, without changing behavior. Circular imports: move what is
     shared to `shared/` (§1.1).
   - Ask first, all together and once (§11.6): changes the user sees, a library's public API
     or a microfrontend's `exposes`, refactors of more than ~400 lines.
   - Read-only request ("solo revisá", "no toques nada"): only the report.
   - After each batch: build, lint, `ponytail-review` and manual test of each touched place (§11.3).
6. **Scale.** Sweep by area in parallel subagents if it meets §14.3.4. 5+ independent
   units (e.g. one feature per unit): propose `/batch <instruction>`.
