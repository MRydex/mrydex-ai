# Cómo funciona mrydex-ai

El detalle de lo que hace el instalador. Para instalarlo y usarlo alcanza con el [README](./README.md).

## Dónde instala

- **Skills**: `~/.claude/skills`, `~/.agents/skills` (Codex) y `~/.gemini/config/skills` (Antigravity: con
  todos los agentes solo si existe `~/.gemini`; con `--agent antigravity` se crea). Con todos los agentes, además la carpeta de skills de cada agente presente: Gemini CLI, Cursor,
  Copilot CLI, OpenCode, Kilo Code, Qwen Code, Windsurf y Kiro. Si una herramienta de terceros crea la carpeta de un
  agente durante la corrida, sus skills se instalan en esa misma corrida.
- **Subagentes**: carpeta `agents/` de Claude Code, Codex, Cursor, Gemini CLI, Antigravity y Copilot, solo si el
  agente está. Claude Code recibe además un `Explore` propio en Haiku.
- **Instrucciones globales**: un bloque entre `<!-- mrydex-ai:start -->` y `<!-- mrydex-ai:end -->` en
  `~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md`, `~/.gemini/GEMINI.md`, `~/.config/opencode/AGENTS.md`,
  `~/.config/kilo/AGENTS.md`, `~/.qwen/QWEN.md` y `~/.copilot/copilot-instructions.md`. Lo demás del archivo no se toca.
- **Binario**: `~/.mrydex-ai/bin/mrydex-ai` (`.exe` en Windows). `install` y `sync` dejan ahí una copia del que corrió.
- **Hooks**: registrados en `~/.claude/settings.json` como `<binario> hook <nombre>` y `<binario> review hook-start|hook-stop`. La ruta va sin comillas si no las necesita, así la línea corre igual en sh, Git Bash y PowerShell; con espacios va entre comillas simples y, en Windows sin Git Bash, como `& '<binario>' …` con `"shell": "powershell"`.
  Los scripts de Node que dejaban las versiones hasta la 4.2.9 (`~/.claude/hooks/mrydex-ai/` y `~/.mrydex-ai/review.js`)
  se quitan en el primer `install` o `sync`.
- **En el repo**: `.agents/skills/<skill>`, `skills/<skill>`, `AGENTS.md`, `CLAUDE.md`, `.cursorrules`, las entradas
  de IA en `.gitignore`, el grafo de graphify con un hook de git (post-commit) que lo mantiene al día, y las reglas
  de caveman (salvo con `--no-external`). Solo el stack que el repo usa. Un archivo puente ajeno no se pisa.
- **Comando `mrydex-ai`**: por `npx`, en el prefijo global de npm (un lanzador que corre el binario; se quita con
  `npm uninstall -g mrydex-ai`) y el binario que bajó o compiló, en `~/.mrydex-ai/cache/`. Con `install.ps1`,
  `install.sh` o `mrydex-ai update`, en `~/.mrydex-ai/bin`.
- **Estado y copias**: `~/.mrydex-ai/state.json` y `~/.mrydex-ai/backups/`. La carpeta de cada skill se reemplaza entera en
  `install` y `sync` y se borra en `uninstall`. Si le hiciste cambios después de instalar con 2.1.12 o más nueva, antes queda una copia en
  `~/.mrydex-ai/editadas/` (esa carpeta no se poda sola). Si la copia falla, la skill no se toca. Recibos de revisión: `~/.mrydex-ai/reviews/`.

Se respetan `CODEX_HOME`, `COPILOT_HOME` y `XDG_CONFIG_HOME` (OpenCode). `MRYDEX_AI_HOME` cambia la carpeta de estado.
`MRYDEX_AI_NO_UPDATE_CHECK` con cualquier valor apaga la consulta de `mrydex-ai version` (y con ella `update` con el
binario solo). `MRYDEX_AI_RELEASE_URL` y `MRYDEX_AI_VERSION_URL` cambian de dónde se bajan el binario y su
versión (el lanzador de npx, `update`, `install.sh` e `install.ps1`); aceptan `file://`, para instalar sin red desde un
release copiado a una carpeta (`<carpeta>/vX.Y.Z/` con los binarios y `checksums.txt`, y `<carpeta>/package.json`); `install.sh` lo hace con curl.

## Qué herramientas de terceros baja

caveman, graphify (con uv o Python si falta), las skills externas de cada stack (seguridad, ponytail, agent-skills
y, en frontend, animación, UI y navegador; en juegos, solo `security-audit`, ponytail, arquitectura y parte de agent-skills), los plugins `claude-code-setup` y `claude-security`, el MCP `context7`,
el CLI de Claude Code, la CLI `agent-browser` (frontend) y Engram.

