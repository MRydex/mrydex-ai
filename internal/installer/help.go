package installer

import "strings"

// Texto de `help`. Entre llaves van los colores ({b} negrita, {c} cian, {g} verde, {d} tenue, {/} fin), la versión y la
// carpeta de estado.
const helpText = `
{b}{c}mrydex-ai v{version}{/}
{d}Skills del equipo (.NET 10 backend, Angular 22+ frontend y juegos) para agentes de IA{/}

{b}USO:{/}
  npx -y --allow-git=root github:MRydex/mrydex-ai [comando] [opciones]
  mrydex-ai [comando] [opciones]

{b}COMANDOS:{/}
  {g}install{/}                 Instala o actualiza (por defecto). Suma a lo ya instalado: no quita nada
  {g}update{/}                  Baja la última versión con todos los stacks y actualiza este comando. Acepta las
                          opciones de install
  {g}sync{/}                    Reaplica lo propio (skills, subagentes, bloque global, hooks) según el estado
                          guardado. No baja nada de terceros. Correrlo dos veces no cambia nada la segunda
  {g}uninstall{/}               Quita lo que instaló este paquete. Con --stack, solo ese stack
  {g}doctor{/}                  Chequea qué está instalado, sin escribir nada
  {g}restore{/}                 Devuelve los archivos de un snapshot: --list | latest | <id>
  {g}review{/}                  Revisión con evidencia del cambio del repo actual: assess | start |
                          run -- <comando> | record | approve | status | mode on|off|status
  {g}usage{/}                   Claude Code: uso del plan (sesión de 5 h, semana y semana de Fable) arriba del
                          prompt, en todas las sesiones: on | off | status. Apagado por defecto
  {g}version{/}                 Muestra la versión que tenés y consulta si hay una más nueva
  {g}help{/}                    Muestra esta ayuda: todos los comandos y sus opciones

{b}OPCIONES DE install:{/}
  {g}-s, --stack <nombre>{/}    {b}back{/} | {b}front{/} | {b}game{/} | {b}all{/} (default: all). Acepta back,front
  {g}-a, --agent <nombre>{/}    Agente objetivo (default: lo ya instalado, o all). Acepta varios: claude,codex
                          {b}all{/}         (Todos: global + repo actual si hay)
                          {b}antigravity{/} (Antigravity, global en ~/.gemini/config/skills)
                          {b}claude{/}      (Claude Code, global)
                          {b}codex{/}       (Codex, global en ~/.agents/skills)
                          {b}cursor{/}      (Cursor / Windsurf; alias: windsurf)
                          {b}universal{/}   (Codex / Copilot con AGENTS.md; alias: copilot)
  {g}-y, --yes{/}               Sin preguntar: todos los stacks y agentes (global + repo actual si hay)
  {g}-g, --global{/}            No suma el repo actual (los repos donde ya instalaste se actualizan igual)
  {g}-w, --workspace{/}         También en el repo actual (raíz del repo git), con archivos puente
  {g}-b, --bridge{/}            Igual que --workspace: skill + AGENTS.md, CLAUDE.md y .cursorrules en el repo
  {g}-t, --target <ruta>{/}     Solo copia las skills a <ruta>/<skill>. No configura nada más
  {g}--no-memory{/}             No instalar la memoria persistente entre sesiones, y quitarla si estaba. Por defecto
                          se instala: baja Engram (binario local, SQLite), lo registra como MCP y suma su
                          protocolo al bloque global de los agentes que lo reciben (Claude Code, Codex,
                          Gemini CLI). --memory la vuelve a poner
  {g}--no-auto{/}               Claude Code: no poner ningún modo de permisos, y sacar el que puso este instalador.
                          Por defecto, si no elegiste un modo, se pone auto: un clasificador revisa cada
                          acción y frena las riesgosas. --auto lo vuelve a poner
  {g}--bypass{/}                Claude Code: modo bypassPermissions, las herramientas corren sin revisión ni
                          aprobación (solo frenan las reglas deny). Queda hasta un --auto o un --no-auto
  {g}--no-external{/}           No baja código de terceros: caveman, skills externas, plugins ni
                          el CLI de Claude Code, ni la memoria, ni instala el comando mrydex-ai global.
                          Quedan las skills, subagentes, hooks y graphify
  {g}--advisor <modelo>{/}      Claude Code: advisor (fable | opus | sonnet | off). Sin el flag no se configura
                          ninguno (medido: no mejora al ejecutor solo); off quita el que haya. Se cobra al
                          precio del advisor; solo API de Anthropic.

{b}OPCIONES DE uninstall:{/}
  {g}-s, --stack <nombre>{/}    Quita solo ese stack y deja los demás
  {g}--all{/}                   También las skills externas, los plugins de Claude Code y el MCP context7
  {g}-y, --yes{/}               Sin pedir confirmación

{b}OPCIONES COMUNES:{/}
  {g}--dry-run{/}               Muestra qué haría, sin escribir cambios
  {g}-v, --version{/}           Muestra la versión del paquete
  {g}-h, --help{/}              Muestra esta ayuda

{b}EJEMPLOS:{/}
  # Todo, sin preguntar
  {d}npx -y --allow-git=root github:MRydex/mrydex-ai --yes{/}

  # Solo backend para Claude Code
  {d}npx -y --allow-git=root github:MRydex/mrydex-ai install --stack back --agent claude --global{/}

  # Actualizar lo que ya está instalado
  {d}npx -y --allow-git=root github:MRydex/mrydex-ai install{/}

  # Quitar el stack de frontend y deshacer el último cambio
  {d}mrydex-ai uninstall --stack front{/}
  {d}mrydex-ai restore latest{/}

{d}Estado y snapshots: {state}{/}
`

func printHelp() {
	banner()
	say("%s", strings.NewReplacer("{b}", bold, "{c}", cyan, "{g}", green, "{d}", dim, "{/}", reset, "{version}", pkgVersion, "{state}", stateDir()).Replace(helpText))
}
