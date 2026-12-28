## 11. Orquestación del flujo de trabajo

Cómo encara el agente una tarea de principio a fin: qué mirar antes de tocar código, cuándo planificar,
cómo verificar antes de decir "terminado" y cómo aprender de las correcciones. No repite [14-agent-efficiency.md](./14-agent-efficiency.md)
(modo de comunicación, consulta a otros agentes, reparto orquestador/subagentes): eso vive ahí.

Índice: [11.1](#111-explorar-antes-de-editar) Explorar antes de editar ·
[11.2](#112-plan-para-tareas-no-triviales) Plan para tareas no triviales ·
[11.3](#113-verificación-antes-de-dar-por-terminado) Verificación antes de "terminado" ·
[11.4](#114-commits-pequeños-y-acotados) Commits pequeños ·
[11.5](#115-no-ampliar-el-alcance) No ampliar el alcance ·
[11.6](#116-preguntar-todo-lo-necesario-una-sola-vez-antes-de-empezar) Preguntar todo antes de empezar ·
[11.7](#117-causa-raíz-y-simplicidad) Causa raíz, simplicidad y sin sobreingeniería ·
[11.8](#118-ciclo-de-auto-mejora-taskslessonsmd) Ciclo de auto-mejora ·
[11.9](#119-auditoría-de-calidad-legibilidad-escalabilidad-eficiencia-duplicado-y-sin-uso) Auditoría de calidad.

### 11.1 Explorar antes de editar

- Un pedido de solo lectura (pregunta, explicación, revisión, "¿cómo funciona X?") **sigue siendo de
  solo lectura**: se responde sin editar archivos. Si la respuesta sugiere un cambio, proponerlo en una
  línea y esperar a que el usuario lo pida.
- Antes de tocar un archivo: leer lo que se edita con su contexto (no solo la línea del pedido) y revisar quién lo usa
  (callers, tipos relacionados). Editar a ciegas sobre un fragmento genera regresiones que el
  diff no deja ver.
- Quién lo usa se busca con `grep` por el símbolo **y** por el texto con que otros lo nombran: ruta, selector,
  clave i18n, variable o token de CSS, símbolo exportado en `public-api.ts`. El grep por símbolo no ve strings
  ni nombres armados en tiempo de ejecución. Si lo tocado es un contrato con el back o una librería que usa otra
  app, y ese proyecto está en el workspace o en una carpeta hermana, se busca ahí también, solo leyendo y solo
  por lo tocado. Si no está a mano, el reporte lo dice ("consumidores fuera de alcance: no verificados").
- Buscar la convención ya usada en el módulo/feature (naming, estructura, forma de resolver un caso
  parecido) antes de imponer un patrón propio nuevo.
- Si el pedido es ambiguo sobre **qué** archivos toca, localizar primero (búsqueda por símbolo, grep) y
  confirmar el alcance real antes de escribir una línea.
- La exploración pesada (repos grandes, buscar en múltiples carpetas) se delega a un subagente barato;
  ver [14-agent-efficiency.md](./14-agent-efficiency.md) §14.3.

### 11.2 Plan para tareas no triviales

**Protocolo** (ODD, el mismo de gentle-ai), en cada pedido:

1. **Autorizar**: ¿el pedido autoriza un cambio? Explicar, investigar o proponer queda en solo lectura.
2. **Explorar** el código y los requisitos antes de escribir, en proporción al pedido (§11.1).
3. **Resolver dudas**: las que cambian el resultado se preguntan juntas, una vez (§11.6). Sin decisión humana
   pendiente, se sigue.
4. **Clasificar** chica o grande (tabla de abajo).
5. **Registrar antes de escribir**: en una tarea grande, el documento (y, con memoria instalada, su copia en Engram) existe antes del
   primer cambio de código. Avisar en una línea la ruta y cuántas tasks tiene.
6. **Implementar tarea por tarea** (abajo).
7. **Cerrar**: reportar el resultado verificado, cada chequeo fallado o pendiente y el siguiente paso.

**Clasificar**: la pregunta es si la tarea se puede **retomar en otra sesión solo con el pedido y `git diff`**.
La cantidad de archivos, comandos o arreglos no decide, ni que el usuario pida una lista de pasos.

| Clase | Criterio | Cómo se trabaja |
| :--- | :--- | :--- |
| **Chica** | Se entiende, el riesgo está acotado y se retoma con el pedido + `git diff` (un arreglo, un ajuste de un componente, un rename) | Directo, sin documento de tarea. Subagentes solo si cumplen §14.3.4 |
| **Grande** | No se retoma sin más contexto: decisiones de diseño, varias etapas, pasos que dependen de otros, más de una sesión | Documento de tarea en `odd/tasks/<feature>.md` antes de programar |

**Documento de tarea** (`odd/tasks/<feature>.md`, un archivo por feature con nombre en kebab-case: varias features
en curso conviven sin pisarse). Es la especificación que leen los subagentes:

```markdown
# <feature>
L1: <pedido del usuario, literal, sin resumir>
Runner: <build y lint del repo, ej. `ng build` + `ng lint`>
Rama: <rama de trabajo>

## Specs
- S1: <comportamiento esperado; textos, mensajes de error y ejemplos citados literal>
  - Acepta: <criterio verificable> — Chequeo: <build, lint o prueba en el navegador que lo muestra>

## Tasks
- [ ] T1 (S1) — ruta: inline | <subagente> — riesgo: trivial | medio | alto — commit: <hash o "sin commit">

## Log
- <fecha> T1 hecho: <evidencia observada, decisión y su porqué, archivos tocados>
- <fecha> Bloqueo: <qué falta y quién lo decide>
```

- `L1` guarda el pedido literal: es la referencia para no ampliar el alcance (§11.5). Correcciones del usuario,
  evidencia y motivos se agregan al `Log`; `Log` va siempre último.
- Cada task apunta a sus specs y lleva su riesgo (§11.3). Unas 400 líneas escritas por task es una guía para
  planificar, no un criterio de aceptación: la task se corta por comprensión, riesgo y facilidad de retomar.
- Un cambio de requisito reescribe solo la spec afectada y reabre solo su task. Agregar o reabrir una task lleva
  su motivo en el `Log`. La lista no se reescribe entera.
- **Tarea por tarea**: terminar, verificar y anotar una antes de la siguiente. Cada task se define con su
  criterio de hecho **antes** de programarla (un chequeo que se pueda correr o mirar), y no se cierra hasta
  pasarlo. **Probar primero, sin archivos de test** (§8: ningún `*.spec.ts` ni `*.test.ts` salvo que el usuario
  los pida, pero todo se prueba): antes de cambiar, el chequeo de la spec muestra el bug o la falta (en la app,
  consola o red, §8.3); después, el mismo chequeo muestra lo esperado, con build y lint en verde. Es el RED y GREEN
  de back sin guardar el test. Nunca inventar un runner.
- Una task se marca solo con evidencia observada (el comando y su salida, o lo que se vio) y su línea guarda el
  commit. El commit lo decide el usuario (§11.4): hasta entonces, `commit: sin commit`.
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
  `git log` / `git status`, y el build antes de seguir. Al comparar archivo y copia, un `[omitido]` no cuenta como
  diferencia; si difieren en otra cosa, no pisar ninguna: lo que muestra el repo decide, y si no alcanza, se
  muestran las dos versiones y se pregunta.
- **Cerrar la feature**: cada spec con su veredicto y su evidencia; la copia de Engram se guarda por última vez con
  `[CERRADA]` en el título, la línea `Estado: CERRADA` al principio del contenido y la decisión principal en una
  línea (una búsqueda no la muestra como pendiente), y recién después se borra el archivo.
- Un plan no trivial se relee de forma crítica (o se valida con el usuario cuando la tarea lo amerita)
  antes de arrancar la implementación: cambiar de rumbo después de escribir código sale más caro que
  ajustar el plan a tiempo.
- Si a mitad de camino una asunción del plan resulta falsa (la API no se comporta como se pensaba, el
  alcance real es otro), **parar y replanificar** en el momento, no seguir forzando el plan original.

### 11.3 Verificación antes de dar por "terminado"

- Nunca marcar una tarea como terminada sin probar que funciona: `ng build` y lint sin errores y, salvo en riesgo
  trivial (§11.3), prueba manual del flujo en la app (ver [08-sin-tests.md](./08-sin-tests.md) §8.3). Sin archivos de test, pero siempre probado.
- Releer el propio código no es verificar. El fallo más repetido en las trazas de un agente de código
  ([LangChain, feb 2026](https://www.langchain.com/blog/improving-deep-agents-with-harness-engineering)): escribe la solución,
  la relee, le parece bien y corta. Antes de reportar se corre el chequeo contra lo pedido (el pedido literal y
  las specs de §11.2), no contra lo que se escribió.
- Si el bug o la feature tiene un caso reproducible (error en consola, log de producción, pasos en la
  UI), demostrar que ahora desaparece — no alcanza con "debería andar".
- **Regresión: lo que ya andaba sigue andando.** Probar el caso nuevo no alcanza. Antes de editar se anota
  quién usa lo que se toca (los callers de §11.1: otras pantallas que usan el componente, el servicio, el
  pipe, el modelo o el estilo compartido; `grep -rl` del selector o del símbolo) y, salvo en riesgo trivial, al
  terminar se vuelve a recorrer eso en la app, no solo el flujo del pedido. Cambio en `shared/`, en un interceptor, un guard, una
  ruta o un estilo global: se prueba al menos una pantalla de cada feature que lo usa. También conectan una ruta
  (deep links guardados y redirect de la ruta vieja), un provider (pasar de `providedIn: 'root'` a los
  `providers` de un componente, o al revés, cambia cuántas instancias hay), la forma de un signal o un servicio
  compartido, una clave i18n, un token de diseño y la API pública de una librería (se prueba una app que la
  consume). Cambio en un `Request`, un `Response` o un mapper: se revisan todos los servicios y pantallas que
  usan ese tipo y se contrasta con el back (campo, nulabilidad, enum). Sin archivos de test, la regresión es
  manual (§8.3) y se compara contra el estado previo: antes de editar se anotan los pasos y el resultado actual
  de una pantalla vecina (captura, si el agente maneja el navegador); al terminar se repite y se compara. El
  reporte nombra qué pantallas y consumidores se volvieron a probar, cuáles no y por qué (sin acceso, sin
  entorno, fuera de alcance).
- **No bajar la vara para llegar a verde.** Un build o un lint que falla se arregla en el código, no en el
  chequeo: nada de `eslint-disable`, `@ts-ignore` o `@ts-expect-error` nuevos para tapar el error, regla
  apagada en `eslint.config.*`, `strict` o `strictTemplates` aflojado en `tsconfig`, ni `any` o `as` para
  callar al compilador. Si la regla no aplica a ese caso, se dice en el reporte con el motivo.
- **Reportar lo que no se verificó.** "Build OK" es falso si se salteó lint o la prueba manual: cada
  chequeo que no se corrió o no se pudo correr se dice en el reporte, con el motivo.
- Build que no corre por el entorno (no por el código): `npx ngc -p tsconfig.app.json --noEmit`
  chequea tipos y templates; se reporta el bloqueo con el error exacto.
- Un chequeo en verde prueba una sola cosa: el reporte dice qué cubrió y qué no (el build no prueba
  el flujo en la UI; la prueba manual de un caso no prueba los demás). La evidencia va primero: el
  comando que se corrió y su salida, después el resumen.
- Errores preexistentes: el build y el lint se juzgan por los errores **nuevos** del cambio. Los
  viejos se reportan en una línea, no se arreglan fuera de alcance (§11.5) y no sirven de excusa
  para dejar uno nuevo.
- Tope de reintentos: si el mismo error de build o lint sigue después de **3 intentos** de corrección, parar,
  anotarlo como `Bloqueo` en el `Log` (§11.2; sin documento, en el reporte) con el error exacto y lo probado, y reportarlo. No seguir probando
  variantes a ciegas. Girar en círculo corta igual, aunque el error cambie: el mismo archivo editado varias
  veces sin que ningún chequeo avance pide releer el pedido y el plan y cambiar de enfoque, no otra variante.
- Ante un arreglo que se siente parche: preguntarse si resuelve la causa raíz (§11.7) o solo tapa el
  síntoma.
- **Un arreglo cubre todas las entradas al estado que arregla.** Antes de escribirlo, listar por dónde
  se llega a ese estado: alta y edición, carga inicial y recarga, URL directa y navegación interna,
  valor que entra por `input()` y por servicio. Al revisar, leer la función entera y sus hermanas (la
  otra rama del `@switch` o del `if`, el alta junto a la edición), no solo las líneas del diff.
- **Estado derivado o guardado: qué lo invalida.** Por cada cache, `Map` o signal con un valor
  calculado que el cambio agrega o usa: qué pasa cuando la entrada cambia y cuando desaparece (ítem
  borrado, logout, cambio de ruta). Un `Map` indexado por algo que va y viene necesita su borrado.
- **Un fallo silencioso pesa un nivel más.** Si el cambio puede fallar sin error a la vista (`catch`
  vacío, valor por defecto que tapa un dato faltante), se revisa con el riesgo de arriba. Un script o
  una automatización falla cerrado: salida cortada, timeout o comando fallido nunca se lee como "nada
  que hacer".
- Antes de reportar el cambio, releer el diff completo (no solo el archivo pedido): código muerto,
  imports sin usar, `console.log` de depuración, HTML o código comentado, un tipo quitado o pasado
  a `any` para que compile, o el error original sin resolver de fondo no deberían llegar a revisión.
- Código muerto: borrar solo lo que el propio cambio dejó sin uso (imports, variables, métodos). El
  código muerto que ya existía se reporta en una línea y no se toca (§11.5).

**Revisión según el riesgo**. El cambio se congela antes de
revisarlo: la revisión no agrega features.

| Riesgo | Cuándo | Revisión |
| :--- | :--- | :--- |
| **Trivial** | No cambia comportamiento: textos visibles, estilos SCSS sin selectores ni mixins nuevos, HTML estático (sin bindings ni control flow), rename mecánico, comentarios, formato | Releer el diff + build/lint + tabla rápida de §15.2 |
| **Medio** | Todo lo demás: lógica de componente o servicio, bindings, formularios, rutas, SCSS nuevo | Lo anterior + `ponytail-review` sobre el diff |
| **Alto** | Auth, tokens, interceptores, permisos, datos sensibles, `package.json`, borrar o migrar datos | Lo anterior + revisor independiente (`revisor-checklist` o `/code-review`; en auth, también `revisor-auth`) + revisión ofensiva profunda con la skill del área (§15.14, tabla de skills) |

- El revisor independiente recibe el pedido (`L1`), las specs y el diff; no el razonamiento de quien
  lo escribió. Así juzga contra lo pedido y no hereda sus supuestos.

- **Doble juez**, solo en riesgo alto con mucho en juego (auth,
  migración de datos, interceptor de tokens): dos revisores independientes en paralelo, que no ven el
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
- "Terminado" es un chequeo que pasa o falla, definido antes de empezar: `ng build` y lint en verde, más la prueba en el navegador del flujo tocado (sin archivos de test: §8).
- Hook de `Stop` que corre esos chequeos: salir con 2 y el detalle por stderr devuelve al agente a corregir; con 1,
  Claude Code lo toma como hook roto y el agente termina igual. Con tope de 3 vueltas, para que un chequeo que no
  puede pasar no retenga la sesión.
- El merge lo deciden el CI y las reglas de la rama (PR obligatorio, job requerido por nombre, `CODEOWNERS` sobre los
  archivos que deciden qué pasa), no la sesión: un hilo de Project en la nube no carga las reglas `deny` ni los hooks
  del repo.
- `.claude/` está en `.gitignore` (§10.9): compartir `.claude/settings.json` con el equipo pide una excepción, que
  decide el usuario. Sin ella, las reglas van en el `settings.json` de cada persona.

### 11.4 Commits pequeños y acotados

- Un commit = un cambio lógico coherente (una corrección, una feature chica, un refactor). No mezclar
  refactor y feature en el mismo commit: dificulta el review y el revert selectivo.
- Tamaño: unas **400 líneas escritas** por commit como máximo. Una tarea grande se parte en varios
  commits, uno por tarea (o grupo de tareas) del documento de §11.2.
- Un cambio de riesgo alto (§11.3) va en su propio commit, sin mezclar con el resto.
- El mensaje describe el **por qué** del cambio; el **qué** ya lo muestra el diff.
- Si una tarea terminó tocando módulos sin relación entre sí, separarlos en commits distintos aunque se
  hayan hecho en la misma sesión de trabajo.

#### 11.4.1 Nombre de ramas

Formato `tipo/nombre-tarea`, igual en front y back:

- `features/nombre-tarea`: funcionalidad nueva.
- `bugs/nombre-tarea`: corrección de un error encontrado en desarrollo o pruebas.
- `hotfix/nombre-tarea`: corrección urgente sobre producción.
- Puede haber otros tipos: siguen el mismo formato `tipo/nombre-tarea`. Antes de inventar uno, mirar los
  que ya usa el repo (`git branch -r`).

Minúsculas, palabras separadas por guiones, sin espacios ni tildes, corto y descriptivo
(`features/login-con-pin`). Si el repo ya usa otra convención, se sigue la del repo. Si una skill externa
(`git-workflow-and-versioning`) propone otro formato, gana este.

### 11.5 No ampliar el alcance

- Resolver exactamente lo pedido, aunque la skill prefiera otro enfoque: hacerlo y proponer la
  alternativa en una línea. No reescribir la arquitectura por cuenta propia.
- Respetar el estilo del archivo que se edita (nombres, formato, forma de los comentarios), aunque se
  haría distinto. No reformatear ni "mejorar" líneas vecinas que la tarea no toca.
- Si en el camino aparece otro problema (bug ajeno a la tarea, código
  mejorable, TODO viejo), anotarlo y reportarlo — no arreglarlo de paso dentro del mismo cambio.
- Un refactor "ya que estamos" que no hace falta para la tarea pedida se propone aparte, no se aplica
  sin que el usuario lo pida.
- Excepción: un cambio mínimo indispensable para que la tarea pedida compile o funcione (ej. ajustar un
  tipo que rompe con el cambio) sí entra en el mismo commit, documentado en el mensaje.
- Antes de reportar, el diff se recorre bloque por bloque y cada cambio tiene su razón: lo pide el pedido,
  lo exige un error que se reprodujo (build, lint, consola, el bug del pedido o una regresión vista en la app
  durante la prueba de §11.3), o lo exige otra regla de esta skill para que lo pedido funcione (provider,
  ruta, contrato con la API; el reporte nombra la sección). Un test que ya existía también cuenta; no se crea uno para justificar un cambio
  ([08](./08-sin-tests.md)). Un cambio sin razón no entra: se revierte o se propone aparte. Vale igual para
  una implementación y para un fix.

### 11.6 Preguntar todo lo necesario, una sola vez, antes de empezar

- Antes de una tarea no trivial (§11.2), identificar **todo** lo que falta saber para hacerla bien:
  alcance, comportamiento esperado, casos borde, restricciones, preferencias entre caminos válidos.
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
  documentación), mostrar las dos con su ubicación y preguntar. Nunca promediarlas ni elegir una en
  silencio.
- No preguntar por algo que el agente puede resolver solo con la información del repo: convención ya
  usada en un archivo similar, tipo ya definido, patrón ya aplicado en otro módulo.
- Reporte de bug con evidencia (error, log, pasos en la UI, pipeline que falla): ir directo a
  reproducirlo y a la causa raíz (§11.7), sin pedir guía. Preguntar solo si no hay forma de
  reproducirlo. Si el arreglo resulta grande, igual lleva el plan de §11.2.
- Preguntar cuando: la decisión es de negocio o producto (qué debe mostrar la UI, qué regla aplica),
  hay ambigüedad real entre dos caminos técnicos válidos sin una convención del equipo que desempate, o
  la acción es irreversible/riesgosa (borrar datos, `push --force`, romper un contrato público de API).
- Al preguntar, proponer una opción por defecto razonada en vez de una pregunta abierta: "¿Uso X o
  dejo Y? Recomiendo X porque [razón corta]" avanza más rápido que "¿Qué hago acá?".

### 11.7 Causa raíz y simplicidad

- Buscar la causa raíz del problema, no el parche que lo esconde. Un arreglo temporal solo se acepta si
  queda documentado como tal (comentario + motivo) y no se presenta como solución definitiva.
- Cambio mínimo necesario: tocar solo lo que la tarea requiere. Reescribir alrededor "para dejarlo
  prolijo" es scope creep (§11.5), no una mejora gratis.
- Lo que un comando puede responder lo responde el comando: contar, buscar usos, validar tipos,
  formatear y comparar los resuelven `grep`, `graphify query`, el compilador o un script; el
  modelo queda para las decisiones de criterio.
- Los límites de tamaño de archivo y la regla anti-monolito (componentizar en vez de acumular
  responsabilidades) ya están definidos en [01-project-structure.md](./01-project-structure.md) §1.4: no
  se repiten acá.

#### 11.7.1 Sin sobreingeniería

**Regla**: la solución más simple que resuelve lo pedido hoy. Nada "por si acaso". Código simple se
lee, se revisa y se cambia más rápido que una abstracción.

**Prohibido sin un caso real que lo pida:**

| ❌ Sobreingeniería | ✅ Simple |
| :--- | :--- |
| Interfaz + clase abstracta + factory para una sola implementación | Una clase o función |
| `InjectionToken` / `useFactory` para un valor que nunca cambia | Una constante exportada |
| Servicio "genérico" (`BaseCrudService<T>`) para un solo endpoint | El servicio concreto |
| Componente configurable con 8 inputs para un único uso | El componente concreto |
| Partir en subcomponentes un template chico o usado una sola vez | Dejarlo en el template del padre (§1.4) |
| Capa de "adapters" o "repositories" sobre `HttpClient` / `httpResource` | Llamar directo desde el servicio |
| Store propio (estilo NgRx) para estado de una pantalla | Signals en el componente o en su servicio |
| Utilidades, tipos o helpers "para el futuro" | Nada. Se crean cuando aparece el segundo uso |
| Librería nueva para algo que Angular o la plataforma ya resuelven | La API nativa |

**Cuándo sí abstraer:** cuando el mismo código aparece **por segunda vez** (§1.5, §7.10), o cuando el
usuario lo pide. Nunca antes.

**Chequeo antes de entregar:**

- ¿Un dev nuevo entiende el cambio en 5 minutos?
- ¿Cada archivo, clase, input y parámetro nuevo tiene un uso hoy?
- ¿Se puede borrar algo y sigue funcionando? Entonces sobra: borrarlo.
- ¿Hay una forma más simple o más clara, sabiendo ahora todo lo que se sabe? Solo en cambios no
  triviales: un arreglo obvio no se rediseña.
- ¿Lo aprobaría un staff engineer al revisar el diff?
- ¿Qué se rompe primero (dato vacío o nulo, volumen x10, red o servicio caído)? Cubierto, o
  avisado en una línea.
- ¿Hubo una corrección del usuario que sirva a sesiones futuras? Entonces `tasks/lessons.md` actualizado (§11.8).

Si la solución simple tiene un límite real (rendimiento, seguridad), elegir la simple igual y avisar
el límite en una línea. El usuario decide si vale la complejidad extra.

### 11.8 Ciclo de auto-mejora: `tasks/lessons.md`

- Después de una corrección del usuario (rechazó un enfoque, señaló un error, pidió deshacer algo),
  registrar en `tasks/lessons.md` solo lo que ayudaría a sesiones futuras: qué se hizo mal y la regla
  concreta. Un tropiezo puntual de esta sesión no se vuelve regla.
- Formato de cada lección, 5 líneas cortas (más una opcional):

  ```markdown
  ## <tema corto, estable: si el tema vuelve, se actualiza esta entrada>
  - Qué: <lo que pasó>
  - Por qué: <causa>
  - Dónde: <archivo, comando o área>
  - Regla: <qué hacer la próxima vez>
  - Chequeo: <cómo detectarlo antes la próxima vez>
  - Skill: <§ donde iría>  ← solo si vale para cualquier proyecto, no solo para este repo
  ```

- La línea `Skill:` marca candidatas para subir a la skill del equipo. Buscarlas con
  `grep -n "^- Skill:" tasks/lessons.md`; el usuario decide cuáles se suman.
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
  | Se olvida de lo que ya hizo o decidió | Estado fuera del contexto | `odd/tasks/<feature>.md` y memoria (§11.2, §14.4) |
  | Dice "listo" y no anda | Un chequeo que no dependa de su opinión | §11.3: comando definido antes de empezar, hook de `Stop` |
  | Prueba variantes y no avanza | Un tope | §11.3: 3 intentos y reportar |
  | Edita el archivo equivocado o ignora una convención | El dato no estaba a la vista, o quedó tapado por contexto de más | Mapa del proyecto en `CLAUDE.md` / `AGENTS.md`, regla en `tasks/lessons.md` |

- Lección que vuelve aunque ya está escrita: proponer al usuario pasarla a un chequeo que falle
  (regla de lint o paso del CI), con el arreglo escrito en el mensaje de error: el agente lo lee justo
  cuando la rompe
  ([OpenAI, feb 2026](https://openai.com/index/harness-engineering/)). El archivo de instrucciones queda como
  mapa corto de dónde está cada cosa (el de ese equipo: unas 100 líneas): uno que acumula todo tapa la tarea y
  envejece sin que nadie lo note.

---

### 11.9 Auditoría de calidad: legibilidad, escalabilidad, eficiencia, duplicado y sin uso

Todo pedido de auditoría que no sea solo de seguridad hace esta pasada completa y corrige lo que
encuentra. Vale para la app completa, una feature, una carpeta o el diff. Sin alcance en el pedido: la
app completa (`src/`; en un workspace de librerías, `projects/<lib>/src` y `tsconfig.lib.json` en lugar de
`tsconfig.app.json`), sin preguntar.

**Qué corre según el pedido:**

| Pedido | Corre |
| :--- | :--- |
| Auditoría a secas ("auditá", "auditá la app", "revisá todo") | Esta pasada completa + auditoría de seguridad completa red + blue + network (§15.14) |
| Solo seguridad ("auditá la seguridad", "¿es segura la app?", "pentest", "hardening") | Solo §15.14; con "solo reportá", sin editar y con `security-audit` en modo guía (regla 8) |
| Pregunta de seguridad sobre algo concreto ("¿es seguro X?") | Solo lectura: `security-audit` en modo guía, sin auditoría completa (§15.14 pasos 5 y 7), más la consulta de CVE en vivo (§15.10) |
| Solo calidad ("optimizá", "limpiá", "qué sobra", "auditá la calidad / performance") | Esta pasada + seguridad base (tabla de §15.2 y `npm audit`, §15.10) |
| Calidad y seguridad juntas ("auditá la calidad y la seguridad", con o sin alcance) | Esta pasada + §15.14, sobre el alcance pedido (igual que auditoría a secas) |

**Áreas.** Cada una termina en **OK** (con evidencia `archivo:línea`), **hallazgo** o **N/A** (con
motivo). Ninguna se saltea en silencio.

| Área | Qué se busca | Herramienta |
| :--- | :--- | :--- |
| Calidad | Bugs de lógica, errores sin manejar, convenciones de la skill ([checklists.md](./checklists.md)), sobreingeniería (§11.7.1) | `code-review-and-quality`, `ponytail-audit`, `revisor-checklist` |
| Legibilidad y mantenimiento | Nombres que no dicen qué hacen, funciones largas o con más de 3 niveles de anidación, archivos fuera del límite de §1.4, `any` y tipos débiles, números mágicos, comentarios desactualizados o que repiten el código, imports circulares, features que importan internos de otra en vez de su API pública | `npx madge --circular --extensions ts src`; con ESLint en el proyecto: `npx eslint src --rule "complexity: [warn, 10]" --rule "max-depth: [warn, 3]"`; lectura del código |
| Escalabilidad | Lo que se rompe cuando crecen los datos, los usuarios o el equipo: listas o tablas que traen todo sin paginar o sin virtual scroll (§9.9), algoritmos O(n²) sobre colecciones que crecen (§9.10), estado global para datos de una sola pantalla, polling donde hace falta push (§16), features no lazy que agrandan el bundle inicial (§9.6), límites entre microfrontends (§17) | `graphify query` sobre los flujos con más datos, budgets de `ng build` (§9.8), lectura del código |
| Eficiencia | Bundle fuera de budget (§9.8), rutas no lazy (§9.6), falta de `@defer` (§9.3), `@for` sin `track` estable (§9.4), `computed` caro o funciones en el template (§9.10), leaks (§9.11), imágenes sin `NgOptimizedImage` (§9.5), requests repetidas o en cascada, búsquedas dentro de loops en caminos calientes (§9.10) | `performance-optimization`, `ng build --stats-json`, Lighthouse |
| Código duplicado | Componentes, lógica, templates y estilos copiados | `npx jscpd src --min-tokens 50 --reporters console` |
| Dependencias | Vulnerabilidades (runtime y dev), paquetes deprecados o sin uso | `npm audit --omit=dev`, `npm audit`, `npm outdated` (informativo), `npx knip` |
| Código sin uso | Archivos, exports, componentes, servicios, dependencias, imports standalone, variables, parámetros, clases SCSS | `npx knip`, `ng build` (diagnóstico `unusedStandaloneImports`), `npx tsc --noEmit -p tsconfig.app.json --noUnusedLocals --noUnusedParameters`, `grep` de cada clase del `.scss` en su template |
| Instrucciones de agentes | `CLAUDE.md`, `AGENTS.md`, `.claude/` (rules, skills, commands, agents): reglas pensadas para modelos viejos, referencias a archivos o comandos que no existen, instrucciones que se contradicen (el modelo elige una al azar), `CLAUDE.md` de más de 200 líneas. N/A si el repo no los tiene | `/claude-api prompt-audit` en Claude Code (informe + diff propuesto; aplica solo si se pide); en otros agentes, la misma revisión a mano |

**Pasos:**

1. **Orientar con `grep -rl`** para mapear usos (`graphify query` solo sin nombre conocido). Un símbolo sin
   referencias es candidato, no prueba.
2. **Correr las herramientas** (gratis, con `npx`, sin sumarlas al `package.json`) y revisar a mano lo
   que no ven: calidad y eficiencia se leen en el código, no solo en el reporte de una herramienta.
   Si el proyecto ya las tiene como script (`"knip": "knip"`, `"jscpd": "jscpd src"`), usar
   `npm run knip` y `npm run jscpd`: corren la versión fijada en el lockfile y la configuración del
   repo (`knip.json`, `.jscpd.json`).
3. **Verificar cada candidato** antes de reportarlo o borrarlo. Uso dinámico que las herramientas no
   ven: rutas lazy (`loadComponent`, `loadChildren`), `providers`, selectores en templates, `exposes`
   de Native Federation (§17), claves de `environment`, API pública de una librería. Falso positivo:
   se descarta, no se reporta.
4. **Reporte** con la tabla de cobertura por área y una fila por hallazgo: categoría, `archivo:línea`,
   evidencia, acción y riesgo. Orden: bugs, dependencias sin uso (bundle y supply chain), eficiencia
   con impacto medible, lógica duplicada, el resto.
5. **Corregir**, en tandas chicas (§11.4) y sin cambiar comportamiento:
   - Vulnerabilidades: corregirlas siempre, primero las de runtime (§15.10). `ng update` de Angular
     dentro de su major, `npm audit fix` y `overrides` para lo que siga; `--force`, cambio de major de
     Angular, override que salta de major o reemplazar el paquete se pregunta antes. Después:
     `npm ci`, build, prueba manual de lo que usa el paquete y `npm audit` de nuevo hasta que no quede
     nada corregible. Lo que no tiene fix se reporta con la salida propuesta.
   - Código sin uso verificado: borrarlo, no comentarlo. Dependencia sin uso: `npm uninstall` y
     `npm audit`.
   - Duplicados: unificar con la forma de §1.5 (componente, directiva, pipe, servicio o capa ITCSS),
     reemplazar todas las copias y borrar las viejas.
   - Eficiencia: aplicar la regla de §9 que corresponde, la solución más simple (§11.7.1). Medir antes
     y después cuando se pueda (tamaño del bundle, Lighthouse). Priorizar por impacto medido
     (camino caliente, tamaño, frecuencia); una micro-optimización que empeora la legibilidad sin
     ganancia medible no se aplica.
   - Legibilidad y mantenimiento: renombrar, aplanar anidación (early return) y partir solo lo que
     supera el límite de §1.4, sin cambiar comportamiento. Imports circulares: mover lo
     compartido a `shared/` (§1.1).
   - Preguntar antes, todo junto y una sola vez (§11.6): cambios que el usuario ve, API pública de una
     librería o `exposes` de un microfrontend, refactors de más de ~400 líneas.
   - Pedido de solo lectura ("solo revisá", "no toques nada"): solo el reporte.
   - Tras cada tanda: build, lint, `ponytail-review` y prueba manual de cada lugar tocado (§11.3).
6. **Escala.** Barrido por área en subagentes en paralelo si cumple §14.3.4. 5+ unidades
   independientes (ej. una feature por unidad): proponer `/batch <instrucción>`.
