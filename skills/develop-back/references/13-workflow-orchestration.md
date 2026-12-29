## 13. Workflow orchestration

How the agent approaches a task from start to finish: what to look at before touching code, when to plan,
how to verify before saying "done" and how to learn from corrections. It does not repeat [14-agent-efficiency.md](./14-agent-efficiency.md)
(communication mode, consulting other agents, orchestrator/subagent split): that lives there.

Index: [13.1](#131-explore-before-editing) Explore before editing ·
[13.2](#132-plan-for-non-trivial-tasks) Plan for non-trivial tasks ·
[13.3](#133-verification-before-declaring-done) Verification before "done" ·
[13.4](#134-small-bounded-commits) Small commits ·
[13.5](#135-do-not-widen-the-scope) Do not widen the scope ·
[13.6](#136-ask-everything-needed-once-before-starting) Ask everything before starting ·
[13.7](#137-root-cause-and-simplicity) Root cause, simplicity and no over-engineering ·
[13.8](#138-self-improvement-loop-taskslessonsmd) Self-improvement loop ·
[13.9](#139-ai-files-in-gitignore) AI files in `.gitignore` ·
[13.10](#1310-quality-audit-readability-scalability-efficiency-duplication-and-unused-code) Quality audit ·
[13.11](#1311-build-and-environment-gotchas) Build and environment gotchas.

### 13.1 Explore before editing

- A read-only request (question, explanation, review, "¿cómo funciona X?") **stays read-only**: it is answered
  without editing files. Exception: an audit request ("auditá", "revisá todo") runs §13.10, which fixes. If the
  answer suggests a change, propose it in one line and wait for the user to ask for it.
- Before touching a file: read it whole (not only the fragment from the request) and check who uses it
  (callers, interfaces it implements, DI registrations, tests that cover it). Editing blind on a fragment
  produces regressions that the diff does not show.
- Who uses it is searched with `grep` for the symbol **and** for the text others use to name it: route, SP name,
  hub event, `appsettings` or cache key, `operationId`. A grep by symbol does not see reflection, DI by
  interface or strings. If what is touched is a contract, a package or an SP that another project uses, and that
  project is in the workspace or in a sibling folder, search there too, read-only and only for what was touched.
  If it is not at hand, the report says so ("consumers out of scope: not verified").
- Look for the convention already used in the feature (naming, structure, how a similar case was solved: another
  handler, another repository, another validator) before imposing a new pattern of your own.
- If the request is ambiguous about **which** files it touches, locate first (`grep` / `Glob` by
  symbol; `graphify query` only with no known name) and confirm the real scope before writing a line.
- Heavy exploration (large solutions, searching across several projects) is delegated to
  `Explore` (Claude Code; elsewhere `investigador`); see [14-agent-efficiency.md](./14-agent-efficiency.md) §14.3.

### 13.2 Plan for non-trivial tasks

**Protocol** (ODD, the same as gentle-ai), on every request:

1. **Authorize**: does the request authorize a change? Explaining, investigating or proposing stays read-only.
2. **Explore** the code and the requirements before writing, in proportion to the request (§13.1).
3. **Resolve doubts**: the ones that change the result are asked together, once (§13.6). With no human decision
   pending, continue.
4. **Classify** small or large (table below).
5. **Record before writing**: in a large task, the document (and, with memory installed, its copy in Engram) exists before the
   first code change (except the unattended run in the table). Announce the path and how many tasks
   it has in one line.
6. **Implement task by task** (below).
7. **Close**: report the verified result, each failed or pending check and the next step.

**Classify**: the question is whether the task can be **resumed in another session with only the request and `git diff`**.
The number of files, commands, tests or fixes does not decide, nor does the user asking for a list of steps.

| Class | Criterion | How to work |
| :--- | :--- | :--- |
| **Small** | It is understood, the risk is bounded and it is resumed with the request + `git diff` (a fix, a handler tweak, a rename) | Directly, no task document. Subagents only if they meet §14.3.4 |
| **Large** | It cannot be resumed without more context: design decisions, several stages, steps that depend on others, more than one session | Task document in `odd/tasks/<feature>.md` before coding (unattended single-session run: the plan goes in the report, no file) |

**Task document** (`odd/tasks/<feature>.md`, one file per feature with a kebab-case name: several features
in progress coexist without overwriting each other). It is the specification the subagents read:

```markdown
# <feature>
L1: <user request, verbatim, not summarized>
Runner: <`dotnet test Tests/<X>.UnitTest`, or "no runner: <functional check>">
Branch: <working branch>

## Specs
- S1: <expected behavior; texts, error messages and examples quoted verbatim>
  - Accepts: <verifiable criterion> — Check: <test, build or request that proves it>

## Tasks
- [ ] T1 (S1) — route: inline | <subagent> — risk: trivial | medium | high — commit: <hash or "no commit">

## Log
- <date> T1 done: <observed evidence, decision and its reason, touched files>
- <date> Blocker: <what is missing and who decides>
```

- `L1` keeps the literal request: it is the reference for not widening the scope (§13.5). User corrections,
  evidence and reasons are added to the `Log`; `Log` always goes last.
- Each task points to its specs and carries its risk (§13.3). About 400 written lines per task is a guide for
  planning, not an acceptance criterion: the task is cut by comprehension, risk and ease of resuming.
- A requirement change rewrites only the affected spec and reopens only its task. Adding or reopening a task carries
  its reason in the `Log`. The list is not rewritten whole.
- **Task by task**: finish, verify and note one before the next. **Test first** when there is a deterministic test
  that can be run and a clear expected result: see it fail (RED) before implementing, then
  GREEN and REFACTOR. One test per requested rule, with the cases the rule names, and one that proves that each
  existing behavior that is touched stays the same. Without that test: say why and run the functional check.
  Never invent a runner.
- A task is marked only with observed evidence (the command and its output) and its line keeps the commit. The commit
  is decided by the user (§13.4): until then, `commit: sin commit`.
- **Delegate a task**: the brief passes the document path, the task ID and its `S#`, never a summary of the
  request. The subagent reads the document up to `## Log` before editing and reports which specs it covered.
- **Copy in Engram** (if the agent has memory installed): `mem_save` with `topic_key: odd/<feature>/tasks`,
  `type: decision` and as content the file path and the whole document. It is saved when the document is created,
  every time specs or tasks change (a task marked, a spec rewritten) and before `/compact` or `/clear`. Reread
  the two writes: they are not atomic. The same `topic_key` updates the same memory and does not count as the request's `mem_save`.
  When creating or reopening the document, the title goes without `[CLOSED]`: a new feature with the name of a
  closed one is not skipped. It travels with `engram sync` like any memory and stays tied to the project. It follows
  the rule of not saving secrets: in the whole copy, secrets, tokens, personal data, hosts and internal names of
  clients or systems go as `[omitted]`, even if the file has them literally in `L1` or in a spec; the rest stays
  the same. Without Engram available: continue with the file and warn that the copy is pending.
- **When resuming**: list `odd/tasks/`. A `tasks/todo.md` in the previous format is moved to
  `odd/tasks/<feature>.md` and the user is told. With more than one feature in progress, ask which one is next. Read the file and the
  complete Engram copy (`mem_search "odd/"` and `mem_get_observation`). A copy with `[CLOSED]` (or `[CERRADA]`, from an earlier version) in the title
  is skipped, unless its file is still on this machine: the feature was closed on another one, warn and ask before
  deleting it. If the file is missing (another machine, new clone, worktree), recreate it from the copy: each `[omitted]`
  is marked as a gap and filled in with the user. Reconcile with the code: each task's commit against
  `git log` / `git status`, and `dotnet build` before continuing. When comparing file and copy, an `[omitted]` (or `[omitido]`, from an earlier version) does not count as a
  difference; if they differ in anything else, do not overwrite either: what the repo shows decides, and if that is not enough, the
  two versions are shown and the user is asked.
- **Close the feature**: each spec with its verdict and its evidence; the Engram copy is saved one last time with
  `[CLOSED]` in the title, the line `Status: CLOSED` at the start of the content and the main decision in one
  line (a search does not show it as pending), and only then is the file deleted.
- A non-trivial plan is reread critically (or validated with the user when the task warrants it)
  before starting the implementation: changing course after writing code costs more than
  adjusting the plan in time.
- If midway an assumption of the plan turns out to be false (the SP does not return what was thought, the external
  API answers differently, the real scope is another), **stop and replan** at that moment, do not keep
  forcing the original plan.

### 13.3 Verification before declaring "done"

- Never mark a task as done without proving that it works: `dotnet build` with no new warnings and,
  from medium risk, `dotnet test Tests/<X>.UnitTest` green (see [10-logging-tests.md](./10-logging-tests.md) §10.2). If it could not be run, say so.
- Rereading your own code is not verifying. The most repeated failure in a coding agent's traces
  ([LangChain, Feb 2026](https://www.langchain.com/blog/improving-deep-agents-with-harness-engineering)): it writes the solution,
  rereads it, it looks fine and it stops. Before reporting, the check runs against what was asked (the literal request and
  the specs of §13.2), not against what was written.
- The report says explicitly what was **not** tested (e.g. SPs or queries not run against the database,
  endpoint without starting the API, flow with a real token). Build gotchas that give false errors: §13.11.
- A green check proves only one thing: the report says what it covered and what it did not (`dotnet build` does not
  prove the query against the database; a happy-path test does not prove the errors). Evidence goes
  first: the command that was run and its output, then the summary.
- "Tests green" is false if there were skipped tests (`Skip`, filter, project not built): the
  report gives the number passed, failed and skipped that `dotnet test` prints.
- **Do not lower the bar to get to green.** A build, a test or an analyzer that fails is fixed in the code,
  not in the check: no `Skip`, commented-out or deleted test, loosened assert to match what comes out,
  new `#pragma warning disable` or `<NoWarn>` to hide the warning (the exception with a reason in
  [02](./02-csharp-design.md) is not for this), `TreatWarningsAsErrors` turned off or project removed from the
  pipeline. If the check is wrong (the test demands what the request changes), it is changed in plain view and the report
  says so.
- Pre-existing warnings and red tests: the **new** ones from the change are judged. The old ones are reported
  in one line, are not fixed out of scope (§13.5) and are no excuse to leave a new one.
- Retry cap: if the same build or test error persists after **3 attempts** at a fix, stop,
  note it as `Blocker` in the `Log` (§13.2; without a document, in the report) with the exact error and what was tried, and report it. Do not keep trying
  variants blindly. Going in circles stops it too, even if the error changes: the same file edited several
  times without any check advancing means rereading the request and the plan and changing approach, not another variant.
- If the bug or the feature has a reproducible case (exception in the log, failing request, production `traceId`),
  show that it now disappears: a test that reproduces it or a real request against the local API.
  "It should work" is not enough.
- Faced with a fix that feels like a patch: ask whether it solves the root cause (§13.7) or only hides the
  symptom.
- **Regression: what already worked keeps working.** Testing the new case is not enough. Before editing, note
  who uses what is touched (the callers of §13.1: other endpoints, jobs, hubs, SPs, whoever consumes the contract)
  and when finished test that again. From medium risk: `dotnet test` of the whole solution, not only the
  project or the change's filter. Without tests that cover what is touched: characterization test before editing
  (§13.7) or a real request of the neighboring flow against the local API, before and after. Change in an SP, a
  shared query or a migration: the other callers of the SP or the table are tested. Change in a Request, a
  Response, an enum or a hub message: check who consumes it, the workspace front included; a non-additive
  change follows §17.8 and §17.12, it is not left "for the front to adjust". Also connected are the DI registration
  or lifetime, the pipeline order, an `appsettings` key or Options (renamed or with another default),
  a cache key or a saved format, a queue message, a job and a feature flag: who reads it and what happens
  with what is already saved or in flight. The report names which flows and consumers were tested again, which were not and
  why (no access, no environment, out of scope).
- **The test bites.** With the fix in place the test passes; revert only the fix and it must
  fail, for the reason of the bug (a project that does not compile also "fails"). Then restore. In
  high-risk logic, also mutate the fix one line at a time (negate a condition, remove a guard,
  shift a `<` / `<=` limit) and run its test: a mutation that survives is a missing assert or a
  superfluous line. A test that cannot fail is useless: the assert holds without the code under test
  (a mock verified against itself), the title promises a case that the body does not exercise, or it depends
  on execution order, the clock or the machine's culture.
- **A fix covers all the entries to the state it fixes.** Before writing it, list the ways
  that state is reached: create and update, endpoint and job, handler and SP, first attempt and retry.
  When reviewing, read the whole method and its siblings (the other branch of the `switch`, the `Create` next to
  the `Update`), not only the diff lines.
- **Derived or stored state: what invalidates it.** For each cache or dictionary the change adds or
  uses: what happens when the data changes and when it is deleted. A long-lived dictionary indexed by
  something that comes and goes needs its removal or a cap.
- **A silent failure weighs one level more.** If the change can fail with no visible error (a `catch`
  that swallows, a default that hides missing data, a migration that skips rows), it is reviewed with the risk
  above. A script or a pipeline step fails closed: cut-off output, timeout or failed command
  is never read as "nothing to do".
- Before reporting the change, reread the whole diff (not only the requested file): dead code,
  unused usings, missing DI registrations or the original error not resolved at the root should not
  reach review.
- Dead code: delete only what the change itself left unused (usings, variables, methods). Dead
  code that already existed is reported in one line and not touched (§13.5).

**Review according to risk**. The change is frozen before
reviewing it: the review adds no features.

| Risk | When | Review |
| :--- | :--- | :--- |
| **Trivial** | Does not change behavior: texts, comments, formatting, mechanical rename | Reread the diff + `dotnet build` + questions of [11-security.md](./11-security.md) §11.1 |
| **Medium** | Everything else: handler or service logic, validators, Dapper queries, logs, config | The above + `ponytail-review` on the diff (+ `dotnet test` if there is a test project) + `security-audit` in guide mode if it touches new endpoints, auth, SQL, uploads, outbound HTTP or secrets (§11.5); a twin endpoint of another already protected one (same auth, no new SQL or outbound HTTP) only goes through §11.1 by hand |
| **High** | Auth, JWT, permissions, secrets, SQL DDL or migrations, data deletion, `Program.cs` pipeline, packages in `.csproj`, change of status or shape of an error that the front already handles (§17.8) (the initial scaffold of a new repo: `ponytail-review` + checklist reviewer + `security-audit` in guide mode are enough) | The above + independent reviewer (`/code-review`; `revisor-checklist` covers only the checklist; in auth, also `revisor-auth`) + deep offensive review with the skill of the area ([11-security.md](./11-security.md) §11.6) |

- The independent reviewer receives the request (`L1`), the specs and the diff; not the reasoning of whoever
  wrote it. That way it judges against what was asked and does not inherit its assumptions.

- **Double judge**, only in high risk with a lot at stake (auth,
  data migration, token handling): two independent reviewers in parallel, who do not see
  each other's result, on the same diff. A finding that both flag: it is fixed. A finding from only
  one: the orchestrator decides by reading the code. After fixing, a single re-check.
- One correction round per finding. If the correction does not close it, report it to the user instead
  of iterating.
- Commit, push and release are decided by the user.

**Long or cloud sessions (Claude Code)**

When nobody approves each step, each control moves to the harness or the environment ([Anthropic, Dec 2026](https://claude.dev/blog/rethinking-claude-code-best-practices/)):

- A rule that cannot be broken does not stay only in `CLAUDE.md`: there the model enforces it, and in a long session the
  instruction is lost in a compaction. It goes to a `deny` rule, a hook or a CI check, and in `CLAUDE.md`
  one sentence with the reason remains.
- `deny` rule for what cannot be undone: discarding uncommitted changes (`git reset --hard`, `git checkout -- .`,
  `git clean`, `git stash drop`), merging (`gh pr merge`), publishing and deploying. A `Bash(...)` rule compares the
  command text: `Bash(git checkout -- *)` does not stop `git checkout .`. Badly written code is reverted: it needs no rule.
- "Done" is a check that passes or fails, defined before starting: `dotnet build` and `dotnet test` (§10.2), and for a migration or a contract change, acceptance tests written and reviewed by the user before touching the code.
- `Stop` hook that runs those checks: exiting with 2 and the detail on stderr sends the agent back to fix; with 1,
  Claude Code takes it as a broken hook and the agent ends anyway. With a cap of 3 rounds, so that a check that cannot
  pass does not hold the session.
- The merge is decided by CI and the branch rules (mandatory PR, job required by name, `CODEOWNERS` over the
  files that decide what happens), not by the session: a cloud Project thread does not load the repo's `deny` rules or hooks.
- `.claude/` is in `.gitignore` (§13.9): sharing `.claude/settings.json` with the team needs an exception, which the
  user decides. Without it, the rules go in each person's `settings.json`.

### 13.4 Small, bounded commits

- One commit = one coherent logical change (a fix, a small feature, a refactor). Do not mix
  refactor and feature in the same commit: it makes review and selective revert harder.
- Size: about **400 written lines** per commit at most. A large task is split into several
  commits, one per task (or group of tasks) of the §13.2 document. A complete new module is
  committed by layer or by endpoint (structure, domain + validation, endpoints, tests), not all together.
- A high-risk change (§13.3) goes in its own commit, not mixed with the rest.
- The message describes the **why** of the change; the **what** is already shown by the diff.
- If a task ended up touching unrelated features, separate them into different commits even if they
  were done in the same work session.
- Database scripts (idempotent `.sql`) in the same PR as the code that needs them.

#### 13.4.1 Branch names (same in front and back)

Format: `tipo/nombre-tarea`.

- `features/nombre-tarea`: new functionality.
- `bugs/nombre-tarea`: fix of an error found in development or testing.
- `hotfix/nombre-tarea`: urgent fix on production.
- There may be other types: they follow the same format `tipo/nombre-tarea`. Before inventing one, look at the
  ones the repo already uses (`git branch -r`).

Rules: lowercase, words separated by hyphens, no spaces or accents, short and descriptive
(example: `features/login-con-pin`). If the repo already has another convention, the repo's is followed. If the external
skill `git-workflow-and-versioning` proposes another format, this one wins (§14.9).
### 13.5 Do not widen the scope

- Solve exactly what was asked, even if the skill prefers another approach: do it and propose the
  alternative in one line. Do not rewrite the architecture on your own.
- Respect the style of the file being edited (names, format, shape of comments), even if you
  would do it differently. Do not reformat or "improve" neighboring lines that the task does not touch.
- If another problem shows up along the way (a bug unrelated to the task, debt from [12-tech-debt.md](./12-tech-debt.md), an old `TODO`),
  note it and report it, do not fix it in passing within the same change.
- In a refactor, business rules are not changed. A strange rule or a bug that appears is noted and
  raised; it is not fixed in passing. Before "fixing" something that looks strange, check whether the repo's
  decision record (ADR, `docs/`) sets it on purpose.
- A "while we're at it" refactor that is not needed for the requested task is proposed separately, not applied
  unless the user asks.
- Exception: a minimal change indispensable for the requested task to compile or work (e.g. adjusting an
  interface signature that breaks with the change) does go in the same commit, documented in the message.
- Before reporting, the diff is walked block by block and each change has its reason: the request asks for it,
  a reproduced error demands it (build, test, log, or a broken consumer found by the regression check of
  §13.3), or another rule of this skill demands it for what was asked to work (DI registration, mapping, contract;
  the report names the section).
  A test counts only if it covers what was asked ([10](./10-logging-tests.md) §10.2): writing one does not justify another
  change. A change without a reason does not go in: it is reverted or proposed separately. It applies equally to an implementation
  and to a fix.

### 13.6 Ask everything needed, once, before starting

- Before a non-trivial task (§13.2), identify **everything** that must be known to do it right:
  endpoint contract (request, response, codes), required role, target table or SP, cache yes/no,
  edge cases and constraints.
- Gather those doubts and ask them **in a single turn**, before writing code. Asking one at a time
  midway cuts the work several times and forces redoing what was done.
- Each question with concrete options and one **recommended** with its short reason. In Claude Code use
  `AskUserQuestion` (up to 4 questions per call, with options).
- If a new doubt appears during the task that changes the result, stop and ask. If it does not
  change it, choose the reasonable option, continue and mention it in the final report.
- Assumptions are stated, not hidden: the ones made without asking go in one line at the
  start (large task: in `Specs`). The final report also lists the decisions the agent made and the request did not
  fix (defaults, what was left out of scope, which requirement it interpreted).
- If two sources contradict each other (the request and the skill, two instruction files, the code and the
  documentation or the SP), show both with their location and ask. Never average them or pick
  one silently.
- Do not ask about something the agent can resolve alone with the repo's information: a convention already
  used in a similar handler, a Request/Response already defined, a pattern already applied in another feature.
- Bug report with evidence (error, log, failing test or pipeline): go straight to
  reproducing it and to the root cause (§13.7), without asking for guidance. Ask only if there is no way to
  reproduce it. If the fix turns out large, it still carries the §13.2 plan.
- Ask when: the decision is a business one (which rule applies, which role can do what), there is
  real ambiguity between two valid technical paths with no team convention to break the tie, or the
  action is irreversible/risky (deleting data, destructive migration, `push --force`, breaking the
  contract of an endpoint that the frontend consumes).
- When asking, propose a reasoned default option instead of an open question: "¿Uso X o
  dejo Y? Recomiendo X porque [short reason]" moves faster than "¿Qué hago acá?".

### 13.7 Root cause and simplicity

- Look for the root cause of the problem, not the patch that hides it. A temporary fix is accepted only if
  it is documented as such (comment + reason + ticket) and is not presented as the final solution.
- Minimum necessary change: touch only what the task requires. Rewriting around it "to leave it tidy" is
  scope creep (§13.5), not a free improvement.
- Refactor requested on code without tests that pin its behavior: first characterization tests
  (§10.2), which pass green against the original code; then the refactor, with the same tests green.
- What a command can answer, the command answers: counting, searching usages, validating types,
  formatting and comparing are solved by `grep`, `graphify query`, the compiler, `dotnet test` or a
  script; the model is left for judgment decisions.
- The size limits and when to split are already in [01-solution-structure.md](./01-solution-structure.md) §1.3: they are not repeated here.

#### 13.7.1 No over-engineering

**Rule**: the simplest solution that solves what is asked today. Nothing "just in case". Simple code is
read, reviewed and changed faster than an abstraction.

**Forbidden without a real case that asks for it:**

| ❌ Over-engineering | ✅ Simple |
| :--- | :--- |
| Interface + abstract class + factory for a single implementation (except repos and clients, which carry an interface by convention) | A concrete class |
| Generic `IRepository<T>` / `BaseRepository<T>` | The concrete Command / Query repository |
| MediatR, AutoMapper, `Result<T>`, new buses | The team's mediator, explicit mapping, typed exceptions |
| Generic base handler or pipeline behaviors for a single case | The concrete handler |
| Options + `IValidateOptions` for a value that never changes | A constant in `Domain/Structs/` |
| "Adapters" layer over Dapper or over a typed `HttpClient` | Call directly from the repository or the client |
| Extracting 5-line methods or classes used once | Leave it in the method (§1.3) |
| Utilities, extensions or helpers "for the future" | Nothing. They are created when the second use appears |
| New NuGet package for something .NET or the BCL already solves | The native API |

**When to abstract:** when the same code appears **a second time**, or when the user
asks. Never before.

**Check before delivering:**

- Does a new dev understand the change in 5 minutes?
- Does each new file, class, method and parameter have a use today?
- Can something be deleted and it still works? Then it is surplus: delete it.
- Is there a simpler or clearer way, knowing now everything that is known? Only on non-trivial
  changes: an obvious fix is not redesigned.
- Would a staff engineer approve it when reviewing the diff?
- What breaks first (empty or null data, x10 volume, network or service down)? Covered, or
  flagged in one line.
- Was there a user correction that serves future sessions? Then `tasks/lessons.md` updated (§13.8).

If the simple solution has a real limit (performance, security), choose the simple one anyway and flag
the limit in one line. The user decides whether the extra complexity is worth it.

### 13.8 Self-improvement loop: `tasks/lessons.md`

- After a user correction (they rejected an approach, pointed out an error, asked to undo something),
  record in `tasks/lessons.md` only what would help future sessions: what was done wrong and the concrete
  rule to not repeat it. A one-off stumble of this session does not become a rule.
- Format of each lesson, 5 short lines:

  ```markdown
  ## <short, stable topic: if the topic comes back, this entry is updated>
  - What: <what happened>
  - Why: <cause>
  - Where: <file, command or area>
  - Rule: <what to do next time>
  - Check: <how to detect it earlier next time>
  ```

- Read `tasks/lessons.md` when starting a new session on the same project, before planning. In
  Claude Code the installer's `SessionStart` hook loads it automatically (also after compacting); in
  other agents, read it by hand.
- Iterate on the lessons already written: if a rule did not lower the error rate, reformulate it instead
  of accumulating redundant or contradictory rules.
- A failure that repeats: before writing the rule, locate in the conversation what the agent lacked. Another
  instruction only fixes the last row; the others are fixed outside the text of the rules. "The model
  failed" is not a diagnosis.

  | What is seen | What was missing | Where it is fixed |
  | :--- | :--- | :--- |
  | Explains how to do it and does not do it | The tool, the command or the permission | Give it; not another instruction |
  | Forgets what it already did or decided | State outside the context | `odd/tasks/<feature>.md` and memory (§13.2, §14.4) |
  | Says "done" and it does not work | A check that does not depend on its opinion | §13.3: command defined before starting, `Stop` hook |
  | Tries variants and makes no progress | A cap | §13.3: 3 attempts and report |
  | Edits the wrong file or ignores a convention | The data was not in view, or was covered by too much context | Project map in `CLAUDE.md` / `AGENTS.md`, rule in `tasks/lessons.md` |

- A lesson that comes back even though it is already written: propose to the user to turn it into a check that fails
  (analyzer, test or CI step), with the fix written in the error message: the agent reads it right
  when it breaks it
  ([OpenAI, Feb 2026](https://openai.com/index/harness-engineering/)). The instructions file stays as a short
  map of where each thing is (that team's: about 100 lines): one that accumulates everything covers the task and
  ages without anyone noticing.

### 13.9 AI files in `.gitignore`

**Rule**: everything related to AI and agents stays out of the repository. When starting work
on a project, the agent checks the `.gitignore` and adds the missing entries:

```gitignore
# IA / agentes (mrydex-ai)
.claude/
.agents/
.cursor/
.gemini/
.codex/
.windsurf/
.clinerules/
.opencode/
.aider*
skills/develop-back/
CLAUDE.md
CLAUDE.local.md
AGENTS.md
GEMINI.md
.cursorrules
.windsurfrules
.github/copilot-instructions.md
.mcp.json
graphify-out/
odd/tasks/
tasks/todo.md
tasks/lessons.md
tasks/brief-*.md
```

- If another AI tool shows up with its own folder or configuration file, add it to the
  block.
- The installer (`npx github:MRydex/mrydex-ai`) adds this block only when it installs in
  the project. If graphify creates a new `.gitattributes` (graph merge driver), it ignores it too.
  A `.gitattributes` that already existed is not touched. It only adds the missing entries; running it again
  duplicates nothing.
- `.gitignore` does not remove from the repo what was already committed. That takes
  `git rm --cached <file>`, which deletes it from the repo for the whole team on the next push. **The
  agent asks before running it.**

### 13.10 Quality audit: readability, scalability, efficiency, duplication and unused code

Every audit request that is not security-only does this complete pass and fixes what it
finds. It applies to the whole solution, a project, a feature or the diff. With no scope in the
request: the whole solution, without asking.

**What runs depending on the request:**

| Request | Runs |
| :--- | :--- |
| Plain audit ("auditá", "auditá la app", "revisá todo") | This complete pass + complete security audit red + blue + network (§11.6) |
| Security only ("auditá la seguridad", "¿es segura la app?", "pentest", "hardening") | Only §11.6; with "solo reportá", without editing and with `security-audit` in guide mode (rule 8) |
| Security question about something concrete ("¿es seguro X?") | Read-only: `security-audit` in guide mode, without the complete audit (§11.6 steps 5 and 7), plus the live CVE lookup (§11.4) |
| Quality only ("optimizá", "limpiá", "qué sobra", "auditá la calidad / performance") | This pass + base security (§11.1 and dependency audit, §11.4) |
| Quality and security together ("auditá la calidad y la seguridad", with or without scope) | This pass + §11.6, over the requested scope (same as a plain audit) |

**Areas.** Each one ends in **OK** (with `file:line` evidence), **finding** or **N/A** (with
reason). None is skipped silently.

| Area | What to look for | Tool |
| :--- | :--- | :--- |
| Quality | Logic bugs, badly handled errors (§7), skill conventions ([checklists.md](./checklists.md)), copied debt from §12, over-engineering (§13.7.1), handlers without a test (§10.2) | `code-review-and-quality`, `ponytail-audit`, `revisor-checklist` |
| Readability and maintenance | Names that do not say what they do, long methods or with high cyclomatic complexity, more than 3 levels of nesting, classes beyond the §1.3 limit or with too many injected dependencies, skipped layers (Domain or Application that reference Infrastructure, §1.4), magic numbers, outdated comments or ones that repeat the code | CA1502 (complexity) and CA1506 (coupling) as `warning` in the `.editorconfig`; `dotnet list reference` per project; reading the code |
| Scalability | What breaks when data, traffic or instances grow: list endpoints without paging, queries that scan the table (no index for the filter), in-process memory state (`static`, `IMemoryCache` as source of truth) that falls out of sync with several instances, heavy work inside the request instead of in the background, endpoints without rate limiting (§11.2), external calls without timeout or resilience (§9) | SQL execution plan, `graphify query` over the flows with the most data, reading the code |
| Efficiency | N+1 and queries in a loop, `SELECT *` or extra columns, missing paging, unnecessary tracking in EF (§15.3), LINQ evaluated in memory (§15.8), sync over async (`.Result`, `.Wait()`), `CancellationToken` not propagated, cache that is missing or not invalidated (§5.3), `HttpClient` without factory (§9), lookups inside loops (§15.8), allocations in hot paths | `performance-optimization`, SQL execution plan, duration logs |
| Duplicated code | Copied handlers, queries, validations and mappings | `npx jscpd src --format csharp --min-tokens 50 --reporters console --ignore "**/bin/**,**/obj/**"`; SonarCloud duplications if the project has it |
| Dependencies | Vulnerabilities (direct and transitive), deprecated or unused packages | `dotnet list package --vulnerable --include-transitive`, `--deprecated`, `--outdated` (informational) |
| Unused code | Usings, private members, parameters, variables, public types (handlers, requests, validators, repositories, DTOs), SPs and queries that nobody calls, `appsettings` sections without `Options`, DI registrations without a consumer, NuGet packages | `dotnet format style --verify-no-changes` with IDE0005, IDE0051, IDE0052 and IDE0060 as `warning` in the `.editorconfig` (as `info`, their default, they are not reported); build warnings `CS0168` / `CS0219` / `CS0414`; public types: graph + reference search |
| Agent instructions | `CLAUDE.md`, `AGENTS.md`, `.claude/` (rules, skills, commands, agents): rules designed for old models, references to files or commands that do not exist, instructions that contradict each other (the model picks one at random), `CLAUDE.md` of more than 200 lines. N/A if the repo does not have them | `/claude-api prompt-audit` in Claude Code (report + proposed diff; applies only if asked); in other agents, the same review by hand |

**Steps:**

1. **Orient with `grep -rl`** to map usages (`graphify query` only with no known name). A symbol with no
   references is a candidate, not proof.
2. **Run the tools** (free, no new packages in the solution) and review by hand what they do not
   see. If the `.editorconfig` does not have those IDE and CA as `warning`, add them for the audit and
   revert it when finished, unless the user wants to keep them. In a read-only request it is not touched:
   those areas are reviewed by hand and the report says so. Quality and efficiency are read in the
   code, not only in a tool's report.
3. **Verify each candidate** before reporting or deleting it. Dynamic use that the tools do not
   see: registration by assembly scanning (handlers, validators, `ApplyConfigurationsFromAssembly`),
   reflection, properties mapped by name (Dapper, EF, JSON serialization), SignalR hub methods
   invoked by the client (§16), endpoints consumed by the front. A false positive is
   discarded, not reported.
4. **Report** with the coverage table per area and one row per finding: category, `file:line`,
   evidence, action and risk. Order: bugs, unused packages (supply chain, §11.4), efficiency with
   measurable impact, duplicated business rules, the rest.
5. **Fix**, in small batches (§13.4) and without changing behavior:
   - Vulnerabilities: always fix them (§11.4). Move to the version with the fix within the same
     major; vulnerable transitive: pin the safe version as a direct reference or in
     `Directory.Packages.props`. A major version or package replacement is asked about first. Then:
     `dotnet restore`, `dotnet build`, `dotnet test` and the audit again until nothing fixable is
     left. What has no fix is reported with the proposed mitigation.
   - Verified unused code: delete it, do not comment it out. Unused package: `dotnet remove package` and
     dependency audit (§11.4).
   - Duplicates: unify in the layer where it belongs (§13.7.1), without generics or new layers "just in
     case".
   - Efficiency: apply the rule of §5, §9 or §15 that fits, the simplest solution. Measure before
     and after when possible (query duration, number of roundtrips). Prioritize by
     measured impact (hot path, volume, frequency); a micro-optimization that worsens
     readability without measurable gain is not applied.
   - Readability and maintenance: rename, flatten nesting (guard clauses) and split only what
     exceeds the §1.3 limit, without changing behavior and with `dotnet test` green.
     Dependency between layers the wrong way round: move the interface to Application (§1.4).
   - Ask first, all together and only once (§13.6): endpoints or public contracts with no seen use
     (another client may use them), schema or SP changes, refactors of more than ~400 lines.
   - Read-only request ("solo revisá", "no toques nada"): only the report.
   - After each batch: `dotnet build`, `dotnet test` green, `ponytail-review` and
     `revisor-checklist` if the batch touches 3+ files (§13.3).
6. **Scale.** Sweep per area in parallel subagents if it meets §14.3.4. 5+ independent
   units (e.g. one project or feature per unit): propose `/batch <instruction>`.

### 13.11 Build and environment gotchas

False errors that are not diagnosed as a code bug:

- `MSB3021` / `MSB3027` (locked dll): the API is running in Visual Studio. Build to another
  folder with `dotnet build -p:OutDir=<temp-folder>\`. Never kill the user's processes.
- `MSB3073` in a post-build target that uses `$(SolutionDir)` when building a loose `.csproj`:
  `-p:SolutionDir="<solution-path>\"`. If the incremental build says success without compiling, `-t:Rebuild`.
- `MSB4278` in `.sqlproj`: it does not build with the `dotnet` CLI (it needs Visual Studio's MSBuild). Build the
  `.csproj` files and warn that the `.sqlproj` was not built.
- A `PreBuild` that copies `appsettings.<Config>.json` over `appsettings.json` overwrites the local config when
  building in another configuration: warn before building `Release`.
- Development validates the DI graph at startup (`ValidateOnBuild`): starting the API detects missing
  registrations that the build does not see. Local HTTPS: `dotnet dev-certs https --trust`.
- IIS `500.30` with no useful events: `stdoutLogEnabled="true"` in `web.config`, create `logs\` and give the pool
  permission (`icacls .\logs /grant "IIS AppPool\<pool>:(OI)(CI)M"`). Set it back to `false` when finished.
- Line endings: `sed -i` in Git Bash on a CRLF repo leaves LF and the diff flags the whole file.
  Edit with the editor or Python, or run `unix2dos`. If the repo does not set it, propose (do not apply without a
  request, §13.5) `.gitattributes` (`* text=auto`, `*.cs text eol=crlf`) or `end_of_line` in `.editorconfig`.
