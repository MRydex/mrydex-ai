## 18. Angular libraries by entry points and the team's private library

### Index

- 18.1 When it applies
- 18.2 Secondary entry points (18.2.1 create a new one, 18.2.2 rules)
- 18.3 `peerDependencies`, `dependencies` and `allowedNonPeerDependencies`
- 18.4 Library resources: SCSS, images, files
- 18.5 Abstract contracts: the library defines, the app implements
- 18.5.1 A single instance: `useExisting`, adapter or `useClass`
- 18.6 Configuration with `InjectionToken` and `provideUiLib()`
- 18.7 Private registry and `.npmrc`
- 18.8 Versioning and CHANGELOG
- 18.9 Test before publishing: `npm pack`
- 18.10 Local development: `npm link` and its alternative
- 18.11 Documentation and relation to microfrontends

The examples use generic names: `@acme/ui-lib`, `mi-app`, `https://registry.example.com`.

---

### 18.1 When it applies

**It applies only if** the workspace already has a library (`projectType: "library"` in `angular.json`)
or the app consumes the team's private library (an `@scope/...` package from its own registry). The
user can also explicitly ask to create one.

**If the project has no library, do not create one.** What is shared between features goes in `shared/`
([01](./01-project-structure.md) §1.1, §1.5). A library adds versioning, publishing and a release
cycle: it is justified when **two or more apps** consume the same thing (simplicity rule, §11.7.1).

**Create the library** (only if the user asked for it), with a scope from day one (§18.7):

```bash
ng new mi-workspace --no-create-application   # workspace only for the library; skip if it already exists
ng generate library @acme/ui-lib --prefix acme
ng build @acme/ui-lib                          # always before using it: the app reads dist/, not src/
```

It creates `projects/acme/ui-lib/`, the project in `angular.json` and the `paths` of `@acme/ui-lib` to
`dist/` in the workspace `tsconfig.json`. Do not use the `ng-` prefix in the name (reserved).
`ng generate library` has no `--skip-tests`: delete the `.spec.ts` it leaves ([08](./08-sin-tests.md)).
For the other options: `ng generate library --help`.

**There are two builders, and they change where the entry points are declared.** Look at
`architect.build.builder` of the library in `angular.json` before touching anything:

| Builder | Version | Entry points | Assets and `allowedNonPeerDependencies` |
| :--- | :--- | :--- | :--- |
| `@angular/build:ng-packagr` | Up to v22.2; deprecated since v22.3 | One `ng-package.json` per entry point | In `ng-package.json` |
| `@angular/build:library` | v22.3+ | `exports` field of the library `package.json` | In `options` of the `build` target of `angular.json` |

In older repos the same ng-packagr builder appears as
`@angular-devkit/build-angular:ng-packagr`. Do not mix the two forms: the new builder discovers the
entry points from `exports`, not from `ng-package.json`. Migrate from one to the other only on request,
with CLI 22.3 already installed: `ng update @angular/cli --name use-library-builder`. It deletes the
`ng-package.json` files, moves the entry points to `exports` and the assets to `angular.json`; then
run `ng build` of the library and compare the contents of `dist/` with the previous one.
The resulting package is the same in both (`fesm2022/`, `types/`, generated `exports`).

### 18.2 Secondary entry points

A secondary entry point lets the consumer import only what it uses (`@acme/ui-lib/table`)
and lets the bundler discard the rest. Each entry point is a subfolder of the library with its own
`public-api.ts`, and it is output as a separate file (`fesm2022/acme-ui-lib-table.mjs`):

```text
projects/acme/ui-lib/
├── package.json               # name, version, peerDependencies, exports
├── ng-package.json            # ng-packagr only: primary entry point, dest, assets
├── src/
│   └── public-api.ts          # primary entry point: @acme/ui-lib
├── core/                      # @acme/ui-lib/core: tokens, contracts, provideUiLib() (§18.5, §18.6)
│   ├── ng-package.json        # ng-packagr only
│   └── src/
│       ├── public-api.ts
│       └── config.ts
├── table/                     # @acme/ui-lib/table
│   ├── ng-package.json        # ng-packagr only
│   └── src/
│       ├── public-api.ts
│       └── data-table.ts
└── forms/                     # @acme/ui-lib/forms
    └── src/public-api.ts
```

