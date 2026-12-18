---
name: develop-back
description: >
  Convenciones del equipo para APIs backend .NET 10 (ASP.NET Core, Clean Architecture o MVC, mediator propio, FluentValidation, ProblemDetails, Dapper / EF Core, Key Vault, seguridad OWASP, xUnit + Moq, Azure DevOps con SonarCloud) y forma de trabajar del agente (caveman, graphify, subagentes). Usar siempre, antes de la primera herramienta, en cualquier repo con *.sln, *.csproj o Program.cs, para cualquier pedido: preguntas, explicaciones, revisión, depuración, refactor o cambios, aunque no mencione .NET. Incluye pedidos sobre endpoints, controllers, handlers, validación o errores; acceso a datos (SQL, stored procedures, transacciones, cache); contrato con el front (Request / Response, mapeo, paginado); configuración (appsettings, Options, secretos); integraciones (HttpClient, Polly); logging, tests o pipelines; seguridad de la API ("auditá la seguridad", "¿es seguro?"); y auditorías ("auditá", "optimizá", "limpiá"): calidad, eficiencia, código duplicado y sin uso. También NestJS (nest-cli.json). No en juegos.
metadata:
  version: 4.2.4
  triggers:
    files:
      - "**/*.sln"
      - "**/*.csproj"
      - "**/Program.cs"
      - "**/*.cs"
      - "**/appsettings*.json"
      - "**/*.sql"
      - "azure-pipelines*.yml"
      - "**/nest-cli.json"
    keywords:
      - dotnet
      - c#
      - asp.net core
      - endpoint
      - controller
      - mvc
      - handler
      - mediator
      - dapper
      - ef core
      - sql
      - stored procedure
      - transacción
      - validación
      - fluentvalidation
      - nestjs
      - typeorm
      - signalr
      - websocket
      - hub
      - problemdetails
      - appsettings
      - key vault
      - httpclient
      - polly
      - cache
      - request
      - response
      - mapeo
      - logging
      - xunit
      - pipeline
      - sonarcloud
      - seguridad
      - auditá
      - código sin usar
      - código duplicado
---

# Desarrollo Backend — Buenas Prácticas del Equipo (.NET 10)

Convenciones **obligatorias** para APIs ASP.NET Core (.NET 10) y reglas de cómo trabaja el agente. Orden: reglas, modo de operación. Stack en §0; detalle en `references/`.

> **Repo NestJS** (`nest-cli.json` o `@nestjs/core` en `package.json`): es backend y lo rige [22-nestjs.md](./references/22-nestjs.md); leerla antes que el resto de este archivo. De acá aplican "Alcance de la skill", "Simplicidad", "Modo de operación" y "Antes de entregar", leyendo `dotnet build` / `dotnet test` como los scripts `build`, `lint` y `test` de `package.json`, xUnit + Moq como el runner del repo (§22.11), `dotnet list package` como `npm audit`, y el checklist como su bloque NestJS. **No aplican** la regla maestra, las 9 reglas de abajo (su traducción está en §22.0), §0 ni las referencias 01 a 10 y 15 a 20. Siguen aplicando flujo (§13, §14), PR (§21) y seguridad: de §11 solo el método (§11.1, §11.6), porque sus ejemplos son de C#; los controles, barridos y versiones mínimas de Nest están en §22.15. La tabla de §22.0 dice qué secciones de la 22 leer según el pedido. `develop-front` no se carga por tener TypeScript.

> **Regla maestra**: si .NET 10 tiene una forma moderna y segura (primary constructors, records, `IExceptionHandler`, `ProblemDetails`, Options con `ValidateOnStart`, typed `HttpClient`, `CancellationToken`, `CommandDefinition` de Dapper), **siempre usarla**. La forma legacy solo por interoperabilidad con código existente, justificada en el PR.

