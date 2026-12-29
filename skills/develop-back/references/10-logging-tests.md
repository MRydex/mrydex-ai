## 10. Logging, observability and tests

Logging with `ICorpLoggerHandler`, data that is never logged and xUnit + Moq tests. Read when logging, writing tests or verifying a task.

### 10.1 Logging

- Business logs with `ICorpLoggerHandler` (`LogInformation` / `LogError` with the corporate model: data, description, origin, destination, code, transaction type, user, entity). The global `LoggerFilter` already logs request/response: do not duplicate in controllers.
- Errors: the `IExceptionHandler` logs them via `IExceptionHelper`. Do not log and rethrow the same exception in every layer. In .NET 10 that log is the only one: the middleware does not write the diagnostic of an exception that a handler resolved (§7).
- **Never** log: tokens, `Authorization`, passwords, PINs, session ids, connection strings, full CBU/CVU/CUIT (mask: `0000***1234`), full body of requests with PII, content or name of user documents. Routes with secret ids: log the endpoint name, not `Request.Path`.
- Correlation: propagate `traceId` (OpenTelemetry). Do not invent own ids. The one that is logged is the same as in the `ProblemDetails`: `Activity.Current?.Id ?? HttpContext.TraceIdentifier`.
- **Telemetry** (OWASP *Observability and Telemetry Pipeline Security Cheat Sheet*, 25/12/2026): what does not go to the
  log does not go in span attributes, metric labels or `baggage` either. In a public API, `traceparent` and
  `baggage` that arrive from outside are not trusted: the caller does not decide the sampling and `baggage` is not forwarded to
  third parties. Metrics endpoints, debugging endpoints and OTLP receivers only on an internal network or with authentication. Metric
  labels with bounded values (never user id nor email).
- Repo without the corporate logger: `ILogger<T>` with `[LoggerMessage]` (complies with CA1848). Verify that production has a persistent destination: only `AddDebug` / console in a desktop app or service means having no logs. `Microsoft` and `System` categories at `Warning`: at `Information` they write routes and query, which may carry secret ids.
- **Logging under load**: logging does not stall the request. No synchronous destination (file, database, HTTP) writes inside the request: a slow sink delays every request. With `ICorpLoggerHandler`, check in the corporate package where it writes and whether it waits for the I/O (if it waits, it is a finding to report, not to fix in the repo). With `ILogger`, the console provider queues (`MaxQueueLength` 2500) and with `QueueFullMode = Wait` (the default) it **blocks the caller** when the queue fills up; in production, `DropWrite` loses logs rather than stall requests. OpenTelemetry exporters go in batches (batch), not one by one (`Simple`). No `LogInformation` per item inside large loops nor full request bodies.
- Health checks: `AddHealthChecks().AddSqlServer(...)` per database, with tag `"db"`. The health endpoint (`Echo`) stays outside auth and the `LoggerFilter`.
- Two probes: liveness ("the process is alive", no dependencies) and readiness ("can serve": database and critical services, filtering by tag). If a single probe queries the database, the orchestrator restarts the process when the one failing is the database. No internal data in the response ([11](./11-security.md)).

### 10.2 Tests

- `UnitTest` project: xUnit + Moq + native `Assert`. One folder per feature, in plural (`Customers/`) so it does not clash with the entity (`CS0118`, §2). Class `<Class>Tests`.
- If the test project already has its convention (hand-written fakes, other naming, another mocking library), follow that one. Moq is not added just because of this rule.
- Test name: `<Method>_When<Condition>_Should<Result>` (`Handle_WhenCodeExists_ShouldThrowSystemValidationException`).
- Arrange / Act / Assert structure. Mocks as `readonly` fields created in the constructor. `It.IsAny<CancellationToken>()` in the `Setup`s.
- New or modified handler with logic ⇒ tests of its happy path and its errors. Fixed bug ⇒ a test that reproduces it.
- Error cases: the `Assert` verifies the exact field and message (`ErrorMessage.X`), not just that there is an error.
- The test verifies the intent (the rule of the spec or the request), not the implementation: the `Assert` looks at the result or the exception the business expects. `Verify` on a mock only when the call **is** the result (the mail was sent, the record was saved). A test that repeats the `Setup` in the `Assert` proves nothing.
- Refactor of code without tests that pin its behavior (business rule, validation, endpoint): first characterization tests that pin
  today's behavior, oddities included (comment `// Fijado a propósito: ...`). If the rule
  changes, it changes on purpose together with its test, never in passing during the refactor. Check that the test
  detects: break the rule, see it fail, restore.
- Scenarios with many data points: a builder of the base case with names and `Con<X>(...)` methods, so each
  test shows only what changes. Over a set of flags, compare the whole set, not just one.
- Do not test the mediator (except a resolution + DI smoke test when writing a new one), Dapper nor getters. Do not mock what you do not own if it can be wrapped in an existing interface of our own.
- `internal` handlers ⇒ `<InternalsVisibleTo Include="<X>.UnitTest" />` in the Application `.csproj`; the test creates the handler with `new` and its mocks.
- Multiple cases: `[Theory]` + `[ClassData]`, with the data classes in `Data/` inside the feature folder.
- **Negative tests** on everything that parses external input (validator, own binder, file importer, parser of a format, upload endpoint): besides the happy path, a `[Theory]` with hostile inputs: empty, `null`, very long, very deeply nested, number out of range, impossible date, control characters and odd Unicode, repeated field, wrong type, truncated file and body larger than the limit. The expected result is the repo's validation error (§6, §7), never a 500, a timeout nor unbounded memory.
- **Basic fuzzing**: proposed, not added unless asked, for an own parser of a binary or text format that arrives from outside. A test that generates random inputs with a fixed seed and verifies that the parser terminates and throws only the expected exceptions is enough; a dedicated fuzzing tool goes apart from the `UnitTest` pipeline.
- E2E (`WebApplicationFactory<Program>`) and tests against real services (database, external APIs) depend on the environment: they are not run in CI nor on your own initiative, only if the user asks; asserts with a single expected status. A `CustomWebApplicationFactory<Program>` replaces the external clients with mocks.
- Verification before "done": `dotnet build` without new warnings and, from medium risk, `dotnet test Tests/<X>.UnitTest` green (§13.3). If it could not be run, say so.

### 10.3 Load tests

- "It works" is not "it holds up". Before claiming the capacity of an endpoint or closing a performance task: local load test with a real database and realistic volume. Tool: k6 or NBomber (.NET); autocannon only if the environment already has Node.
- Report RPS, p95 / p99 latency, error rate and the point where it starts to degrade. Compare before / after the change with the same script.
- Only against our own environments (local, dev), never against production nor third-party services. It does not go in CI (the pipeline runs only `UnitTest`): it is a manual verification, on request or when the task is about performance (§5.4 for the SQL side).
