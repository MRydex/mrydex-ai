## 10. Logging, observabilidad y tests

Logging con `ICorpLoggerHandler`, datos que nunca se loguean y tests xUnit + Moq. Leer al loguear, escribir tests o verificar una tarea.

### 10.1 Logging

- Logs de negocio con `ICorpLoggerHandler` (`LogInformation` / `LogError` con el modelo corporativo: datos, descripción, origen, destino, código, tipo de transacción, usuario, entidad). El `LoggerFilter` global ya loguea request/response: no duplicar en controllers.
- Errores: los loguea el `IExceptionHandler` vía `IExceptionHelper`. No loguear y relanzar la misma excepción en cada capa. En .NET 10 ese log es el único: el middleware no escribe el diagnóstico de una excepción que un handler resolvió (§7).
- **Nunca** loguear: tokens, `Authorization`, contraseñas, PIN, ids de sesión, connection strings, CBU/CVU/CUIT completos (enmascarar: `0000***1234`), body completo de requests con PII, contenido o nombre de documentos del usuario. Rutas con ids secretos: loguear el nombre del endpoint, no `Request.Path`.
- Correlación: propagar `traceId` (OpenTelemetry). No inventar ids propios. El que se loguea es el mismo del `ProblemDetails`: `Activity.Current?.Id ?? HttpContext.TraceIdentifier`.
- **Telemetría** (OWASP *Observability and Telemetry Pipeline Security Cheat Sheet*, 25/12/2026): lo que no va al
  log tampoco va en atributos de span, etiquetas de métrica ni `baggage`. En una API pública, `traceparent` y
  `baggage` que llegan de afuera no son de confianza: el que llama no decide el muestreo y `baggage` no se reenvía a
  terceros. Endpoints de métricas, depuración y receptores OTLP, solo en red interna o con autenticación. Etiquetas
  de métrica con valores acotados (nunca id de usuario ni email).
- Repo sin el logger corporativo: `ILogger<T>` con `[LoggerMessage]` (cumple CA1848). Verificar que producción tenga un destino persistente: solo `AddDebug` / consola en una app de escritorio o servicio es no tener logs. Categorías `Microsoft` y `System` en `Warning`: en `Information` escriben rutas y query, que pueden traer ids secretos.
- **Logging bajo carga**: el log no frena el request. Ningún destino sincrónico (archivo, base, HTTP) escribe dentro del request: un sink lento atrasa a todos los pedidos. Con `ICorpLoggerHandler`, verificar en el paquete corporativo a dónde escribe y si espera el I/O (si lo espera, es un hallazgo a reportar, no a arreglar en el repo). Con `ILogger`, el proveedor de consola encola (`MaxQueueLength` 2500) y con `QueueFullMode = Wait` (el default) **bloquea a quien loguea** cuando la cola se llena; en producción, `DropWrite` pierde logs antes que frenar requests. Los exportadores de OpenTelemetry van por lote (batch), no uno por uno (`Simple`). Sin `LogInformation` por ítem dentro de loops grandes ni body completo de requests.
- Health checks: `AddHealthChecks().AddSqlServer(...)` por base, con tag `"db"`. El endpoint de salud (`Echo`) queda fuera de auth y del `LoggerFilter`.
- Dos sondas: liveness ("el proceso vive", sin dependencias) y readiness ("puede atender": base y servicios críticos, filtrando por tag). Si una sola sonda consulta la base, el orquestador reinicia el proceso cuando la que falla es la base. Sin datos internos en la respuesta ([11](./11-security.md)).

### 10.2 Tests

