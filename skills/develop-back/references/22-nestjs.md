## 22. NestJS APIs (TypeScript)

Rules for a NestJS backend (`nest-cli.json`, `@nestjs/core` in `package.json`). Read for every request about
a Nest repo. References 01 to 10 and 15 to 20 are .NET and do not apply here; these do apply: security
([11](./11-security.md)), workflow ([13](./13-workflow-orchestration.md), [14](./14-agent-efficiency.md)),
PRs and issues ([21](./21-pull-requests-issues.md)) and the simplicity principle of `SKILL.md`.
Source: docs.nestjs.com (validation, serialization, configuration, TypeORM, authentication, guards,
rate limiting, migration guide) and the errors seen in a real Nest repo (§22.14). In an existing repo
that does not follow these rules, read §22.13 first.

Index: [22.0](#220-version-and-scope) Version and scope ·
[22.1](#221-structure-and-modules) Structure and modules ·
[22.2](#222-maints) `main.ts` ·
[22.3](#223-controllers) Controllers ·
[22.4](#224-dtos-and-validation) DTOs and validation ·
[22.5](#225-responses-and-errors) Responses and errors ·
[22.6](#226-services-and-typeorm) Services and TypeORM ·
[22.7](#227-configuration-and-secrets) Configuration and secrets ·
[22.8](#228-authentication-and-authorization) Authentication and authorization ·
[22.9](#229-api-security) API security ·
[22.10](#2210-logging) Logging ·
[22.11](#2211-tests) Tests ·
[22.12](#2212-typescript-and-lint) TypeScript and lint ·
[22.13](#2213-new-feature-in-a-repo-that-does-not-comply) New feature in a repo that does not comply ·
[22.14](#2214-errors-seen-in-a-real-repo) Errors seen in a real repo ·
[22.15](#2215-security-audit-of-a-nest-api) Security audit of a Nest API.

### 22.0 Version and scope

- **The repo rules.** Follow the major of Nest, the ORM, the test runner and the module format (CommonJS or ESM)
  that the repo already has. The examples in the current docs are for Nest 12 (ESM, imports with `.js`, Vitest,
  `@nestjs/platform-node`): do not copy them as is into a repo on 11 with Express and Jest.
- `latest` of `@nestjs/core` is 12.x (12.6.3 as of 02/12/2026); 11.x moved to the `legacy` tag. Moving up a major is
  a project change: only on request, with `nest upgrade` (requires Node 20.19+ or 22.12+, raises TypeScript to 6 and
  Jest to 30, and lists what does not migrate by itself). A CommonJS app runs on 12 without moving to ESM.
- **The HTTP adapter is not changed in passing either.** Moving from `@nestjs/platform-express` to `NodeAdapter`
  (`@nestjs/platform-node`, since 12.3.0) is a migration: only on request. It compiles the same and changes
  behavior (Nest docs, "Express compatibility"):
  - Routes by specificity, not by declaration order, and case-sensitive paths (routes, middleware and
    `exclude()`).
  - No automatic `ETag`: a conditional request gets the whole response, not `304` (except `res.sendFile()` and
    `useStaticAssets()`).
  - A `string` returned by a handler goes out as `text/plain`, not `text/html`.
  - `res.render()` (use `@Render()`), `res.download()`, `res.attachment()`, `res.location()`, `req.host`,
    `req.accepts()` and the Express settings do not exist: `app.set('trust proxy', ...)` becomes the `trustProxy`
    option of the adapter (§22.2).
  - A route parameter longer than 100 characters does not match; a JSON with `__proto__` is rejected.

  Express middleware (`helmet`, `cookie-parser`, `express-session`, `passport`) keeps working (headers:
  §22.2). After the change, regression test every route (§13.3): those that depended on order, on case or on
  `ETag` change behavior without raising an error.
- `typeorm` 1.x is another major compared with 0.3.x: do not upgrade it together with a feature. What it breaks: §22.6.
- **What to read according to the request**, besides this section:

| Request | Sections |
| :--- | :--- |
| Feature or endpoint in an existing repo | §22.13 first; then §22.3 to §22.6 and §22.8 according to what it touches, §22.11 |
| Targeted fix (bug, security finding) | §22.13 and the section of the topic; tests only of the fixed behavior |
| Audit or security question | §22.15, §22.14, §22.8 |
| New repo | Everything, in order |
| Upgrading Nest or TypeORM | §22.0, §22.6 |

- How the rules of `SKILL.md` translate:

| .NET rule | In Nest |
| :--- | :--- |
| Thin controller + mediator handler | Thin controller + service. No `@nestjs/cqrs` if the repo does not use it. |
| `CancellationToken` | It has no direct equivalent: do not invent one. |
| Parameterized SQL | Repository / `QueryBuilder` with `:name` parameters (§22.6). |
| FluentValidation + `Guard` | DTO with `class-validator` + global `ValidationPipe` (§22.4). |
| Typed exceptions + `ProblemDetails` | `HttpException` and its subclasses (§22.5). |
| `IUnitOfWork` | `dataSource.transaction(...)` (§22.6). |
| Options + Key Vault | `@nestjs/config` validated at startup; secrets via environment variables (§22.7). |
| One class per file, size limits | Same: controller 150 lines, service 300 (the class limit), method 40. |
| Paginated listings with stable order | Same: `take` with a maximum and a stable `order` (§22.6). |
| xUnit + Moq | Jest or Vitest, whichever the repo has, + `@nestjs/testing` (§22.11). |

### 22.1 Structure and modules

```text
src/
  main.ts
  app.module.ts
  config/            env.validation.ts, <name>.config.ts
  common/            guards, decorators, filters, interceptors used by more than one feature
  users/
    users.module.ts
    users.controller.ts
    users.service.ts
    dto/             create-user.dto.ts, user-response.dto.ts
    entities/        user.entity.ts
```

- One module per feature. What is shared lives inside `src/` (`common/`), not in a folder sibling to `src/`:
  it ends up outside `rootDir`, the lint and `collectCoverageFrom`.
- **A module that `AppModule` does not import (directly or through another module) does not exist**: its controllers
  do not respond. When creating a module, import it in the same commit. An empty service or module "for later" is not created.
- A module exports only the providers that another module uses. `@Global()` only for infrastructure (config).
- Relative imports, or an alias declared in `paths` of `tsconfig.json` **and** in `moduleNameMapper` of Jest.
  `import ... from 'src/users/...'` resolves only through `baseUrl`: Jest does not find it.
- Names: `kebab-case` in files with a role suffix (`.controller.ts`, `.service.ts`, `.dto.ts`, `.entity.ts`,
  `.guard.ts`); classes `PascalCase`; fields and parameters `camelCase` (`private readonly jwtService`). Identifiers
  and comments in English; user-facing messages in the language of the product.
- Providers are singletons: never request state in a field of the service. `Scope.REQUEST` propagates to everything
  that injects it and creates instances per request: only with a reason.
- Circular dependency between modules: fix the design (extract the common part into a third one). `forwardRef` is the
  last resort.

### 22.2 `main.ts`

```typescript
async function bootstrap(): Promise<void> {
  const app = await NestFactory.create<NestExpressApplication>(AppModule);
  const config = app.get(ConfigService);

  app.use(helmet());
  app.enableCors({ origin: config.getOrThrow<string>('CORS_ORIGINS').split(',') });
  app.setGlobalPrefix('api/v1');
  app.useGlobalPipes(new ValidationPipe({ whitelist: true, forbidNonWhitelisted: true, transform: true }));
  app.enableShutdownHooks();

  await app.listen(config.getOrThrow<number>('PORT'));
}
void bootstrap();
```

- **Global `ValidationPipe`, always.** Without it, the DTO decorators do not run and any body gets in.
  `whitelist` drops what the DTO does not declare; `forbidNonWhitelisted` rejects it with `400`; `transform`
  turns the body into an instance of the DTO and the primitive types of params and query.
- **CORS with explicit origins from the configuration.** `app.enableCors()` without options accepts any origin.
  Never `origin: true` nor `'*'` together with `credentials: true`.
- Security headers: `helmet` with Express, before the routes. In a Nest 12 app on
  `@nestjs/platform-node`, the docs use `app.useSecurityHeaders()`.
- `enableShutdownHooks()` so that a deploy closes connections (`onModuleDestroy`, `onApplicationShutdown`).
- Prefix and version: `setGlobalPrefix` with the fixed version works while there is only one. With two versions
  coexisting, `app.enableVersioning({ type: VersioningType.URI })` and `@Version('2')`.
- Behind a proxy: `app.set('trust proxy', <known proxies>)` (with `NodeAdapter`, its `trustProxy` option),
  never `true`; without that, rate limiting sees a single IP. Never read `X-Forwarded-For` by hand.
- Swagger (`@nestjs/swagger`) only outside production or with auth, and only if the repo already uses it or it is requested.

### 22.3 Controllers

```typescript
@Controller('users')
export class UsersController {
  constructor(private readonly usersService: UsersService) {}

  @Get(':id')
  findOne(@Param('id', ParseIntPipe) id: number): Promise<UserResponseDto> {
    return this.usersService.findOne(id);
  }

  @Post()
  @Roles(Role.Admin)
  create(@Body() dto: CreateUserDto): Promise<UserResponseDto> {
    return this.usersService.create(dto);
  }
}
```

- Action = receive, call the service, return. No business logic, no repositories, no `try/catch`.
- **Never `@Body() body: any`** nor an inline type: always a DTO class (an `interface` disappears on compile
  and the pipe validates nothing). Params with `ParseIntPipe` / `ParseUUIDPipe`; query with its DTO.
- **Never return `req`, the entity or the raw token payload.** Explicit return type with a response DTO. The
  authenticated user is read with a parameter decorator (`@CurrentUser()` with
  `createParamDecorator`), not with `@Req() req: any`.
- Routes in plural and lowercase (`users`, `roles`); the HTTP verb says the action (`POST /users`, not
  `POST /users/create`). In a repo with singular routes, follow what is there.
- Default status code: `201` on `POST`, `200` on the rest. Change it with `@HttpCode()` (`login` is
  `200`; delete with no body, `204`). `@Res()` takes the response out of the Nest cycle (interceptors, serialization):
  only with `{ passthrough: true }` and with a reason (cookies, streams).
- Every new endpoint stays behind the global guard (§22.8); the public one carries a visible `@Public()`. In a
  repo with no global guard, it carries the guard of its neighboring routes (§22.13).

### 22.4 DTOs and validation

```typescript
export class CreateUserDto {
  @IsString() @IsNotEmpty() @MaxLength(80)
  name!: string;

  @IsEmail() @MaxLength(254)
  email!: string;

  @IsString() @MinLength(12) @MaxLength(72)
  password!: string;
}

export class UpdateUserDto extends PartialType(OmitType(CreateUserDto, ['password'] as const)) {}
```

- `class-validator` and `class-transformer` are direct dependencies: without them `ValidationPipe` fails at startup.
- One DTO per operation (`Create`, `Update`, `Login`, response). Do not reuse the entity nor a single "DTO" with
  `id` and `password` for everything.
- Every property carries at least one decorator: with `whitelist`, a property without a decorator is dropped.
  Every text with `@MaxLength`. Nested ones with `@ValidateNested()` + `@Type(() => Child)`; arrays with
  `@ArrayMaxSize`.
- `PartialType` / `PickType` / `OmitType` come from `@nestjs/mapped-types` (or from `@nestjs/swagger` if the repo
  exposes OpenAPI), never by copying fields.
- **Mass assignment**: role, id, state flags and owner never arrive in the body of a public sign-up. The role
  is assigned by the service or by an admin endpoint.
- bcrypt ignores what goes past 72 **bytes**, and `@MaxLength` counts characters: with accents or emojis, 72
  characters already go over. If the hash is bcrypt, the cap is validated in bytes (`Buffer.byteLength(value, 'utf8')`
  in a custom validator) or with a lower character maximum.
- Numeric or boolean query: `@Type(() => Number)` with `@IsInt() @Min(1) @Max(100)`; the cap of `pageSize` goes
  in the DTO.

### 22.5 Responses and errors

```typescript
const user = await this.usersRepository.findOneBy({ id });
if (!user) throw new NotFoundException('Usuario no encontrado');
```

- **The HTTP code says the result.** Never an envelope `{ httpCode, message, data }` returned with `200` for an
  error: the front, the proxies, the retries and the monitoring read the status, not the body. An error is an
  exception: `BadRequestException`, `UnauthorizedException`, `ForbiddenException`, `NotFoundException`,
  `ConflictException`.
- The service throws, it does not return error objects. No `try/catch` that turns everything into "500 with
  `error.message`": what is not foreseen bubbles up, Nest responds with a generic `500` and logs it. The `error.message` of the database or
  of a library never reaches the client.
- Error body: Nest's (`{ statusCode, message, error }`) unless the repo already has a global filter.
  A filter (`@Catch()` + `APP_FILTER`) is added only once and only if another format is needed (for example
  `ProblemDetails`, to share a contract with the team's .NET APIs).
- **The response never carries the password hash.** Returning the result of `repository.save()` leaks
  it. Map it to a response DTO; as a second barrier, `@Column({ select: false })` on the entity
  (login asks for it with an explicit `select`) or `@Exclude()` + global `ClassSerializerInterceptor`, which only
  acts if an instance of the class is returned.
- Changing a response envelope that the front already consumes is a contract change: ask first and
  coordinate with the front, do not fix it in passing.
- Empty listing: in a new API, ask whether it follows the team convention (`204`) or `200` with an empty
  list; in an existing one, whatever the front already expects.

### 22.6 Services and TypeORM

- `@InjectRepository(User) private readonly usersRepository: Repository<User>`, with `TypeOrmModule.forFeature`
  in the feature module. Typed parameters and returns: never an untyped `create(user)`.
- **Never SQL built with input.** `QueryBuilder` with parameters (`.where('u.email = :email', { email })`), never
  a template string with the value inside, neither in `.where()` nor in `query()`. Columns of a dynamic `orderBy`
  only from a whitelist.
- Connection with `TypeOrmModule.forRootAsync({ inject: [ConfigService], useFactory })`. `process.env` read inside
  the `@Module` decorator depends on the order of the imports array and does not go through validation.
- **`synchronize: false` always outside the local machine, and the schema comes from migrations.** With
  `synchronize: false` and no migrations folder, the schema has no source: a new environment cannot be
  created. `autoLoadEntities: true` or a glob of `entities`, not both.
- Entities: explicit type and length (`@Column({ type: 'varchar', length: 254 })`); `unique: true` on what
  the business treats as unique (email); foreign keys as a relation or at least with the type of the key they
  reference (an `idRol` `string` against a numeric id, no). No `eager: true` nor `cascade` by default: relations
  are loaded where they are used.
- **Uniqueness: the index guarantees it, not a previous `findOne`.** Two sign-ups at the same time pass the check together.
  Insert and translate the duplicate error (`QueryFailedError`; in MySQL `driverError.code ===
  'ER_DUP_ENTRY'`) to `ConflictException`.
- Transaction: `this.dataSource.transaction(async (manager) => { ... })`, and inside **only `manager`**: an
  injected repository uses another connection and stays outside. With a manual `QueryRunner`, `release()` in `finally` and the
  `catch` rethrows after the rollback (the docs example swallows it).
- Listings: `take` with a maximum, `skip`, stable `order` (with the key as tiebreaker) and `select` of the columns
  the response uses. No queries inside a `for` (N+1): `relations` or an `IN`.
- Every promise is awaited or returned. A loose promise loses the error and, in a transaction, runs outside
  of it.
- **Never `null` nor `undefined` in a `where`.** In TypeORM 0.3, `findOneBy({ id: undefined })` ignores the filter
  and returns the first row of the table: with an id that comes from the token or from an unvalidated param, it is the wrong
  user. Validate the value beforehand (`ParseIntPipe`, DTO, explicit check) and look for null with
  `IsNull()`. In 1.x that throws by default (`invalidWhereValuesBehavior`).
- **Upgrading to TypeORM 1.x** (only on request; guide `typeorm.io/docs/releases/1.0/upgrading-from-0.3`): requires
  Node 20+ and `@nestjs/typeorm` 11.0.1 or higher. Gone are `Connection`, global `getRepository` / `getConnection`,
  `findByIds`, `findOneById`, `@EntityRepository`, `select` and `relations` as an array of strings (they go
  as an object), the `mysql` driver (`mysql2` remains) and the automatic loading of `.env` and `TYPEORM_*`. Behavior
  changes: `null` / `undefined` in `where` throws; a `ManyToOne` relation with `nullable: false` becomes
  `INNER JOIN` (orphan rows stop appearing). `npx @typeorm/codemod v1 src/ --dry` shows what migrates
  by itself.

### 22.7 Configuration and secrets

```typescript
ConfigModule.forRoot({ isGlobal: true, validate })   // validate throws if a variable is missing or invalid
```

- `isGlobal: true` and validation at startup (`validate` with `class-validator`, or `validationSchema` with Joi or a
  Standard Schema in Nest 12): a missing variable stops the startup, not the first request. In a
  repo without `class-validator`, `validate` is a hand-written function that throws: do not add a dependency for a
  targeted fix.
- Read with `ConfigService.getOrThrow()` or a typed namespace (`registerAs` + `ConfigType`). Loose `process.env`
  only inside the `config/` files.
- **Never a secret in the code, neither as a "development" constant nor as a default value**
  (`process.env.JWT_SECRET ?? 'secreto'`): that value reaches production the day the variable is missing, and whoever
  reads the repo can sign tokens. The JWT secret, the database password and third-party keys come from
  environment variables (or from the secrets manager of the environment) and are validated at startup.
- `.env` in `.gitignore`; `.env.example` versioned with the keys and without values. Port, host and database name also
  through configuration, not literals.
- A secret that was in a commit is rotated: deleting it from the code is not enough. Report it even if it is out of
  scope (§11).

### 22.8 Authentication and authorization

```typescript
// app.module.ts
providers: [
  { provide: APP_GUARD, useClass: JwtAuthGuard },
  { provide: APP_GUARD, useClass: RolesGuard },
]

// roles.guard.ts
const roles = this.reflector.getAllAndOverride<Role[]>(ROLES_KEY, [context.getHandler(), context.getClass()]);
if (!roles) return true;
const user = context.switchToHttp().getRequest().user; // undefined on a @Public() route
return !!user && roles.includes(user.role);
```

- **Secure by default**: global authentication guard (`APP_GUARD`) and `@Public()` on what is public (login,
  sign-up, health). With `@UseGuards` route by route, the endpoint that gets forgotten stays open.
- **A single mechanism.** A custom guard with `JwtService` **or** Passport (`PassportStrategy` + `AuthGuard('jwt')`),
  not both. `AuthGuard` of `@nestjs/passport` is a function that is called with the name of the strategy and
  needs that strategy registered; the custom guard is named differently (`JwtAuthGuard`) so as not to import the
  wrong one. Auth packages that are not used (`passport`, `passport-jwt`, third-party wrappers) are removed from
  `package.json`.
- `JwtModule.registerAsync` with the secret from `ConfigService`. The guard verifies with the same module
  (`jwtService.verifyAsync(token)`), without repeating the secret, and with an explicit `algorithms`.
- Payload: `sub` with the user id and the minimum needed to authorize (role). Never only the email (it changes), never
  personal data nor the hash. Short access token (minutes); if a long session is needed, a rotated and revocable
  refresh token, not a one-day access token.
- Roles: `@Roles()` decorator + guard with `Reflector.getAllAndOverride`. The role comes from the token or from the database,
  never from the body nor from a header. Besides the role, the service verifies that the resource belongs to the user (BOLA).
- Login: `UnauthorizedException` with the same message for a nonexistent email and a wrong password; its own rate
  limit (§22.9). A sign-up that answers "already exists" reveals which emails are registered: decide it
  deliberately (generic response + email) or accept it, stated in the PR.
- Hash: the one the repo already uses, without changing the algorithm in passing. `bcrypt` / `bcryptjs` with cost 10 or more;
  in a new repo, Argon2id (`argon2`).
- An endpoint that creates users outside the sign-up flow (`POST /users`) goes through the same service that hashes
  and takes an admin role: if it stores the body as is, it stores the password in plain text and lets the caller choose the role.
### 22.9 API security

- The OWASP API Top 10 applies equally. The examples in [11](./11-security.md) are in C#: in a Nest repo, read
  only the method from there (§11.1, and §11.6 if an audit is requested), with the controls and sweeps of §22.15.
- Rate limiting: `@nestjs/throttler` with a global `ThrottlerGuard` (`ttl` in milliseconds) and a stricter
  limit on login, sign-up and recovery, per account as well as per IP. With more than one instance, shared
  storage (Redis): the in-memory one counts per process.
- Dependencies: `npm audit` at the start and after each package change; `npm ci` with lockfile in CI; no unmaintained
  packages on the auth path (check the date of the last publish before adding one). npm supply
  chain campaigns: skill `develop-front` §15.10.
- File upload (`FileInterceptor`): `limits.fileSize`, type validated by content, name generated by the
  server.
- Body size: the default Express limit (100 kb for JSON) is raised only on the route that needs it.

### 22.10 Logging

- `private readonly logger = new Logger(UsersService.name)`; never `console.log`. In production, JSON
  (`new ConsoleLogger({ json: true })`, Nest 11+).
- Never log a password, token, `Authorization` header, full login body or PII.
- A `catch` exists only to handle the error: translate it to an `HttpException`, compensate or retry. It does not
  log and rethrow the same exception: Nest already logs it when responding `500` (§22.5), and every layer that logs it
  duplicates it in the log.

### 22.11 Tests

- In backend, tests are part of the work. Runner: the repo's (Jest in projects up to 11; Vitest in those
  generated with Nest 12).
- Service unit tests with `Test.createTestingModule` and the repository replaced
  (`{ provide: getRepositoryToken(User), useValue: mock }`). E2E with `supertest` on the real app and
  `overrideProvider` for external things; the e2e builds the app with the same global pipes and guards as `main.ts`.
- Cover the error cases with their code (`400` for an invalid DTO, `401`, `403`, `404`, `409`) and that the
  response does not carry `password`.
- The template specs (`app.controller.spec.ts`, `app.e2e-spec.ts` with "Hello World!") are deleted together with the
  example `AppController` / `AppService` when creating the repo: a template e2e that needs the database fails and
  nobody looks at it. In an existing repo they are deleted only if the request touches them; otherwise they are reported (§22.13).

### 22.12 TypeScript and lint

- New repo: `"strict": true`. Existing repo with `noImplicitAny: false`: do not tighten it in passing (project
  change), but new code does not use `any`: DTO, own type or `unknown` with a check.
- `@typescript-eslint/no-floating-promises` as `error`; `no-explicit-any` is not turned off in a new repo.
- DTO and entity properties with `!` (the framework fills them), not with `strictPropertyInitialization: false`.
- `nest build` and lint with no new errors, and tests green, before calling it done.

### 22.13 New feature in a repo that does not comply

The usual case: the request is a feature and the repo has no global pipe, global guard, migrations or clean lint.
The new feature follows the rules without breaking what is there, and the rest is reported in one line, not fixed in passing.

- **No global `ValidationPipe` and DTOs without decorators**: turning on the global pipe with `whitelist` wipes
  all their fields (and with `forbidNonWhitelisted` responds `400`): it breaks login and sign-up. The new feature validates
  with the pipe in its controller (`@UsePipes(new ValidationPipe({ whitelist: true, forbidNonWhitelisted: true,
  transform: true }))`) and it is reported as pending to make it global together with decorating the old DTOs.
- **Guards route by route**: the new route uses the guard of its neighbors, at least as protected, and a
  single mechanism (if there are two authentication guards, the one that really validates the token). The global guard is
  proposed, not mounted in passing.
- **Token without a role**: the role guard looks the user up in the database with the identity from the token. Do not change the
  payload nor the token lifetime inside a feature: it invalidates sessions and is a contract with the front.
- **Roles in a table**, not in an enum: the guard compares against a constant with the role name, defined
  in a single place; who creates that initial role is stated in the report.
- **No migrations and `synchronize: false`**: do not set up the migrations infrastructure in passing. Deliver
  the SQL of the new table or column in the report or the PR, and report that the schema has no source.
- **Lint with previous errors**: judge by new failures against the baseline, and run `--fix` only on
  own files. Line ending: the one git stores, not the one on disk (`git ls-files --eol`; with
  `core.autocrlf=true` the index has LF and the working copy CRLF, and Prettier was already failing on the whole repo).
  New file: the one Prettier's `endOfLine` asks for (LF by default). Existing file: the one it already has on
  disk, without mixing.
- **Removing from a response data that was leaking** (hash, token, `req`) is a security fix, not a
  contract change to ask about: do it and say so. Changing the shape of the rest of the response does need
  asking (§22.5).
- **Scope of a fix**: fix what was requested in all its entry points (if the hash leaves through two endpoints, both)
  and nothing else; the rest of what is seen is reported.
- **Empty listing with no user to answer**: `200` with `[]`, stated as an assumption.
- **Template leftovers** (`AppController`, "Hello World!" specs): deleted when creating the repo or when the
  request touches them; otherwise reported.

### 22.14 Errors seen in a real repo

| What was there | Rule |
| :--- | :--- |
| No `ValidationPipe`, no `class-validator`, `@Body() x: any` | §22.2, §22.3, §22.4 |
| JWT secret as a constant in the code | §22.7 |
| Sign-up and user `POST` that return the entity with the hash | §22.5 |
| User `POST` without a guard that stores the body as is (unhashed password, role chosen by the client) | §22.4, §22.8 |
| Errors as an object `{ httpCode, message }` with HTTP `200` / `201` | §22.5 |
| `app.enableCors()` without options | §22.2 |
| Two different `AuthGuard`s (own and Passport's without a strategy), `passport-jwt` and an auth wrapper installed unused | §22.8 |
| Controller that returns the whole `req` | §22.3 |
| Module created and never imported in `AppModule`; empty service | §22.1 |
| `synchronize: false` without migrations; email without a unique index and a previous check with `findOne` | §22.6 |
| `ConfigModule.forRoot()` without validation and `process.env` in the decorator | §22.6, §22.7 |
| Token with only the email and a one-day lifetime | §22.8 |
| `'src/...'` imports through `baseUrl`; shared folder outside `src/` | §22.1 |
| Only the template tests | §22.11 |

### 22.15 Security audit of a Nest API

Method and report format: §11.6 (coverage per area, `file:line`, severity). Here, what to look at in Nest.
In an audit everything found is a finding, even if it predates the request.

**Review of a change (Red Team, translation of §11.1)**: for each touched endpoint,
who can call it (guard, `@Public()`)? Can it touch another user's resource (BOLA)? Which body fields
reach the database (DTO with `whitelist`)? What does it return in excess (entity, hash, `req`)? What happens with two
simultaneous requests? What does the error say?

**Sweeps** (with `rg`, over `src/`):

| What | Pattern |
| :--- | :--- |
| Unvalidated input | `@Body\(\) \w+: any`, `@Query\(\) \w+: any`, `@Req\(\)`, `@Request\(\)` |
| Routes without a guard | each `@Controller` against `APP_GUARD`, `@UseGuards` and `@Public` |
| Built SQL | `\.query\(`, `createQueryBuilder`, `\.where\(\x60` (`\x60` is the backtick), `orderBy\(` with a variable |
| Secrets | `secret`, `password`, `apiKey`, `process\.env\.\w+ \?\?` (and the same with the OR operator); and in the history, `git log -S'<text>' --all` |
| CORS and headers | `enableCors`, `helmet`, `trust proxy` |
| Token | `JwtModule.register`, `expiresIn`, `verifyAsync`, `signAsync` (payload) |
| Responses | `return .*\.save\(`, `return req`, `error\.message` |
| Schema | `synchronize`, `select: false`, `unique` |
| Dead modules | each `*.module.ts` against the `imports` of `AppModule` |
| Paths with an external name | `path\.join\(` and `path\.resolve\(` with data from the request, `\.startsWith\(` on a path, `unzipper`, `tar\.x\(`, `\.extract\(` |

- Areas of the §11.6 table that apply: authorization, mass assignment, JWT, SQL, CORS, secrets, errors,
  rate limiting, dependencies, logging, file upload. Those the repo does not have (SignalR, LDAP, XML,
  Key Vault, IIS) go as `N/A` with the reason in one line.
- Vulnerable code in a module that `AppModule` does not import: latent finding, one severity lower, stated as such.
  The day someone imports it, it is exposed.
- Dependencies: `npm audit --omit=dev` (with `--package-lock-only` if there is no `node_modules`). What it flags in
  development dependencies is listed separately. Installed and unused auth packages: finding.
- Node and database engine: the live CVE lookup of §11.4 (mandatory in every security request). If `npm audit`
  cannot be run, OSV with `"ecosystem":"npm"`. Node floor as of 17/12/2026: 22.24.0, 24.24.0 or 26.15.1 (security release
  of 09/12 with 17 CVEs, 4 high, in HTTP/2 and TLS; it brings the embedded `undici` at 6.29.2, 7.30.4 and 8.14.1, the floor in the table). On line 26 the floor is 26.15.1 and not 26.15.0:
  CVE-2026-143945, critical use-after-free (9.8) in `JSON.parse` in Node 26.0.0 to 26.15.0, reachable through a JSON body parser (detail in `develop-front` §15.10).
- Path built with an external name (ZIP or TAR entry, file name, storage key): the rule of §11.2.
  In Node, `destination.startsWith(root)` lets the sibling folder through (`/srv/out` accepts `/srv/out-evil/x`, the defect
  of CVE-2026-59972 in `unzipper`); compare with `path.relative`:

  ```ts
  const destination = path.resolve(root, name);
  const rel = path.relative(root, destination);
  if (rel === '' || rel === '..' || rel.startsWith('..' + path.sep) || path.isAbsolute(rel)) {
    throw new BadRequestException('Ruta inválida');
  }
  ```

**Minimum patched versions** (GitHub advisories read on 02/12/2026; what `npm audit` says today wins):

| Package | Minimum | Reason |
| :--- | :--- | :--- |
| `@nestjs/core` | 11.1.18 | CVE-2026-35515, output injection |
| `@nestjs/common` | 11.0.16 (10.4.16 on line 10) | CVE-2024-29409, code execution through `Content-Type` |
| `typeorm` | 0.3.31 (1.1.0 on line 1) | SQL injection in `save` / `update` (CVE-2025-60542, up to 0.3.25) and in `orderBy` of update / soft delete with MySQL (up to 0.3.28); code injection in `migration:generate` (CVE-2026-73651) |
| `mysql2` | 3.26.5 | SQL injection through `query()` with `?` and through `escape()` when the server has `NO_BACKSLASH_ESCAPES` in `sql_mode` (not the default): the quote is escaped as `\'` and closes the literal (CVE-2026-139877, GHSA-f763-mv98-7rv9, 21/12/2026, high, up to 3.24.6; `execute()` is not affected; with that mode, also `noBackslashEscapes: true` in the connection). Fix for the auth plugin that leaks the password in plain text (up to 3.21.x); decompression bomb (up to 3.23.0); 3.26.2 to 3.26.5 (09 and 10/12/2026) add security fixes without a CVE: client charset re-read before escaping, values that go past the end of the packet and cap of `maxAllowedPacket` |
| `tedious` (comes with `mssql`, the SQL Server driver of TypeORM; `npm ls tedious`) | 20.6.0 | Only with SQL Server: a malformed `sql_variant` value leaves the process in a loop that blocks the event loop (GHSA-wwm4-gmj2-446j, 16/12/2026, high, CVSS 7.5, no CVE; `npm audit` did not flag it on 26/12/2026). Below 20.3.7, `encrypt: true` sends credentials in plain text if someone in the middle strips the encryption from PRELOGIN, even with `trustServerCertificate: false` (GHSA-wj7m-ffj3-574h, 11/10/2026, high). Also, a malicious server, or whoever can impersonate it, sends an invalid `PACKET_SIZE` in the login and leaves the process in a synchronous loop that blocks the event loop (CVE-2026-150442, GHSA-2mw9-3rwf-qwcg, 14/12/2026, high). Impersonating the server requires encryption off or `trustServerCertificate: true`: use `encrypt: true` and `trustServerCertificate: false`. `tedious` 20 requires Node 22. `mssql` 12.x requires `^19.2.2 \|\| ^20.0.0` and line 19 has no fix: `npm update tedious`, or `overrides` if it stayed on 19.x |
| `ws` (direct, or through `@nestjs/platform-ws` and `engine.io`; `npm ls ws`) | 8.23.4 (7.5.16, 6.2.9 or 5.2.10 on their lines) | WebSocket gateways: unauthenticated DoS. A peer that sends pings without reading exhausts memory with the queued pongs (CVE-2026-140009, 8.23.0); retained buffers and an uncaught `TypeError` when parsing frames (8.23.2, 09/12/2026); event loop blocked when parsing frames and decompression that continues after passing `maxPayload`, the latter with `perMessageDeflate` on (8.23.4, 18/12/2026). The December ones are high: CVE-2026-162252, 162253, 162250 and 162251 (GHSA-w7p6-25gg-jppr, GHSA-rx28-c24h-x234, GHSA-8862-65x6-997w and GHSA-25qv-j4h4-x525), published with CVE on 30 and 31/12/2026; `npm audit` flags them since then. `@nestjs/platform-ws` pins the exact version: 12.7.6 and 11.2.15 (22/12/2026) already bring 8.23.4, so upgrade the parent (12.7.4 pins 8.23.0, 12.7.5 8.23.2 and 11.2.14 8.21.2; only if it cannot be upgraded, `"overrides": { "@nestjs/platform-ws": { "ws": "8.23.4" } }`); `engine.io` 6.6.13 requires `^8.23.0`: `npm update ws` |
| `multer` (comes with `@nestjs/platform-express` and with `@nestjs/platform-node`) | 2.5.0 | Series of denial-of-service issues in file upload |
| `jsonwebtoken` / `jws` (come with `@nestjs/jwt`) | 9.0.0 / 3.2.3 or 4.0.1 | Signature verification (CVE-2022-23540, CVE-2025-65945) |
| `class-validator` | 0.14.0 | CVE-2019-18413 |
| `engine.io` (comes with `socket.io`, from `@nestjs/platform-socket.io`) | 6.6.13 | Only with Socket.IO gateways: unauthenticated DoS through memory in the polling POST and through a cut-off upgrade (CVE-2026-144306, CVE-2026-137200). It falls within the `~6.6.0` range: `npm update engine.io`, no `overrides`. If the client does not use long-polling, `@WebSocketGateway({ transports: ['websocket'] })` |
| `undici` (direct, or brought by another package; `npm ls undici`) | 6.29.2, 7.30.4 or 8.14.1 | 14 CVEs of 04/12/2026. Almost all require an interceptor (`cache`, `retry`, `redirect`, `dump`) or `ProxyAgent`; CVE-2026-141997 reaches `request()` and `fetch()`: a crafted HTTP/1.1 response kills the process. It almost always falls within the range of the parent: `npm update undici`. The global `fetch` uses the `undici` that Node embeds (`node -p process.versions.undici`): that one goes up with the Node patch, not with npm |

A transitive package is upgraded by updating the one that brings it or with `overrides` in `package.json`, and say which.
