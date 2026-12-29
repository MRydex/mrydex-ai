## 20. Migrating a legacy Angular project

### Index

- 20.1 When it applies and rules
- 20.2 Migration order
- 20.3 Steps 0 to 3: baseline, `ng update`, tslint, builder
- 20.4 Steps 4 to 8: standalone, control flow, `inject`, signals, lazy routes
- 20.5 Step 9: zoneless
- 20.6 Steps 10 to 12: Signal Forms, state, jQuery and legacy CSS
- 20.7 What to do if it fails
- 20.8 What to use depending on the project version (without migrating)

---

### 20.1 When it applies and rules

**It applies only when the user asks to migrate or upgrade** a legacy project: `NgModule`, `zone.js`,
webpack builder (`@angular-devkit/build-angular`), `tslint`, Reactive Forms, state with RxJS.

- **Never migrate on your own initiative** during another task ("while I'm at it"). A migration is a
  separate request, with its own branch and its `odd/tasks/<feature>.md` ([11](./11-workflow-orchestration.md)).
- **Do not refactor code that is not touched.** Each step applies the official schematic and fixes what
  it breaks; what works is not rewritten out of taste (SKILL.md, scope rule).
- **One commit per step, with the build green in each one.** If a step does not compile, do not go on to the
  next. That way any step can be reverted on its own.
- The migrated code ends up following the team rules ([02](./02-typescript-signals.md),
  [03](./03-html-templates.md), [06](./06-signal-forms.md)). What the schematic leaves half done is
  noted, not rushed.
- **No tests**: the verification of each step is build, lint and walking through the flow in the app ([08](./08-sin-tests.md)
  §8.3). If the project already has specs, they must stay green (§8.2).

### 20.2 Migration order

| # | Step | Tool |
| :--- | :--- | :--- |
| 0 | Baseline: build, lint and `npm audit` before touching anything | `ng build`, `ng lint` |
| 1 | Update one major at a time | `ng update @angular/core@N @angular/cli@N` |
| 2 | Remove `tslint` / `codelyzer` | Migrate to ESLint (`ng add angular-eslint`) |
| 3 | Builder to `application` (esbuild) | `use-application-builder` migration |
| 4 | Standalone | `ng generate @angular/core:standalone` |
| 5 | Control flow | `ng generate @angular/core:control-flow` |
| 6 | `inject()` and `@Service` | `ng generate @angular/core:inject`, then `ng generate @angular/core:service` (v22.1+) |
| 7 | Signal inputs / outputs / queries | `signal-input-migration`, `output-migration`, `signal-queries-migration` (or `signals`, which runs all three) |
| 8 | Lazy routes | `ng generate @angular/core:route-lazy-loading` |
| 9 | Zoneless (after the steps with a schematic, 4-8) | `provideZonelessChangeDetection()` |
| 10 | Reactive Forms to Signal Forms | By hand, **per form**, only if it is touched |
| 11 | `BehaviorSubject` as state to signals | Gradual, per service |
| 12 | jQuery and legacy CSS frameworks | Last |

Check the names with `ng generate @angular/core: --help` (it lists the schematics of the installed
version) and the official guide at `update.angular.dev`: some change between majors.

### 20.3 Steps 0 to 3: baseline, `ng update`, tslint, builder

**Step 0 — Baseline.** Before touching anything: `ng build`, `ng lint` and `npm audit` on the current state, and
note the errors and warnings that already exist. "No **new** errors" is measured against this (§11.3). If the
build is already broken, warn and do not start.

**Step 1 — `ng update`, one major at a time.** With a clean git tree:

```bash
ng update @angular/core@20 @angular/cli@20     # N = the next major, never skip
```

- Consult `update.angular.dev` with the source and target versions: it lists the manual steps and the
  breaking changes of each jump.
- After each major: install, `ng build`, `ng lint`, walk through the app and commit. Only then
  the next major.
- Libraries tied to Angular (`ng-zorro-antd`, `@angular/material`, `angular-eslint`): `ng
  update` them too, in the same step. Those with no compatible version are reported, not patched.
- Project with SSR: `@angular/ssr` goes in the same `ng update` as the CLI, with the floors from
  [15](./15-security.md) §15.10.
- Update Node and TypeScript to what each major requires (shown in the `ng update` error or in the docs).
  TypeScript does not go past 6.0.x even though TS 7 exists: Angular does not support it yet ([02](./02-typescript-signals.md) §2.1).
  The day it supports TS 7.1 (beta since 20/10/2026): run `ng build` and review new errors in
  distributive conditional types (stricter) and in the DOM types of `lib.d.ts`. No
  `contentMappers` in `tsconfig.json` nor `tsc --runExternalCode` without review: they run code from a
  package ([15](./15-security.md) §15.10).
