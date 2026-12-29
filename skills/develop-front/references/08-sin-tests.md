## 8. No test files

**Index**: 8.1 Angular CLI: `skipTests` by default · 8.2 Projects with existing tests · 8.3 How to verify
without test files.

**Rule**: the frontend **has no test files**. Never generate `*.spec.ts`, `*.test.ts`,
`tests/` / `__tests__/` folders, test mocks or test runner configuration. Not "while at it" either, and not
even if a library's example or the Angular documentation includes them.
Only exception: the user explicitly asks for them; then they are written.

**No test files does not mean no testing.** Every change is verified working before it is considered
done: build, lint and a run of the flow in the app (§8.3). The only thing not done is saving
tests in the repo.

### 8.1 Angular CLI: `skipTests` by default

`ng generate` creates a `.spec.ts` by default. Disable it once per project in `angular.json`:

```json
"projects": {
  "<project>": {
    "schematics": {
      "@schematics/angular:component": { "skipTests": true },
      "@schematics/angular:service": { "skipTests": true },
      "@schematics/angular:directive": { "skipTests": true },
      "@schematics/angular:pipe": { "skipTests": true },
      "@schematics/angular:guard": { "skipTests": true },
      "@schematics/angular:interceptor": { "skipTests": true },
      "@schematics/angular:resolver": { "skipTests": true },
      "@schematics/angular:class": { "skipTests": true }
    }
  }
}
```

- New project: `ng new <name> --skip-tests`.
- If `angular.json` does not have `skipTests` yet, add it or pass `--skip-tests` on every
  `ng generate`.

### 8.2 Projects with existing tests

- Do not create or update any `*.spec.ts` unless the user explicitly asks.
- Delete specs, the `test` target of `angular.json` and the test dependencies (`vitest`,
  `jasmine`, `karma`, `@angular/build:unit-test`) **only if the user confirms**: it is a change
  that affects the team.
- If a change breaks an existing spec, tell the user. Do not fix the spec on your own.
- Project that **already has** Karma or Vitest config, or specs: do not delete the config or the specs unless
  the user asks, and do not add new specs. Check the state of the tests before starting
  (§11.3); if your change breaks one, report it, do not fix it on your own.
- In Claude Code, the `guard-spec` hook ([10](./10-environment-tooling.md) §10.12) asks the user for confirmation
  before creating `*.spec.ts` / `*.test.ts` in Angular repos. If the user did not ask for tests,
  do not try to create them.

### 8.3 How to verify without test files

"Done" = it compiles, passes lint and, unless the risk is trivial (§11.3), it was tried in the app. This is what the
original sources ask for without saving tests: a check the agent runs that passes or fails (Claude Code, *Give Claude a check
to run*), with observed evidence before marking anything (ODD from gentle-ai), in a real browser (Google's Chrome DevTools
MCP) and with `ng build` before considering something done (the Angular team's `angular-developer` skill).

**The cycle**: the check is defined before coding (the spec of §11.2). Before changing, reproduce: the bug
is seen or the gap is seen. Then change, run the check, read the output, fix and repeat until it
passes. A reported failure is reproduced before deciding that it already works.

1. `ng build` with no new errors or warnings. With the Angular CLI MCP (§10.8), `devserver_start` and
   `devserver_wait_for_build` show the compile error while editing.
2. Lint with no errors (`ng lint` or the project's linter). Project with no linter configured: do not install one
   unless asked; the report says that lint did not run.
3. Manual test in the browser of the touched flow: happy path, errors, empty and loading states.
   If the change touches layout, typography or a text (of variable length or in a container of bounded width),
   also under the hard conditions it can break: 320 px width with no horizontal scroll (WCAG
   1.4.10; does not apply to what needs two dimensions: data tables, maps, editors), browser zoom at 200 % (WCAG 1.4.4)
   and the longest text that can arrive (§13.5). Another language or RTL, only
   if the app has i18n.
   If it touches something interactive (control, dialog, menu, form), a keyboard-only pass: Tab and
   Shift+Tab reach everything in a logical order, focus is always visible, Enter, Space and Escape do what is
   expected, and when a dialog closes focus returns to what opened it (WCAG 2.1.1, 2.4.3 and 2.4.7). An
   automatic scan (axe) does not replace it.
4. In the browser, besides what is seen:
   - **Console** with no new errors. Look for patterns (`ERROR`, `NG0`, the component name), do not dump
     everything: the log can be long.
   - **Network**: the expected requests go out, with the expected method, body and status; no duplicate requests
     or 4xx / 5xx other than the case being tested.
   - **Accessibility**: axe (or the Lighthouse accessibility audit) with no new violations on the touched screen;
     the angular.dev AI prompt asks to pass all AXE and WCAG AA checks.
   - **Performance**, only if the change touches the load or render of a page (long list, images,
     `@defer`): trace before and after, without worsening LCP, INP or CLS (§9).
   - For behavior use the accessibility tree (`take_snapshot`, `browser_snapshot`); for
     appearance, the screenshot. If there is a design (Figma, reference screenshot), the screenshot goes next to it and the
     differences are listed.
5. For security: test by hand the payloads of [15-security.md](./15-security.md) §15.12.

**Evidence** in the report: the command and its output, what console and network said, and the screenshots. "It compiles" or
"it works" alone are not evidence.

Who does the manual test:

- If the agent has a browser it can drive, it does it: starts `ng serve`, walks the flow and leaves the
  evidence above. In order: Chrome DevTools MCP with the `browser-testing-with-devtools` skill (console, network,
  accessibility and traces, §10.8), Playwright MCP, the `agent-browser` CLI (the installer installs it) or Claude in
  Chrome. Driving the browser is not writing tests: no script or test file is saved in the repo.
- The agent's browser goes against `ng serve` or a test environment, with a test user. Never a
  flow that writes to production. Claude in Chrome uses the user's real session: do not open production or
  a site unrelated to the change. Screenshots must not contain tokens or personal data: cover them or do not attach them.
- If it has no browser, say so in the report and leave the user the concrete steps to try
  (URL, data, what should be seen). Never report "tested" without having tested (§11.3).

---
