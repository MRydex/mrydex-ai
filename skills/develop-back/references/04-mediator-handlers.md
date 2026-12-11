## 4. Mediator y handlers

Requests, handlers y uso del mediator del equipo. Leer al crear o modificar un caso de uso.

> Forma Clean. En un repo MVC (§23.1) no hay mediator: §23.4 y §23.5.

```csharp
// Application/Dtos/ItemDtos/CreateItemRequest.cs
// EmptyResult es el del mediator del equipo: en el controller choca con Microsoft.AspNetCore.Mvc.EmptyResult (usar alias o nombre completo)
public record CreateItemRequest(string Code, string Name, IEnumerable<int> Services) : IRequest<EmptyResult>;

// Application/Services/ItemHandlers/CreateItemHandler.cs
internal class CreateItemHandler(
    IValidator<CreateItemRequest> validator,
    IUnitOfWork unitOfWork) : IRequestHandler<CreateItemRequest, EmptyResult>
{
    public async Task<EmptyResult> Handle(CreateItemRequest request, CancellationToken cancellationToken)
    {
        await Guard.AgainstInvalidSpecification(validator, request);
        // Modificar o borrar: primero que el recurso exista (404); después, reglas contra otros datos (duplicados = 400)

        await unitOfWork.BeginTransactionAsync(cancellationToken);
        try
        {
            await unitOfWork.ItemCommandRepository.CreateAsync(request.Code, request.Name, cancellationToken);
            await unitOfWork.ItemServiceCommandRepository.CreateManyAsync(request.Code, request.Services, cancellationToken);
            await unitOfWork.CommitAsync(cancellationToken);
        }
        catch
        {
            await unitOfWork.RollbackAsync(CancellationToken.None);   // sin el token del request: si se canceló, el rollback igual tiene que correr
            throw;
        }

        return new EmptyResult();
    }
}
```

- Transacción: `BeginTransactionAsync` / `CommitAsync` / `RollbackAsync` (`DbTransaction` las trae async). Si el `UnitOfWork` del repo todavía es sincrónico (`BeginTransaction` / `Commit` / `Rollback`, deuda de [12](./12-tech-debt.md)), el código nuevo usa la forma del repo y no lo reescribe sin pedido. Dentro de la transacción solo SQL: sin `HttpClient`, colas, mails ni esperas (§5.1); hacer eso antes de abrirla o después del `Commit`.
- Un handler por caso de uso. El handler orquesta: valida, llama repos/clientes, arma la respuesta. Sin SQL ni `HttpClient` directo.
- Handlers `internal`; el mediator los resuelve por reflexión con `ActivatorUtilities` (no se registran en DI). Dependencias del handler sí deben estar registradas.
- Sin resultado ⇒ `IRequest<EmptyResult>`. Listado o búsqueda vacía ⇒ devolver `null` y el controller responde `204`. Recurso puntual pedido por id o código que no existe ⇒ `NotFoundException` (404).
- Un handler **no** llama a otro handler ni a `mediator.Send`. Lógica compartida ⇒ servicio en `Services/<Feature>Handlers/` con interfaz.
- "No existe" ⇒ `throw new NotFoundException(ErrorMessage.X)`. Regla de negocio violada ⇒ `SystemValidationException`.