En cada `install`, salvo con `--no-external`, quita las skills `task-observer` y las de Caveman Cloud (`caveman-setup`, `caveman-discover`,
`caveman-evidence-review`, `caveman-manage`, `caveman-optimize`, `caveman-learn`), que no se usan. Los restos de Headroom se quitan en todo `install`.

Las skills externas se bajan del commit revisado de cada repo (`pinned` en `internal/installer/externalskills.go`): un cambio
posterior en esos repos no llega hasta que una versión de mrydex-ai sube el commit. El resto (caveman, graphify, los
plugins, `context7`, el CLI de Claude Code, `agent-browser` y Engram) se baja en su última versión, sin fijar: quien
controle uno de esos repos o paquetes puede correr código en tu máquina. Engram, uv y el binario de mrydex-ai se verifican contra el SHA-256 que publica su mismo release. Las skills de terceros que su autor
marcó solo para `/nombre` quedan también disponibles para que el agente las cargue solo.

No instala herramientas de pentest dinámico. Antes de una release, opcional: Shannon (`KeygraphHQ/shannon`) o ARTEX
(`BaaRai/ARTEX`) contra staging, nunca producción, y solo con autorización escrita: lanzan ataques reales, modifican
datos y consumen API del LLM.

## Qué cambia en Claude Code

En `~/.claude/settings.json`: autocompactación al 40%, subagentes sin modelo propio en Sonnet, skills del
paquete listadas solo por nombre (el presupuesto del listado sube al 2,5%), reglas `deny` de secretos y de borrados de raíz o home, y permiso para `graphify query`, `update`,
`explain` y `path`. Un valor que ya tenías no se pisa.

Modo de permisos: pone `permissions.defaultMode: auto` solo si no tenías un modo. En ese modo un clasificador de
Claude Code revisa cada acción y frena las riesgosas; las reglas `deny` siguen valiendo. Claude Code pide aceptarlo
la primera vez; si tu cuenta, modelo o versión no lo tiene, arranca en el modo normal, sin error. `--no-auto` quita
el modo que puso el instalador y no pone ninguno; `--bypass` pone `bypassPermissions` (sin revisión ni aprobación,
pensado para contenedores o máquinas aisladas); `--auto` vuelve al modo por defecto. Lo elegido se recuerda en las
corridas siguientes. Un `bypassPermissions` que puso una versión hasta la 2.1.6 pasa a `auto` al actualizar.
`uninstall` quita el modo que puso el instalador.

Uso del plan (`mrydex-ai usage on`, apagado por defecto): copia un mod a `~/.mrydex-ai/mods/uso-plan` y suma esa
carpeta a `env.CLAUDE_CODE_PLUGIN_DIRS`, sin quitar las que ya tuvieras ahí. Claude Code lo carga en cada sesión
nueva y dibuja arriba del prompt el uso de la sesión de 5 horas, de la semana y, si tu plan lo informa, de la semana
de Fable. Para leerlo corre `claude -p "/usage"` desde tu home, como mucho una vez cada 5 minutos por sesión y solo
mientras la usás: es un comando local, no un pedido al modelo. `usage off` y `uninstall` quitan la carpeta y la
variable; `sync` e `install` lo dejan al día.

## Versión nueva

Ningún comando ni hook avisa de una versión nueva: `mrydex-ai version` consulta la última publicada cuando lo
corrés. Del número de versión que se lee de GitHub solo se acepta la forma `X.Y.Z`.

Hasta la 4.0.37 se registraba un hook de inicio de sesión para ese aviso en Codex (`~/.codex/hooks.json`), Gemini
CLI (`~/.gemini/settings.json`), Cursor (`~/.cursor/hooks.json`), Copilot CLI (`~/.copilot/hooks/mrydex-ai.json`)
y Antigravity (`~/.gemini/config/hooks.json`). `install`, `sync` y `uninstall` quitan esa entrada y borran el
archivo si quedó vacío; tus otros hooks no se tocan. Si el archivo no se puede editar (JSON roto u otra forma), avisa
para que la quites a mano y deja `~/.mrydex-ai/update-notice.js` como un script que no consulta ni avisa, así el
hook no falla.

## Hooks de Claude Code: cuándo corren