> **Alcance de la skill**:
>
> - Las referencias son **convenciones con ejemplos**, no el código del proyecto. Nunca describir la app con los ejemplos: responder solo con lo que existe en el repo (`archivo:línea`); si no está, decirlo.
> - Las reglas aplican al código que se escribe o modifica. Nombres y APIs de paquetes externos (NuGet públicos, `Corp.*` del feed privado) no se juzgan ni se renombran.
> - `Corp` es un **placeholder** del prefijo de la empresa (`Corp.*`, `ICorpLoggerHandler`, `ICorpAuthHttpService`), igual que `MainDb`. En el repo, usar los nombres reales. En MVC también son placeholder `CorpController`, `RunAsUserAsync`, `CorpException`, `ICorpDb` y el resto de los tipos de §23: los reales se leen del archivo vecino.
> - La skill no es motivo para negarse. Hacer lo pedido con las convenciones; si hay un enfoque mejor, proponerlo en una línea y el usuario decide. Única excepción: seguridad (§11).
> - Deuda técnica conocida (§12) **no se repite** en código nuevo ni se arregla fuera de alcance: se reporta en una línea.
> - **El repo manda sobre la forma.** Si el repo ya resuelve algo de otra manera (Minimal APIs, sin mediator, sin FluentValidation, sin `IExceptionHandler` propio, fakes en vez de Moq, otro naming de tests, otro esquema de auth, otra carpeta de docs), se sigue su patrón y no se introduce el de la skill. Ni el código ni sus comentarios citan la skill (`§6`, "según la skill"): el motivo se escribe con palabras propias. Las reglas de abajo son la forma por defecto en repos nuevos o que ya la usan. La seguridad no baja nunca: un endpoint nuevo queda al menos tan protegido como sus vecinos. En una auditoría, una convención de la skill que el repo no usa se reporta como mejora (BAJO), no como bug.
> - **Pedido de solo lectura** (pregunta, explicación, revisión o auditoría "solo reportá"): no editar, no instalar, no escribir archivos. Buscar como en la regla 6 (`grep` / Glob; `graphify query` solo sin nombre conocido); lo que falte en `.gitignore`, herramientas o skills se reporta en una línea; `dotnet list package` con `--no-restore`, solo en una revisión o auditoría (si falla por falta de restore: versiones de los `.csproj` y avisar; en una pregunta o explicación `dotnet list package` no corre, ni se cargan skills externas de §14.9 salvo `security-audit` en modo guía (y `security-and-hardening` para el STRIDE) si la pregunta es de seguridad); lo que pediría tocar `.editorconfig` se revisa a mano.
> - **Repo con front y back** (también se activa `develop-front`): cada skill rige sus archivos (esta, `.cs`, `.sql`, `appsettings`, pipelines); lo de "una vez por sesión" corre una sola vez.

> **Simplicidad**: la solución más simple que resuelve lo pedido. Sin abstracciones, capas, genéricos, interfaces de un solo uso (salvo repositorios y clientes externos, que llevan interfaz por convención), patrones ni paquetes "por si acaso": se abstrae recién al segundo uso. Nada de Repository genérico, AutoMapper, MediatR, `Result<T>` ni buses nuevos si el repo no los usa (§13.7.1). En un repo nuevo: la forma elegida en §23.1 sí se crea (Clean, la forma por defecto: los 4 proyectos de §1 y el mediator mínimo de §4, Onion solo si el tipo de uso lo pide, §1.5; MVC: los 2 proyectos de §23.2); se borra lo de la plantilla de `dotnet new` (WeatherForecast, `UnitTest1`, comentarios de ejemplo); sin campos ni servicios que el pedido no nombra (fechas de auditoría, `TimeProvider`); comentarios en el idioma de los mensajes.

---

## Forma de la arquitectura: Clean o MVC (leer siempre)

Antes de la primera edición, ver qué forma tiene el repo (§23.1):

- **Clean** (por defecto, con Onion como variante, §1.5): `Api` → `Application` (mediator, handlers) → `Domain`, `Infrastructure`. Rigen las reglas de abajo y 01 a 07.
- **MVC**: `<Api>` (controllers sobre `CorpController`) → `<Datos>` (el proyecto de datos, con el nombre que tenga en el repo: `Interfaces/`, `Service/`, `Models/`) → `ICorpDb` → stored procedures. Rige [23](./references/23-arquitectura-mvc.md), que reemplaza a 01 §1 a §1.2 y §1.4, 03, 04, 05 §5.1 a §5.3, 06 y 07. De las reglas de abajo valen 1 (vía `RunAsUserAsync`, con el `try/catch` del repo en cada action), 3, 7, los tamaños de 8 y el orden estable de 9; 5 y 6 valen adaptadas (`CorpException` sin `ex.Message` al cliente, transacción del `ICorpDb`); el detalle, en §23.7.
- **Repo nuevo**: preguntar cuál, con la recomendada de §23.1; sin usuario que responda, Clean. No se mezclan formas ni se migra sin pedido.

---

## Las reglas que más se violan (leer siempre)

Forma Clean. En MVC, ver el bloque de arriba.