**How to split**: one entry point per component or group that is used together (`table`, `forms`, `dialog`),
plus `core` for what the others share. The primary one (`@acme/ui-lib`) can have its own code
(`src/lib/`, exported from `src/public-api.ts`), but it **does not re-export** the secondary ones: each symbol
has a single import path.

#### 18.2.1 Create a new entry point

**v22.3+ (`@angular/build:library`)**: one command.

```bash
ng generate entry-point table --project @acme/ui-lib --skip-tests
ng generate entry-point testing/harness --project @acme/ui-lib --skip-tests   # nested subpath
```

It creates `table/src/public-api.ts`, registers `"./table"` in `exports` of the library `package.json` and
adds (only once) the wildcard `@acme/ui-lib/*` to the workspace `paths`:

```json
// projects/acme/ui-lib/package.json: the paths point to the source; the build replaces them
"exports": {
  ".": "./src/public-api.ts",
  "./core": "./core/src/public-api.ts",
  "./table": "./table/src/public-api.ts"
}
```

By hand it is the same: create the folder with its `public-api.ts` and add the key to `exports`.

**Up to v22.2 (`@angular/build:ng-packagr`)**: the schematic does not exist. Four steps:

1. Create `projects/acme/ui-lib/table/src/public-api.ts`.
2. Create `projects/acme/ui-lib/table/ng-package.json`:

   ```json
   { "lib": { "entryFile": "src/public-api.ts" } }
   ```

3. Add the wildcard to the `paths` of the workspace `tsconfig.json` (only once; it covers all present
   and future entry points):

   ```json
   "paths": {
     "@acme/ui-lib": ["./dist/acme/ui-lib"],
     "@acme/ui-lib/*": ["./dist/acme/ui-lib/*"]
   }
   ```

4. `ng build @acme/ui-lib`: the log must say `Building entry point '@acme/ui-lib/table'`.

With both builders, the only thing the consumer sees is the `public-api.ts`:

```ts
// projects/acme/ui-lib/table/src/public-api.ts
export { DataTable } from './data-table';
export type { Column } from './data-table';
```

```ts
// table/src/data-table.ts: another entry point of the same library is imported by package name
import { UI_LIB_CONFIG } from '@acme/ui-lib/core';

// in the app
import { DataTable } from '@acme/ui-lib/table';
```

After the build, the `package.json` in `dist/` carries the final `exports`; it is not written by hand:

```json
"./table": { "types": "./types/acme-ui-lib-table.d.ts", "default": "./fesm2022/acme-ui-lib-table.mjs" }
```

#### 18.2.2 Rules

- **Between entry points, always by package name** (`@acme/ui-lib/core`). **Never** relative paths
  (`'../../core/src/config'`) or deep ones (`'@acme/ui-lib/table/src/data-table'`): they expose
  internals. ng-packagr stops the build with `TS6059 ... is not under 'rootDir'`. The new builder **does not warn**:
  it compiles and moves the code to a shared chunk. The rule applies all the same.
- **No cycles**: if `table` imports from `forms`, `forms` cannot import from `table`. What is common goes to
  `core`. ng-packagr fails with `Entry point ... has a circular dependency on ...`; the new builder
  **does not detect it**, so it has to be checked by hand (`grep` of the `@acme/ui-lib/` imports of each
  entry point). Never break it with `any` or a relative import.
- Within the same entry point, normal relative imports.
- What is not in the `public-api.ts` is private (it does not appear in the `.d.ts`). Export the minimum: each
  exported symbol is a contract (§18.8). With `export { X }` by name you can see what is public; with
  `export * from './file'` everything that file exports comes out.
- In the monorepo, the `paths` point to the library `dist/`; never to `src/`. While
  developing: `ng build @acme/ui-lib --watch` in one terminal and the app in another.

### 18.3 `peerDependencies`, `dependencies` and `allowedNonPeerDependencies`

| Field | What goes in it | Example |
| :--- | :--- | :--- |
| `peerDependencies` | What the app **already has and must be a single instance**: Angular, RxJS, the UI library | `@angular/core`, `@angular/common`, `rxjs` |
| `dependencies` | The library's own code that the app does not need to know about | A small utility, only if essential |
| `devDependencies` | Everything for the workspace build | `ng-packagr`, `typescript` |

