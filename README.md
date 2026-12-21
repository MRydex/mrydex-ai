![mrydex-ai](assets/logo.png)

# mrydex-ai

**Un solo comando deja a tus agentes de IA trabajando con las reglas del equipo.**

[![Versión](https://img.shields.io/github/v/tag/MRydex/mrydex-ai?label=versi%C3%B3n&color=2ea44f)](https://github.com/MRydex/mrydex-ai/tags)
[![Go](https://img.shields.io/badge/binario-Go-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Dependencias](https://img.shields.io/badge/dependencias-0-blue)](package.json)
[![Licencia](https://img.shields.io/badge/licencia-MIT-yellow)](LICENSE)

[Instalar](#instalar) · [Actualizar](#actualizar) · [Deshacer](#deshacer) · [Desinstalar](#desinstalar) ·
[Memoria](#memoria) · [Revisión](#revisión-con-evidencia) · [Agentes](#qué-recibe-cada-agente) ·
[Comandos](#comandos)

Más documentos: [Funcionamiento](FUNCIONAMIENTO.md) · [Memoria](MEMORIA.md) · [Fuentes](FUENTES.md) ·
[Changelog](CHANGELOG.md)

---

Instala tres skills del equipo en Claude Code, Codex, Cursor, Windsurf, GitHub Copilot, Antigravity y Gemini CLI:

| Skill | Stack | Se carga sola en repos con | A mano |
| --- | --- | --- | --- |
| `develop-back` | .NET 10 (ASP.NET Core, Clean Architecture o MVC, Dapper / EF Core, SQL) y APIs NestJS | `*.sln`, `*.csproj`, `Program.cs` o `nest-cli.json` | `/develop-back` |
| `develop-front` | Angular 22+ (signals, zoneless, Signal Forms, SCSS) | `angular.json` o código de frontend | `/develop-front` |
| `develop-game` | Juegos: Godot 4, Unity 6 y Unreal Engine 5 | `project.godot`, `ProjectSettings/ProjectVersion.txt` o `*.uproject` | `/develop-game` |

Cada repo carga solo la skill de su stack. Un juego no carga las de web (aunque Unity o Unreal generen `.sln` y
`.csproj`), una web no carga la de juegos, y de la de juegos se lee solo la referencia del motor del repo. Con varios
stacks instalados, lo único fijo por cada uno en toda sesión es un párrafo en las instrucciones globales, el nombre de
sus skills y unas líneas en las de delegación.

La carga automática funciona en los agentes con instrucciones globales ([ver tabla](#qué-recibe-cada-agente)); en
otra carpeta, invocala a mano. No existe `/mrydex-ai`: es el nombre del instalador.

**Requisitos:** `git` en el `PATH`. El instalador es un binario (Go), sin dependencias. Node 22.20+ hace falta solo
para instalarlo con `npx` y para las herramientas de terceros que se instalan con npm (caveman, las skills externas,
`agent-browser`): sin Node, esas se saltean con un aviso y el resto se instala igual.

## Antes de instalar

> [!IMPORTANT]
> El instalador cambia la configuración de tus agentes y baja herramientas de terceros. Esto es lo que hace y,
> donde existe, cómo evitarlo.

| Qué hace | Cómo evitarlo |
| --- | --- |
| Baja herramientas de terceros ([lista](FUNCIONAMIENTO.md)): las skills externas, cada una en un commit revisado; el resto, en su última versión. Confiás en sus autores. | `--no-external` evita casi todas. graphify (con uv o Python si faltan) se instala igual. |
| Cambia `settings.json` de Claude Code: hooks que corren el binario `mrydex-ai` al abrir la sesión y al editar, reglas `deny`, variables de entorno. | — |
| Registra dos servidores MCP: `context7` (remoto) y la memoria `engram` (local). | `--no-memory` evita la memoria. |
| Escribe un bloque de instrucciones en el archivo global de cada agente (`~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md`, `~/.gemini/GEMINI.md`...). Lo tuyo en esos archivos queda. | — |
| Deja Claude Code en modo de permisos `auto` si no elegiste otro: un clasificador revisa cada acción y frena las riesgosas. Si tu cuenta no tiene ese modo, sigue pidiendo aprobación. | `--no-auto` |
| Al correr por `npx`, instala el comando `mrydex-ai` en tu npm global (`npm install -g`). También el CLI de Claude Code si falta y, en frontend, `agent-browser`. | `--no-external` |
| Dentro de un repo git, también escribe en ese repo: `AGENTS.md`, `CLAUDE.md`, `.cursorrules`, `.gitignore`, `skills/` y un hook de git de graphify. | `--global` no suma el repo actual. Los repos donde ya instalaste se actualizan igual. |

> [!WARNING]
> Los hooks de Claude Code corren `git`, `dotnet format` y el prettier del repo en el que trabajás, con su
> configuración: abrí con Claude Code solo repos en los que confiás. Un prettier sin versionar solo se ejecuta
> dentro de un repo git (es el que deja `npm install`); si git no responde, no se formatea.
>
> `guard-secrets` es una red de seguridad, no una barrera: en los archivos revisa lo que el agente edita; en los
> comandos de terminal y en los pedidos web (`WebFetch`, `WebSearch`), solo tokens y claves de formato conocido.
> [Qué no reconoce](FUNCIONAMIENTO.md#hooks-de-claude-code-cuándo-corren).

## Instalar

Todos los stacks, en todos los agentes que tengas:

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai --yes
```

`npx` baja el binario de tu plataforma del release de GitHub y verifica su SHA-256; si no lo consigue o no corre, lo
compila con Go si está instalado. Sin Node, [el binario se instala solo](#sin-node-el-binario-solo).

Verificar la instalación (todo en verde está bien; una cruz dice qué falta):

```bash
mrydex-ai doctor
```

Ver todos los comandos y qué hace cada uno:

```bash
mrydex-ai help
```

> [!TIP]
> Si la terminal no reconoce `mrydex-ai`, abrí una nueva. Si sigue igual (no se instala con `--no-external`, en
> CI o si npm falló), instalalo a mano:

```bash
npm install -g --allow-git=root github:MRydex/mrydex-ai
```

### Sin Node: el binario solo

Baja el binario del último release, lo verifica contra su SHA-256 y lo deja en `~/.mrydex-ai/bin`. Después se corre
`install` desde ahí.

<details>
<summary>Comandos para Windows, Linux, macOS y Go</summary>

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/MRydex/mrydex-ai/main/install.ps1 | iex
& "$HOME\.mrydex-ai\bin\mrydex-ai.exe" install --yes
```

Linux y macOS:

```bash
curl -fsSL https://raw.githubusercontent.com/MRydex/mrydex-ai/main/install.sh | sh
~/.mrydex-ai/bin/mrydex-ai install --yes
```

Con Go 1.24+ instalado, compilado en tu máquina:

```bash
go install github.com/MRydex/mrydex-ai/cmd/mrydex-ai@main
mrydex-ai install --yes
```

</details>

> [!WARNING]
> Un antivirus corporativo puede frenar o borrar un ejecutable recién bajado que todavía no conoce (visto con
> Symantec Endpoint Protection). Si el binario bajado no corre, `npx` lo compila con Go cuando está instalado; con
> `install.ps1` o `mrydex-ai update` el mensaje lo dice y la salida es `go install`, o pedir que se permita el binario.

### Instalar solo una parte

Un stack, un agente, sin herramientas de terceros o sin tocar los permisos.

<details>
<summary>Ver los comandos</summary>

Un stack y un agente, solo en tu home (se suma a lo que ya tenías):

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install --stack back --agent claude --global
```

Varios agentes a la vez:

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install --agent claude,codex
```

Con menú para elegir stack y agente (aparece solo la primera vez y con terminal):

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai
```

Sin caveman, skills externas, plugins, context7 ni memoria (graphify se instala igual):

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install --no-external
```

Sin tocar el modo de permisos de Claude Code:

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install --no-auto
```

</details>

## Actualizar

Trae la última versión con todos los stacks y actualiza el comando `mrydex-ai`:

```bash
mrydex-ai update
```

Instalado con `npx`, `update` vuelve a pasar por `npx`. Con el binario solo, baja el del último release, lo verifica
contra su SHA-256 y corre su `install`.

Sin el comando instalado, o con una versión anterior a la 2.1.8:

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install
```

`mrydex-ai install` y `mrydex-ai sync` no traen la versión nueva: reaplican la que ya tenés.

Nada avisa de una versión nueva ni actualiza solo: `mrydex-ai version` consulta la última publicada cuando lo
corrés.

> [!NOTE]
> En Codex hay que aprobar el hook una vez: abrí Codex y escribí `/hooks`.

> [!TIP]
> Para que todo el equipo use la misma versión, fijá el tag: `github:MRydex/mrydex-ai#v4.0.0`.

## Deshacer

Antes de cambiar un archivo tuyo (`settings.json`, `CLAUDE.md`, `AGENTS.md`, `.gitignore`...), guarda una copia.
Conserva las de las últimas 10 corridas y la primera, con tus archivos como estaban antes de instalar.

Ver las copias disponibles:

```bash
mrydex-ai restore --list
```

Deshacer la última corrida:

```bash
mrydex-ai restore latest
```

Volver a una copia puntual (el id sale de `--list`):

```bash
mrydex-ai restore 20261129-121205
```

Reponer las skills y subagentes del paquete:

```bash
mrydex-ai sync
```

`restore` también deja una copia: repetir `restore latest` vuelve al estado anterior, no retrocede más. Restaurar
una copia vieja pisa lo que editaste desde entonces.

> [!WARNING]
> Las copias guardan tu `settings.json` tal cual: si tenía tokens, siguen ahí hasta que borres
> `~/.mrydex-ai/backups`. `uninstall` no borra esa carpeta ni `~/.mrydex-ai/editadas` (copias de las skills que
> habías editado): se borran a mano.

## Desinstalar

Quita lo que instaló el paquete y deja lo tuyo (pide confirmación). No toca graphify (ni su hook de git ni
`graphify-out/`), caveman, las entradas de `.gitignore` ni lo guardado en la memoria:

```bash
mrydex-ai uninstall
```

Quitar solo un stack:

```bash
mrydex-ai uninstall --stack front
```

Quitar también las skills externas y, si no queda ningún stack, los plugins de Claude Code y el MCP context7:

```bash
mrydex-ai uninstall --all
```

Quitar el comando `mrydex-ai` (`uninstall` no lo quita): borrar `~/.mrydex-ai/bin` y, si lo instalaste con npm:

```bash
npm uninstall -g mrydex-ai
```

## Memoria

Viene activa: el agente recuerda decisiones entre sesiones con
[Engram](https://github.com/Gentleman-Programming/engram), un binario local con SQLite, sin cuenta, nube ni
servicio pago. El instalador baja el binario, verifica su SHA-256 y, en cada `install` o `update`, lo deja en su
último release. En Claude Code, Codex y Gemini CLI no hay que invocarla: el agente busca y guarda solo, en todas
las sesiones.

Ver lo que guardó:

```bash
engram tui
```

Buscar un texto:

```bash
engram search "<texto>"
```

No instalarla, o quitarla si estaba:

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install --no-memory
```

Volver a activarla:

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install --memory
```

Llevarla a otra máquina, sincronizarla entre varias, cambiar su carpeta y qué hacer si `engram` no está en el
`PATH`: [MEMORIA.md](./MEMORIA.md).

## Revisión con evidencia

Un control que ata una revisión a un cambio exacto y deja constancia en un recibo. No revisa el código sola.
Corre dentro de un repo git.

> [!IMPORTANT]
> El recibo no autoriza commit, push ni PR: eso sigue siendo tuyo.

No hace falta escribir los comandos: pedíselo al agente ("hacé una revisión", "revisá esta rama contra main"). Con
un cambio de riesgo alto lo hace solo. El flujo completo corre en Claude Code y en Codex.

| Paso | Comando | Qué hace |
| :---: | --- | --- |
| 1 | `assess` | Mide el riesgo del cambio (`passive`, `medium` o `high`) según lo que toca: datos, seguridad, contratos que otros consumen, concurrencia, entrega. |
| 2 | `start` | Congela el cambio (guarda el hash del diff) y dice qué revisores hacen falta. |
| 3 | `record` | Anota el resultado de cada revisor: un subagente que lee el diff y devuelve hallazgos. |
| 4 | `run -- <comando>` | Corre el build o los tests y ata el resultado a ese mismo cambio. |
| 5 | `approve` | Emite el recibo solo si están todos los revisores y la verificación, y el código no cambió después de congelarlo. |

Si se edita algo después de `start`, el hash cambia y la revisión empieza de nuevo. Con riesgo `passive` o `medium`
no hay revisión, salvo que la pidas. [Cómo se dispara](FUNCIONAMIENTO.md#revisión-con-evidencia-cómo-se-dispara).

Revisar lo que tenés sin commitear, incluidos los archivos nuevos (por defecto):

```bash
mrydex-ai review assess
```

Revisar una rama contra otra: parate en la rama a revisar y pasá la otra (rama, tag o hash) con `--base-ref`.
Revisa los commits de tu rama que no están en la otra:

```bash
mrydex-ai review start --base-ref main
```

Ver en qué paso está:

```bash
mrydex-ai review status
```

Apagar o volver a prender la revisión automática (viene activada):

```bash
mrydex-ai review mode off
```

## Uso del plan en Claude Code

Muestra arriba del prompt cuánto llevás usado del plan: la sesión de 5 horas, la semana y, si tu plan la informa, la
semana de Fable, cada una con su porcentaje y cuándo se renueva. Sirve en la terminal, en la app de escritorio y en
la extensión de VS Code. Viene apagado.

```bash
mrydex-ai usage on
```

Vale para las sesiones nuevas de Claude Code. No gasta cuota: lee `/usage`, que es un comando local, como mucho una
vez cada 5 minutos por sesión.

Apagarlo, o ver cómo está:

```bash
mrydex-ai usage off
mrydex-ai usage status
```

## Qué recibe cada agente

Solo los agentes que ya están en tu máquina. Excepción: las carpetas de skills `~/.claude/skills` y
`~/.agents/skills` (Codex) se crean siempre que elijas esos agentes o todos.

| Agente | Skills | Subagentes | Instrucciones globales | Hooks de edición | MCP de memoria | Aviso de versión |
| --- | :---: | :---: | :---: | :---: | :---: | :---: |
| Claude Code | ✔ | ✔ | ✔ | ✔ | ✔ | ✔ |
| Codex | ✔ | ✔ | ✔ | — | ✔ | ✔ |
| Gemini CLI | ✔ | ✔ | ✔ | — | ✔ | ✔ |
| Cursor | ✔ | ✔ | — | — | ✔ | ✔ |
| Copilot | ✔ | ✔ | ✔ | — | — | ✔ (CLI) |
| Antigravity | ✔ | ✔ | — | — | — | ✔ |
| OpenCode, Kilo Code, Qwen Code | ✔ | — | ✔ | — | — | — |
| Windsurf, Kiro | ✔ | — | — | — | — | — |

La tabla vale para `--agent all`. Con `--agent claude` o `codex`, subagentes e instrucciones globales van solo a
ese agente; con `--agent antigravity`, solo la skill. Los hooks y ajustes de Claude Code y el MCP de la memoria
se aplican aunque elijas otro agente.

## Comandos

| Comando | Qué hace |
| --- | --- |
| `install` | Instala o reaplica la versión que tenés. Es el que corre por defecto. |
| `update` | Trae la última versión con todos los stacks y actualiza el comando `mrydex-ai`. Con `--stack`, solo suma los que se nombran. |
| `sync` | Repone las skills y subagentes del paquete. |
| `doctor` | Chequea que la instalación quedó bien. |
| `restore` | Vuelve tus archivos a una copia anterior. |
| `uninstall` | Quita lo que instaló este paquete. |
| `review` | Revisión con evidencia de un cambio. |
| `usage on\|off\|status` | Claude Code: uso del plan (sesión de 5 h, semana y semana de Fable) arriba del prompt, en todas las sesiones. Apagado por defecto. |
| `version` | Muestra la versión que tenés y si hay una más nueva. |
| `help` | Muestra todos los comandos y qué hace cada uno. |

Todos menos `review` aceptan `--dry-run`: muestra qué haría sin escribir nada.

Las opciones de cada comando: `mrydex-ai help` o
[FUNCIONAMIENTO.md](./FUNCIONAMIENTO.md#comandos-y-opciones).

## Más detalle

Dónde instala, qué cambia en Claude Code, qué herramientas de terceros baja, los hooks, los subagentes y cómo se
publica una versión: [FUNCIONAMIENTO.md](./FUNCIONAMIENTO.md). La memoria, paso a paso: [MEMORIA.md](./MEMORIA.md).

## Licencia

MIT. Ver [LICENSE](./LICENSE).