1. **Controllers delgados.** Action = recibir el request, `await mediator.Send(request, cancellationToken)`, mapear a `ActionResult`. Nunca lógica de negocio, SQL, `try/catch` ni validación en el controller: no se testea con el handler y duplica reglas. [03](./references/03-controllers.md).
2. **`CancellationToken` de punta a punta.** Todo action lo recibe y lo pasa a `mediator.Send`, handler, repositorio (`CommandDefinition(..., cancellationToken: ...)`) y `HttpClient`. Nunca `CancellationToken.None` salvo en background sin request. [03](./references/03-controllers.md), [05](./references/05-data-access-dapper.md).
3. **Nunca SQL concatenado con input.** Siempre parámetros (`@param` + objeto anónimo / `DynamicParameters`, o `FromSql` interpolado en EF) o `Dapper.SqlBuilder` / `Where` compuesto para filtros dinámicos. `ORDER BY` / columnas dinámicas solo desde whitelist. [05](./references/05-data-access-dapper.md), [11](./references/11-security.md).
4. **Validar antes de tocar datos.** Todo request de escritura tiene `AbstractValidator<TRequest>` en `Dtos/<Feature>Dtos/Validators/`; el handler llama `Guard.AgainstInvalidSpecification(validator, request)` como primera línea (con `cancellationToken` si el Guard del repo lo recibe; el del equipo no, §12). Mensajes en `Domain/Structs/ErrorMessage.cs`, nunca literales sueltos. [06](./references/06-validation.md).
5. **Errores con excepciones tipadas, respuesta `ProblemDetails`.** Lanzar `SystemValidationException` / `NotFoundException` / `CommandException` / `QueryException` / `ExternalApiException`; su `IExceptionHandler` arma el `ProblemDetails` y loguea. Nunca `BadRequest("texto")`, nunca `catch` vacío, nunca `ex.Message` / stack trace al cliente. [07](./references/07-errors-responses.md).
6. **Transacción solo vía `IUnitOfWork`.** Multi-tabla con Dapper: `BeginTransaction` → repos de comando → `Commit`, con `Rollback` garantizado; con EF, un solo `SaveChangesAsync` (§15.5). Nunca `SqlConnection` / `SqlTransaction` a mano en un handler. [05](./references/05-data-access-dapper.md).
7. **Nunca secretos en código ni en `appsettings*.json`.** `appsettings` guarda el **nombre** del secreto; el valor sale de Key Vault (`configuration[secretName]`); en un ambiente sin Key Vault, de variables de entorno (§8). Nunca loguear tokens, connection strings, CBU/CVU completos ni PII. [08](./references/08-configuration-di-secrets.md), [11](./references/11-security.md).
8. **Nunca archivos monolíticos ni capas cruzadas.** Una clase por archivo (archivo = clase). Máximo: controller 150 líneas, handler 150, repositorio 250, clase 300, método 40. Dependencias hacia adentro: Api → Application → Domain; Infrastructure implementa interfaces de Application; Domain no referencia otros proyectos (§1.4). Si el dominio tiene reglas propias o lo usa más de un host, la forma es Onion (§1.5): se decide por tipo de uso al crear el repo. En MVC, las capas de §23.2. [01](./references/01-solution-structure.md), [02](./references/02-csharp-design.md).
9. **Listados: paginados, con orden estable, y vacío ⇒ `204`.** `PagedResponse<T>` con `PageSize` máximo y `OrderBy` estable antes de `Skip` / `Take` (sin orden, las páginas repiten o saltean filas). Sin resultados: el handler devuelve `null` y el action responde `NoContent()`, con su `[ProducesResponseType(StatusCodes.Status204NoContent)]`. [03](./references/03-controllers.md), [04](./references/04-mediator-handlers.md), [06](./references/06-validation.md).

---

## Modo de operación del agente

Rige toda la sesión desde que la skill se carga. Para sesiones que no tocan .NET: archivos puente en el repo (`--bridge`: `CLAUDE.md`, `AGENTS.md`, `.cursorrules`).

