![mrydex-ai](assets/logo.png)

# mrydex-ai

**Un solo comando deja a tus agentes de IA trabajando con las reglas del equipo.**

[![Versión](https://img.shields.io/github/v/tag/MRydex/mrydex-ai?label=versi%C3%B3n&color=2ea44f)](https://github.com/MRydex/mrydex-ai/tags)
[![Node](https://img.shields.io/badge/node-%E2%89%A5%2018-339933?logo=nodedotjs&logoColor=white)](https://nodejs.org)
[![Dependencias](https://img.shields.io/badge/dependencias-0-blue)](package.json)
[![Licencia](https://img.shields.io/badge/licencia-MIT-yellow)](LICENSE)

[Instalar](#instalar) · [Usar](#usar-las-skills) · [Actualizar](#actualizar) · [Memoria](#memoria) ·
[Deshacer](#deshacer) · [Desinstalar](#desinstalar) · [Agentes](#qué-recibe-cada-agente) ·
[Comandos](#comandos-y-opciones) · [Revisión](#revisión-con-evidencia)

---

Instala en tus agentes de IA (Claude Code, Codex, Cursor, Windsurf, GitHub Copilot, Antigravity y Gemini CLI)
dos skills del equipo:

| Skill | Para qué repos |
| --- | --- |
| `develop-back` | .NET 10: ASP.NET Core, Clean Architecture, Dapper / EF Core, SQL. También APIs NestJS |
| `develop-front` | Angular 22+: signals, zoneless, Signal Forms, SCSS |

**Requisitos:** Node 18 o superior y `git` en el `PATH`. Sin dependencias.

## Antes de instalar

> [!IMPORTANT]
> El instalador cambia la configuración de tus agentes y baja herramientas de terceros. Esto es lo que hace y,
> donde existe, cómo evitarlo.

- **Baja herramientas de terceros**, siempre en su última versión (la lista está en
  [FUNCIONAMIENTO.md](FUNCIONAMIENTO.md)): confiás en sus autores. `--no-external` evita casi todas; graphify
  (con uv o Python si faltan) se instala igual.
- **Cambia `settings.json` de Claude Code**: hooks que corren `node` al abrir la sesión y al editar, reglas
  `deny`, variables de entorno. Registra dos servidores MCP (`context7`, remoto, y la memoria `engram`, local;
  `--no-memory` la evita).
- **Escribe un bloque de instrucciones** en el archivo global de cada agente (`~/.claude/CLAUDE.md`,
  `~/.codex/AGENTS.md`, `~/.gemini/GEMINI.md`...). Lo tuyo en esos archivos queda.
- **Deja el modo de permisos `auto` en Claude Code** si no elegiste otro modo: un clasificador revisa cada
  acción y frena las riesgosas. Si tu cuenta no tiene ese modo, Claude Code sigue pidiendo aprobación.
  `--no-auto` lo evita.
- **Registra un hook de inicio de sesión** en los agentes que tengas (Codex, Gemini CLI, Cursor, Copilot CLI,
  Antigravity) para avisarte de una versión nueva. `MRYDEX_AI_NO_UPDATE_CHECK=1` apaga la consulta.
- **Instala el comando `mrydex-ai` en tu npm global** (`npm install -g`) al correr por `npx`. También el CLI de
  Claude Code si falta y, en frontend, `agent-browser`. `--no-external` lo evita.
- **Dentro de un repo git también escribe en ese repo** (`AGENTS.md`, `CLAUDE.md`, `.cursorrules`, `.gitignore`, `skills/`,
  un hook de git de graphify). `--global` no suma el repo actual; los repos donde ya instalaste se actualizan
  igual.

> [!WARNING]
> Los hooks de Claude Code corren `git`, `dotnet format` y el prettier del repo en el que trabajás, con su
> configuración: abrí con Claude Code solo repos en los que confiás. Solo se ejecuta un prettier sin versionar
> dentro de un repo git, que es el que deja `npm install`; si git no responde, no se formatea.
>
> `guard-secrets` es una red de seguridad, no una barrera: revisa lo que el agente edita, no lo que escribe por
> terminal.

## Instalar

Instala todo (los dos stacks, en todos los agentes que tengas):

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai --yes
```

Chequea que quedó bien (todo en verde es que está bien; una cruz dice qué falta):

```bash
mrydex-ai doctor
```

Muestra todos los comandos y qué hace cada uno:

```bash
mrydex-ai help
```

> [!TIP]
> Si la terminal no reconoce `mrydex-ai`, abrí una nueva. Si sigue sin reconocerlo (no se instala con
> `--no-external`, en CI o si npm falló), instalalo a mano con el comando de abajo.

```bash
npm install -g --allow-git=root github:MRydex/mrydex-ai
```

## Usar las skills

Se cargan solas en los agentes con instrucciones globales (ver [la tabla de agentes](#qué-recibe-cada-agente)):

| Skill | Se carga en repos con | Para forzarla en otra carpeta |
| --- | --- | --- |
| `develop-back` | `*.sln`, `*.csproj`, `Program.cs` o `nest-cli.json` | `/develop-back` |
| `develop-front` | `angular.json` o código de frontend | `/develop-front` |

No existe un `/mrydex-ai`: ese es el nombre del instalador.

## Actualizar

Trae la última versión y actualiza lo que ya tenías y el comando `mrydex-ai`:

```bash
mrydex-ai update
```

Lo mismo sin el comando instalado, o con una versión anterior a la 2.1.8 (`mrydex-ai install` y `sync` no traen
la versión nueva: reaplican la que ya tenés):

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install
```

Si hay una versión nueva, te avisa una vez por día: el comando `mrydex-ai` al terminar (por ejemplo
`mrydex-ai doctor`) y tu agente al abrir la sesión (Claude Code, Codex, Gemini CLI, Cursor, Copilot CLI y
Antigravity). Nunca actualiza solo.

> [!NOTE]
> En Codex hay que aprobar el hook una vez: abrí Codex y escribí `/hooks`.

## Instalar solo una parte

Un stack y un agente, en tu home (por ejemplo, backend y Claude Code). Se suma a lo que ya tenías:

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install --stack back --agent claude --global
```

Varios agentes a la vez:

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install --agent claude,codex
```

Con menú para elegir stack y agente (sale solo la primera vez y con terminal):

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

## Memoria

Viene activa: el agente recuerda decisiones entre sesiones con
[Engram](https://github.com/Gentleman-Programming/engram), un binario local con SQLite, sin cuenta ni servicio
pago. Al instalarlo baja el binario y verifica su SHA-256. En Claude Code, Codex y Gemini CLI no hay que
invocarla: el agente busca y guarda solo, en todas las sesiones. Cada `install` o `update` deja Engram en su
último release.

Ver lo que guardó:

```bash
engram tui
```

Buscar un texto:

```bash
engram search "<texto>"
```

Si `engram` no está en el PATH, usá su ruta completa:

```bash
# Windows (PowerShell)
& "$env:LOCALAPPDATA\engram\bin\engram.exe" tui

# macOS y Linux
~/.local/bin/engram tui
```

### Copia y otra máquina

Todo vive en un solo archivo: `~/.engram/engram.db`. No hay cuenta ni nube: la memoria pasa de una máquina a otra
con un archivo que vos movés. Los comandos de abajo andan igual en PowerShell, bash y zsh.

Pasarla a mano:

1. En la máquina de origen:

   ```bash
   cd ~
   engram export memoria.json --all
   ```

2. Abrí la carpeta donde quedó `memoria.json` y copialo (pendrive, mail, Drive) a la otra máquina:

   ```bash
   # Windows (PowerShell)
   explorer $HOME

   # macOS
   open ~
   ```

   En la otra máquina, dejalo en la carpeta que abre el mismo comando.

3. En la otra máquina:

   ```bash
   cd ~
   engram import memoria.json
   ```

Importar suma a lo que ya hay y no duplica: se puede repetir sin borrar nada. Para que las dos queden iguales,
hacelo en los dos sentidos.

### Elegir la carpeta

Engram lee y escribe en una sola carpeta. Para que use otra en vez de `~/.engram`, definí la variable de entorno
`ENGRAM_DATA_DIR` y cerrá y volvé a abrir el agente y la terminal:

```bash
# Windows
setx ENGRAM_DATA_DIR "D:\engram"

# macOS y Linux: en ~/.bashrc o ~/.zshrc
export ENGRAM_DATA_DIR="$HOME/datos/engram"
```

La carpeta nueva arranca vacía: exportá antes de cambiarla e importá después. `engram stats` muestra qué base
está usando.

No puede leer de varias carpetas a la vez. Para juntar memorias de varios lados, importá cada una: `engram import`
con cada JSON, o `engram sync --import` en cada carpeta que tenga un `.engram/`. Todo queda en la misma base.

### Sincronizar

**Con GitHub (recomendado).** Un repo privado funciona como un pendrive compartido: cada máquina deja ahí lo que
anotó y levanta lo que anotaron las otras. No tiene código, solo memorias. Tiene que ser **privado**: lleva lo que
el agente anotó de tus proyectos.

Una sola vez: creá en GitHub un repo privado vacío (por ejemplo `engram-memorias`) y clonalo en cada máquina:

```bash
cd ~
git clone https://github.com/<tu-usuario>/engram-memorias.git
```

Subir lo de esta máquina:

```bash
cd ~/engram-memorias
engram sync --all
git add .engram/
git commit -m "sync engram"
git push
```

`engram sync --all` guarda en `.engram/` solo las memorias que todavía no subió, en un archivo nuevo cada vez: dos
máquinas que suben a la vez no se pisan.

Traer lo de las otras máquinas:

```bash
cd ~/engram-memorias
git pull
engram sync --import
```

`engram sync --import` suma a tu base lo que todavía no tenías. No borra nada.

`engram sync --status` muestra cuánto falta importar. Dentro del repo de un proyecto, `engram sync` (sin `--all`)
exporta solo las memorias de ese proyecto: sirve para compartirlas con el equipo, y quien clone el repo las ve.

**Con Google Drive, OneDrive o Dropbox.** Exportá el JSON a la carpeta sincronizada y en la otra máquina importalo
desde ahí:

```bash
engram export "G:\Mi unidad\engram\memoria.json" --all
engram import "G:\Mi unidad\engram\memoria.json"
```

No pongas la base adentro de la carpeta sincronizada (ni con `ENGRAM_DATA_DIR`): es un SQLite que se escribe
mientras el agente trabaja, y el cliente de sincronización puede subirlo a medias y corromperlo.

**Con servidor propio.** `engram cloud` sincroniza contra un servidor que levantás vos (`engram cloud serve`, con
Postgres). No hay servicio alojado al que registrarse.

En los tres casos lo exportado va sin cifrar y tiene lo que el agente anotó de tus proyectos: repo privado o
carpeta que solo veas vos.

No instalarla, o quitarla si estaba:

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install --no-memory
```

Volver a activarla:

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install --memory
```

## Deshacer

Antes de cambiar un archivo tuyo (`settings.json`, `CLAUDE.md`, `AGENTS.md`, `.gitignore`...), se guarda una
copia. Se conservan las de las últimas 10 corridas y la primera, que tiene tus archivos como estaban antes de
instalar.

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

`restore` deja una copia nueva: repetir `restore latest` vuelve al estado anterior, no retrocede más. Restaurar
una copia vieja pisa lo que editaste desde entonces.

> [!WARNING]
> Las copias guardan tu `settings.json` tal cual: si tenía tokens, siguen ahí hasta que borres
> `~/.mrydex-ai/backups`. `uninstall` no borra esa carpeta ni `~/.mrydex-ai/editadas`, donde quedan las copias
> de las skills que habías editado: se borran a mano.

## Desinstalar

Quita lo que instaló este paquete y deja lo tuyo (pide confirmación). No toca graphify (ni su hook de git ni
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

Quitar el comando `mrydex-ai` (`uninstall` no lo quita):

```bash
npm uninstall -g mrydex-ai
```

## Qué recibe cada agente

Solo los agentes que ya están en tu máquina. La excepción son las carpetas de skills `~/.claude/skills` y
`~/.agents/skills` (Codex), que se crean siempre que elijas esos agentes o todos.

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

## Comandos y opciones

| Comando | Qué hace |
| --- | --- |
| `install` | Instala o reaplica la versión que tenés. Es el que corre por defecto. |
| `update` | Trae la última versión y actualiza lo instalado y el comando `mrydex-ai`. |
| `sync` | Repone las skills y subagentes del paquete. |
| `doctor` | Chequea que la instalación quedó bien. |
| `restore` | Vuelve tus archivos a una copia anterior. |
| `uninstall` | Quita lo que instaló este paquete. |
| `review` | Revisión con evidencia de un cambio. |
| `version` | Muestra la versión que tenés y si hay una más nueva. |
| `help` | Muestra todos los comandos y qué hace cada uno. |

Todos menos `review` aceptan `--dry-run`, que muestra qué haría sin escribir nada.

| Opción de `install` | Qué hace |
| --- | --- |
| `-s, --stack back\|front\|all` | Stack a instalar. Acepta `back,front`. |
| `-a, --agent <nombre>` | `all`, `claude`, `codex`, `antigravity`, `cursor` (o `windsurf`), `universal` (o `copilot`). Acepta varios con coma. Con `cursor`, `windsurf`, `universal` o `copilot` equivale a `all`. |
| `-y, --yes` | Sin preguntar: todos los stacks y agentes. En `uninstall`, sin pedir confirmación. |
| `-g, --global` | Solo el home, aunque estés en un repo. |
| `-w, --workspace` (o `-b, --bridge`) | También en el repo actual, con archivos puente (`AGENTS.md`, `CLAUDE.md`, `.cursorrules`). Dentro de un repo git ya es así con `--agent all`, `codex`, `cursor`, `windsurf`, `universal` o `copilot`. |
| `-t, --target <ruta>` | Solo copia las skills a `<ruta>/<skill>`. No configura nada más. |
| `--no-memory` / `--memory` | Sin memoria persistente / con memoria. |
| `--no-auto` / `--auto` | Sin modo de permisos en Claude Code / con el modo `auto` (por defecto). |
| `--bypass` | Claude Code en `bypassPermissions`: las herramientas corren sin revisión ni aprobación. |
| `--no-external` | No baja caveman, skills externas, plugins, context7, el CLI de Claude Code, `agent-browser` ni la memoria. Graphify se instala igual. |
| `--advisor <modelo>` | Claude Code: advisor (`fable`, `opus`, `sonnet`, `off`). Sin el flag no se configura. |

> [!TIP]
> Para que todo el equipo use la misma versión, fijá el tag: `github:MRydex/mrydex-ai#v4.0.0`.

## Revisión con evidencia

No revisa el código sola: es un control que ata una revisión a un cambio exacto y deja constancia. Corre dentro
de un repo git.

> [!IMPORTANT]
> El recibo no autoriza commit, push ni PR: eso sigue siendo tuyo.

### No hace falta escribir el comando

Alcanza con pedírselo al agente en tus palabras: "hacé una revisión", "revisá esta rama contra main". Las
instrucciones globales que deja `install` le dicen que siga estos pasos cuando vos pedís una revisión, y también
solo, sin que se lo pidas, cuando el cambio es de riesgo alto. En Claude Code, además, un hook se lo recuerda si
termina un cambio de riesgo alto sin recibo.

Los revisores son subagentes, así que el flujo completo corre en Claude Code y en Codex. Sin `mrydex-ai` instalado
el agente puede revisar igual, pero a su manera: sin medir el riesgo, sin revisores fijos y sin recibo.

### Qué pasos sigue

| Paso | Comando | Qué hace |
| :---: | --- | --- |
| 1 | `assess` | Mide el riesgo del cambio (`passive`, `medium` o `high`) según lo que toca: datos, seguridad, contratos que otros consumen, concurrencia, entrega. |
| 2 | `start` | Congela el cambio (guarda el hash del diff) y dice qué revisores hacen falta. |
| 3 | `record` | Cada revisor es un subagente que lee el diff y devuelve hallazgos. El resultado se anota acá. |
| 4 | `run -- <comando>` | Corre el build o los tests y ata el resultado a ese mismo cambio. |
| 5 | `approve` | Emite el recibo solo si están todos los revisores y la verificación, y el código no cambió después de congelarlo. |

Si se edita algo después de `start`, el hash cambia y la revisión empieza de nuevo. Con riesgo `passive` o `medium`
no hay revisión, salvo que la pidas.

### Qué cambio revisa

Por defecto, lo que tenés sin commitear (incluidos los archivos nuevos):

```bash
mrydex-ai review assess
```

Una rama contra otra: parate en la rama a revisar y pasá la otra con `--base-ref`. Revisa los commits de tu rama que
no están en la otra. Acepta una rama, un tag o un hash:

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

## Más detalle

Dónde instala, qué cambia en Claude Code, qué herramientas de terceros baja, los hooks, los subagentes y cómo se
publica una versión: [FUNCIONAMIENTO.md](./FUNCIONAMIENTO.md).

## Licencia

MIT. Ver [LICENSE](./LICENSE).
