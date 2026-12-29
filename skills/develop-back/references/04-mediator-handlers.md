## 4. Mediator and handlers

Requests, handlers and use of the team mediator. Read when creating or changing a use case.

> Clean form. In an MVC repo (§23.1) there is no mediator: §23.4 and §23.5.

```csharp
// Application/Dtos/ItemDtos/CreateItemRequest.cs
// EmptyResult is the team mediator's: in the controller it clashes with Microsoft.AspNetCore.Mvc.EmptyResult (use an alias or the full name)
public record CreateItemRequest(string Code, string Name, IEnumerable<int> Services) : IRequest<EmptyResult>;

// Application/Services/ItemHandlers/CreateItemHandler.cs
internal class CreateItemHandler(
    IValidator<CreateItemRequest> validator,
    IUnitOfWork unitOfWork) : IRequestHandler<CreateItemRequest, EmptyResult>
{
    public async Task<EmptyResult> Handle(CreateItemRequest request, CancellationToken cancellationToken)
    {
        await Guard.AgainstInvalidSpecification(validator, request);
        // Modify or delete: first the resource must exist (404); then rules against other data (duplicates = 400)

        await unitOfWork.BeginTransactionAsync(cancellationToken);
        try
        {
            await unitOfWork.ItemCommandRepository.CreateAsync(request.Code, request.Name, cancellationToken);
            await unitOfWork.ItemServiceCommandRepository.CreateManyAsync(request.Code, request.Services, cancellationToken);
            await unitOfWork.CommitAsync(cancellationToken);
        }
        catch
        {
            await unitOfWork.RollbackAsync(CancellationToken.None);   // without the request token: if it was canceled, the rollback still has to run
            throw;
        }

        return new EmptyResult();
    }
}
```

- Transaction: `BeginTransactionAsync` / `CommitAsync` / `RollbackAsync` (`DbTransaction` provides them async). If the
  repo's `UnitOfWork` is still synchronous (`BeginTransaction` / `Commit` / `Rollback`, debt in [12](./12-tech-debt.md)),
  new code uses the repo's form and does not rewrite it without a request. Inside the transaction only SQL: no
  `HttpClient`, queues, mails or waits (§5.1); do that before opening it or after the `Commit`.
- One handler per use case. The handler orchestrates: validates, calls repos/clients, builds the response. No SQL or direct `HttpClient`.
- Handlers are `internal`; the mediator resolves them by reflection with `ActivatorUtilities` (they are not registered in DI). The handler's dependencies must be registered.
- No result ⇒ `IRequest<EmptyResult>`. Empty list or search ⇒ return `null` and the controller answers `204`. A specific resource requested by id or code that does not exist ⇒ `NotFoundException` (404).
- A handler does **not** call another handler or `mediator.Send`. Shared logic ⇒ a service in `Services/<Feature>Handlers/` with an interface.
- "Does not exist" ⇒ `throw new NotFoundException(ErrorMessage.X)`. Business rule violated ⇒ `SystemValidationException`.