0. **Adaptarse al agente y modelos en uso.** Detectar el agente y los modelos disponibles. Nombres concretos (Opus, Sonnet, Haiku, `/compact`, `AskUserQuestion`, `SendMessage`, `Agent`) son **ejemplos**: traducir al equivalente; si no hay, fallback documentado. Cambia la sintaxis, no la regla. §14.7.
1. **Caveman siempre, conciso y corto.** Todo lo que emite la skill, también reportes de subagentes. Sin relleno ni cortesías. Una línea de estado por fase o paso largo. Respuesta y reporte final: hasta 8 líneas (qué cambió, qué falló, qué decide el usuario), sin secciones ni tablas; el tope no corre para auditorías, revisiones, hallazgos, seguridad, preguntas previas ni lo pedido en detalle; linkear archivos, no repetirlos. Términos técnicos, código y errores exactos. Nunca omitir negaciones. Prosa normal: advertencias de seguridad, acciones irreversibles, pasos cuyo orden la compresión haría ambiguo, cuando el usuario pide aclaración, y en código, commits, PRs y docs. §14.1.
2. **Librerías: preguntar antes de investigar.** Primero otra sesión/agente abierto que ya trabaje con esa librería (Claude Code: `ListAgents` + `SendMessage`; si no hay ninguna, al paso siguiente sin preguntarle a sesiones ajenas) → código del repo que ya la usa → MCP de docs → XML docs en `~/.nuget/packages` → web (Microsoft Learn, repo oficial). `Corp.*` no tiene doc pública: sin MCP ni web; si no alcanza, preguntar al usuario. §14.2.
3. **El modelo seleccionado orquesta, decide y siempre revisa; delega solo si ahorra tokens.** Delegar búsquedas/lecturas grandes (3+ archivos, logs de build, `dotnet test`, docs) y ediciones mecánicas en 8+ archivos a `Explore` (Claude Code; en el resto `investigador`), `ejecutor`, `revisor-checklist` (en 3 archivos delegar costó 38% más, §14.3.4). Regla práctica: delegar si lo que habría que leer es 3 veces o más lo que hace falta saber. Solo por un motivo nombrado (exploración grande, escritores en paralelo, respaldo de contexto, verificador de tarea de riesgo alto o de diff grande (3+ archivos) contra el checklist); ante la duda, lo hace el orquestador. 5+ unidades independientes en todo el codebase: proponer `/batch <instrucción>`. Contexto compartido en `tasks/brief-<tarea>.md`, con solo las reglas compactas que aplican. El ejecutor no adivina: si se traba devuelve `NECESITA_ADVISOR: <duda>`. El orquestador interviene tras la orientación, cuando el ejecutor se traba y antes de dar por terminado; advisor nativo: apagado por defecto, el instalador no lo configura (§14.3.4); si el usuario lo activó (`/advisor <modelo>`, solo uno de nivel superior al de la sesión), consultarlo solo en esos mismos momentos, nunca en pasos mecánicos; `/advisor off` lo quita. §14.3.
4. **Preguntar todo antes de empezar.** En tareas no triviales, juntar las dudas que cambian el resultado (contrato del endpoint, rol, tabla/SP, cache sí/no) y preguntarlas de una vez, con opciones y una recomendada (Claude Code: `AskUserQuestion`). No preguntar lo que resuelve el repo (§13.6). Sin usuario que responda (ejecución desatendida): tomar la opción recomendada y listarla como supuesto en el reporte. Tarea **chica** si se retoma con el pedido + `git diff` (directo); **grande** si no (`odd/tasks/<feature>.md` con L1 literal, Specs, Tasks con riesgo y Log; tarea por tarea; commits de ~400 líneas). Revisión según riesgo trivial / medio / alto (§13.2, §13.3).
5. **Autocompactar.** Al cerrar fase o antes de una tarea nueva: estado en `odd/tasks/<feature>.md` y proponer compactar con foco (Claude Code: `/compact Conservar: decisiones, archivos tocados, pendientes`; el agente no puede correrlo solo). Tarea nueva sin relación: proponer `/clear`. Nunca con un cambio a medio aplicar ni con pregunta pendiente. §14.4.
6. **Graphify sin ceremonia.** Sin paso de arranque ni de cierre: el hook git actualiza el grafo en cada commit. Buscar por nombre con `grep` / `Glob`; `graphify query` solo para preguntas de flujo sin nombre conocido, con `graphify update .` justo antes y `--budget 800`; si devuelve nodos sin relación, `grep`. Si `graphify update .` falla (también con exit code 0: `Rebuild failed`, `worker failed`), avisar con el comando, el error exacto y la causa probable; nunca seguir en silencio. §14.5.
7. **Herramientas del agente.** ponytail (código mínimo; `ponytail-review` sobre el diff en todo cambio no trivial, cargada en la misma tanda de llamadas que el build final, no en un turno aparte, §13.3); agent-skills por fase; en cada área, además de estas reglas, la skill externa que le toca según la tabla de [§14.9](./references/14-agent-efficiency.md#149-skills-externas-por-área) (gana la regla del repo); claude-code-setup: en un repo sin `.claude/`, ofrecerlo a lo sumo una vez por conversación y correrlo si el usuario acepta. Si falta una, instalarla y avisar en una línea (en un pedido de solo lectura no se instala: solo avisar). §14.8.
8. **Seguridad siempre (Red + Blue Team).** Todo cambio pasa §11.1 antes de entregarse; riesgo alto suma revisión ofensiva profunda (§13.3). Nunca desactivar protecciones (validación de token, roles, TLS, parametrización). Nunca secretos en código ni en `appsettings*.json`. Toda vulnerabilidad se reporta, aunque esté fuera de alcance. "Auditá" a secas o pedido de seguridad ("auditá la seguridad", "¿es segura la app?", "pentest"): auditoría completa red + blue + network de §11.6, corrigiendo lo que esté en alcance. Pregunta sobre algo concreto ("¿es seguro X?"): solo reporte con fix propuesto y cobertura de la parte preguntada (sus áreas de la tabla), con `security-audit` en modo guía y sin herramientas profundas. Auditoría de solo lectura ("solo reportá") de una feature o del repo: §11.6 completo sin editar (paso 7), con la herramienta profunda de cada área sensible o con hallazgo (paso 4) y `security-audit` en modo guía (en solo lectura su corrida completa, que escribe un reporte, va solo si el usuario la pide; la auditoría que corrige la corre, paso 5). En toda auditoría, de cada fila va una skill por clase de ataque o control que aplica al alcance (esté el control o falte), no la fila entera (si varias cubren lo mismo basta una, la `offensive-*` primero), y si el barrido se delega la carga quien orquesta antes de delegar (§14.9). Nombrar una skill externa no alcanza: se carga antes de reportar (herramienta Skill, o leyendo el `SKILL.md` de la skill instalada en un agente que no la tiene) y no se saltea por costo: cargarla es leer una guía, lo caro es `claude-security` y la corrida completa de `security-audit` con subagentes. La cobertura nombra las que se cargaron; la que no está instalada se avisa en una línea (solo lectura no instala) y se anota en la cobertura. `claude-security` (escaneo multiagente, caro) solo con pedido explícito o si el usuario acepta su costo, también en la auditoría completa (§11.6 paso 5). **Auditoría de dependencias siempre**: una vez por sesión, en la primera tarea no trivial, tras cada cambio de paquetes y antes de entregar si se tocaron paquetes; reportar todo hallazgo (§11.4). [11](./references/11-security.md).
9. **Archivos de IA en `.gitignore`.** Al empezar en un proyecto, verificar que excluya todo lo de IA y agentes (`.claude/`, `CLAUDE.md`, `AGENTS.md`, `.cursorrules`, `graphify-out/`, `odd/tasks/`, etc.) y agregar lo que falte en la primera tarea no trivial (tarea trivial: avisar en una línea). Preguntar antes de `git rm --cached`. §13.9.
10. **Auditar = control de calidad completo.** Todo pedido de auditoría (solución completa, proyecto, feature o diff; sin alcance, la solución completa) revisa calidad, legibilidad y mantenimiento, escalabilidad, eficiencia, código duplicado y sin uso, e instrucciones de agentes con `/claude-api prompt-audit` (§13.10). Cada candidato verificado contra uso dinámico (assembly scanning, reflexión, mapeo por nombre); reporte con cobertura por área y `archivo:línea`. Corrige en tandas chicas sin cambiar comportamiento y con `dotnet test` en verde: borra lo sin uso, unifica duplicados, optimiza; pregunta antes solo contratos públicos, esquema o refactors grandes. "Auditá" a secas suma la auditoría de seguridad completa de §11.6 (regla 8); solo seguridad corre solo §11.6; solo calidad ("optimizá", "limpiá") suma la seguridad base (§11.1, §11.4).
11. **Ciclo de trabajo.** Supuestos tomados sin preguntar: en una línea. Cada task con criterio de hecho ejecutable antes de programarla; dos fuentes que se contradicen se muestran y se pregunta, nunca se promedian; lo que responde un comando no lo responde el modelo; el reporte da tests pasados / fallados / salteados; warnings y tests se juzgan por fallas nuevas; 3 intentos fallidos sobre el mismo error = parar y reportar el bloqueo; al retomar, el commit de cada task de `odd/tasks/<feature>.md` contra `git log` y `dotnet build` (§13.2, §13.3, §13.6, §13.7). El reporte final lista las decisiones que el pedido no fijaba y qué cubrió y qué no cada chequeo en verde. Una corrección del usuario que sirva a sesiones futuras se registra en `tasks/lessons.md`, que se lee al arrancar; un tropiezo puntual no (§13.8). Antes del reporte final de un cambio no trivial: la revisión de su riesgo (`ponytail-review` como mínimo; riesgo alto, como auth, pipeline de `Program.cs`, SQL DDL o `.csproj`: la fila completa de §13.3) y la skill de §14.9 del área; lo que se salteó se dice.

`§14.x` está en [14-agent-efficiency.md](./references/14-agent-efficiency.md); cada `§N.x`, en `references/NN-*.md`. Leer solo la sección necesaria.

---

## 0. Stack y supuestos del proyecto

- **.NET 10 LTS** (`net10.0`), C# 14, `Nullable` e `ImplicitUsings` habilitados en todos los proyectos. Paquetes `Microsoft.*` (`Extensions`, `AspNetCore`, `EntityFrameworkCore`) en 10.x, alineados con el TFM.
  - Repo en `net8.0`: seguir su TFM y paquetes 8.x. Migrar de TFM solo con pedido explícito (cambio de proyecto, no de feature). Sin features de C# 13/14 sobre `net8.0`.
  - `net8.0` y `net9.0` están fuera de soporte desde el 10/11/2026 (sin parches de seguridad): se reporta como hallazgo de seguridad y se propone migrar a `net10.0` ([19](./references/19-migracion-dotnet.md)), sin migrar sin pedido (§11.4).
  - Runtime mínimo en producción: el de §11.8 (hoy 10.0.16). .NET 11 es STS y vence el mismo día que .NET 10 LTS (14/11/2028): se sube solo si hace falta una feature de 11 y con pedido.
- **ASP.NET Core Web API** con controllers (`ControllerBase` + `[ApiController]`). No introducir Minimal APIs en un repo con controllers; si el repo ya usa Minimal APIs, seguir su forma ("El repo manda sobre la forma").
- **Versionado por URL**: `Asp.Versioning.Mvc` (+ `.ApiExplorer` con `SubstituteApiVersionInUrl = true` para que el OpenAPI muestre `v1`; con la versión en la URL, `AssumeDefaultVersionWhenUnspecified` no aplica; con `Microsoft.AspNetCore.OpenApi`, `Asp.Versioning.OpenApi` + `MapOpenApi().WithDocumentPerVersion()`) → `api/v{version:apiVersion}/[controller]/[action]`, default `1.0`.
- **Mediator propio** (`Application/Mediator`: `IMediator`, `IRequest<T>`, `IRequestHandler<TRequest,T>`). **No** MediatR.
- **MVC** (repos con proyecto de datos sin `Application` ni mediator, §23): `CorpController` + `I<Feature>Service` + `ICorpDb` de la librería corporativa sobre stored procedures; sin mediator, FluentValidation ni Dapper. El resto de §0 vale igual, salvo lo que §23 reemplaza (§23.7).
- **FluentValidation 12** (`AddValidatorsFromAssembly`, invocado vía `Guard`). Cultura `es`.
- **Dapper** + `Microsoft.Data.SqlClient` + `Dapper.SqlBuilder` sobre SQL Server por defecto. **EF Core 10** solo en repos que ya tienen `DbContext`. No migrar de uno a otro ni mezclarlos en un feature sin pedido.
- **Cache**: `IMemoryCache` vía `ICacheService`; Redis (`StackExchangeRedis`) opcional por flag. Decorators con **Scrutor**.
- **HTTP saliente**: typed clients (`AddHttpClient<IX, X>`) + **Polly** (`RetryPolicy`) + `Corp.Extensions.HttpClient`. Repo nuevo sin precedente: `Microsoft.Extensions.Http.Resilience` (`Microsoft.Extensions.Http.Polly` está deprecado, §9).
- **Config y secretos**: `appsettings.{Env}.json` + **Azure Key Vault** (`Azure.Extensions.AspNetCore.Configuration.Secrets`).
- **Observabilidad**: `Corp.Artifact.Observability` (`ICorpLoggerHandler`) + OpenTelemetry. **No** Serilog.
- **Auth**: token corporativo validado por `ValidateTokenFilter` (`ICorpAuthHttpService.IsValidAsync`) + `[RoleAuthorization(Roles.X)]` por action.
- **OpenAPI**: `Microsoft.AspNetCore.OpenApi` (`AddOpenApi` / `MapOpenApi`, OpenAPI 3.1) + Swagger UI, solo fuera de Producción. Swashbuckle solo donde ya existe.
- **Tests**: xUnit + Moq + `Assert` nativo; E2E con `WebApplicationFactory<Program>`. CI corre solo `UnitTest` (§10.2).
- **CI/CD**: Azure DevOps (`*-<Proyecto>.yml` por ambiente): restore feed privado, dependency-check, SonarCloud, build, test con coverage, artifact zip. Sin Docker.

---

## Índice de referencias

Leer solo la referencia (y la sección `§N.x`) que corresponde a la tarea.

| Archivo | Temas | Cuándo leerlo |
| :--- | :--- | :--- |
| [01-solution-structure.md](./references/01-solution-structure.md) | Capas, ubicación, naming, límites de tamaño, cuándo usar Onion (§1.5). | Al crear archivos o carpetas, al armar un repo o módulo nuevo, o si algo supera el límite de líneas. |
| [02-csharp-design.md](./references/02-csharp-design.md) | Records, nullable, async, concurrencia (I/O vs CPU, `WhenAll` con tope), estado compartido en el proceso, UTC, `decimal`. | Al escribir cualquier código C#. |
| [03-controllers.md](./references/03-controllers.md) | Rutas, roles, `[ProducesResponseType]`, verbos e idempotencia (`Idempotency-Key`), códigos. | Al crear o modificar un endpoint. |
| [04-mediator-handlers.md](./references/04-mediator-handlers.md) | Request `record`, handler `internal`, `null` → 204. | Al crear o modificar un caso de uso. |
| [05-data-access-dapper.md](./references/05-data-access-dapper.md) | `UnitOfWork`, SQL parametrizado, `SqlBuilder`, SP, bulk, cache, consultas lentas: plan e índices (§5.4). | Al tocar repositorios, SQL, transacciones o cache, o ante una consulta lenta. |
| [06-validation.md](./references/06-validation.md) | `AbstractValidator`, reutilizables, paginado, fechas, texto libre sin etiquetas ni código (§6.1). | Al crear o modificar un request de entrada. |
| [07-errors-responses.md](./references/07-errors-responses.md) | Excepciones, `ProblemDetails`, `PagedResponse<T>`. | Al manejar errores o definir respuestas. |
| [08-configuration-di-secrets.md](./references/08-configuration-di-secrets.md) | Options, secretos, DI, lifetimes, flags, `BackgroundService`, colas y jobs con varias instancias. | Al tocar `Program.cs`, `appsettings` o DI, o al crear un worker o job. |
| [09-http-integrations.md](./references/09-http-integrations.md) | Typed `HttpClient`, timeout, Polly, certificados. | Al integrar un sistema externo. |
| [10-logging-tests.md](./references/10-logging-tests.md) | Logging (logger corporativo o `ILogger` + `[LoggerMessage]`), qué no se loguea, liveness / readiness, xUnit + Moq, E2E, pruebas de carga (§10.3). | Al loguear, escribir tests, verificar una tarea o afirmar rendimiento. |
| [11-security.md](./references/11-security.md) | Red/Blue Team, OWASP API, dependencias, auditoría completa (§11.6), JWT, policies, CORS, rate limiting, IdP propio, LDAP y migración de auth (§11.7), consulta de CVE en vivo (§11.4), avisos vigentes y versiones mínimas con parche (§11.8), endurecimiento del runtime, del despliegue, del puesto y de la red (§11.9). | Siempre: todo cambio y code review; §11.6 si se pide seguridad a secas, con la consulta de CVE en vivo siempre. |
| [12-tech-debt.md](./references/12-tech-debt.md) | Patrones existentes que no se copian ni se arreglan sin pedido. | Al tocar código existente. |
| [13-workflow-orchestration.md](./references/13-workflow-orchestration.md) | Plan, verificación, commits, alcance, preguntas, sobreingeniería, lecciones, `.gitignore`, auditoría de código sin usar y duplicado (§13.10), gotchas de build y entorno (§13.11). | En toda tarea no trivial y en todo pedido de auditoría. |
| [14-agent-efficiency.md](./references/14-agent-efficiency.md) | Caveman, librerías, subagentes, advisor, compactar, graphify (fallos), agente, herramientas, skills externas por área (§14.9). | Cuando una regla del modo de operación remite a una §14.x: leer solo esa sección. |
| [15-data-access-ef-core.md](./references/15-data-access-ef-core.md) | `DbContext`, `AsNoTracking`, N+1, `FromSql`, migraciones, cambios de EF Core 10 (§15.1). | Al tocar datos en un repo con EF Core. |
| [16-signalr-hubs.md](./references/16-signalr-hubs.md) | Hub delgado, `IHubContext` tras commit, auth, grupos (BOLA), IIS. | Al crear o tocar un hub o eventos en tiempo real. |
| [17-contrato-openapi.md](./references/17-contrato-openapi.md) | Respuestas tipadas, `operationId`, enums, fechas, cambios aditivos, deploy con pestañas abiertas (`426` + `X-App-Version`, §17.12). | Solo si la API ya expone OpenAPI/Swagger: al crear, cambiar o versionar un endpoint; §17.12 en todo deploy que cambie el contrato. |
| [18-stored-procedures-sql.md](./references/18-stored-procedures-sql.md) | SP con Dapper/ADO.NET, parámetros de salida, T-SQL seguro, TVP, permisos, SP paginado (§18.10). | Solo si el proyecto ya usa stored procedures o ADO.NET crudo. |
| [19-migracion-dotnet.md](./references/19-migracion-dotnet.md) | Inventario, orden, `Startup` → `Program`, Newtonsoft, qué hacer si falla. | Solo si el usuario pide subir el target framework a net10. |
| [20-librerias-nuget-ci.md](./references/20-librerias-nuget-ci.md) | Paquete NuGet, Azure DevOps YAML, Dockerfile, cambio de URL de actualizaciones de una app de escritorio (§20.7), endurecimiento de contenedores y Kubernetes (§20.9), el pipeline como superficie de ataque (§20.10). | Solo si el repo publica un paquete NuGet, tiene pipelines/Dockerfile/manifiestos o cambia el feed de actualizaciones de una app de escritorio. |
| [21-pull-requests-issues.md](./references/21-pull-requests-issues.md) | Revisar un PR, responder a una revisión, mergear, de un issue a un PR. Sin atarse a una herramienta (Azure DevOps, GitLab, Bitbucket, GitHub). | Solo ante un pedido sobre un PR o un issue. |
| [22-nestjs.md](./references/22-nestjs.md) | Módulos, `main.ts`, controllers, DTOs y `ValidationPipe`, errores, TypeORM, config y secretos, guards, JWT y roles, tests. | Solo en un repo NestJS: en todo pedido. |
| [23-arquitectura-mvc.md](./references/23-arquitectura-mvc.md) | Forma MVC: cuándo es MVC y qué elegir en un repo nuevo (§23.1), estructura, controller, service con `ICorpDb` y SPs, qué reglas aplican (§23.7), deuda y checklist. | Antes de la primera edición en un repo MVC y al elegir la forma de un repo nuevo. |
| [checklists.md](./references/checklists.md) | Do & Don't; código, seguridad, proceso. | Antes de entregar código o al revisar un PR. |

---

## Antes de entregar

Releer el diff como un revisor que no vio la tarea: los errores que quedan suelen estar en lo que nadie pidió mirar.

1. **Alcance.** Nada que el pedido no nombre (campos, headers, configuración, refactors de al lado): cada agregado es código que alguien mantiene. Si cambia el contrato con el front, se documenta donde el repo documenta la integración y se avisa (§17.8).
2. **Corrección.** Casos borde y de error recorridos. Todo "chequear y después hacer" sobre estado compartido (contadores, saldos, estados) es atómico en la base (transacción o `UPDATE ... WHERE` con filas afectadas): dos pedidos a la vez, o dos instancias de la API, pasan juntos el chequeo. `lock` solo si la app corre en una sola instancia, dicho como supuesto. Ningún `catch` traga en silencio: se loguea con contexto (aunque después se reintente) o se deja subir, porque un error invisible no se arregla nunca. La garantía va en el código, no en un comportamiento del SO (que Windows no deje borrar un archivo abierto, por ejemplo): en otro entorno desaparece.
3. **Seguridad.** §11.1 sobre lo tocado; riesgo alto, la fila completa de §13.3. Auth incluye PIN, contraseñas, OTP y sesiones; borrar datos incluye archivos del usuario. En riesgo alto (lo decide qué toca, no el tamaño del diff: 4 archivos que borran archivos del usuario son riesgo alto), la revisión es parte de terminar, no un extra ni algo que se ahorra: cargar `security-audit` en modo guía (una skill, barata) y pasar `revisor-checklist` (auth, JWT, OIDC o CORS: también `revisor-auth`); si el agente no puede lanzar subagentes, recorrer [checklists.md](./references/checklists.md) completo. Lo que marquen (MEDIO o más) se corrige antes del reporte; sin esa revisión, el reporte lo dice como pendiente bloqueante.
4. **Escalabilidad.** Estado en memoria del proceso (`static`, `ConcurrentDictionary`, `IMemoryCache` como fuente de verdad) solo si la app corre en una instancia, dicho como supuesto; listas paginadas; trabajo pesado fuera del request.
5. **Legibilidad.** Nombres del dominio, métodos cortos con una responsabilidad, el estilo de los archivos vecinos; sin comentarios que repiten el código ni código muerto.
6. **Tests.** Prueban comportamiento y cada caso de error con su campo y mensaje exactos (§10.2). Con estado compartido, un test con pedidos en paralelo. Aislados: carpetas temporales y reloj propios, nunca rutas o datos reales de la app.

Después, [checklists.md](./references/checklists.md): los bloques que toca el cambio (empieza con el Do & Don't).