- Proyecto `UnitTest`: xUnit + Moq + `Assert` nativo. Carpeta por feature, en plural (`Customers/`) para no chocar con la entidad (`CS0118`, §2). Clase `<Clase>Tests`.
- Si el proyecto de tests ya tiene su convención (fakes a mano, otro naming, otra librería de mocks), se sigue esa. No se agrega Moq solo por esta regla.
- Nombre del test: `<Metodo>_When<Condicion>_Should<Resultado>` (`Handle_WhenCodeExists_ShouldThrowSystemValidationException`).
- Estructura Arrange / Act / Assert. Mocks como campos `readonly` creados en el constructor. `It.IsAny<CancellationToken>()` en los `Setup`.
- Handler nuevo o modificado con lógica ⇒ tests de su camino feliz y sus errores. Bug corregido ⇒ test que lo reproduce.
- Casos de error: el `Assert` verifica el campo y el mensaje exactos (`ErrorMessage.X`), no solo que haya un error.
- El test verifica la intención (la regla de la spec o del pedido), no la implementación: el `Assert` mira el resultado o la excepción que el negocio espera. `Verify` sobre un mock solo cuando la llamada **es** el resultado (se envió el mail, se grabó el registro). Un test que repite el `Setup` en el `Assert` no prueba nada.
- Refactor de código sin tests que fijen su comportamiento (regla de negocio, validación, endpoint): primero tests de caracterización que fijan el
  comportamiento de hoy, rarezas incluidas (comentario `// Fijado a propósito: ...`). Si la regla
  cambia, cambia a propósito junto con su test, nunca de paso en el refactor. Comprobar que el test
  detecta: romper la regla, verlo fallar, restaurar.
- Escenarios con varios datos: un builder del caso base con nombres y métodos `Con<X>(...)`, así cada
  test muestra solo lo que cambia. Sobre un conjunto de flags, comparar el conjunto completo, no uno solo.
- No testear el mediator (salvo un smoke de resolución + DI cuando se escribe nuevo), Dapper ni getters. No mockear lo que no se posee si se puede envolver en una interfaz propia ya existente.
- Handlers `internal` ⇒ `<InternalsVisibleTo Include="<X>.UnitTest" />` en el `.csproj` de Application; el test crea el handler con `new` y sus mocks.
- Casos múltiples: `[Theory]` + `[ClassData]`, con las clases de datos en `Data/` dentro de la carpeta del feature.
- **Tests negativos** en todo lo que parsea entrada externa (validator, binder propio, importador de archivos, parser de un formato, endpoint de subida): además del camino feliz, un `[Theory]` con entradas hostiles: vacío, `null`, larguísimo, anidado muy profundo, número fuera de rango, fecha imposible, caracteres de control y Unicode raro, campo repetido, tipo equivocado, archivo truncado y cuerpo más grande que el límite. Se espera el error de validación del repo (§6, §7), nunca un 500, un timeout ni memoria sin tope.
- **Fuzzing básico**: se propone, no se agrega sin pedido, para un parser propio de un formato binario o de texto que llega de afuera. Alcanza con un test que genera entradas al azar con semilla fija y verifica que el parser termina y solo lanza las excepciones esperadas; una herramienta de fuzzing dedicada va aparte del pipeline de `UnitTest`.
- E2E (`WebApplicationFactory<Program>`) y tests contra servicios reales (base, APIs externas) dependen de entorno: no se corren en CI ni por cuenta propia, solo si el usuario lo pide; asserts con un único status esperado. Una `CustomWebApplicationFactory<Program>` reemplaza los clientes externos por mocks.
- Verificación antes de "terminado": `dotnet build` sin warnings nuevos y, desde riesgo medio, `dotnet test Tests/<X>.UnitTest` verde (§13.3). Si no se pudo correr, decirlo.

### 10.3 Pruebas de carga

- "Funciona" no es "aguanta". Antes de afirmar la capacidad de un endpoint o de cerrar una tarea de rendimiento: prueba de carga local con base real y volumen realista. Herramienta: k6 o NBomber (.NET); autocannon solo si el entorno ya tiene Node.
- Reportar RPS, latencia p95 / p99, tasa de error y el punto donde empieza a degradar. Comparar antes / después del cambio con el mismo script.
- Solo contra entornos propios (local, dev), nunca contra producción ni servicios de terceros. No va a CI (el pipeline corre solo `UnitTest`): es una verificación manual, a pedido o cuando la tarea es de rendimiento (§5.4 para el lado SQL).