| Momento | Qué hace |
| --- | --- |
| Al abrir la sesión | Carga `tasks/lessons.md` del repo (si no está versionado en git ni es un enlace) y borra snapshots viejos de graphify. |
| Antes de editar | `guard-secrets` frena secretos en lo que el agente edita y, en los comandos de terminal y los pedidos web (`WebFetch`, `WebSearch`), tokens y claves de formato conocido. En Angular, `guard-spec` pide confirmación para crear `*.spec.ts` o `*.test.ts`. |
| Después de editar | Formatea: `dotnet format` si hay `.editorconfig`, prettier si el repo ya lo usa (corre el prettier que dejó `npm install` en un repo git, con la configuración del repo; uno versionado, fuera de un repo git, o si git no responde, no se ejecuta). |
| Al terminar el turno | En Angular, `guard-rules` revisa las líneas agregadas. Si hubo un cambio de alto riesgo sin recibo, recuerda la revisión con evidencia. |

`guard-secrets` es una red de seguridad, no una barrera. El recibo de `review run` guarda el comando sin los valores
que reconoce como secreto; `-p valor` fuera de `docker login`, `az login`, `mysql`, `mysqldump` y `mysqladmin`
(pegada), `sqlcmd`, `osql` y `bcp` (estos tres, `-P`) no se reconoce (de `dotnet user-secrets set` se tapan la clave y
el valor), y un valor sin comillas termina en el primer espacio. Dos comandos que solo difieren en ese valor cuentan
como la misma verificación: vale la última corrida.

## Revisión con evidencia: cómo se dispara

Las instrucciones globales que deja `install` le indican al agente seguir los pasos de la revisión cuando la pedís, y
también solo cuando el cambio es de riesgo alto. En Claude Code, además, un hook se lo recuerda si termina un cambio
de riesgo alto sin recibo.

Los revisores son subagentes: el flujo completo corre en Claude Code y en Codex. Sin `mrydex-ai`, el agente puede
revisar igual, pero a su manera: sin medir el riesgo, sin revisores fijos y sin recibo.

Si después de dos correcciones los revisores siguen confirmando hallazgos, el agente deja de corregir y te informa lo
que queda abierto: decidís vos.

## Comandos y opciones

