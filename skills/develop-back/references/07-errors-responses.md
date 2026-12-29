## 7. Errors and responses

Typed exceptions, `IExceptionHandler` and `ProblemDetails`. Read when handling errors or defining responses.

> Clean form. In an MVC repo (§23.1): `CorpException` + `try/catch` with `CorpErrorResult`, §23.4 and §23.5.

- Exceptions of `Application/Exceptions`: `SystemValidationException` (400), `NotFoundException` (404), `ConflictException` (409: the resource is already in the requested state or there was a concurrency conflict: `RowVersion` mismatch, deadlock with retries exhausted; a duplicate is validation, 400), `LoginException` / `ClaimException` (401/403), `ExternalApiException` (502/503/504 depending on the failure, §9), `CommandException` / `QueryException` (500), `KeyVaultException` (500).
- Each exception has its own `IExceptionHandler` in `Exceptions/Handlers/`, registered with `AddExceptionHandler<T>()` in order from the specific to the general; `UnhandledExceptionHandler` last.
- **Each `IExceptionHandler` logs by itself.** Since .NET 10, if `TryHandleAsync` returns `true` the middleware no longer writes the exception diagnostic: without its own log, a 500 leaves no trace. Log inside the handler (5xx and 401/403 with `traceId`, §11.3) before returning `true`.

  ```csharp
  public async ValueTask<bool> TryHandleAsync(HttpContext context, Exception exception, CancellationToken cancellationToken)
  {
      logger.LogError(exception, "Error no controlado. traceId={TraceId}", Activity.Current?.Id ?? context.TraceIdentifier);
      // build the ProblemDetails and write it
      return true;
  }
  // Back to the previous behavior, only if needed:
  // app.UseExceptionHandler(new ExceptionHandlerOptions { SuppressDiagnosticsCallback = _ => false });
  ```

- Error response: `ProblemDetails` (`type` RFC 9110, `title`/`detail` from `ExceptionMessages.resx` if the repo has it (new repo: `Domain/Structs/ErrorMessage.cs`), `status`, `traceId`). Always the same format: the frontend depends on it.
- New exception ⇒ class + handler + message (`.resx` entry or `ErrorMessage.cs`, depending on the repo). A new `code` or field in the error is a contract: document it where the repo documents the integration and notify the front (§17.8). Do not add `catch` in controllers or filters to map errors.
- Success: a new endpoint returns the `Response` directly (`ItemResponse`, §1.2), with no `{ success, data }` envelope. Paged lists: `PagedResponse<T>`. An API that already responds with an envelope keeps it in its endpoints, new ones included: changing it breaks the clients. The front supports both forms (frontend skill §2.11).
- Binding error (`?page=abc`, malformed JSON): MVC responds with its own `ValidationProblemDetails`, a different format. To make it come out the same as a validation of its own, in `Program.cs`:

  ```csharp
  builder.Services.AddControllers()
      .ConfigureApiBehaviorOptions(options => options.InvalidModelStateResponseFactory =
          _ => throw new SystemValidationException(ErrorMessage.RequestInvalid));
  ```

  The message is fixed: the MVC one is not returned, because with a malformed JSON it carries the full name of the C# type.

  If the API already responds binding errors in the MVC format and the front consumes them, do not change it without a request: it is a contract.
- Never use exceptions for normal flow (e.g. "no data" in a search ⇒ empty list / `204`, not an exception).