- `tsconfig.json` with `strict: false` (or without `strict`): turn on one flag at a time, in this order, fixing
  the errors of each one before the next: `strictNullChecks: true` (the one that surfaces the most errors and prevents the most
  bugs: unchecked `null` / `undefined`), `noImplicitAny: true`, then `strict: true` and delete
  the loose flags; in `angularCompilerOptions`, `strictTemplates: true`. Fix with narrowing
  (`if (!x) return`, `?.`, `??`), never with `!` nor `as` in bulk. If a flag leaves hundreds of errors,
  commit per folder (`src/app/<feature>`), without mixing with the `ng update`.

**Step 2 — Remove `tslint` and `codelyzer`.** They are discontinued. `ng add angular-eslint` and
migrate the rules (`ng generate angular-eslint:...` depending on version; check with `--help`). Delete
`tslint.json`, `codelyzer` and the old scripts. If the project already uses ESLint, skip the step.

**Step 3 — `@angular/build:application` builder.** It replaces the webpack builder
`@angular-devkit/build-angular:browser`:

```bash
ng update @angular/cli --name=use-application-builder
```

- It moves `main` to `browser`, adjusts `polyfills`, `assets`, `styles` and the `serve` target, and adds
  `@angular/build`.
- Review by hand what does not migrate on its own: custom `webpack` (`@angular-builders/custom-webpack`),
  `require` / `import` of unsupported paths, `proxy.conf`, `baseHref`. If there is own webpack config,
  document what it did and replace it with the equivalent option or warn the user.
- Compare the output (`dist/`) and the budgets before committing; on IIS, verify that `web.config` still
  serves the correct `browser/` ([10](./10-environment-tooling.md) §10.2).

### 20.4 Steps 4 to 8: standalone, control flow, `inject`, signals, lazy routes

**Step 4 — Standalone.** The schematic runs in **three modes, in order**, with a commit between each:

```bash
ng generate @angular/core:standalone     # 1) "Convert all components, directives and pipes to standalone"
ng generate @angular/core:standalone     # 2) "Remove unnecessary NgModule classes"
ng generate @angular/core:standalone     # 3) "Bootstrap the project using standalone APIs"
```

- When mode 3 finishes: `main.ts` with `bootstrapApplication(App, appConfig)` and providers in
  `app.config.ts` (`provideRouter`, `provideHttpClient`), without `AppModule`.
- `HttpClientModule` / class-based `HTTP_INTERCEPTORS` move to `provideHttpClient(withInterceptorsFromDi())`
  so as not to change the order; only afterwards are they converted to functional ones ([05](./05-http-interceptors.md)).
- Since v19 `standalone: true` is the default and the schematic removes it; in v18 or lower it is declared
  (SKILL.md, rule 4).

**Step 5 — Control flow.** `ng generate @angular/core:control-flow` replaces `*ngIf`, `*ngFor` and
`*ngSwitch` with `@if`, `@for`, `@switch`. Check that each `@for` has a correct `track` (the
schematic puts `$index` if it finds no `trackBy`: switch to a stable key, [09](./09-performance-zoneless.md)).
After that: `ng generate @angular/core:cleanup-unused-imports` to remove `NgIf`/`NgFor` from `imports`, and
`ng generate @angular/core:common-to-standalone` to replace `CommonModule` with the individual
imports the template uses. `ng generate @angular/core:self-closing-tag` turns components without content
into `<app-x />`: a separate commit, it is formatting only.
`[ngClass]` / `[ngStyle]` (§3.3): `ng generate @angular/core:ngclass-to-class-migration` and
`ng generate @angular/core:ngstyle-to-style-migration`. Since v22.2.4 the first one also migrates
`ngClass` with a static string or array; whatever dynamic usage it does not migrate is done by hand.

**Step 6 — `inject()`.** `ng generate @angular/core:inject` converts constructor injection.
Review classes with inheritance (the schematic has the option `--backwards-compatible-constructors`,
check with `--help`) and that the field order still follows §2.6.
With `inject()` already applied and the project on v22.1 or higher: `ng generate @angular/core:service`
converts `@Injectable({ providedIn: 'root' })` into `@Service()` (it accepts `--path`). An `@Injectable()`
without options becomes `@Service({ autoProvided: false })`, which keeps the behavior. It skips
classes with constructor injection (own or inherited), with options other than `providedIn`
or with `providedIn` other than `'root'`: that is why it goes after `inject`. What it skips is left
as is, unless the service is touched.

**Step 7 — Signal inputs, outputs and queries.** Three independent schematics, one commit each:

```bash
ng generate @angular/core:signal-input-migration
ng generate @angular/core:output-migration
ng generate @angular/core:signal-queries-migration
```

`ng generate @angular/core:signals` runs the three together (it asks which ones): it is useful on a small
folder, not for the whole project in one commit.
They ask for the path to migrate: start with a small folder, validate and widen. What cannot be migrated
(writes to the input from inside, `@Input` with a complex setter) is left with a `TODO`: resolve it by hand
only if that component is touched.

**Step 8 — Lazy routes.** `ng generate @angular/core:route-lazy-loading` converts routes with
`component:` into `loadComponent: () => import(...)`. Keep eager only what must load at
startup (shell, login). Expected result: smaller chunks in the build ([09](./09-performance-zoneless.md) §9.6).