```json
// projects/acme/ui-lib/package.json
{
  "name": "@acme/ui-lib",
  "version": "1.4.0",
  "peerDependencies": {
    "@angular/core": "^22.0.0",
    "@angular/common": "^22.0.0",
    "rxjs": "^7.8.0"
  },
  "sideEffects": false
}
```

- **Angular always `peerDependencies`**, never `dependencies`: two copies of `@angular/core` break
  DI (`NG0201`) and signals.
- The build **fails** if there is a `dependencies` entry not declared as allowed
  (`Dependency date-fns must be explicitly allowed using the "allowedNonPeerDependencies" option`). It is
  on purpose. Authorize it only if essential, explicitly: in `ng-package.json`
  (ng-packagr) or in `options` of the `build` target in `angular.json` (new builder):

```json
{
  "allowedNonPeerDependencies": ["date-fns"]
}
```

- `tslib`: ng-packagr leaves it in `dependencies` (it comes with the skeleton); the new builder adds it
  only if the compiled code uses it. Do not touch it.

- Peer range: the Angular major that the library supports (`^22.0.0`), not `*`. When bumping the major,
  update the library first and publish before the apps.
- Do not add dependencies to the library "for convenience": each one is installed in every app.

### 18.4 Library resources: SCSS, images, files

The build only packages the code of the entry points. Everything else (SCSS, images, JSON, fonts,
a `CHANGELOG.md`) goes into the package **only if declared as an asset**. `README.md` and `LICENSE` are
copied on their own. What to do depending on the resource:

| Resource | How it is distributed | What the app does |
| :--- | :--- | :--- |
| Styles of a component | Inside the component (encapsulated, [07](./07-styles-scss.md)). Sizes in `px`, never `rem`: they depend on the `html` of each consuming app ([07](./07-styles-scss.md) §7.2) | Nothing |
| Background image of a component | `url('./img/background.svg')` **relative** in the component styles: the build inlines it as a data URL | Nothing |
| Tokens, mixins, theme (SCSS) | Asset + `sass` condition in `exports` | `@use '@acme/ui-lib/styles/theme'` |
| Sheet with global rules (classes, reset) | Asset | It declares it in `styles` of its `angular.json` |
| Icons, `<img>` images, JSON, fonts | Asset | It copies them with `assets` of its `angular.json` |

**1. Declare the assets** in the library. Folders next to `src/`:

```text
projects/acme/ui-lib/
├── styles/_theme.scss
└── assets/
    ├── icons/logo.svg
    └── textos.es.json
```

```json
// ng-packagr: projects/acme/ui-lib/ng-package.json (paths relative to the library)
{
  "$schema": "../../../node_modules/ng-packagr/ng-package.schema.json",
  "dest": "../../../dist/acme/ui-lib",
  "lib": { "entryFile": "src/public-api.ts" },
  "assets": [
    "CHANGELOG.md",
    { "input": "styles", "glob": "**/*.scss", "output": "styles" },
    { "input": "assets", "glob": "**/*", "output": "assets" }
  ]
}
```

```json
// new builder (v22.3+): angular.json, build target options (paths from the workspace root)
"assets": [
  "projects/acme/ui-lib/CHANGELOG.md",
  { "glob": "**/*.scss", "input": "projects/acme/ui-lib/styles", "output": "styles" },
  { "glob": "**/*", "input": "projects/acme/ui-lib/assets", "output": "assets" }
]
```

**2. Export the SCSS.** For `@use '@acme/ui-lib/styles/theme'` to resolve in any
tool, the library `package.json` declares the `sass` condition pointing to the partial. The
Angular application builder also finds it by path inside `node_modules` without this
key; other resolvers, which respect `exports` strictly, do not:

```json
// projects/acme/ui-lib/package.json
"exports": {
  "./styles/theme": { "sass": "./styles/_theme.scss" },
  "./assets/*": { "default": "./assets/*" }
}
```

`"./assets/*"` lets the app reference a library file by package name from its
SCSS (step 3). Without that key, the app build fails with `Could not resolve "@acme/ui-lib/assets/..."`.

