## 23. Arquitectura MVC (Controller → Service → `ICorpDb`)

Segunda forma de la solución, junto a la de §1 (Clean, con Onion como variante, §1.5). Leer antes de la primera
edición en un repo MVC (§23.1) o cuando en un repo nuevo se elige MVC.

Índice: [23.1](#231-cuándo-es-mvc) Cuándo es MVC ·
[23.2](#232-estructura) Estructura ·
[23.3](#233-flujo-de-un-pedido) Flujo de un pedido ·
[23.4](#234-controller) Controller ·
[23.5](#235-service) Service ·
[23.6](#236-modelos) Modelos ·
[23.7](#237-qué-de-la-skill-aplica-en-mvc) Qué de la skill aplica en MVC ·
[23.8](#238-deuda-que-no-se-copia-en-mvc) Deuda que no se copia en MVC ·
[23.9](#239-checklist-mvc) Checklist MVC.

En un repo MVC esta referencia **reemplaza** a 01 §1 a §1.2 y §1.4, 03, 04, 05 §5.1 a §5.3, 06 y 07. El resto
de la skill rige igual (seguridad, flujo de trabajo, agente, configuración, SPs, contrato); qué aplica y qué no,
en §23.7.

**Todos los nombres de la librería son placeholder**: `Corp.Core` y `Corp.Shared` (las librerías de la empresa),
`CorpController`, `CorpService`, `RunAsUserAsync`, `CorpResponse<T>`, `CorpException`, `CorpErrorResult`,
`CorpExceptionHandler`, `ICorpDb` con sus métodos y `CorpParameter`. Nombran un rol, no un tipo real. Antes de
escribir, se leen del controller y del service vecinos los nombres y las firmas reales de cada rol, y se usan esos.
Sin vecino (repo nuevo, primer controller): se preguntan al usuario, o se leen de otra API del mismo sistema si
está a mano; nunca se escribe un `Corp*` literal.

**Los nombres de estructura también son placeholder**: el proyecto de datos `<Datos>`, las carpetas
`<EntradaComun>/` y `<SalidaComun>/`, el método de registro `AddAppServices` y su archivo `<Registro>.cs`, la base `EntityBase`, los
modelos de paginado `PageIn` / `PageOut` con `page` / `pageSize`, y los parámetros de salida del SP `resultCode` /
`resultMessage`. Cada repo tiene los suyos: se leen del vecino y se usan esos, sin renombrar nada. Vale igual para
los que van sin ángulos (`AddAppServices`, `EntityBase`, `PageIn`, `pageSize`, `resultCode`): ninguno se escribe literal. `Interfaces/`,
`Service/`, `Models/` y `Base/` son los nombres habituales de esas carpetas; si el repo las llama distinto, valen
las suyas. `<Solucion>`, `<Api>`, `<Feature>` y `<Recurso>` son huecos que se completan con el nombre del caso.

### 23.1 Cuándo es MVC

Un repo es MVC si tiene al menos dos de estos signos:

- Un proyecto de datos aparte del host (acá `<Datos>`) con carpetas de interfaces, de services y de modelos, sin
  `Application` ni `Domain`.
- Controllers que heredan de una clase base de la librería de la empresa (acá `CorpController`), no de
  `ControllerBase` directo, y llaman a un `I<Feature>Service`, sin mediator.
- Services que reciben la interfaz de acceso a datos de esa librería (acá `ICorpDb`) y ejecutan stored procedures.
- Registro de los services en un método de extensión propio del host (acá `AddAppServices`).

El signo de los controllers cuenta si más de la mitad hereda `CorpController`: uno existente que hereda
`Controller` directo no cambia la forma del repo ni se migra sin pedido; el código nuevo hereda `CorpController`.
Un repo con proyecto `Application` o con mediator es de la forma de §1 aunque tenga dos de estos signos. Si aun así
no queda claro cuál es, se pregunta (§13.6).

| Situación | Forma |
| :--- | :--- |
| Repo existente con esos signos | MVC (esta referencia) |
| Repo existente con `Application` / `Domain` / mediator | La de §1, u Onion (§1.5) |
| Repo nuevo | Preguntar antes de crear nada (§13.6), con la recomendada según la tabla de abajo |
| Repo nuevo sin usuario que responda | La de §1, listada como supuesto en el reporte |

Qué recomendar en un repo nuevo:

| Tipo de uso | Recomendada |
| :--- | :--- |
| API de un sistema que ya es MVC: comparte sus librerías, la base y sus SPs, y la autenticación de las APIs vecinas | MVC |
| API independiente, reglas en C#, integraciones, más de un host | La de §1 (u Onion, §1.5) |

- No se mezclan formas en un repo ni se migra de una a otra sin pedido explícito. Un módulo nuevo en un repo MVC es MVC.
- Hosts que solo reenvían (un BFF que llama a la API con un proxy HTTP, un gateway YARP) quedan fuera de esta
  referencia: se tocan solo si el pedido los nombra, siguiendo su archivo vecino.

### 23.2 Estructura

```text
<Solucion>/
├── <Api>/                            # Host ASP.NET Core
│   ├── Controllers/                  # un controller por recurso, hereda CorpController
│   ├── <Registro>.cs                 # AddAppServices: método de extensión que registra los services
│   ├── Options/                      # clases de config del host
│   ├── appsettings.{Config}.json
│   └── Program.cs
└── <Datos>/                          # services y modelos
    ├── Interfaces/                   # I<Feature>Service
    ├── Service/                      # <Feature>Service : I<Feature>Service
    └── Models/
        ├── Base/                     # bases compartidas (EntityBase, ...)
        ├── <EntradaComun>/           # entrada compartida entre features: filtros de búsqueda
        ├── <SalidaComun>/            # salida compartida entre features (el resultado genérico de una escritura)
        └── <Feature>/                # modelos del feature (también los de alta y edición), en carpeta cuando son varios
```

Los modelos de paginado (`PageIn`, `PageOut`) se usan desde donde el repo ya los tiene (la raíz de
`Models/` o una de estas carpetas): no se mueven ni se duplican.

| Qué | Dónde |
| :--- | :--- |
| Endpoint | `<Api>/Controllers/<Recurso>Controller.cs` |
| Interfaz del service | `<Datos>/Interfaces/I<Feature>Service.cs` |
| Service | `<Datos>/Service/<Feature>Service.cs`, registrado `AddScoped` en el método de registro del repo (acá `AddAppServices`) |
| `ICorpDb` | Ya registrado en `Program.cs`: no se cambia su lifetime ni se registra otro |
| Modelo de entrada o salida | `<Datos>/Models/` (o su subcarpeta), donde está el del vecino |
| Script del SP | Donde el repo versiona SPs (§18.4); si no los versiona, avisar en una línea |

Dependencias: `<Api>` → `<Datos>`; `<Datos>` → `Corp.Core`, `Corp.Shared`. `<Datos>` no referencia al
host ni a ASP.NET Core MVC (`HttpContext`, `IActionResult`). No se crean proyectos nuevos sin pedido.

**Naming: el del repo.** Se copia el del archivo vecino: nombres del dominio en español, propiedades en
camelCase iguales a las columnas del SP y al JSON del front, rutas `get<Cosa>/<param>/{param}`, sufijo `Async`
solo si el service ya lo usa. No se renombra lo existente. Código nuevo: una clase por archivo y los límites de
§1.3 (controller 150 líneas, clase 300, método 40); un archivo existente que ya los pasa recibe igual el método
del mismo recurso y se reporta en una línea.

### 23.3 Flujo de un pedido

`Controller` → `RunAsUserAsync(service.Metodo, args)` → `Service` → `ICorpDb` → SP.
El SP valida y devuelve `resultCode` / `resultMessage`; el service lanza `CorpException`; el `catch` del action la
convierte en respuesta con `CorpErrorResult`. El controller envuelve el éxito en `CorpResponse<T>`.

### 23.4 Controller

```csharp
// Auth: los mismos atributos que el controller vecino; el ejemplo no los muestra
[Route("api/items")]
public class ItemsController : CorpController
{
    private readonly IItemsService itemsService;

    public ItemsController(IItemsService itemsService)
    {
        this.itemsService = itemsService;
    }

    [HttpGet, Route("getItemsByArea/idArea/{idArea}")]
    public async Task<IActionResult> GetItemsByArea(int idArea)
    {
        try
        {
            List<Item> res = await RunAsUserAsync<int, List<Item>>(itemsService.GetItemsByArea, idArea);
            return Ok(new CorpResponse<List<Item>>(HttpStatusCode.OK, "Ok", res));
        }
        catch (Exception e)
        {
            return this.CorpErrorResult(e.InnerException ?? e);
        }
    }

    [HttpPost, Route("addItem")]
    public async Task<IActionResult> AddItem([FromBody] ItemAlta data)
    {
        try
        {
            string res = await RunAsUserAsync<ItemAlta, string>(itemsService.AddItem, data);
            return Ok(new CorpResponse<string>(HttpStatusCode.OK, "Ok", res));
        }
        catch (Exception e)
        {
            return this.CorpErrorResult(e.InnerException ?? e);
        }
    }
}
```

- El action llama al service por `RunAsUserAsync`, como los vecinos: corre con la identidad
  del usuario. Llamarlo directo cambia la identidad con la que se ejecuta el SP y sus permisos. Tiene una
  sobrecarga por cantidad de argumentos, con el tipo del resultado al final: `<TRes>(service.Metodo)`,
  `<T1, TRes>(service.Metodo, a1)`, `<T1, T2, TRes>(service.Metodo, a1, a2)`. Se usa la que coincide con la firma
  del método del service; un método nuevo con más de dos argumentos los recibe en un modelo de entrada.
- Éxito: `Ok(new CorpResponse<T>(HttpStatusCode.OK, "Ok", res))`. Listado vacío: igual, con la lista vacía.
- **Todo action con `try/catch`**: el cuerpo en el `try`; un solo `catch (Exception e)` que devuelve
  `this.CorpErrorResult(e.InnerException ?? e)`. `RunAsUserAsync` envuelve la excepción
  del service: sin desenvolver `InnerException`, la `CorpException(412, ...)` llega como otro error y el front
  recibe otro status y otro cuerpo. Es la forma del repo; no se reemplaza por `CorpExceptionHandler` sin pedido.
- El `catch` no hace nada más: sin lógica, sin logs propios (los hace `CorpErrorResult` o el logger del
  repo), sin otro status armado a mano, sin `catch` vacío.
- Sin lógica, sin validación y sin parseos: parámetros de ruta tipados (`int idItem`), nunca `string` + `TryParse`.
- Sin `CancellationToken`: `ICorpDb` no lo recibe.
- Auth: la de los vecinos. Un endpoint nuevo queda al menos tan protegido como ellos; nunca `[AllowAnonymous]` en
  código nuevo (§11.1).

### 23.5 Service

```csharp
public class ItemsService : IItemsService
{
    protected ICorpDb db;

    public ItemsService(ICorpDb db)
    {
        this.db = db;
    }

    public async Task<List<Item>> GetItemsByArea(int idArea) =>
        await this.db.QueryListAsync<Item>(
            "dbo.GetItemsByArea",
            [new CorpParameter(nameof(idArea), ParameterDirection.Input, idArea)]);

    public async Task<string> AddItem(ItemAlta data)
    {
        string resultMessage;
        await db.BeginTransactionAsync();   // fuera del try: si falla, no hay nada que deshacer
        try
        {
            List<CorpParameter> parameters = [];
            CorpParameter.AddInput(ref parameters, new Dictionary<string, object>()
            {
                { nameof(data.idArea), data.idArea },
                { nameof(data.motivo), data.motivo ?? (object)DBNull.Value }
            });
            CorpParameter.AddOutput(ref parameters, new Dictionary<string, object>()
            {
                { "resultCode", 0 },
                { "resultMessage", "" }
            });
            await this.db.ExecuteAsync("dbo.AddItem", parameters);
            var resultCode = await this.db.GetOutputAsync<int>("resultCode");
            resultMessage = await this.db.GetOutputAsync<string>("resultMessage");
            if (resultCode != 0)
            {
                throw new CorpException(412, resultMessage);
            }
            await db.CommitTransactionAsync();
        }
        catch
        {
            await this.db.RollbackTransactionAsync();
            throw;
        }
        // efectos fuera de la base (mail, notificaciones): acá, después del try
        return resultMessage;
    }
}
```

- Interfaz en `Interfaces/`, implementación en `Service/`, `AddScoped` en el método de registro del repo.
- El ejemplo usa `using System.Data;` (`ParameterDirection`) y `[]` de C# 12; si el vecino escribe
  `new List<CorpParameter>()`, se sigue su forma.
- Recibe `ICorpDb` por constructor. Si los services del repo heredan de una clase base de la librería que ya
  lo guarda (`CorpService`, con `base(db)`), el service nuevo hace lo mismo que su vecino y no
  declara otro campo. Si la operación ya existe en un service de la librería compartida (`Corp.Shared`), se
  usa esa y no se duplica la llamada al SP: el service de la librería se inyecta por constructor, no se crea con
  `new`. A la librería se le pasa el `ICorpDb` inyectado; el cast a la clase concreta solo si su firma lo exige.
- Toda llamada asíncrona con `await`, también las de la librería: sin él, el error no llega al `catch` y el
  commit corre antes de que la operación termine.
- **Lectura**: `QueryListAsync<T>` con `CorpParameter` por parámetro, en una expresión si no hay más lógica.
- **Escritura**: transacción del `ICorpDb` como el vecino (`BeginTransactionAsync` → SP → `CommitTransactionAsync`).
  La transacción se abre antes del `try`: un rollback sin transacción abierta tapa el error original. Todo error
  posterior hace `RollbackTransactionAsync` y se relanza tal cual (`catch { ...; throw; }`). Si el rollback mismo
  falla (conexión caída), sube ese error en lugar del original: es la forma del repo y no se envuelve en otro `try`.
- **Errores de negocio**: el SP devuelve `resultCode` / `resultMessage` de salida; `resultCode != 0` →
  `CorpException(412, resultMessage)`. El primer argumento es el status HTTP: va `412`, nunca el `resultCode` del SP.
  `resultMessage` es un mensaje escrito en el SP para el usuario. Nunca el mensaje de una `SqlException` ni de otra
  excepción al cliente.
- **Validación**: en el SP, como el repo. Lo que el SP no puede validar (formato de un texto, un rango que no
  llega a la base) va al principio del service con `CorpException(412, "<mensaje>")`. Nunca en el controller.
- Efectos fuera de la base (mail, notificaciones, otra API) **después** del commit y fuera del `try` de la
  transacción: adentro, un fallo cae al `catch`, que hace rollback sin transacción abierta y devuelve error con el
  dato ya guardado. Si fallan no deshacen la operación, se loguean con el logger del repo.
- SQL: solo SPs con `CorpParameter`; nunca SQL armado con input (regla 3, §11). SQL dinámico dentro del SP: §18.6.
  T-SQL del SP: §18.5.
- Listados paginados (acá `PageIn`: `page`, `pageSize`): el SP ordena por una clave única al final (sin orden
  estable las páginas repiten o saltean filas) y el tamaño de página tiene un tope en el service o en el SP (sin tope, un
  pedido trae la tabla entera).
- Un service que ya pasa 300 líneas recibe igual el método de su feature y se reporta en una línea; un feature
  nuevo va en un service nuevo.

### 23.6 Modelos

- Clases con `{ get; set; }` y el naming del repo (§23.2), como el modelo vecino. Sin `record` ni primary
  constructors si el repo no los usa.
- Entrada: solo los campos que el SP recibe. Los permisos no se deciden con un id que viene del body: los
  resuelve el SP con la identidad impersonada o el código vecino (§11, BOLA).
- Salida: el modelo del feature (columnas = propiedades), envuelto en `CorpResponse<T>` por el controller.
- Mismo nombre del modelo en C# y en TypeScript cuando el front lo tipa (skill de frontend §2.11).

### 23.7 Qué de la skill aplica en MVC

| Regla o referencia | En MVC |
| :--- | :--- |
| Regla 1, controllers delgados | Sí, con `RunAsUserAsync` en vez de mediator y el `try/catch` del repo (§23.4) |
| Regla 2, `CancellationToken` | No: `ICorpDb` no lo recibe |
| Regla 3, SQL parametrizado | Sí |
| Regla 4, FluentValidation + `Guard` | No: validación en el SP y en el service (§23.5) |
| Regla 5, excepciones tipadas + `ProblemDetails` | `CorpException` + `try/catch` con `CorpErrorResult` (§23.4), sin `ex.Message` de una excepción interna ni stack trace al cliente |
| Regla 6, `IUnitOfWork` | Transacción del `ICorpDb` (§23.5) |
| Regla 7, secretos | Sí |
| Regla 8, tamaños y capas | Tamaños sí en código nuevo; capas, las de §23.2 |
| Regla 9, listados | Orden estable y tope de página, sí; vacío ⇒ `200` con lista vacía, como el repo |
| 02 C# | `async` de punta a punta, nunca `.Result` / `.Wait()`; records y primary constructors, solo si el repo los usa |
| 08 Configuración y DI | Sí, con el registro de §23.2 |
| 09, 10 | Sí; logger del repo. Tests: si el repo tiene proyecto de tests; si no, no se crea sin pedido |
| 11 Seguridad, 13 Flujo, 14 Agente | Sí, completas |
| 17 Contrato OpenAPI | Sí, si la API expone OpenAPI. Los errores se declaran con el cuerpo que devuelve `CorpErrorResult`, no con `ProblemDetails` |
| 18 Stored procedures | §18.4 a §18.6 y §18.10 sí; §18.7 a §18.9, en lo que no nombre Dapper, `IUnitOfWork` ni ADO.NET; §18.1 a §18.3 no (se usa `ICorpDb`) |
| 12 Deuda | Sí, más §23.8 |
| checklists | Controller, Handler y Datos se reemplazan por §23.9. De "Estructura y C#" no aplican los ítems de capas, de forma (§1 u Onion) ni de contrato `Request` / `Response` (§1.2, §1.4, §1.5): rigen las capas y el naming de §23.2. Primary constructors, `record` y sufijo `Async`, solo si el repo ya los usa (§23.2, §23.6). Los demás ítems de ese bloque valen igual. En cualquier otro bloque, un ítem que nombra algo que esta referencia reemplaza (mediator o handler, FluentValidation, `ProblemDetails` o `IExceptionHandler`, `IUnitOfWork`, Dapper, `CancellationToken`) se lee con su equivalente de esta tabla; ante la duda manda esta tabla |

### 23.8 Deuda que no se copia en MVC

Si aparece en el código vecino, no se copia en código nuevo ni se arregla fuera de alcance; se reporta en una línea
(igual que §12).

- Validación o parseo en el controller (parámetro `string` convertido a mano).
- `catch` que castea la excepción a un tipo concreto para sacar un código: si es de otro tipo, el cast falla y tapa
  el error real.
- Service que atrapa todo y devuelve un objeto de error: el fallo sale con status de éxito.
- Mensaje de una excepción interna en la respuesta (`throw new CorpException(500, e.Message)`).
- `resultCode` del SP usado como status HTTP de la `CorpException`.
- `BeginTransactionAsync` dentro del `try`; `catch (Exception) { throw; }` que no hace nada.
- `.Result` sobre una llamada asíncrona; llamada asíncrona sin `await`.
- `new` de un service de la librería en vez de inyectarlo.
- Primer elemento de una lista (`[0]`) sin comprobar que haya uno.
- Controller que hereda `Controller` directo, o con `[AllowAnonymous]`.
- Varias clases por archivo; modelos duplicados entre proyectos.
- Código comentado.
- Log de la URL con su query string (regla de §16.6: vale para cualquier endpoint, no solo para hubs).

### 23.9 Checklist MVC

- [ ] Controller: hereda `CorpController`, action con `RunAsUserAsync` y `CorpResponse<T>` dentro
  del `try`, `catch` con `CorpErrorResult(e.InnerException ?? e)` y nada más, sin lógica ni parseos.
- [ ] Endpoint al menos tan protegido como sus vecinos; sin `[AllowAnonymous]`.
- [ ] Service con interfaz, registrado en el método de registro del repo; reusa la librería compartida si ya tiene la operación.
- [ ] Solo SPs con `CorpParameter`; `resultCode != 0` → `CorpException(412, resultMessage)`, con `412` y no el `resultCode`
  del SP como status; rollback y `throw` en todo error.
- [ ] Toda llamada asíncrona con `await`; service de la librería inyectado, no creado con `new`.
- [ ] Ningún `catch` que trague el error o lo devuelva como éxito; ningún `ex.Message` al cliente.
- [ ] Mail, notificaciones y llamadas externas después del commit.
- [ ] Listado: orden estable en el SP y tope del tamaño de página.
- [ ] Script del SP versionado donde el repo los versiona (§18.4).
- [ ] Código nuevo dentro de los tamaños de §1.3; una clase por archivo.
