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
- **Hooks**: `~/.claude/hooks/mrydex-ai/` y su registro en `~/.claude/settings.json`.
- **En el repo**: `.agents/skills/<skill>`, `skills/<skill>`, `AGENTS.md`, `CLAUDE.md`, `.cursorrules`, las entradas
  de IA en `.gitignore`, el grafo de graphify con un hook de git (post-commit) que lo mantiene al día, y las reglas
  de caveman (salvo con `--no-external`). Solo el stack que el repo usa. Un archivo puente ajeno no se pisa.
- **Comando `mrydex-ai`**: en el prefijo global de npm. Se quita con `npm uninstall -g mrydex-ai`.
- **Estado y copias**: `~/.mrydex-ai/state.json` y `~/.mrydex-ai/backups/`. La carpeta de cada skill se reemplaza entera en
  `install` y `sync` y se borra en `uninstall`. Si le hiciste cambios después de instalar con 2.1.12 o más nueva, antes queda una copia en
  `~/.mrydex-ai/editadas/` (esa carpeta no se poda sola). Si la copia falla, la skill no se toca. Recibos de revisión: `~/.mrydex-ai/reviews/`.

Se respetan `CODEX_HOME`, `COPILOT_HOME` y `XDG_CONFIG_HOME` (OpenCode). `MRYDEX_AI_HOME` cambia la carpeta de estado.
`MRYDEX_AI_NO_UPDATE_CHECK` con cualquier valor apaga la consulta diaria de versión nueva, en el comando y en el hook de Claude Code, y también la de `mrydex-ai version`.

## Qué herramientas de terceros baja

caveman, graphify (con uv o Python si falta), las skills externas de cada stack (seguridad, ponytail, agent-skills
y, en frontend, animación, UI y navegador), los plugins `claude-code-setup` y `claude-security`, el MCP `context7`,
el CLI de Claude Code, la CLI `agent-browser` (frontend) y Engram.

En cada `install`, salvo con `--no-external`, quita las skills `task-observer` y las de Caveman Cloud (`caveman-setup`, `caveman-discover`,
`caveman-evidence-review`, `caveman-manage`, `caveman-optimize`, `caveman-learn`), que no se usan. Los restos de Headroom se quitan en todo `install`.

Las skills externas se bajan del commit revisado de cada repo (`PINNED` en `lib/external-skills.js`): un cambio
posterior en esos repos no llega hasta que una versión de mrydex-ai sube el commit. El resto (caveman, graphify, los
plugins, `context7`, el CLI de Claude Code, `agent-browser` y Engram) se baja en su última versión, sin fijar: quien
controle uno de esos repos o paquetes puede correr código en tu máquina. Engram y uv se verifican contra el SHA-256 que publica su mismo release. Las skills de terceros que su autor
marcó solo para `/nombre` quedan también disponibles para que el agente las cargue solo.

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

## Aviso de versión nueva en los demás agentes

El instalador copia `update-notice.js` a `~/.mrydex-ai/` y lo registra como hook de inicio de sesión en cada agente
que tengas instalado. Corre al abrir la sesión, consulta una vez por día y, si no hay versión nueva, no dice nada.

| Agente | Archivo | Adónde va el aviso |
| --- | --- | --- |
| Codex | `~/.codex/hooks.json` | A vos (no gasta tokens). Hay que aprobarlo una vez con `/hooks`. |
| Gemini CLI | `~/.gemini/settings.json` | A vos (no gasta tokens). |
| Cursor | `~/.cursor/hooks.json` | Al contexto del modelo, que te lo dice. |
| Copilot CLI | `~/.copilot/hooks/mrydex-ai.json` | Al contexto del modelo, que te lo dice. |
| Antigravity | `~/.gemini/config/hooks.json` | Al contexto del modelo, que te lo dice. |

