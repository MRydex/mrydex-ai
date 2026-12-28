## 13. Orquestación del flujo de trabajo

Cómo encara el agente una tarea de principio a fin: qué mirar antes de tocar código, cuándo planificar,
cómo verificar antes de decir "terminado" y cómo aprender de las correcciones. No repite [14-agent-efficiency.md](./14-agent-efficiency.md)
(modo de comunicación, consulta a otros agentes, reparto orquestador/subagentes): eso vive ahí.

Índice: [13.1](#131-explorar-antes-de-editar) Explorar antes de editar ·
[13.2](#132-plan-para-tareas-no-triviales) Plan para tareas no triviales ·
[13.3](#133-verificación-antes-de-dar-por-terminado) Verificación antes de "terminado" ·
[13.4](#134-commits-pequeños-y-acotados) Commits pequeños ·
[13.5](#135-no-ampliar-el-alcance) No ampliar el alcance ·
[13.6](#136-preguntar-todo-lo-necesario-una-sola-vez-antes-de-empezar) Preguntar todo antes de empezar ·
[13.7](#137-causa-raíz-y-simplicidad) Causa raíz, simplicidad y sin sobreingeniería ·
[13.8](#138-ciclo-de-auto-mejora-taskslessonsmd) Ciclo de auto-mejora ·
[13.9](#139-archivos-de-ia-en-gitignore) Archivos de IA en `.gitignore` ·
[13.10](#1310-auditoría-de-calidad-legibilidad-escalabilidad-eficiencia-duplicado-y-sin-uso) Auditoría de calidad ·
[13.11](#1311-gotchas-de-build-y-entorno) Gotchas de build y entorno.

### 13.1 Explorar antes de editar

- Un pedido de solo lectura (pregunta, explicación, revisión, "¿cómo funciona X?") **sigue siendo de
  solo lectura**: se responde sin editar archivos. Excepción: un pedido de auditoría ("auditá",
  "revisá todo") corre §13.10, que corrige. Si la respuesta sugiere un cambio, proponerlo en una
  línea y esperar a que el usuario lo pida.
- Antes de tocar un archivo: leerlo completo (no solo el fragmento del pedido) y revisar quién lo usa
  (callers, interfaces que implementa, registros en DI, tests que lo cubren). Editar a ciegas sobre un
  fragmento genera regresiones que el diff no deja ver.
- Quién lo usa se busca con `grep` por el símbolo **y** por el texto con que otros lo nombran: ruta, nombre del
  SP, evento del hub, clave de `appsettings` o de cache, `operationId`. El grep por símbolo no ve reflexión, DI
  por interfaz ni strings. Si lo tocado es un contrato, un paquete o un SP que usa otro proyecto, y ese proyecto
  está en el workspace o en una carpeta hermana, se busca ahí también, solo leyendo y solo por lo tocado.
  Si no está a mano, el reporte lo dice ("consumidores fuera de alcance: no verificados").
- Buscar la convención ya usada en el feature (naming, estructura, forma de resolver un caso parecido:
  otro handler, otro repositorio, otro validador) antes de imponer un patrón propio nuevo.
- Si el pedido es ambiguo sobre **qué** archivos toca, localizar primero (`grep` / `Glob` por
  símbolo; `graphify query` solo sin nombre conocido) y confirmar el alcance real antes de escribir una línea.
- La exploración pesada (soluciones grandes, buscar en varios proyectos) se delega a
  `Explore` (Claude Code; en el resto `investigador`); ver [14-agent-efficiency.md](./14-agent-efficiency.md) §14.3.

### 13.2 Plan para tareas no triviales

**Protocolo** (ODD, el mismo de gentle-ai), en cada pedido:

1. **Autorizar**: ¿el pedido autoriza un cambio? Explicar, investigar o proponer queda en solo lectura.
2. **Explorar** el código y los requisitos antes de escribir, en proporción al pedido (§13.1).
3. **Resolver dudas**: las que cambian el resultado se preguntan juntas, una vez (§13.6). Sin decisión humana
   pendiente, se sigue.
4. **Clasificar** chica o grande (tabla de abajo).
5. **Registrar antes de escribir**: en una tarea grande, el documento (y, con memoria instalada, su copia en Engram) existe antes del
   primer cambio de código (salvo la corrida desatendida de la tabla). Avisar en una línea la ruta y cuántas tasks
   tiene.
6. **Implementar tarea por tarea** (abajo).
7. **Cerrar**: reportar el resultado verificado, cada chequeo fallado o pendiente y el siguiente paso.

**Clasificar**: la pregunta es si la tarea se puede **retomar en otra sesión solo con el pedido y `git diff`**.
La cantidad de archivos, comandos, tests o arreglos no decide, ni que el usuario pida una lista de pasos.

| Clase | Criterio | Cómo se trabaja |
| :--- | :--- | :--- |
| **Chica** | Se entiende, el riesgo está acotado y se retoma con el pedido + `git diff` (un arreglo, un ajuste de un handler, un rename) | Directo, sin documento de tarea. Subagentes solo si cumplen §14.3.4 |
| **Grande** | No se retoma sin más contexto: decisiones de diseño, varias etapas, pasos que dependen de otros, más de una sesión | Documento de tarea en `odd/tasks/<feature>.md` antes de programar (corrida desatendida de una sola sesión: el plan va en el reporte, sin archivo) |

**Documento de tarea** (`odd/tasks/<feature>.md`, un archivo por feature con nombre en kebab-case: varias features
en curso conviven sin pisarse). Es la especificación que leen los subagentes:

```markdown
# <feature>
L1: <pedido del usuario, literal, sin resumir>
Runner: <`dotnet test Tests/<X>.UnitTest`, o "sin runner: <chequeo funcional>">
Rama: <rama de trabajo>

## Specs
- S1: <comportamiento esperado; textos, mensajes de error y ejemplos citados literal>
  - Acepta: <criterio verificable> — Chequeo: <test, build o request que lo prueba>

## Tasks
- [ ] T1 (S1) — ruta: inline | <subagente> — riesgo: trivial | medio | alto — commit: <hash o "sin commit">

## Log
- <fecha> T1 hecho: <evidencia observada, decisión y su porqué, archivos tocados>
- <fecha> Bloqueo: <qué falta y quién lo decide>
```

- `L1` guarda el pedido literal: es la referencia para no ampliar el alcance (§13.5). Correcciones del usuario,
  evidencia y motivos se agregan al `Log`; `Log` va siempre último.
- Cada task apunta a sus specs y lleva su riesgo (§13.3). Unas 400 líneas escritas por task es una guía para
  planificar, no un criterio de aceptación: la task se corta por comprensión, riesgo y facilidad de retomar.
- Un cambio de requisito reescribe solo la spec afectada y reabre solo su task. Agregar o reabrir una task lleva
  su motivo en el `Log`. La lista no se reescribe entera.
- **Tarea por tarea**: terminar, verificar y anotar una antes de la siguiente. **Test primero** cuando hay un test
  determinista que se pueda correr y un resultado esperado claro: verlo fallar (RED) antes de implementar, después
  GREEN y REFACTOR. Un test por regla pedida, con los casos que la regla nombra, y uno que pruebe que cada
  comportamiento existente que se toca sigue igual. Sin ese test: decir por qué y correr el chequeo funcional.
  Nunca inventar un runner.
- Una task se marca solo con evidencia observada (el comando y su salida) y su línea guarda el commit. El commit
  lo decide el usuario (§13.4): hasta entonces, `commit: sin commit`.
- **Delegar una task**: el brief pasa la ruta del documento, el ID de la task y sus `S#`, nunca un resumen del
  pedido. El subagente lee el documento hasta `## Log` antes de editar y reporta qué specs cubrió.
- **Copia en Engram** (si el agente tiene la memoria instalada): `mem_save` con `topic_key: odd/<feature>/tasks`,
  `type: decision` y como contenido la ruta del archivo y el documento completo. Se guarda al crear el documento,
  cada vez que cambian specs o tasks (una task marcada, una spec reescrita) y antes de `/compact` o `/clear`. Releer
  las dos escrituras: no son atómicas. El mismo `topic_key` actualiza la misma memoria y no cuenta como el `mem_save` del pedido. Al crear o
  reabrir el documento, el título va sin `[CERRADA]`: una feature nueva con el nombre de una cerrada no se saltea. Viaja con `engram sync` como cualquier memoria y queda atada al proyecto. Sigue la regla de
  no guardar secretos: en toda la copia, secretos, tokens, datos personales, hosts y nombres internos de clientes o
  sistemas van como `[omitido]`, aunque el archivo los tenga literal en `L1` o en una spec; el resto queda igual. Sin Engram disponible: seguir con el archivo y avisar que
  la copia quedó pendiente.
- **Al retomar**: listar `odd/tasks/`. Un `tasks/todo.md` del formato anterior se mueve a
  `odd/tasks/<feature>.md` y se avisa. Con más de una feature en curso, preguntar cuál sigue. Leer el archivo y la
  copia completa de Engram (`mem_search "odd/"` y `mem_get_observation`). Una copia con `[CERRADA]` en el título
  se saltea, salvo que su archivo siga en esta máquina: la feature se cerró en otra, se avisa y se pregunta antes de
  borrarlo. Si falta el archivo (otra máquina, clon nuevo, worktree), recrearlo desde la copia: cada `[omitido]`
  queda marcado como hueco y se completa con el usuario. Reconciliar con el código: el commit de cada task contra
  `git log` / `git status`, y `dotnet build` antes de seguir. Al comparar archivo y copia, un `[omitido]` no cuenta como
  diferencia; si difieren en otra cosa, no pisar ninguna: lo que muestra el repo decide, y si no alcanza, se
  muestran las dos versiones y se pregunta.
- **Cerrar la feature**: cada spec con su veredicto y su evidencia; la copia de Engram se guarda por última vez con
  `[CERRADA]` en el título, la línea `Estado: CERRADA` al principio del contenido y la decisión principal en una
  línea (una búsqueda no la muestra como pendiente), y recién después se borra el archivo.
- Un plan no trivial se relee de forma crítica (o se valida con el usuario cuando la tarea lo amerita)
  antes de arrancar la implementación: cambiar de rumbo después de escribir código sale más caro que
  ajustar el plan a tiempo.
- Si a mitad de camino una asunción del plan resulta falsa (el SP no devuelve lo que se pensaba, la API
  externa responde distinto, el alcance real es otro), **parar y replanificar** en el momento, no seguir
  forzando el plan original.

### 13.3 Verificación antes de dar por "terminado"

- Nunca marcar una tarea como terminada sin probar que funciona: `dotnet build` sin warnings nuevos y,
  desde riesgo medio, `dotnet test Tests/<X>.UnitTest` en verde (ver [10-logging-tests.md](./10-logging-tests.md) §10.2). Si no se pudo correr, decirlo.
- Releer el propio código no es verificar. El fallo más repetido en las trazas de un agente de código
  ([LangChain, feb 2026](https://www.langchain.com/blog/improving-deep-agents-with-harness-engineering)): escribe la solución,
  la relee, le parece bien y corta. Antes de reportar se corre el chequeo contra lo pedido (el pedido literal y
  las specs de §13.2), no contra lo que se escribió.
- El reporte dice explícitamente qué **no** se probó (ej. SPs o queries sin correr contra la base,
  endpoint sin levantar la API, flujo con token real). Gotchas de build que dan falsos errores: §13.11.
- Un chequeo en verde prueba una sola cosa: el reporte dice qué cubrió y qué no (`dotnet build` no
  prueba la query contra la base; un test del camino feliz no prueba los errores). La evidencia va
  primero: el comando que se corrió y su salida, después el resumen.
- "Tests en verde" es falso si hubo tests salteados (`Skip`, filtro, proyecto sin compilar): el
  reporte da la cantidad de pasados, fallados y salteados que imprime `dotnet test`.
- **No bajar la vara para llegar a verde.** Un build, un test o un analyzer que falla se arregla en el código,
  no en el chequeo: nada de `Skip`, test comentado o borrado, assert aflojado para que coincida con lo que sale,
  `#pragma warning disable` o `<NoWarn>` nuevos para tapar el aviso (la excepción con motivo de
  [02](./02-csharp-design.md) no es para esto), `TreatWarningsAsErrors` apagado ni proyecto sacado del
  pipeline. Si el chequeo está mal (el test exige lo que el pedido cambia), se cambia a la vista y el reporte lo
  dice.
- Warnings y tests rojos preexistentes: se juzgan los **nuevos** del cambio. Los viejos se reportan
  en una línea, no se arreglan fuera de alcance (§13.5) y no sirven de excusa para dejar uno nuevo.
- Tope de reintentos: si el mismo error de build o de test sigue después de **3 intentos** de corrección, parar,
  anotarlo como `Bloqueo` en el `Log` (§13.2; sin documento, en el reporte) con el error exacto y lo probado, y reportarlo. No seguir probando
  variantes a ciegas. Girar en círculo corta igual, aunque el error cambie: el mismo archivo editado varias
  veces sin que ningún chequeo avance pide releer el pedido y el plan y cambiar de enfoque, no otra variante.
- Si el bug o la feature tiene un caso reproducible (excepción en el log, request que falla, `traceId`
  de producción), demostrar que ahora desaparece: test que lo reproduce o request real contra la API
  local. No alcanza con "debería andar".
- Ante un arreglo que se siente parche: preguntarse si resuelve la causa raíz (§13.7) o solo tapa el
  síntoma.
- **Regresión: lo que ya andaba sigue andando.** Probar el caso nuevo no alcanza. Antes de editar se anota
  quién usa lo que se toca (los callers de §13.1: otros endpoints, jobs, hubs, SPs, quien consume el contrato)
  y al terminar se vuelve a probar eso. Desde riesgo medio: `dotnet test` de la solución entera, no solo el
  proyecto ni el filtro del cambio. Sin tests que cubran lo tocado: test de caracterización antes de editar
  (§13.7) o request real del flujo vecino contra la API local, antes y después. Cambio en un SP, una query
  compartida o una migración: se prueban los otros llamadores del SP o de la tabla. Cambio en un Request, un
  Response, un enum o un mensaje de hub: se revisa quién lo consume, el front del workspace incluido; un cambio
  no aditivo sigue §17.8 y §17.12, no queda "para que el front lo ajuste". También conectan el registro o el
  lifetime en DI, el orden del pipeline, una clave de `appsettings` u Options (renombrada o con otro default),
  una clave de cache o un formato guardado, un mensaje de cola, un job y un feature flag: quién lo lee y qué pasa
  con lo ya guardado o en vuelo. El reporte nombra qué flujos y consumidores se volvieron a probar, cuáles no y
  por qué (sin acceso, sin entorno, fuera de alcance).
- **El test muerde.** Con el arreglo puesto el test pasa; se revierte solo el arreglo y tiene que
  fallar, por el motivo del bug (un proyecto que no compila también "falla"). Después se restaura. En
  lógica de riesgo alto, además, mutar el arreglo de a una línea (negar una condición, sacar un guard,
  correr un límite `<` / `<=`) y correr su test: una mutación que sobrevive es un assert que falta o una
  línea que sobra. No sirve un test que no puede fallar: el assert se cumple sin el código bajo prueba
  (un mock verificado contra sí mismo), el título promete un caso que el cuerpo no ejercita, o depende
  del orden de ejecución, del reloj o de la cultura de la máquina.
- **Un arreglo cubre todas las entradas al estado que arregla.** Antes de escribirlo, listar por dónde
  se llega a ese estado: alta y modificación, endpoint y job, handler y SP, primer intento y reintento.
  Al revisar, leer el método entero y sus hermanos (la otra rama del `switch`, el `Create` junto al
  `Update`), no solo las líneas del diff.
- **Estado derivado o guardado: qué lo invalida.** Por cada cache o diccionario que el cambio agrega o
  usa: qué pasa cuando el dato cambia y cuando se borra. Un diccionario de vida larga indexado por
  algo que va y viene necesita su borrado o un tope.
- **Un fallo silencioso pesa un nivel más.** Si el cambio puede fallar sin error a la vista (`catch`
  que traga, default que tapa un dato faltante, migración que saltea filas), se revisa con el riesgo
  de arriba. Un script o un paso de pipeline falla cerrado: salida cortada, timeout o comando fallido
  nunca se lee como "nada que hacer".
- Antes de reportar el cambio, releer el diff completo (no solo el archivo pedido): código muerto,
  usings sin usar, registros de DI faltantes o el error original sin resolver de fondo no deberían
  llegar a revisión.
- Código muerto: borrar solo lo que el propio cambio dejó sin uso (usings, variables, métodos). El
  código muerto que ya existía se reporta en una línea y no se toca (§13.5).

**Revisión según el riesgo**. El cambio se congela antes de
revisarlo: la revisión no agrega features.

| Riesgo | Cuándo | Revisión |
| :--- | :--- | :--- |
| **Trivial** | No cambia comportamiento: textos, comentarios, formato, rename mecánico | Releer el diff + `dotnet build` + preguntas de [11-security.md](./11-security.md) §11.1 |
| **Medio** | Todo lo demás: lógica de handler o servicio, validadores, queries Dapper, logs, config | Lo anterior + `ponytail-review` sobre el diff (+ `dotnet test` si hay proyecto de tests) + `security-audit` en modo guía si toca endpoints nuevos, auth, SQL, uploads, HTTP saliente o secretos (§11.5); un endpoint gemelo de otro ya protegido (misma auth, sin SQL ni HTTP saliente nuevos) solo pasa §11.1 a mano |
| **Alto** | Auth, JWT, permisos, secretos, SQL DDL o migraciones, borrado de datos, pipeline de `Program.cs`, paquetes en `.csproj`, cambio de status o de forma de un error que el front ya maneja (§17.8) (el scaffold inicial de un repo nuevo: `ponytail-review` + revisor de checklist + `security-audit` en modo guía alcanzan) | Lo anterior + revisor independiente (`/code-review`; `revisor-checklist` solo cubre el checklist; en auth, también `revisor-auth`) + revisión ofensiva profunda con la skill del área ([11-security.md](./11-security.md) §11.6) |

- El revisor independiente recibe el pedido (`L1`), las specs y el diff; no el razonamiento de quien
  lo escribió. Así juzga contra lo pedido y no hereda sus supuestos.

- **Doble juez**, solo en riesgo alto con mucho en juego (auth,
  migración de datos, manejo de tokens): dos revisores independientes en paralelo, que no ven el
  resultado del otro, sobre el mismo diff. Hallazgo que marcan los dos: se corrige. Hallazgo de uno
  solo: lo decide el orquestador leyendo el código. Después de corregir, un solo re-chequeo.
- Una sola ronda de corrección por hallazgo. Si la corrección no cierra, reportarlo al usuario en vez
  de iterar.
- Commit, push y release los decide el usuario.

**Sesiones largas o en la nube (Claude Code)**

Cuando nadie aprueba cada paso, cada control pasa al harness o al entorno ([Anthropic, dic 2026](https://claude.dev/blog/rethinking-claude-code-best-practices/)):

- Una regla que no se puede romper no queda solo en `CLAUDE.md`: ahí la cumple el modelo, y en una sesión larga la
  instrucción se pierde en una compactación. Va a una regla `deny`, un hook o un chequeo del CI, y en `CLAUDE.md`
  queda una oración con el motivo.
- Regla `deny` para lo que no se deshace: descartar cambios sin commitear (`git reset --hard`, `git checkout -- .`,
  `git clean`, `git stash drop`), mergear (`gh pr merge`), publicar y desplegar. Una regla `Bash(...)` compara el
  texto del comando: `Bash(git checkout -- *)` no frena `git checkout .`. Código mal escrito se revierte: no pide regla.
- "Terminado" es un chequeo que pasa o falla, definido antes de empezar: `dotnet build` y `dotnet test` (§10.2), y para una migración o un cambio de contrato, tests de aceptación escritos y revisados por el usuario antes de tocar el código.
- Hook de `Stop` que corre esos chequeos: salir con 2 y el detalle por stderr devuelve al agente a corregir; con 1,
  Claude Code lo toma como hook roto y el agente termina igual. Con tope de 3 vueltas, para que un chequeo que no
  puede pasar no retenga la sesión.
- El merge lo deciden el CI y las reglas de la rama (PR obligatorio, job requerido por nombre, `CODEOWNERS` sobre los
  archivos que deciden qué pasa), no la sesión: un hilo de Project en la nube no carga las reglas `deny` ni los hooks
  del repo.
- `.claude/` está en `.gitignore` (§13.9): compartir `.claude/settings.json` con el equipo pide una excepción, que
  decide el usuario. Sin ella, las reglas van en el `settings.json` de cada persona.

### 13.4 Commits pequeños y acotados

- Un commit = un cambio lógico coherente (una corrección, una feature chica, un refactor). No mezclar
  refactor y feature en el mismo commit: dificulta el review y el revert selectivo.
- Tamaño: unas **400 líneas escritas** por commit como máximo. Una tarea grande se parte en varios
  commits, uno por tarea (o grupo de tareas) del documento de §13.2. Un módulo nuevo completo se
  commitea por capa o por endpoint (estructura, dominio + validación, endpoints, tests), no todo junto.
- Un cambio de riesgo alto (§13.3) va en su propio commit, sin mezclar con el resto.
- El mensaje describe el **por qué** del cambio; el **qué** ya lo muestra el diff.
- Si una tarea terminó tocando features sin relación entre sí, separarlos en commits distintos aunque se
  hayan hecho en la misma sesión de trabajo.
- Scripts de base de datos (`.sql` idempotentes) en el mismo PR que el código que los necesita.

#### 13.4.1 Nombre de ramas (igual en front y back)

Formato: `tipo/nombre-tarea`.

- `features/nombre-tarea`: funcionalidad nueva.
- `bugs/nombre-tarea`: corrección de un error encontrado en desarrollo o pruebas.
- `hotfix/nombre-tarea`: corrección urgente sobre producción.
- Puede haber otros tipos: siguen el mismo formato `tipo/nombre-tarea`. Antes de inventar uno, mirar los
  que ya usa el repo (`git branch -r`).

Reglas: minúsculas, palabras separadas por guiones, sin espacios ni tildes, corto y descriptivo
(ejemplo: `features/login-con-pin`). Si el repo ya tiene otra convención, se sigue la del repo. Si la skill
externa `git-workflow-and-versioning` propone otro formato, gana este (§14.9).

### 13.5 No ampliar el alcance

- Resolver exactamente lo pedido, aunque la skill prefiera otro enfoque: hacerlo y proponer la
  alternativa en una línea. No reescribir la arquitectura por cuenta propia.
- Respetar el estilo del archivo que se edita (nombres, formato, forma de los comentarios), aunque se
  haría distinto. No reformatear ni "mejorar" líneas vecinas que la tarea no toca.
- Si en el camino aparece otro problema (bug ajeno a la tarea, deuda de [12-tech-debt.md](./12-tech-debt.md), `TODO` viejo),
  anotarlo y reportarlo, no arreglarlo de paso dentro del mismo cambio.
- En un refactor no se cambian reglas de negocio. Una regla rara o un bug que aparece se anota y se
  consulta; no se corrige de paso. Antes de "arreglar" algo que parece raro, buscar si el registro de
  decisiones del repo (ADR, `docs/`) lo fija a propósito.
- Un refactor "ya que estamos" que no hace falta para la tarea pedida se propone aparte, no se aplica
  sin que el usuario lo pida.
- Excepción: un cambio mínimo indispensable para que la tarea pedida compile o funcione (ej. ajustar una
  firma de interfaz que rompe con el cambio) sí entra en el mismo commit, documentado en el mensaje.
- Antes de reportar, el diff se recorre bloque por bloque y cada cambio tiene su razón: lo pide el pedido,
  lo exige un error que se reprodujo (build, test, log, o un consumidor roto que encontró la regresión de
  §13.3), o lo exige otra regla de esta skill para que lo pedido funcione (registro en DI, mapeo, contrato;
  el reporte nombra la sección).
  Un test cuenta solo si cubre lo pedido ([10](./10-logging-tests.md) §10.2): escribir uno no justifica otro
  cambio. Un cambio sin razón no entra: se revierte o se propone aparte. Vale igual para una implementación
  y para un fix.

### 13.6 Preguntar todo lo necesario, una sola vez, antes de empezar

- Antes de una tarea no trivial (§13.2), identificar **todo** lo que falta saber para hacerla bien:
  contrato del endpoint (request, response, códigos), rol requerido, tabla o SP destino, cache sí/no,
  casos borde y restricciones.
- Juntar esas dudas y preguntarlas **en un solo turno**, antes de escribir código. Preguntar de a una
  a mitad de camino corta el trabajo varias veces y obliga a rehacer lo ya hecho.
- Cada pregunta con opciones concretas y una **recomendada** con su razón corta. En Claude Code usar
  `AskUserQuestion` (hasta 4 preguntas por llamada, con opciones).
- Si durante la tarea aparece una duda nueva que cambia el resultado, parar y preguntar. Si no lo
  cambia, elegir la opción razonable, seguir y mencionarla en el reporte final.
- Los supuestos se dicen, no se esconden: los que se tomaron sin preguntar van en una línea al
  empezar (tarea grande: en `Specs`). El reporte final lista además las decisiones que tomó el
  agente y el pedido no fijaba (defaults, qué quedó fuera de alcance, qué requisito interpretó).
- Si dos fuentes se contradicen (el pedido y la skill, dos archivos de instrucciones, el código y la
  documentación o el SP), mostrar las dos con su ubicación y preguntar. Nunca promediarlas ni elegir
  una en silencio.
- No preguntar por algo que el agente puede resolver solo con la información del repo: convención ya
  usada en un handler similar, Request/Response ya definido, patrón ya aplicado en otro feature.
- Reporte de bug con evidencia (error, log, test o pipeline que falla): ir directo a
  reproducirlo y a la causa raíz (§13.7), sin pedir guía. Preguntar solo si no hay forma de
  reproducirlo. Si el arreglo resulta grande, igual lleva el plan de §13.2.
- Preguntar cuando: la decisión es de negocio (qué regla aplica, qué rol puede hacer qué), hay
  ambigüedad real entre dos caminos técnicos válidos sin una convención del equipo que desempate, o la
  acción es irreversible/riesgosa (borrar datos, migración destructiva, `push --force`, romper el
  contrato de un endpoint que consume el frontend).
- Al preguntar, proponer una opción por defecto razonada en vez de una pregunta abierta: "¿Uso X o
  dejo Y? Recomiendo X porque [razón corta]" avanza más rápido que "¿Qué hago acá?".

### 13.7 Causa raíz y simplicidad

- Buscar la causa raíz del problema, no el parche que lo esconde. Un arreglo temporal solo se acepta si
  queda documentado como tal (comentario + motivo + ticket) y no se presenta como solución definitiva.
- Cambio mínimo necesario: tocar solo lo que la tarea requiere. Reescribir alrededor "para dejarlo
  prolijo" es scope creep (§13.5), no una mejora gratis.
- Refactor pedido sobre código sin tests que fijen su comportamiento: primero tests de caracterización
  (§10.2), que pasan en verde contra el código original; después el refactor, con los mismos tests en verde.
- Lo que un comando puede responder lo responde el comando: contar, buscar usos, validar tipos,
  formatear y comparar los resuelven `grep`, `graphify query`, el compilador, `dotnet test` o un
  script; el modelo queda para las decisiones de criterio.
- Los límites de tamaño y cuándo dividir ya están en [01-solution-structure.md](./01-solution-structure.md) §1.3: no se repiten acá.

#### 13.7.1 Sin sobreingeniería

**Regla**: la solución más simple que resuelve lo pedido hoy. Nada "por si acaso". Código simple se
lee, se revisa y se cambia más rápido que una abstracción.

**Prohibido sin un caso real que lo pida:**

| ❌ Sobreingeniería | ✅ Simple |
| :--- | :--- |
| Interfaz + clase abstracta + factory para una sola implementación (fuera de repos y clientes, que llevan interfaz por convención) | Una clase concreta |
| `IRepository<T>` / `BaseRepository<T>` genérico | El repositorio Command / Query concreto |
| MediatR, AutoMapper, `Result<T>`, buses nuevos | El mediator del equipo, mapeo explícito, excepciones tipadas |
| Handler base genérico o pipeline behaviors para un solo caso | El handler concreto |
| Options + `IValidateOptions` para un valor que nunca cambia | Una constante en `Domain/Structs/` |
| Capa de "adapters" sobre Dapper o sobre un typed `HttpClient` | Llamar directo desde el repositorio o el cliente |
| Extraer métodos o clases de 5 líneas usadas una vez | Dejarlo en el método (§1.3) |
| Utilidades, extensiones o helpers "para el futuro" | Nada. Se crean cuando aparece el segundo uso |
| Paquete NuGet nuevo para algo que .NET o el BCL ya resuelven | La API nativa |

**Cuándo sí abstraer:** cuando el mismo código aparece **por segunda vez**, o cuando el usuario lo
pide. Nunca antes.

**Chequeo antes de entregar:**

- ¿Un dev nuevo entiende el cambio en 5 minutos?
- ¿Cada archivo, clase, método y parámetro nuevo tiene un uso hoy?
- ¿Se puede borrar algo y sigue funcionando? Entonces sobra: borrarlo.
- ¿Hay una forma más simple o más clara, sabiendo ahora todo lo que se sabe? Solo en cambios no
  triviales: un arreglo obvio no se rediseña.
- ¿Lo aprobaría un staff engineer al revisar el diff?
- ¿Qué se rompe primero (dato vacío o nulo, volumen x10, red o servicio caído)? Cubierto, o
  avisado en una línea.
- ¿Hubo una corrección del usuario que sirva a sesiones futuras? Entonces `tasks/lessons.md` actualizado (§13.8).

Si la solución simple tiene un límite real (rendimiento, seguridad), elegir la simple igual y avisar
el límite en una línea. El usuario decide si vale la complejidad extra.

### 13.8 Ciclo de auto-mejora: `tasks/lessons.md`

- Después de una corrección del usuario (rechazó un enfoque, señaló un error, pidió deshacer algo),
  registrar en `tasks/lessons.md` solo lo que ayudaría a sesiones futuras: qué se hizo mal y la regla
  concreta para no repetirlo. Un tropiezo puntual de esta sesión no se vuelve regla.
- Formato de cada lección, 5 líneas cortas:

  ```markdown
  ## <tema corto, estable: si el tema vuelve, se actualiza esta entrada>
  - Qué: <lo que pasó>
  - Por qué: <causa>
  - Dónde: <archivo, comando o área>
  - Regla: <qué hacer la próxima vez>
  - Chequeo: <cómo detectarlo antes la próxima vez>
  ```

- Leer `tasks/lessons.md` al arrancar una sesión nueva sobre el mismo proyecto, antes de planificar. En
  Claude Code lo carga automáticamente el hook `SessionStart` del instalador (también después de compactar); en
  otros agentes, leerlo a mano.
- Iterar sobre las lecciones ya escritas: si una regla no bajó la tasa de errores, reformularla en vez
  de acumular reglas redundantes o contradictorias.
- Falla que se repite: antes de escribir la regla, ubicar en la conversación qué le faltó al agente. Otra
  instrucción solo arregla la última fila; las demás se arreglan fuera del texto de las reglas. "El modelo
  falló" no es un diagnóstico.

  | Lo que se ve | Qué faltó | Dónde se arregla |
  | :--- | :--- | :--- |
  | Explica cómo se hace y no lo hace | La herramienta, el comando o el permiso | Dárselo; no otra instrucción |
  | Se olvida de lo que ya hizo o decidió | Estado fuera del contexto | `odd/tasks/<feature>.md` y memoria (§13.2, §14.4) |
  | Dice "listo" y no anda | Un chequeo que no dependa de su opinión | §13.3: comando definido antes de empezar, hook de `Stop` |
  | Prueba variantes y no avanza | Un tope | §13.3: 3 intentos y reportar |
  | Edita el archivo equivocado o ignora una convención | El dato no estaba a la vista, o quedó tapado por contexto de más | Mapa del proyecto en `CLAUDE.md` / `AGENTS.md`, regla en `tasks/lessons.md` |

- Lección que vuelve aunque ya está escrita: proponer al usuario pasarla a un chequeo que falle
  (analyzer, test o paso del CI), con el arreglo escrito en el mensaje de error: el agente lo lee justo
  cuando la rompe
  ([OpenAI, feb 2026](https://openai.com/index/harness-engineering/)). El archivo de instrucciones queda como
  mapa corto de dónde está cada cosa (el de ese equipo: unas 100 líneas): uno que acumula todo tapa la tarea y
  envejece sin que nadie lo note.

### 13.9 Archivos de IA en `.gitignore`

**Regla**: todo lo relacionado con IA y agentes queda fuera del repositorio. Al empezar a trabajar
en un proyecto, el agente verifica el `.gitignore` y agrega las entradas que falten:

```gitignore
# IA / agentes (mrydex-ai)
.claude/
.agents/
.cursor/
.gemini/
.codex/
.windsurf/
.clinerules/
.opencode/
.aider*
skills/develop-back/
CLAUDE.md
CLAUDE.local.md
AGENTS.md
GEMINI.md
.cursorrules
.windsurfrules
.github/copilot-instructions.md
.mcp.json
graphify-out/
odd/tasks/
tasks/todo.md
tasks/lessons.md
tasks/brief-*.md
```

- Si aparece otra herramienta de IA con su propia carpeta o archivo de configuración, sumarlo al
  bloque.
- El instalador (`npx github:MRydex/mrydex-ai`) agrega este bloque solo cuando instala en
  el proyecto. Si graphify crea un `.gitattributes` nuevo (merge driver del grafo), también lo ignora.
  Un `.gitattributes` que ya existía no se toca. Solo suma las entradas que faltan; correrlo de nuevo
  no duplica nada.
- `.gitignore` no saca del repo lo que ya estaba commiteado. Para eso hace falta
  `git rm --cached <archivo>`, que lo borra del repo para todo el equipo en el próximo push. **El
  agente pregunta antes de correrlo.**

### 13.10 Auditoría de calidad: legibilidad, escalabilidad, eficiencia, duplicado y sin uso

Todo pedido de auditoría que no sea solo de seguridad hace esta pasada completa y corrige lo que
encuentra. Vale para la solución completa, un proyecto, una feature o el diff. Sin alcance en el
pedido: la solución completa, sin preguntar.

**Qué corre según el pedido:**

| Pedido | Corre |
| :--- | :--- |
| Auditoría a secas ("auditá", "auditá la app", "revisá todo") | Esta pasada completa + auditoría de seguridad completa red + blue + network (§11.6) |
| Solo seguridad ("auditá la seguridad", "¿es segura la app?", "pentest", "hardening") | Solo §11.6; con "solo reportá", sin editar y con `security-audit` en modo guía (regla 8) |
| Pregunta de seguridad sobre algo concreto ("¿es seguro X?") | Solo lectura: `security-audit` en modo guía, sin auditoría completa (§11.6 pasos 5 y 7), más la consulta de CVE en vivo (§11.4) |
| Solo calidad ("optimizá", "limpiá", "qué sobra", "auditá la calidad / performance") | Esta pasada + seguridad base (§11.1 y auditoría de dependencias, §11.4) |
| Calidad y seguridad juntas ("auditá la calidad y la seguridad", con o sin alcance) | Esta pasada + §11.6, sobre el alcance pedido (igual que auditoría a secas) |

**Áreas.** Cada una termina en **OK** (con evidencia `archivo:línea`), **hallazgo** o **N/A** (con
motivo). Ninguna se saltea en silencio.

| Área | Qué se busca | Herramienta |
| :--- | :--- | :--- |
| Calidad | Bugs de lógica, errores mal manejados (§7), convenciones de la skill ([checklists.md](./checklists.md)), deuda de §12 copiada, sobreingeniería (§13.7.1), handlers sin test (§10.2) | `code-review-and-quality`, `ponytail-audit`, `revisor-checklist` |
| Legibilidad y mantenimiento | Nombres que no dicen qué hacen, métodos largos o con complejidad ciclomática alta, más de 3 niveles de anidación, clases fuera del límite de §1.3 o con demasiadas dependencias inyectadas, capas que se saltean (Domain o Application que referencian Infrastructure, §1.4), números mágicos, comentarios desactualizados o que repiten el código | CA1502 (complejidad) y CA1506 (acoplamiento) en `warning` en el `.editorconfig`; `dotnet list reference` por proyecto; lectura del código |
| Escalabilidad | Lo que se rompe cuando crecen los datos, el tráfico o las instancias: endpoints de lista sin paginado, consultas que escanean la tabla (sin índice para el filtro), estado en memoria del proceso (`static`, `IMemoryCache` como fuente de verdad) que se desincroniza con varias instancias, trabajo pesado dentro del request en vez de en segundo plano, endpoints sin rate limiting (§11.2), llamadas externas sin timeout ni resiliencia (§9) | Plan de ejecución SQL, `graphify query` sobre los flujos con más datos, lectura del código |
| Eficiencia | N+1 y consultas en loop, `SELECT *` o columnas de más, falta de paginado, tracking innecesario en EF (§15.3), LINQ evaluado en memoria (§15.8), sync sobre async (`.Result`, `.Wait()`), `CancellationToken` no propagado, cache que falta o que no se invalida (§5.3), `HttpClient` sin factory (§9), búsquedas dentro de loops (§15.8), allocations en caminos calientes | `performance-optimization`, plan de ejecución SQL, logs de duración |
| Código duplicado | Handlers, queries, validaciones y mapeos copiados | `npx jscpd src --format csharp --min-tokens 50 --reporters console --ignore "**/bin/**,**/obj/**"`; duplicaciones de SonarCloud si el proyecto lo tiene |
| Dependencias | Vulnerabilidades (directas y transitivas), paquetes deprecados o sin uso | `dotnet list package --vulnerable --include-transitive`, `--deprecated`, `--outdated` (informativo) |
| Código sin uso | Usings, miembros privados, parámetros, variables, tipos públicos (handlers, requests, validators, repositorios, DTOs), SPs y queries que nadie llama, secciones de `appsettings` sin `Options`, registros de DI sin consumidor, paquetes NuGet | `dotnet format style --verify-no-changes` con IDE0005, IDE0051, IDE0052 e IDE0060 en `warning` en el `.editorconfig` (en `info`, su default, no se reportan); warnings `CS0168` / `CS0219` / `CS0414` del build; tipos públicos: grafo + búsqueda de referencias |
| Instrucciones de agentes | `CLAUDE.md`, `AGENTS.md`, `.claude/` (rules, skills, commands, agents): reglas pensadas para modelos viejos, referencias a archivos o comandos que no existen, instrucciones que se contradicen (el modelo elige una al azar), `CLAUDE.md` de más de 200 líneas. N/A si el repo no los tiene | `/claude-api prompt-audit` en Claude Code (informe + diff propuesto; aplica solo si se pide); en otros agentes, la misma revisión a mano |

**Pasos:**

1. **Orientar con `grep -rl`** para mapear usos (`graphify query` solo sin nombre conocido). Un símbolo sin
   referencias es candidato, no prueba.
2. **Correr las herramientas** (gratis, sin paquetes nuevos en la solución) y revisar a mano lo que no
   ven. Si el `.editorconfig` no tiene esas IDE y CA en `warning`, agregarlas para la auditoría y
   revertirlo al terminar, salvo que el usuario quiera dejarlas. En un pedido de solo lectura no se toca:
   esas áreas se revisan a mano y el reporte lo dice. Calidad y eficiencia se leen en el
   código, no solo en el reporte de una herramienta.
3. **Verificar cada candidato** antes de reportarlo o borrarlo. Uso dinámico que las herramientas no
   ven: registro por assembly scanning (handlers, validators, `ApplyConfigurationsFromAssembly`),
   reflexión, propiedades mapeadas por nombre (Dapper, EF, serialización JSON), métodos de hub
   SignalR invocados por el cliente (§16), endpoints consumidos por el front. Falso positivo: se
   descarta, no se reporta.
4. **Reporte** con la tabla de cobertura por área y una fila por hallazgo: categoría, `archivo:línea`,
   evidencia, acción y riesgo. Orden: bugs, paquetes sin uso (supply chain, §11.4), eficiencia con
   impacto medible, reglas de negocio duplicadas, el resto.
5. **Corregir**, en tandas chicas (§13.4) y sin cambiar comportamiento:
   - Vulnerabilidades: corregirlas siempre (§11.4). Subir a la versión con fix dentro de la misma
     mayor; transitivo vulnerable: fijar la versión segura como referencia directa o en
     `Directory.Packages.props`. Versión mayor o reemplazo de paquete se pregunta antes. Después:
     `dotnet restore`, `dotnet build`, `dotnet test` y la auditoría de nuevo hasta que no quede nada
     corregible. Lo que no tiene fix se reporta con la salida propuesta.
   - Código sin uso verificado: borrarlo, no comentarlo. Paquete sin uso: `dotnet remove package` y
     auditoría de dependencias (§11.4).
   - Duplicados: unificar en la capa que corresponde (§13.7.1), sin genéricos ni capas nuevas "por si
     acaso".
   - Eficiencia: aplicar la regla de §5, §9 o §15 que corresponde, la solución más simple. Medir antes
     y después cuando se pueda (duración de la query, cantidad de roundtrips). Priorizar por
     impacto medido (camino caliente, volumen, frecuencia); una micro-optimización que empeora la
     legibilidad sin ganancia medible no se aplica.
   - Legibilidad y mantenimiento: renombrar, aplanar anidación (guard clauses) y partir solo lo que
     supera el límite de §1.3, sin cambiar comportamiento y con `dotnet test` en verde.
     Dependencia entre capas al revés: mover la interfaz a Application (§1.4).
   - Preguntar antes, todo junto y una sola vez (§13.6): endpoints o contratos públicos sin uso visto
     (los puede usar otro cliente), cambios de esquema o SPs, refactors de más de ~400 líneas.
   - Pedido de solo lectura ("solo revisá", "no toques nada"): solo el reporte.
   - Tras cada tanda: `dotnet build`, `dotnet test` en verde, `ponytail-review` y
     `revisor-checklist` si la tanda toca 3+ archivos (§13.3).
6. **Escala.** Barrido por área en subagentes en paralelo si cumple §14.3.4. 5+ unidades
   independientes (ej. un proyecto o feature por unidad): proponer `/batch <instrucción>`.

### 13.11 Gotchas de build y entorno

Falsos errores que no se diagnostican como bug del código:

- `MSB3021` / `MSB3027` (dll bloqueada): la API está corriendo en Visual Studio. Compilar a otra
  carpeta con `dotnet build -p:OutDir=<carpeta-temporal>\`. Nunca matar procesos del usuario.
- `MSB3073` en un target post-build que usa `$(SolutionDir)` al compilar un `.csproj` suelto:
  `-p:SolutionDir="<ruta-de-la-solucion>\"`. Si el build incremental dice éxito sin compilar, `-t:Rebuild`.
- `MSB4278` en `.sqlproj`: no compila con `dotnet` CLI (necesita MSBuild de Visual Studio). Compilar los
  `.csproj` y avisar que el `.sqlproj` no se compiló.
- Un `PreBuild` que copia `appsettings.<Config>.json` sobre `appsettings.json` pisa la config local al
  compilar en otra configuración: avisar antes de compilar `Release`.
- Development valida el grafo de DI al arrancar (`ValidateOnBuild`): levantar la API detecta registros
  faltantes que el build no ve. HTTPS local: `dotnet dev-certs https --trust`.
- IIS `500.30` sin eventos útiles: `stdoutLogEnabled="true"` en `web.config`, crear `logs\` y darle
  permiso al pool (`icacls .\logs /grant "IIS AppPool\<pool>:(OI)(CI)M"`). Volver a `false` al terminar.
- Finales de línea: `sed -i` en Git Bash sobre un repo CRLF deja LF y el diff marca el archivo entero.
  Editar con el editor o Python, o pasar `unix2dos`. Si el repo no lo fija, proponer (no aplicar sin
  pedido, §13.5) `.gitattributes` (`* text=auto`, `*.cs text eol=crlf`) o `end_of_line` en `.editorconfig`.
