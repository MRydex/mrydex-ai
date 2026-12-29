## 1. Folder Structure

**Index**: [1.1](#11-placement-rule-by-scope-services-and-models) Placement rule by
scope · [1.2](#12-key-structure-rules) Key structure rules ·
[1.3](#13-official-naming-angular-2022) Official naming · [1.4](#14-componentization-modularity-and-anti-monolith-rule-split-sensibly)
Componentization, modularity and anti-monolith rule ([1.4.1](#141-how-to-break-down-a-monolithic-component-and-template-smart-vs-dumb)
Component/template, [1.4.2](#142-how-to-break-down-a-monolithic-service) Service).

Structure **by access zone** (the one from the team's base project):

- **`protected/`**: what is seen **before** entering the app: OpenID auth, login and error pages.
- **`private/`**: the app screens, behind the `authGuard`. One folder per business **module**
  (vertical slice). In this guide, "feature" and "module" are the same thing: a folder inside
  `private/`.
- **`interceptors/`**: cross-cutting HTTP concerns and global providers (locale).
- **`shared/`**: what **several** modules use, with no business logic from any of them ("Scope Rule": what only one module uses lives in that module).

Modules do not depend on each other; they use `shared/`. **Dependencies go from `private/` → `shared/`,
never the other way around.**

```text
src/
├── main.ts                    # bootstrap (always in src/, fixed name)
├── index.html                 # includes the loading splash before the bootstrap
├── appsettings.json           # published version; read at runtime (see §10.4)
├── app/
│   ├── app.config.ts          # root providers
│   ├── app.routes.ts          # root routes with lazy loading
│   ├── app.ts                 # standalone root component (no .component suffix)
│   ├── app.html
│   ├── app.scss
│   │
│   ├── interceptors/          # Cross-cutting functional interceptors (see §5)
│   │   ├── spinner-interceptor.ts
│   │   ├── error-interceptor.ts
│   │   ├── date-interceptor.ts
│   │   ├── http-context.ts            # HttpContextTokens: SKIP_SPINNER, SKIP_ERROR_HANDLER
│   │   └── locale-providers.ts        # provideLocale(): es-AR for date and number pipes
│   │
│   ├── protected/             # Before entering: auth, login, errors
│   │   ├── auth/
│   │   │   ├── auth-config.ts         # AuthConfig from angular-oauth2-oidc
│   │   │   ├── service/auth.ts        # Auth — no .service suffix
│   │   │   ├── guard/auth-guard.ts    # guards keep the suffix: authGuard
│   │   │   ├── interceptor/auth-error-interceptor.ts
│   │   │   └── models/auth.ts
│   │   ├── login/
│   │   │   ├── login.ts
│   │   │   ├── login.html
│   │   │   └── login.scss
│   │   └── error/                     # 401, 403, 404, IdP down
│   │       ├── error.ts
│   │       └── models/error.ts
│   │
│   ├── private/               # The app screens (behind authGuard)
│   │   ├── private.routes.ts
│   │   └── [module]/                  # Example: items/
│   │       ├── [module].routes.ts
│   │       ├── [module]-list/         # Route component (smart), directly in the module
│   │       │   ├── [module]-list.ts
│   │       │   ├── [module]-list.html
│   │       │   └── [module]-list.scss
│   │       │
│   │       ├── detail/                # Another route component
│   │       │   ├── detail.ts
│   │       │   ├── detail.html
│   │       │   ├── detail.scss
│   │       │   ├── detail.routes.ts   # only if it has child routes (tabs)
│   │       │   ├── pages/             # one folder per child route (see §1.2)
│   │       │   │   ├── [page]/        # simple page: one component with its own pieces
│   │       │   │   │   ├── [page].ts
│   │       │   │   │   ├── [page].html
│   │       │   │   │   ├── [page].scss
│   │       │   │   │   ├── services/  # optional: only used by this page
│   │       │   │   │   └── models/    # optional: only used by this page
│   │       │   │   └── [submodule]/   # page that is a full module
│   │       │   │       ├── [submodule].routes.ts # if it has its own routes (if not: [submodule].ts/.html/.scss)
│   │       │   │       ├── [submodule]-list/
│   │       │   │       ├── [submodule]-create/
│   │       │   │       ├── services/
│   │       │   │       └── models/
│   │       │   ├── services/          # ONLY if used by this component (see §1.1)
│   │       │   ├── models/            # ONLY if used by this component (see §1.1)
│   │       │   │
│   │       │   └── subdetail/         # Child component nested directly (no components/ folder)
│   │       │       ├── subdetail.ts
│   │       │       ├── subdetail.html
│   │       │       ├── subdetail.scss
│   │       │       │
│   │       │       └── subdetail-header/ # Grandchild nested inside subdetail
│   │       │           ├── subdetail-header.ts
│   │       │           ├── subdetail-header.html
│   │       │           └── subdetail-header.scss
│   │       │
│   │       ├── services/              # shared by the whole module
│   │       │   ├── [module].ts             # Logic/orchestration, derived signals
│   │       │   └── [module]-http.ts        # Pure HTTP access
│   │       ├── models/                # shared by the whole module
│   │       │   └── dtos/              # Request / Response from the back, one per operation (§2.11)
│   │       ├── guards/
│   │       ├── pipes/
│   │       └── utils/
│   │
│   └── shared/                # Reusable by several modules, no business logic
│       ├── components/
│       │   ├── dashboard/             # library dashboard (header, sidebar, footer)
│       │   │   ├── dashboard.ts
│       │   │   ├── dashboard.html
│       │   │   └── dashboard.scss
│       │   └── spinner/               # global spinner overlay (see §5.2)
│       ├── directives/
│       ├── pipes/
│       ├── validators/
│       ├── utils/
│       ├── models/                    # models shared by several modules (e.g. response-api.ts)
│       └── services/
│           ├── appsettings/           # AppSettings (reads appsettings.json) and VersionCheck (deploy notice)
│           ├── user/                  # logged-in user: user-context.ts + user-context-http.ts
│           ├── library/               # implementations of the library's abstract services
│           │   ├── user/concrete-user.ts
│           │   └── sidebar/concrete-main-sidebar.ts
│           ├── spinner-state.ts       # spinner state (counter signal, see §5.2)
│           └── error-notifier.ts      # lib-agnostic facade of the error modal (see §5.3)
│
├── environments/
│   ├── environment.ts
│   ├── environment.dev.ts
│   ├── environment.uat.ts
│   └── environment.prod.ts
│
├── assets/
│   ├── images/
│   └── styles/                # styles.scss (global entry) + ITCSS partials: settings/, tools/, components/, utilities/, <module>/ (see §7.10)
│
├── proxy/                     # dev server proxy per environment
└── certificates/              # local HTTPS certificate for ng serve
```

**Imports with the `@/` alias**: `tsconfig.json` declares `"paths": { "@/*": ["./src/*"] }`, without `baseUrl` (in TS 6 it is deprecated and `ngc` stops with `TS5101`) and you import
`@/app/shared/services/user/user-context` or `@/environments/environment`, never
`../../../..`. Between files of the same folder (or of its own subfolder) use `./`.

### 1.1 Placement rule by scope (services and models)

**The file lives at the lowest level that contains all its consumers.** This rule applies
equally to `services/`, `models/`, `pipes/`, `validators/` and `guards/`:

| Who uses it?                               | Where it goes                                                   |
|--------------------------------------------|-----------------------------------------------------------------|
| **A single component**                     | `services/` or `models/` **inside that component's folder**     |
| **Several components of the same module**  | `services/` or `models/` **of the module** (one level up)       |
| **Several modules**                        | `shared/services/` or `shared/models/`                          |
| **Auth, login, error pages**               | `protected/…`                                                   |
| **HTTP interceptor or global provider**    | `interceptors/`                                                 |

- When a second component starts to need a local service or model, **move it up one level**
  in the same commit; do not duplicate it or import it "crosswise" from another component's folder.
- **Never** import from `private/a/**` into `private/b/**`. If two modules need it, move it up
  to `shared/`.

### 1.2 Key structure rules

- **Models** always in a `models/` folder. **Never** declared inside a component.
- **Contract with the back** in `models/dtos/`: `<Action><Entity>Request` for what is sent and `<Entity>Response` for what comes back, one per operation. See §2.11.
- **Services split by responsibility**:
  - `[module].ts` → business logic, orchestration, derived signals, validations.
  - `concrete-[theme].ts` → implementation of an abstract service of the library,
    only when it makes HTTP calls; if not, the business logic service acts as the
    implementation of the abstract contract (registered with `useExisting`, §18.5.1). If the whole app uses it (user, sidebar, routing) it goes in
    `shared/services/library/[theme]/`; if only one module uses it, in that module's `services/`. Minimal example:

    ```ts
    // in the library: abstract class that defines the contract
    export abstract class PdfExporter { abstract export(data: unknown): Promise<void>; }

    // concrete-pdf-exporter.ts: concrete implementation with the real HTTP call
    // with a bare @Service(), useClass creates a second instance (§18.5.1); before v22, @Injectable() without providedIn
    @Service({ autoProvided: false })
    export class ConcretePdfExporter extends PdfExporter { /* ... */ }

    // registered in providers: { provide: PdfExporter, useClass: ConcretePdfExporter }
    ```

  - `[module]-http.ts` → only HTTP calls / `httpResource`. No presentation logic.
- **Cross-cutting concerns** (spinner, global error handling, auth headers, retries, logging)
  go in **functional interceptors** inside `interceptors/`, **not** scattered across each service or
  component (see §5).
- **Route components vs shared components**:
  - Route components (smart, inject services) → directly in the module folder
    (`private/[module]/detail/`). If a route component has child routes (tabs), the
    components of those routes go in its `pages/`, one folder per child route. Each folder of
    `pages/` takes one of two forms:
    - **Simple page**: one component (`[page].ts`, `.html`, `.scss`) with its own `services/` and
      `models/` if it needs them (`private/[module]/detail/pages/[page]/`).
    - **Full module**: several screens with their shared `services/` and `models/`, just like a
      `private/` module (`private/[module]/detail/pages/[submodule]/`). It has `[submodule].routes.ts`
      only if it has its own routes. If it has no routes of its own, a root component
      (`[submodule].ts`, `.html`, `.scss`) shows its screens.

    Inside `pages/` the same rules as in a module apply: §1.1 to place services and
    models, and direct nesting of subcomponents, with no `components/` folder.
  - `shared/components/` → the **only** `components/` folder in the whole project: presentational
    components reused by **several** modules (they receive `input()`, emit `output()`).
  - A presentational component used by **a single** module does **not** go in `shared/components/`: it is
    nested directly where it is consumed (see the nesting rule below and §1.1).
- From **5 or more files** of the same type (directives, pipes, validators, interceptors),
  group them by thematic subfolder.
- **Do not use barrel files (`index.ts`)** except in published libraries: they create import cycles and
  degrade tree-shaking.
- **Never test files** (`*.spec.ts`, `tests/` folder). See [08-sin-tests.md](./08-sin-tests.md).
- **Hierarchical nesting of subcomponents (no `components/` folder)**:
  - Components tied to routes live in the module folder (e.g. `detail/`).
  - Every child subcomponent lives **directly nested** inside the folder of the component that
    consumes it (`detail/subdetail/`).
  - If a subcomponent in turn has smaller parts, they are nested inside it
    (`detail/subdetail/subdetail-header/`).
  - **It is forbidden to create generic folders called `components/`** inside a module or page to
    stuff subcomponents into: the ownership relation must be clear in the folder tree.

> **Conscious divergence from the official style guide**: angular.dev recommends not grouping by file
> type. The team **does** group `services/`, `models/`, `pipes/`, `validators/` and `guards/` that way
> inside each module or component, because it eases navigation in large projects; the scope rule
> of §1.1 keeps it from degenerating into a global "type-first". The exception is `components/`: there
> the team goes **further** than the official style guide asks and removes it outright from
> any feature or component — it only survives in `shared/components/` (see above and §1.4).

### 1.3 Official naming (Angular 20+/22)

> Components, services and directives go **without** a suffix (`.component`, `.service`, `.directive`) in
> files and classes. Pipes, guards, resolvers and interceptors **keep** the suffix. This is what the
> CLI generates from the Angular 20 style guide.

| Type            | File                     | Class / function        |
|-----------------|--------------------------|-------------------------|
| Component       | `user-list.ts`           | `UserList`              |
| Service         | `auth.ts`                | `Auth`                  |
| Directive       | `highlight.ts`           | `Highlight`             |
| Pipe            | `currency-format-pipe.ts`| `CurrencyFormatPipe`    |
| Guard           | `auth-guard.ts`          | `authGuard` (function)  |
| Resolver        | `user-resolver.ts`       | `userResolver` (fn)     |
| Interceptor     | `session-interceptor.ts` | `sessionInterceptor`    |
| Model/Interface | `user.ts`                | `User`                  |

- Files in **kebab-case**, separated by `-`.
- The file name **matches** the main identifier it contains. Avoid generic
  names (`utils.ts`, `helpers.ts`, `common.ts`).

### 1.4 Componentization, Modularity and Anti-Monolith Rule (Split sensibly)

> **Golden rule of modularity:** no TS component, HTML template or service exceeds the
> limits in the list below. **Split only when needed** (see "When to split"). A file
> within the limit and easy to read **is not split**: over-componentizing complicates what is simple.

#### When to split and when NOT to

Create a subcomponent **only** if at least one of these holds:

1. The file **exceeds the limit** in the list below.
2. The block is **used in 2 or more places** (§1.5).
3. The block has **its own state or logic** that clutters the parent: a modal with its Signal Form, a panel
   loaded with `@defer`, a wizard.

**Do not split** if none holds:

- Small markup-only blocks (title, header, a 2-field filter, a row of buttons): they stay in the
  parent's template.
- A subcomponent that only forwards `input()` to the next child (*prop drilling*) is redundant.
- Never a component with a few lines of template used only once.
- When in doubt, keep it together. Splitting later, when it grows, is easy.

#### Maximum limits per file

- **Component (`.ts`)**: 200 lines.
- **Template (`.html`)**: 200 lines.
- **Service (`.ts`)**: 250 lines.
- **Styles (`.scss`)**: 150 lines.

Exceeding the limit signals **mixed responsibilities**: when touching that file, split it; do not relax the number. If it is out of scope, report it (§11.5).

#### 1.4.1 How to break down a monolithic Component and Template (Smart vs Dumb)

- **The route component (the container) must be thin**: it only orchestrates high-level state, routes and service calls.
- **When splitting applies** (see above), extract visual blocks into directly nested subcomponents (never into a `components/` folder, see below). Typical candidates in large screens:
  - Filters and search bars → presentational subcomponent.
  - Tables or listings → subcomponent with `input()` for the data and `output()` for actions (click, sort, paginate).
  - Create/edit modals → independent subcomponent with its own Signal Form.
  - Drawers or detail side panels → subcomponent loaded on demand with `@defer`.
- **No `components/` folder** (rule of §1.2): subcomponents are nested inside the folder of the component that uses them, reflecting the real hierarchy of the view:
  - `detail/` (main component)
    - → `subdetail/` (child subcomponent, nested directly inside `detail/`)
      - → `subdetail-header/` (grandchild subcomponent, nested directly inside `subdetail/`)
  - Never create artificial containers like `private/users/components/`: the folder hierarchy must be identical to the component composition hierarchy.

##### ❌ Monolithic or badly grouped example (giant files, far above the limits of §1.4)

```text
private/users/
└── users/
    ├── users.ts      # 650 lines: table logic, filters, 3 modals, calculations, validations
    ├── users.html    # 580 lines: table + toolbar + create modal + delete modal + permissions drawer
    └── users.scss    # 400 lines

private/users/
└── users-detail/
    ├── users-detail.ts       # 650 lines: everything mixed in one giant file
    ├── users-detail.html     # 580 lines, endless
    └── users-detail.scss     # 400 lines
```

##### ✅ Componentized example (direct nesting, no `components/` folder)

```text
private/users/
└── users/
    ├── users.ts                       # ~80 lines: orchestrates main signals and events
    ├── users.html                     # ~35 lines: clean composition of subcomponents
    ├── users.scss                     # ~30 lines: base layout
    ├── services/
    │   ├── users.ts                   # Facade / local state with signals
    │   └── users-http.ts              # Isolated HTTP calls / resources
    ├── models/
    │   └── user.ts
    ├── user-filters/                  # ~60 lines: search bar and dropdowns
    │   ├── user-filters.ts
    │   ├── user-filters.html
    │   └── user-filters.scss
    ├── user-table/                    # ~120 lines: pure table with inputs/outputs
    │   ├── user-table.ts
    │   ├── user-table.html
    │   └── user-table.scss
    ├── user-form-modal/               # ~140 lines: modal with isolated Signal Form
    │   ├── user-form-modal.ts
    │   ├── user-form-modal.html
    │   └── user-form-modal.scss
    └── user-permissions-drawer/       # ~90 lines: panel loaded with @defer
        ├── user-permissions-drawer.ts
        ├── user-permissions-drawer.html
        └── user-permissions-drawer.scss

private/users/
└── users-detail/                      # Main component (~80 lines)
    ├── users-detail.ts
    ├── users-detail.html
    ├── users-detail.scss
    ├── services/                      # Local services, only for this detail
    │   └── users-detail-http.ts
    └── subdetail/                     # Direct child (no "components/" folder)
        ├── subdetail.ts               # ~70 lines
        ├── subdetail.html             # ~50 lines
        ├── subdetail.scss
        │
        └── subdetail-header/          # Grandchild nested inside subdetail
            ├── subdetail-header.ts        # ~40 lines (pure presentational)
            ├── subdetail-header.html      # ~30 lines
            └── subdetail-header.scss
```

> The subcomponents of `users/` (`user-filters/`, `user-table/`, …) are at the same level as
> `users.ts` because they are exclusive to that page; if another module needs them tomorrow, they move up to
> `shared/components/` (scope rule of §1.1).

#### 1.4.2 How to break down a Monolithic Service

If a service accumulates hundreds of lines because it handles HTTP endpoints, complex data mappings, validations and in-memory state, **split it into 3 layers**:

1. **Pure HTTP / Resource (`[feature]-http.ts`)**: only the definition of endpoints, queries and mutations. No UI logic.
2. **Mappers and pure functions (`[feature]-mappers.ts`)**: pure `to<Destination>()` functions that turn a `Response` into the front's model, or a form into its `Request`. Only when the shape changes (§2.11).
3. **State and Business Logic (`[feature].ts`)**: injectable facade with `signal()`, `computed()` and `linkedSignal()` that components consume.
### 1.5 Reuse: a single component for what repeats

**Rule**: if the same UI or the same behavior appears **a second time** (user selector,
table for a data type, search box, paginator, confirmation modal, status badge), create
**a single component** and reuse it in all places. Never copy and adapt.

**Before creating a component**, look for an existing one that solves the same thing:

1. `grep -ril "select" src/app --include=*.ts` or `Glob` by name; with no known name, `graphify query "componente que selecciona usuario" --budget 800` (§14.5).
2. `shared/components/` and the feature folders.
3. Search by name or selector (`selector-usuario`, `usuario-select`, `user-picker`).

If one exists, reuse it. If it lacks a variant, add it with an `input()` instead of creating another.

**Placement** (same rule as §1.1): the component lives at the lowest level that contains all
its consumers.

| Who uses it? | Where it goes |
| :--- | :--- |
| Several children of the same parent | Folder of the common parent |
| Several screens of the same module | Root folder of the module |
| Several modules | `shared/components/<name>/` |

```text
❌ BAD — 4 components that do the same
private/items/create/create-user-selector/
private/items/edit/edit-user-selector/
private/agenda/event/event-user-select/
private/admin/permissions/permissions-user-picker/

✅ GOOD — a single one, reused in the 4 places
shared/components/user-selector/
├── user-selector.ts
├── user-selector.html
└── user-selector.scss
```

**Design of the reusable component:**

- **Presentational**: receives data through `input()`, emits through `output()` / `model()`. It does not inject
  services of a specific feature.
- Variants are solved with `input()` with a default, **content projection** (`<ng-content>`) or
  `TemplateRef` for customizable parts (e.g. table cells). Not with a boolean flag for
  each screen that uses it.
- **Generic with types** when the data changes (`DataTable<T>`).
- If covering all cases takes more than 4–5 conditional flags, they are two different
  components or composition is missing. Do not create a "God component".

```ts
// shared/components/user-selector/user-selector.ts
@Component({
  selector: 'app-user-selector',
  templateUrl: './user-selector.html',
  styleUrl: './user-selector.scss',
})
export class UserSelector {
  readonly users = input.required<readonly User[]>();
  readonly placeholder = input('Seleccionar usuario');
  readonly disabled = input(false);
  readonly selected = model<User['id'] | null>(null);
}
```

```ts
// shared/components/data-table/data-table.ts — generic table with customizable cells
export interface Column<T> {
  readonly key: keyof T & string;
  readonly title: string;
}

@Component({
  selector: 'app-data-table',
  templateUrl: './data-table.html',
  imports: [NgTemplateOutlet],
})
export class DataTable<T extends { id: string | number }> {
  readonly rows = input.required<readonly T[]>();
  readonly columns = input.required<readonly Column<T>[]>();
  readonly cell = contentChild<TemplateRef<{ $implicit: T; column: Column<T> }>>('cell');
}
```

**Repeated logic that is not UI:**

| What repeats | Form |
| :--- | :--- |
| Behavior on an element (focus, tooltip, overflow) | Directive |
| Transformation of a value for display | Pure pipe |
| Logic or state | Service or pure function (§1.1) |
| Styles | ITCSS layer ([07-styles-scss.md](./07-styles-scss.md) §7.10) |

**Scope** (§11.5):

- Duplicates within what the task touches: unify in the same change, replace all
  the copies and delete the old components.
- Duplicates out of scope: report them with the list of files and propose the unification.
  Apply it if the user accepts.
- Test by hand in the app every place where something was replaced (§11.3).

---
