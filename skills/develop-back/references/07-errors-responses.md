## 7. Errores y respuestas

Excepciones tipadas, `IExceptionHandler` y `ProblemDetails`. Leer al manejar errores o definir respuestas.

> Forma Clean. En un repo MVC (§23.1): `CorpException` + `try/catch` con `CorpErrorResult`, §23.4 y §23.5.

- Excepciones de `Application/Exceptions`: `SystemValidationException` (400), `NotFoundException` (404), `ConflictException` (409: el recurso ya está en el estado pedido o hubo un conflicto de concurrencia: `RowVersion` que no coincide, deadlock con reintentos agotados; un duplicado es validación, 400), `LoginException` / `ClaimException` (401/403), `ExternalApiException` (502/503/504 según la falla, §9), `CommandException` / `QueryException` (500), `KeyVaultException` (500).
- Cada excepción tiene su `IExceptionHandler` en `Exceptions/Handlers/`, registrado con `AddExceptionHandler<T>()` en orden de lo específico a lo general; `UnhandledExceptionHandler` último.
- **Cada `IExceptionHandler` loguea él.** Desde .NET 10, si `TryHandleAsync` devuelve `true` el middleware ya no escribe el diagnóstico de la excepción: sin log propio, un 500 no deja rastro. Loguear dentro del handler (5xx y 401/403 con `traceId`, §11.3) antes de devolver `true`.

  ```csharp
  public async ValueTask<bool> TryHandleAsync(HttpContext context, Exception exception, CancellationToken cancellationToken)
  {
      logger.LogError(exception, "Error no controlado. traceId={TraceId}", Activity.Current?.Id ?? context.TraceIdentifier);
      // armar el ProblemDetails y escribirlo
      return true;
  }
  // Volver al comportamiento anterior, solo si hace falta:
  // app.UseExceptionHandler(new ExceptionHandlerOptions { SuppressDiagnosticsCallback = _ => false });
  ```

- Respuesta de error: `ProblemDetails` (`type` RFC 9110, `title`/`detail` desde `ExceptionMessages.resx` si el repo lo tiene (repo nuevo: `Domain/Structs/ErrorMessage.cs`), `status`, `traceId`). Mismo formato siempre: el frontend depende de él.
- Excepción nueva ⇒ clase + handler + mensaje (entrada `.resx` o `ErrorMessage.cs`, según el repo). Un `code` o campo nuevo en el error es contrato: se documenta donde el repo documenta la integración y se avisa al front (§17.8). No agregar `catch` en controllers ni filtros para mapear errores.
- Éxito: endpoint nuevo devuelve el `Response` directo (`ItemResponse`, §1.2), sin envelope `{ success, data }`. Listas paginadas: `PagedResponse<T>`. Una API que ya responde con envelope lo mantiene en sus endpoints, nuevos incluidos: cambiarlo rompe a los clientes. El front soporta las dos formas (skill de frontend §2.11).
- Error de binding (`?page=abc`, JSON mal formado): MVC responde con su propio `ValidationProblemDetails`, otro formato. Para que salga igual que una validación propia, en `Program.cs`:

  ```csharp
  builder.Services.AddControllers()
      .ConfigureApiBehaviorOptions(options => options.InvalidModelStateResponseFactory =
          _ => throw new SystemValidationException(ErrorMessage.RequestInvalid));
  ```

  El mensaje es fijo: el de MVC no se devuelve, porque ante un JSON mal formado trae el nombre completo del tipo C#.

  Si la API ya responde errores de binding con el formato de MVC y el front los consume, no se cambia sin pedido: es contrato.
- Nunca usar excepciones para flujo normal (ej. "no hay datos" en una búsqueda ⇒ lista vacía / `204`, no excepción).
