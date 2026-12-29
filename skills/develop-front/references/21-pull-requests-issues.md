## 21. Pull requests and issues

Only when the user asks: posting a comment, voting, approving, merging, opening or closing an issue are
outward-facing actions, and commit, push and release are decided by the user (§11.3). The rules do not depend
on the tool (Azure DevOps, GitLab, Bitbucket, GitHub). Use its CLI or API if it is already installed and
authenticated (`az repos pr`, `glab`, `gh`); if not, work on the local branch
(`git diff origin/<base>...HEAD`) or ask for the diff. Do not install a CLI or ask for a token for this.

**Review a PR**

- Read the title, the description and the comments it already has first: what the description claims
  is what gets verified, and a comment already made is not repeated.
- Read every changed file in full, not only the hunks, and the callers of whatever changed
  behavior. The review is the one in §11.3 according to the risk, plus [checklists.md](./checklists.md).
- A finding names the concrete input and the incorrect result. It is **confirmed** (reproduced, or
  with the line that proves it) or **plausible** (say what would confirm it). Before reporting it,
  try to refute it: is it reachable from outside? Is it already handled elsewhere? What is neither one thing nor
  the other is discarded.
- What the PR did not cause is `PRE-EXISTING`: it is not requested in this PR. It is confirmed on the base branch
  and a separate issue is proposed, one per root cause.
- Nothing is posted without written confirmation from the user in the chat: first the report, then the
  comments. Someone else's PR is never approved. Every posted comment starts with `AGENTE:`.
- A concrete change is proposed as an applicable suggestion, if the tool has it.

**Respond to the review of your own PR**

- Every comment, from a person or a bot, is verified against the code before acting. The one that holds
  is fixed; the one that does not gets a reply with what was verified.
- The fix for a finding is a new change: its diff goes through §11.3 again. That is where the next
  round usually falls.
- One round, one push: the fixes go together, with build and lint run beforehand.
- CI red: read the log of the step that failed before retrying. Retry only a known flake;
  if the same failure comes back, it was not a flake.

**Merge** (only on explicit request)

- Everything on the branch's current commit, and checked again right before: checks green, review
  done on that commit (the approval of an earlier commit does not count), no unresolved threads, no
  conflicts and no release or deploy in progress.
- The merge is tied to the reviewed commit: if the head changed since the review, do not merge.
- A query that fails, comes back truncated or hits a rate limit proves nothing: do not merge on that.
- Never `push --force` on someone else's branch.

**Measure whether the automatic review finds the bugs** (only on explicit request; Claude Code)

- `/eval-builder` builds a set with old PRs of the repo that introduced a known bug and others that were clean, runs `/code-review`
  on them and says how many bugs it found and how much noise it made. Useful before and after changing `REVIEW.md`.
- It costs: by default, 3 reviews at `high` effort per PR. It shows the count and a cost limit before running, and
  the total can exceed that limit: the user approves it.
- It requires a Claude subscription (not an API key), Claude Code 2.1.346+, telemetry on, a full clone and a history with
  fixes or reverts. With fewer than ~20 PRs with a bug the score is unstable: it guides, it does not prove.
- It writes to `.claude/code-review/eval/` and the rules to `REVIEW.md`. `.claude/` is in `.gitignore`: sharing the set
  with the team needs an exception, which the user decides.
- It measures `/code-review`, not the review with evidence of mrydex-ai nor its lenses. It is in public beta.

**From an issue to a PR**

1. Check that nobody has it: an open PR or a branch on that topic.
2. Verify the report against the code of the base branch. The symptom is usually real; the cause, the
   scope or the suggested fix often are not. Wrong or already resolved report: stop, no PR, with
   the evidence. Commenting on or closing the issue is the user's decision.
3. Reproduce before touching code: the steps in the app, the console error or
   the failing request ([08](./08-sin-tests.md) §8.3). Without a reproduction there is no fix to test.
4. Minimal fix in the right layer (§11.7). If there is a design decision, ask
   with a recommendation (§11.6).
5. Verify (§11.3). The PR description says what was wrong, how it was reproduced, what changed, what was
   verified and what was not.

What shows up along the way and is not part of the issue is noted and offered at the end (§11.5). Several issues
in parallel: group them by the code they touch, so two agents do not edit the same files, with
one worktree per agent ([14](./14-agent-efficiency.md) §14.3).