Write only the own keys. Both builders **merge** this `exports` with the code entry
points they generate (`"."`, `"./table"`, ...): there is no need to list them by hand. Already compiled CSS:
`"./theme.css": { "style": "./theme.css" }`. After touching `exports`, verify the
`package.json` of `dist/` with `ng build` and an `npm pack` (§18.9).

**3. Consume from the app.**

```scss
// the app's global SCSS
@use '@acme/ui-lib/styles/theme';

:focus-visible {
  @include theme.focus;
}
```

If the SCSS does not resolve `@acme/...` (old builder, library without the `sass` condition), the app needs
`stylePreprocessorOptions.includePaths` pointing to `node_modules`. Check the real path before
touching the config.

If the library ships a sheet that **emits rules** (global classes, reset, custom properties in
`:root`), the `@use` is not needed:
it is declared in `styles` of the app and goes into the global CSS. It does not depend on `exports`:

```json
// the app's angular.json, build target options
"styles": ["node_modules/@acme/ui-lib/styles/base.scss", "src/styles.scss"]
```

- `@use` for tokens and mixins (they emit nothing on their own); `styles` for a sheet with rules. A file
  with only mixins placed in `styles` adds nothing to the CSS.
- The library sheet goes **before** `src/styles.scss`, so the app can override it.

```json
// the app's angular.json: copy the library's icons, images and JSON
"assets": [
  { "glob": "**/*", "input": "public" },
  { "glob": "**/*", "input": "node_modules/@acme/ui-lib/assets", "output": "assets/ui-lib" }
]
```

```html
<img src="assets/ui-lib/icons/logo.svg" alt="" width="16" height="16" />
```

- The copy in `angular.json` goes by file path: it does not depend on `exports`.
- **Asset URLs never start with `/`.** With the app published under a subfolder
  (`baseHref: "/mi-app/"`, [10](./10-environment-tooling.md) §10.13), `/assets/ui-lib/...` points to the
  host root and gives a 404. What to write in each place:

| Where | Correct form | Why |
| :--- | :--- | :--- |
| Template (`src`, `href`) and TS (`HttpClient`, `fetch`) | `assets/ui-lib/icons/logo.svg` (relative, no `/`) | The browser resolves it against the `<base href>` |
| App SCSS / CSS | `url('@acme/ui-lib/assets/icons/logo.svg')` | The build copies the file to `media/` with a hash and writes a URL relative to the CSS. It does not need the `assets` copy nor depend on the `baseHref` |
| SCSS / CSS, **wrong** | `url('/assets/ui-lib/icons/logo.svg')` | The build leaves it literal: it ignores the `baseHref` |

- **A library component cannot assume where the app copied its images.** Inside the
  library: SVG in the template, or relative `url()` in the styles (it ends up inlined). What the app
  must copy is documented in the entry point README with the exact `assets` line.
- In the monorepo, before publishing, the `input` is `dist/acme/ui-lib/assets`; the `@use` by package
  name needs the package in `node_modules` (install the `.tgz`, §18.9).
- Publish **the tokens and mixins**, not CSS that overrides selectors of the UI library (§7.4).
- Nothing sensitive in `assets`: everything declared there ends up in the published package (§18.9).

### 18.5 Abstract contracts: the library defines, the app implements

The library **has no business logic** and does not know any app's backend. When it needs something
that depends on the app (get the user, open a modal, notify), it exports an **abstract class**
that serves as a DI token, and the app provides the implementation:

```ts
// @acme/ui-lib/core — contract
export abstract class NotificationService {
  abstract show(message: string, kind: 'info' | 'error'): void;
}
```

```ts
// my-app — implementation with the app's UI library
@Service({ autoProvided: false }) // before v22: @Injectable() without providedIn
export class AppNotificationService extends NotificationService {
  private readonly _modal = inject(NzModalService);
  show(message: string, kind: 'info' | 'error'): void { /* ... */ }
}

// app.config.ts
providers: [{ provide: NotificationService, useClass: AppNotificationService }]
```

- The library components inject `NotificationService` (the abstract one) with `inject()`; never the
  implementation.
