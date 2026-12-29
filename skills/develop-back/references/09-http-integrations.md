## 9. HTTP integrations

Typed `HttpClient`, Polly, timeouts and certificates. Read when integrating an external system.

```csharp
services.AddHttpClient<IAccountBlockClient, AccountBlockClient>(client =>
    {
        client.BaseAddress = new Uri(settings.BaseUrl);
        client.Timeout = TimeSpan.FromSeconds(settings.TimeoutSeconds);   // cap on the WHOLE operation, retries included
    })
    .AddPolicyHandler(RetryPolicy.GetRetryPolicy(settings.RetryCount))    // outer: retries
    .AddPolicyHandler(Policy.TimeoutAsync<HttpResponseMessage>(TimeSpan.FromSeconds(settings.AttemptTimeoutSeconds))); // inner: per-attempt timeout
```

```csharp
// RetryPolicy: jitter and Retry-After
public static IAsyncPolicy<HttpResponseMessage> GetRetryPolicy(int retryCount) =>
    HttpPolicyExtensions.HandleTransientHttpError()                    // 5xx, 408, HttpRequestException
        .Or<TimeoutRejectedException>()                                // per-attempt timeout
        .OrResult(r => r.StatusCode == HttpStatusCode.TooManyRequests)
        .WaitAndRetryAsync(retryCount,
            (attempt, outcome, _) => outcome.Result?.Headers.RetryAfter?.Delta is { } retryAfter
                ? TimeSpan.FromTicks(Math.Min(retryAfter.Ticks, MaxWait.Ticks))   // the server decides: respected, with a cap
                : TimeSpan.FromSeconds(Math.Pow(2, attempt) * (0.5 + Random.Shared.NextDouble() * 0.5)), // backoff with jitter
            (_, _, _, _) => Task.CompletedTask);
```

- Resilience: a repo that already uses Polly with `AddPolicyHandler` (`Microsoft.Extensions.Http.Polly`) keeps it,
  as in the example. That package is deprecated on nuget.org (it shows up in `dotnet list package --deprecated`):
  report it in one line and propose `Microsoft.Extensions.Http.Resilience`, without migrating unless asked. New repo
  with no precedent: `Microsoft.Extensions.Http.Resilience`
  (`AddStandardResilienceHandler()` or `AddResilienceHandler(...)` with Options), which applies the same rules below.
- Always a typed client (`AddHttpClient<IX, X>`). Never `new HttpClient()` nor a loose `IHttpClientFactory.CreateClient()`: an `HttpClient` created per request exhausts sockets under load and does not rotate DNS; the typed client reuses the pool's handlers. `BannedSymbols` already blocks it ([02](./02-csharp-design.md)).
- **Two different timeouts.** `HttpClient.Timeout` cuts the whole operation: it counts the waits and all the retries together (with 3 retries of 1 s, 2 s and 4 s and a `Timeout` of 3 s, it is cancelled in the middle of the backoff). The **per-attempt** cap goes in a timeout handler inside the retry (above, `AttemptTimeoutSeconds`); its `TimeoutRejectedException` must be included in what the retry handles and, if the attempts run out, it is mapped to `504`. With `AddStandardResilienceHandler()` the `HttpClient.Timeout` is **ignored** (the handler leaves it infinite): the caps are `AttemptTimeout` (10 s by default) and `TotalRequestTimeout` (30 s), and they are configured in its Options.
- Retry only for transient errors (5xx, 408, 429) and idempotent operations; never retry a POST that creates something without an idempotency key (which verb is idempotent: [03](./03-controllers.md)).
- `BaseUrl`, `Timeout`, `RetryCount` and `HandlerLifetime` come from Options validated with a range (§8). Retry with exponential backoff **with jitter** (without it, the retries of all instances land at the same time and knock the service down again) and `.SetHandlerLifetime(...)` from config. On a `429` or `503` with `Retry-After`, wait what the server asks (with a cap). `AddStandardResilienceHandler()` already brings jitter and respects `Retry-After`, but it **also retries `POST`s**: `options.Retry.DisableForUnsafeHttpMethods()` if the client sends creations without an idempotency key.
- **One single resilience handler per client.** Stacking two multiplies the retries and the timeouts do not add up. If there is a global default (`ConfigureHttpClientDefaults`) and a client needs a different one, remove the previous ones first (`RemoveAllResilienceHandlers()`) and add its own.
- Circuit breaker (defaults of the standard handler: failure ratio 10 %, minimum 100 requests, sampling 30 s, break 5 s): `AddStandardResilienceHandler()` already brings it; with classic Polly, `CircuitBreakerAsync` next to the retry. A service that is down is not retried on every request: it is cut off for a while and `ExternalApiException` is answered fast.
- Unsuccessful response ⇒ `ExternalApiException` with target system and status, without the full body if it carries sensitive data. If the call fails, the original exception goes as inner.
- Status the API returns when the downstream fails (the client resolves it, the `ExternalApiException` handler answers it), never a generic 500:

  | Failure | Status |
  | :--- | :--- |
  | No connection (`HttpRequestException` without a response) | `503` |
  | Timeout (`TaskCanceledException` without cancellation of the request) | `504` |
  | 2xx with a body that cannot be deserialized | `502` |
  | The service answered 4xx/5xx | `502`, or its status if the front needs it (e.g. `404` for a requested resource) |

  Cancellation of the client's request (`cancellationToken.IsCancellationRequested`) ⇒ rethrow, do not
  map it to 504. The endpoint that failed goes in the exception and in the log, not in the `detail` sent to the client.
- **API that only forwards to another API of our own (proxy between the front and the backend)**: do not create it. It duplicates every contract (controller, DTO and route per endpoint) and adds a network hop. If the repo already has one: async typed client with the request's `CancellationToken` (never synchronous calls), the backend's validation and business 4xx reach the front with their status and their `ProblemDetails` (in the table above that is the "its status" case, not `502`), without rebuilding the response envelope, and the proxy endpoint and the backend one change in the same PR.
- Service tokens (Basic / Bearer) per handler or per request from config/Key Vault; never hardcoded nor logged.
- **Never** `ServerCertificateCustomValidationCallback = (...) => true` in new code. Internal certificates ⇒ validate the specific thumbprint/CA.
- Process credentials (`UseDefaultCredentials`, `CredentialCache.DefaultCredentials`) only toward our own hosts. `WinHttpHandler` (package `System.Net.Http.WinHttpHandler`, Windows; only if the repo already uses it) with those credentials: package 10.0.16 or higher (11.0.1 on .NET 11; CVE-2026-133287: after a redirect it sent them to another server, and the runtime does not update the package, §11.8) and `AutomaticRedirection = false` against a host the team does not control: the redirect target is validated before following it.
- `CancellationToken` of the request all the way to `SendAsync` / `GetFromJsonAsync`.