El hook corre `node` del `PATH`: un agente abierto sin `node` en su `PATH` no muestra el aviso. Si en Codex ya
tenés hooks en `config.toml`, no se crea `hooks.json` (Codex avisa cuando hay hooks en los dos) y ahí no hay aviso.
Gemini CLI y Antigravity comparten `~/.gemini`: con uno solo instalado se registran los dos archivos, y el que
sobra no se usa. Del número de versión que se lee de GitHub solo se acepta la forma `X.Y.Z`.

Solo se suma una entrada propia; tus otros hooks no se tocan. `uninstall` la quita, y borra el archivo si quedó
vacío. Windsurf no documenta un hook de inicio y OpenCode solo los acepta como plugin: ahí no hay aviso.

## Hooks de Claude Code: cuándo corren

| Momento | Qué hace |
| --- | --- |
| Al abrir la sesión | Carga `tasks/lessons.md` del repo (si no está versionado en git ni es un enlace), avisa si hay versión nueva y borra snapshots viejos de graphify. |
| Antes de editar | `guard-secrets` frena secretos en lo que el agente edita (no en lo que escribe por terminal). En Angular, `guard-spec` pide confirmación para crear `*.spec.ts` o `*.test.ts`. |
| Después de editar | Formatea: `dotnet format` si hay `.editorconfig`, prettier si el repo ya lo usa (corre el prettier que dejó `npm install` en un repo git, con la configuración del repo; uno versionado, fuera de un repo git, o si git no responde, no se ejecuta). |
| Al terminar el turno | En Angular, `guard-rules` revisa las líneas agregadas. Si hubo un cambio de alto riesgo sin recibo, recuerda la revisión con evidencia. |

## Subagentes

Se piden por nombre en el mensaje, por ejemplo "revisá este cambio con `auditor-sql`". En Codex los nombres
llevan guion bajo: `auditor_sql`.

- Para cualquier stack: `investigador`, `auditor-contrato-api`, `revisor-auth`.
- Backend: `ejecutor-backend`, `revisor-checklist-backend`, `migrador-dotnet`, `auditor-sql`,
  `generador-tests-backend`, `operador-pipeline`.
- Frontend: `ejecutor`, `revisor-checklist`, `migrador-angular`.
- Revisión con evidencia: `revisor-confiabilidad`, `revisor-riesgo`, `refutador`.

## Memoria, doctor, estado y revisión: la letra chica

- **Memoria**: el binario de Engram va a `%LOCALAPPDATA%\engram\bin` o `~/.local/bin`; cada `install` o `update`
  lo lleva al último release si quedó viejo. El MCP `engram` se registra en
  Claude Code, Codex, Cursor y Gemini CLI, en los que estén. El protocolo de uso va en las instrucciones globales de
  Claude Code, Codex y Gemini CLI: ahí el agente busca y guarda solo. Cursor tiene las herramientas, sin el protocolo. `sync` y `--no-external` no la bajan. Un `uninstall`
  completo quita el MCP, no el binario ni lo guardado; con `--stack` y otro stack instalado, la memoria queda.
- **`doctor`** chequea: estado y versión, skills por agente, subagentes y bloque global de Claude Code, hooks, reglas
  `deny`, `context7`, graphify, memoria (binario y MCP en Claude Code, Cursor y Gemini CLI) y el grafo del repo.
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

Antes de terminar un cambio: corre la ayuda, el chequeo del paquete y el ciclo completo en un home temporal.

```bash
npm test
```

Publicar una versión: subir `version` en `package.json`, copiarla a las skills, hacer el commit y crear el tag
anotado `vX.Y.Z`. El comando `mrydex-ai` se instala desde ese tag; el aviso de versión nueva lee el `package.json` de `main` y, si no puede, esos tags. Con `npm version` los pasos van juntos.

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

`install` lo deja instalado cuando corre por `npx`. No lo instala con `--no-external`, con `--dry-run`, en un servidor
de CI o si npm falla (avisa el motivo). En ese caso cada comando se corre con
`npx -y --allow-git=root github:MRydex/mrydex-ai <comando>`. Con `--no-external`, `doctor` marca en falta `context7`, la
memoria y, en frontend, `agent-browser`: es lo esperado. `doctor` sale con código 1 si falta algo.