- The contract carries no state, logic or `providedIn`: the app decides which class answers the token.
- The implementation **extends** the contract (`extends`, not `implements`): if the library adds an abstract
  member, the app does not compile until it implements it. An optional member (`logout?(): void`) is not
  checked: only for what not every app really has.
- If the app forgets the provider, it fails with `NG0201` at the first `inject()` of the contract:
  document in the entry point README which contracts must be provided, or request them in `provideX()` (§18.6).
- An abstract contract only if **there are or will be two implementations** or the app owns the data; otherwise
  it is a "just in case" abstraction (§11.7.1).

#### 18.5.1 A single instance: `useExisting`, adapter or `useClass`

`useClass: X` creates **a new instance of `X` for that token**. If `X` is also auto-provided
(`@Service()` or `providedIn: 'root'`) and someone does `inject(X)`, there are two instances: the library
components read one state and the app ones another. It gives no error: you notice when they diverge. `useExisting: X`
creates nothing, it points the token to the instance that already exists.

The state lives in **a single app service**. The contract exposes it by reference:

```ts
// @acme/ui-lib/user — contract: the library reads the user, does not create it
export abstract class UserSession {
  abstract readonly user: Signal<User | null>;
  abstract logout(): void;
}
```

```ts
// my-app — state owner
@Service()
export class UserStore {
  private readonly _user = signal<User | null>(null);
  readonly user = this._user.asReadonly();
}

// my-app — adapter: stores nothing, exposes the same signal and composes what the contract asks for
@Service({ autoProvided: false })
export class UserSessionAdapter extends UserSession {
  private readonly _store = inject(UserStore);
  private readonly _auth = inject(AuthService);

  readonly user = this._store.user; // same signal, not a copy
  logout(): void { this._auth.closeSession(); }
}

// app.config.ts
providers: [{ provide: UserSession, useClass: UserSessionAdapter }]
```

Without an adapter, when the stateful service already has the shape of the contract:

```ts
@Service()
export class SessionStore extends UserSession {
  private readonly _user = signal<User | null>(null);
  readonly user = this._user.asReadonly();
  logout(): void { this._user.set(null); }
}

// app.config.ts
providers: [{ provide: UserSession, useExisting: SessionStore }]
```

Before v22 `@Service` does not exist: `@Injectable({ providedIn: 'root' })` instead of `@Service()`, and
`@Injectable()` without `providedIn` instead of `@Service({ autoProvided: false })`.

| The app service | Registration | What results |
| :--- | :--- | :--- |
| Has state and already fulfills the contract (extends it) | `{ provide: UserSession, useExisting: SessionStore }` | One instance; the service becomes tied to the contract |
| Has state and another shape (names, types, several sources) | Stateless adapter with `useClass`, which delegates to the service | One instance of the service; the adapter only delegates |
| Has no state and nobody else injects it | `useClass` directly | One instance |

- ❌ `{ provide: UserSession, useClass: UserStore }` with `UserStore` auto-provided: two `UserStore`.
- The class that goes in `useClass` carries `@Service({ autoProvided: false })`: a direct `inject()` of that
  class fails with `NG0201` instead of silently creating another instance. The one that goes in `useExisting` is
  auto-provided (or is in `providers`).
- The adapter does not declare its own `signal()`, subjects or caches. If it needs another shape, `computed()`
  over the service signal.
- A token in `providers` of a route or a component creates another instance for that subtree: only if
  that is intended. A service with per-component state is listed **only by the owner component**. If a child
  lists it again in its `providers`, it gets its own instance and stops seeing the parent's state.
- The `useClass` rule applies equally in the `providers` of a component: the class is not auto-provided.
- Two copies of the library in the bundle are two different classes for the same contract: `NG0201` if the
  app provided the other copy, or two instances of an auto-provided service. Causes: §18.3
  (`peerDependencies`), §18.10 (`npm link`) and §17.4 (microfrontends).
- Check when registering: `inject(UserSession) === inject(SessionStore)` (with `useExisting`) gives `true`; with an
  adapter, `inject(UserSession).user()` changes when the service's one changes. Temporary line: it is not delivered.