La lista de comandos está en el [README](./README.md#comandos); `mrydex-ai help` muestra lo mismo que estas tablas.

| Opción de `install` | Qué hace |
| --- | --- |
| `-s, --stack back\|front\|game\|all` | Stack a instalar. Acepta varios con coma: `back,front`. Sin esta opción van todos, también en `update`. Con `--stack` solo se suman los nombrados; para quitar uno, `uninstall --stack`. |
| `-a, --agent <nombre>` | `all`, `claude`, `codex`, `antigravity`, `cursor` (o `windsurf`), `universal` (o `copilot`). Acepta varios con coma. `cursor`, `windsurf`, `universal` y `copilot` equivalen a `all`. |
| `-y, --yes` | Sin preguntar: todos los stacks y agentes. En `uninstall`, sin pedir confirmación. |
| `-g, --global` | Solo el home, aunque estés en un repo. |
| `-w, --workspace` (o `-b, --bridge`) | También en el repo actual, con archivos puente (`AGENTS.md`, `CLAUDE.md`, `.cursorrules`). Dentro de un repo git ya es así con `--agent all`, `codex`, `cursor`, `windsurf`, `universal` o `copilot`. |
| `-t, --target <ruta>` | Solo copia las skills a `<ruta>/<skill>`. No configura nada más. |
| `--no-memory` / `--memory` | Sin memoria persistente / con memoria. |
| `--no-auto` / `--auto` | Sin modo de permisos en Claude Code / con el modo `auto` (por defecto). |
| `--bypass` | Claude Code en `bypassPermissions`: las herramientas corren sin revisión ni aprobación. |
| `--no-external` | No baja caveman, skills externas, plugins, context7, el CLI de Claude Code, `agent-browser` ni la memoria. Graphify se instala igual. |
| `--advisor <modelo>` | Claude Code: advisor (`fable`, `opus`, `sonnet`, `off`). Sin el flag no se configura. |

| Opción de `uninstall` | Qué hace |
| --- | --- |
| `-s, --stack <nombre>` | Quita solo ese stack y deja los demás. |
| `--all` | También las skills externas, los plugins de Claude Code y el MCP context7. |
| `-y, --yes` | Sin pedir confirmación. |

| Opción común | Qué hace |
| --- | --- |
| `--dry-run` | Muestra qué haría, sin escribir cambios. Lo aceptan todos los comandos menos `review`. |
| `-v, --version` | Muestra la versión del paquete. |
| `-h, --help` | Muestra la ayuda. |

## Subagentes

Se piden por nombre en el mensaje, por ejemplo "revisá este cambio con `auditor-sql`". En Codex los nombres
llevan guion bajo: `auditor_sql`.

- Para cualquier stack: `investigador`, `ejecutor`, `revisor-checklist`, `auditor-contrato-api`, `revisor-auth`.
  `ejecutor` y `revisor-checklist` traen las reglas de los stacks instalados. Migrar (.NET o Angular),
  escribir los tests que faltan y crear o arreglar un pipeline también se piden a `ejecutor`: el pedido
  dice qué tipo de trabajo es.
- Backend: `auditor-sql`.
- Revisión con evidencia: `revisor-confiabilidad`, `revisor-riesgo`, `refutador`.

## Memoria, doctor, estado y revisión: la letra chica

- **Memoria**: el binario de Engram va a `%LOCALAPPDATA%\engram\bin` o `~/.local/bin`; cada `install` o `update`
  lo lleva al último release si quedó viejo. El MCP `engram` se registra en
  Claude Code, Codex, Cursor y Gemini CLI, en los que estén. El protocolo de uso va en las instrucciones globales de
  Claude Code, Codex y Gemini CLI: ahí el agente busca y guarda solo. Cursor tiene las herramientas, sin el protocolo. `sync` y `--no-external` no la bajan. Un `uninstall`
  completo quita el MCP, no el binario ni lo guardado; con `--stack` y otro stack instalado, la memoria queda.
- **`doctor`** chequea: estado y versión, skills por agente, subagentes y bloque global de Claude Code, hooks, reglas
  `deny`, `context7`, graphify, memoria (binario y MCP en Claude Code, Cursor y Gemini CLI), el mod del uso del plan
  si está activado y el grafo del repo.
- **Estado**: `state.json` guarda stacks, agentes, repos, archivos del paquete y lo que agregó a `settings.json`. Una
  corrida que no cambia nada no deja copia. Si una corrida falla a mitad, tus archivos vuelven solos.
- **`uninstall`** no toca graphify, caveman, el binario de Engram, los recibos de revisión, las copias de seguridad
  (`backups/`) ni las copias de skills que habías editado (`editadas/`).
- **Menú**: sale solo la primera vez, sin opciones y con terminal. Después, `install` repite lo ya instalado.
- **Revisión**: es de riesgo alto un cambio en autenticación o permisos, SQL o migraciones, contratos de API,
  entrega o entorno, concurrencia, o de más de 400 líneas. Para aprobar hace falta un `ok` de cada revisor y un
  `run -- <comando>` que pase.
- **Paquetes anteriores**: `install` reemplaza lo que dejaron `skills-backend-mrydex` y `skills-frontend-mrydex`.

## Para quien mantiene el repo

Hace falta Go 1.24+ (y Node solo para probar el lanzador de npx). Antes de terminar un cambio: corre `go vet`, el
chequeo del paquete (`go run ./cmd/dev check`) y las pruebas, con el ciclo completo en un home temporal.

```bash
npm test
```

Publicar una versión: subir `version` en `package.json`, copiarla a las skills, hacer el commit y crear el tag
anotado `vX.Y.Z`. El comando `mrydex-ai` se instala desde ese tag; `mrydex-ai version` lee el `package.json` de `main` (por `npx`) o el del último release (binario solo) y, si no puede, esos tags. Todo cambio en lo que lleva el binario (`cmd/`, `internal/`, `skills/`, `templates/`, `mods/`) sube la versión: el lanzador y `update` eligen el binario por versión, y el CI frena el PR que no la sube. Con `npm version` los pasos van juntos.

Los binarios los publica el CI: en cada push a `main`, `.github/workflows/release.yml` mira la versión de
`package.json` y, si todavía no tiene release, compila las seis plataformas (Windows, Linux y macOS, en amd64 y arm64)
y publica el release `vX.Y.Z` con `checksums.txt`. Hasta que ese release existe (unos minutos después del push),
`npx` compila con Go si está instalado y, si no, avisa.

```bash
npm version minor
```

Subir el commit y el tag.

```bash
git push --follow-tags
```

Si subiste la versión a mano, copiala a las skills.

```bash
npm run sync-version
```

Y crear el tag anotado (`--follow-tags` no sube los livianos).

```bash
git tag -a vX.Y.Z -m "X.Y.Z"
```

## Si falta el comando `mrydex-ai`

`install` lo deja instalado en el npm global cuando corre por `npx`. Con el binario solo, el comando es
`~/.mrydex-ai/bin/mrydex-ai`: `install` avisa si esa carpeta no está en el `PATH`. No lo instala con `--no-external`, con `--dry-run`, en un servidor
de CI o si npm falla (avisa el motivo). En ese caso cada comando se corre con
`npx -y --allow-git=root github:MRydex/mrydex-ai <comando>`. Con `--no-external`, `doctor` marca en falta `context7`, la
memoria y, en frontend, `agent-browser`: es lo esperado. `doctor` sale con código 1 si falta algo.