### 20.5 Step 9: zoneless

**After the steps with a schematic (4 to 8)**: zoneless breaks whatever depended on `zone.js` triggering change detection, and
only after steps 4 to 8 (standalone, signals, lazy routes) is the code ready.

```ts
// app.config.ts
providers: [provideZonelessChangeDetection(), /* ... */]
```

```json
// angular.json → build.options: remove "zone.js" from polyfills
"polyfills": []
```

Uninstall `zone.js` (`npm uninstall zone.js`) and delete it from `polyfills`/`main.ts` and from `test` if it exists.

What it breaks and how to fix it:

| Symptom | Cause | Fix |
| :--- | :--- | :--- |
| The view does not update after an event or `setTimeout` | State in loose variables | Move to `signal()` ([02](./02-typescript-signals.md) §2.5) |
| `NG0908: In this configuration Angular requires Zone.js` | `zone.js` or `provideZoneChangeDetection()` was left behind | Remove the config and the polyfill |
| A value from an `Observable` is not shown | `async` pipe missing or manual subscription | `toSignal()` or `rxResource` |
| Third-party library that used `NgZone.run` | It depended on zone.js | Update it; if not possible, warn the user |
| `NgZone.onStable` / `NgZone.isStable` | API tied to the zone | `afterNextRender` / `ApplicationRef.whenStable()` |

The CLI MCP tool `onpush_zoneless_migration` (§10.8) guides the analysis. For details on how to
diagnose views that do not update: [09](./09-performance-zoneless.md).

### 20.6 Steps 10 to 12: Signal Forms, state, jQuery and legacy CSS

**Step 10 — Reactive Forms to Signal Forms.** **Per form and only when** that screen is touched for
another reason or the user asks for it; never a big bang. There is no schematic: the form is rewritten with
`form()` ([06](./06-signal-forms.md)). To coexist in the meantime: `SignalFormControl`
(`@angular/forms/signals/compat`, §6.9). Forms that are not touched are left as they are.

**Step 11 — `BehaviorSubject` as state to signals.** Service by service, gradual: the state moves
to a private `signal()` + `asReadonly()` (§2.3), and RxJS stays only for streams ([02](./02-typescript-signals.md)
§2.9). If a consumer still needs an `Observable`, `toObservable()` bridges it until it is migrated.

**Step 12 — jQuery and legacy CSS frameworks** (old Bootstrap, jQuery plugins). Last, and per
screen: replace with semantic HTML ([12](./12-html5-semantics-seo.md)), the project's UI library
and SCSS with BEM ([07](./07-styles-scss.md)). Remove the package only when no usage is left
(`grep` for the import/global `$`). Do not mix this step with others.

### 20.7 What to do if it fails

| Failure | What to do |
| :--- | :--- |
| `ng update` asks for `--force` or there are conflicting peer deps | Do not force. Read the conflict, update the affected library first or report the one with no compatible version |
| `ng update` leaves changes half applied | `git restore .` to the last green commit and repeat only that step |
| The build does not compile after a schematic | Fix only what the schematic touched; if there are many errors, revert the commit and migrate one folder at a time |
| The schematic says "nothing to migrate" or fails with a path | Check that the path exists and that the previous step is committed; review `ng generate @angular/core: --help` |
| The app starts but something does not work (post-zoneless) | Revert only step 9; the rest stays green |
| Third-party (library) incompatible with the new major | Report it to the user with the minimum required version; do not fork nor patch `node_modules` |
| 3 failed attempts on the same error | Stop and report the blocker (SKILL.md, rule 11) |

### 20.8 What to use depending on the project version (without migrating)

For new code in a project that is not yet on v22. Migrate only on request (§20.1).

| Need | v22+ | v20 – v21 | v19 or lower |
| :--- | :--- | :--- | :--- |
| Forms | Signal Forms (§6) | v21: Signal Forms (experimental, used). v20: `signal` + `computed` of errors + `[value]` / `(input)` (§6, intro) | Same as v20; Reactive Forms where they already exist |
| Debounce of a search | `debounced()` (§2.5) | Search on form submit; live typing: `debounceTime` inside the `stream` of `rxResource` (exception to §4.13, which is for v22), where the repo declares its resources | Same as v20 – v21 |
| `resource` / `rxResource` | `params` + `loader` / `stream` | Same (v20 renamed `request` to `params` and, in `rxResource`, `loader` to `stream`) | `request` + `loader` |
| Reading `value()` of a resource with an error | `hasValue()` before reading | Same: since v20, `value()` throws in error state | `value()` returns `undefined` |
| Singleton service | `@Service()` | `@Injectable({ providedIn: 'root' })` | Same as v20 – v21 |
| Change detection | OnPush by default: do not declare | Explicit `ChangeDetectionStrategy.OnPush` (rule 4) | Same as v20 – v21 |
| Zoneless | Default | v21 default; v20 `provideZonelessChangeDetection()` | Experimental: do not migrate without a request |
| Accessible primitives | `@angular/aria` | ARIA by hand or CDK a11y | Same as v20 – v21 |