- **Code that already exists** with an auto-provided class in a `useClass`: outside an audit (§11.9) it is
  reported in one line and not changed without a request (§11.5). With a request or in an audit, first a `grep`
  of the **class name** in the whole repo (and of its alias, if some `import` renames it). Not counting the
  `import` lines, everything that is neither its declaration nor that `useClass` is a direct use: `inject()`,
  `injectAsync()`, `Injector.get()`, constructor, `@Inject()`, `deps` of a `useFactory`, `useExisting`
  of another token, `providers`, `extends`. Decide in this order:
  1. The `useClass` is in `providers` of a component or a route: the per-subtree instance may be
     intentional. Do not migrate: report and ask.
  2. With direct uses (today there are two instances): switch the registration to `useExisting`. If the class has
     state, the report warns that behavior changes: library and app now see the same state.
  3. Without direct uses (today there is only one): remove the auto-provided. The decorator stays:
     `@Service({ autoProvided: false })`, or `@Injectable()` without `providedIn` before v22. With a direct use
     that the `grep` did not see, it fails at runtime with `NG0201` (or `null` arrives with
     `{ optional: true }`) and `ng build` does not see it. Therefore, if repos that the `grep` does not see use it (the
     entry point of a published library exports it, or a microfrontend exposes or shares it,
     §17.4), it is not removed: it is left as is and reported.

  In 2 and 3 the flows that use it are tested (§11.3).
### 18.6 Configuration with `InjectionToken` and `provideUiLib()`

What is configured per app (base URL, texts, flags) comes in through an `InjectionToken` and is registered with
a `provideX()` function that returns `EnvironmentProviders`, as Angular does:

```ts
// @acme/ui-lib/core
export interface UiLibConfig {
  readonly apiBase: string;
  readonly locale?: string;
}

export const UI_LIB_CONFIG = new InjectionToken<UiLibConfig>('UI_LIB_CONFIG');

export function provideUiLib(config: UiLibConfig): EnvironmentProviders {
  return makeEnvironmentProviders([{ provide: UI_LIB_CONFIG, useValue: config }]);
}
```

```ts
// app.config.ts
providers: [provideUiLib({ apiBase: '/api', locale: 'es-AR' })]
```

- The config is **data only**. No secrets or tokens (§15.8).
- Values that change per environment: read them from the app's runtime config ([10](./10-environment-tooling.md)
  §10.4) and pass them to `provideUiLib(...)`; the library never imports an `environment.ts`.
- With mandatory config, a token with no default value makes a forgotten `provideUiLib()` fail
  on inject (you notice at startup). For optional config, `new InjectionToken(..., { factory: () => DEFAULTS })`.
- Mandatory contract (§18.5): request it as a parameter, so forgetting it is a compile error and not a
  runtime `NG0201`. With `useExisting` a second instance is not created (§18.5.1), but the class that is
  passed has to be auto-provided or be in the `providers` of `app.config.ts`: the type does not check it, and
  without that it fails with `NG0201`:

  ```ts
  export function provideUserLib(session: Type<UserSession>): EnvironmentProviders {
    return makeEnvironmentProviders([{ provide: UserSession, useExisting: session }]);
  }
  // app.config.ts: provideUserLib(SessionStore), auto-provided and extending UserSession (§18.5.1).
  // With an adapter it is not used: the adapter is not auto-provided and is registered with useClass.
  ```

### 18.7 Private registry and `.npmrc`

If the library is published in its own registry, the config goes in the repo's `.npmrc` (it is committed);
**the token never**:

```ini
# .npmrc (committed)
@acme:registry=https://registry.example.com/npm/
//registry.example.com/npm/:_authToken=${NPM_TOKEN}
```

- `${NPM_TOKEN}` is read from an **environment variable**: locally, from the developer's session; in
  CI, from a pipeline secret. Never a literal token in the file or in the git history
  (the `guard-secrets` hook blocks writing it, [10](./10-environment-tooling.md) §10.12).
- **Always HTTPS**. A registry on `http://` exposes the token and allows tampering with packages.
- Registry with its own CA: the CA goes in `ca[]` of `.npmrc`, never `strict-ssl=false`. With pnpm you need
  12.25.0 or higher, which is the first one that respects `ca[]`; the pnpm security floor is 12.31.0 (§15.10).
- Cooldown in pnpm: `minimumReleaseAge` is in minutes (1440 by default), not in days like npm's `min-release-age`;
  the exception for the own scope goes in `minimumReleaseAgeExclude` (§15.10).
- The registry **must require authentication to publish** (and to read, if the code is internal).
  A registry that accepts anonymous `npm publish` is a supply chain vector.
- Only the team scope points to the private registry (`@acme:registry=...`); the rest stays on the
  public registry. This avoids dependency confusion: the internal name **always scoped**
  (§15.10).
- Read-only token for the apps and build CI; publish token only in the release pipeline.
- If the token leaked: revoke and rotate it before anything else (§15.11).

### 18.8 Versioning and CHANGELOG

- **Strict SemVer**: `patch` = fix with no API change; `minor` = new compatible API; `major` =
  incompatible change (exported symbol removed or with a different signature, new Angular peer, abstract
  contract with a new mandatory method).
- A `CHANGELOG.md` in the library with one line per change visible to the consumer and the migration
  if it is `major`. Without a changelog, updating is a gamble for the apps.
- Deprecate before deleting: mark with `@deprecated` and the alternative, keep it for one full `minor`.
- Publish **from the pipeline**, with a git tag equal to the version; never from a
  developer's machine.

### 18.9 Test before publishing: `npm pack`

Without test files ([08](./08-sin-tests.md)), the verification of a library is packing and
consuming it:

```bash
ng build @acme/ui-lib                    # production by default: partial compilation, the one that is published
(cd dist/acme/ui-lib && npm pack)         # creates acme-ui-lib-1.4.0.tgz
cd <route-a>/mi-app && npm install <workspace>/dist/acme/ui-lib/acme-ui-lib-1.4.0.tgz
ng build                                 # the app compiles with the real package
```

In the monorepo, first remove the `paths` of `@acme/ui-lib` from `tsconfig.json` (otherwise the app keeps
reading `dist/` and not the installed package) and put them back when done.

Review the contents of the `.tgz` (`tar -tf acme-ui-lib-1.4.0.tgz`): there must be a
`fesm2022/acme-ui-lib-<entry>.mjs` and a `types/acme-ui-lib-<entry>.d.ts` **for each entry point**,
`styles/` and `assets/` from §18.4, and there must **not** be `src/`, `.env`, `.npmrc` or maps with internal code. Then
test by hand the flow that uses the library. Anything odd: do not publish.

### 18.10 Local development: `npm link` and its alternative

`npm link` usually fails in one way: the linked library resolves **its own** `node_modules` and
loads a second copy of `@angular/core` (`NG0201`, signals that do not react, `inject()` outside
context). If you already use `npm link`:

- What it looks like: **the build passes**, the bundle grows (in one test, from 285 kB to 321 kB) and the
  library components do not render, sometimes with no error in the console.
- In the app's `angular.json`, `"preserveSymlinks": true` in the `options` of the `build` target. That is
  enough with the `application` builder. If a second copy of Angular remains anyway (webpack builder,
  old repos): `tsconfig` `paths` that force `@angular/*` to the app's `node_modules`.
- With `ng serve`, also `"prebundle": { "exclude": ["@acme/ui-lib"] }` in the `options` of the `serve`
  target. Without that, changes in the linked library are not seen until the server is restarted. The
  library has to be in `--watch`: a full `ng build` deletes and recreates `dist/`, and the
  server does not pick it up.
- Rebuild the library (`ng build @acme/ui-lib --watch`) and have the app read `dist/`, not `src/`.

**Recommended alternative**: install the `.tgz` (§18.9). It is slow but reproduces what the real
consumer will see, without symlinks. When done, a clean `git status`: the app's `package.json` must not
end up pointing to a local path or to a `.tgz` (never commit it like that).

### 18.11 Documentation and relation to microfrontends

- A `README.md` **per entry point**: what it exports, a minimal usage example, which contracts
  (§18.5) and providers (§18.6) it requires and the supported Angular peer.
- **The npm library is the default option** to share code between apps; a microfrontend
  ([17](./17-microfrontends.md) §17.1) is evaluated only if there are independent teams or deploys. Inside
  a microfrontend, what is shared is still the library (§17.4).
