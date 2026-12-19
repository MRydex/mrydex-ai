![mrydex-ai](assets/logo.png)

# mrydex-ai

**Un solo comando deja a tus agentes de IA trabajando con las reglas del equipo.**

[![Versión](https://img.shields.io/github/v/tag/MRydex/mrydex-ai?label=versi%C3%B3n&color=2ea44f)](https://github.com/MRydex/mrydex-ai/tags)
[![Go](https://img.shields.io/badge/binario-Go-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Dependencias](https://img.shields.io/badge/dependencias-0-blue)](package.json)
[![Licencia](https://img.shields.io/badge/licencia-MIT-yellow)](LICENSE)

[Instalar](#instalar) · [Actualizar](#actualizar) · [Deshacer](#deshacer) · [Desinstalar](#desinstalar) ·
[Memoria](#memoria) · [Revisión](#revisión-con-evidencia) · [Agentes](#qué-recibe-cada-agente) ·
[Comandos](#comandos-y-opciones)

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
> comandos de terminal y en los pedidos web (`WebFetch`, `WebSearch`), solo tokens y claves de formato conocido. El recibo de `review run` guarda el comando sin
> los valores que reconoce como secreto; `-p valor` fuera de `docker login`, `az login`, `mysql`, `mysqldump` y
> `mysqladmin` (pegada), `sqlcmd`, `osql` y `bcp` (estos tres, `-P`) no se reconoce (de `dotnet user-secrets set` se
> tapan la clave y el valor), y un valor sin comillas termina en el primer espacio. Dos comandos que solo difieren en ese
> valor cuentan como la misma verificación: vale la última corrida.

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

> [!WARNING]
> Un antivirus corporativo puede frenar o borrar un ejecutable recién bajado que todavía no conoce (visto con
> Symantec Endpoint Protection). Si el binario bajado no corre, `npx` lo compila con Go cuando está instalado; con
> `install.ps1` o `mrydex-ai update` el mensaje lo dice y la salida es `go install`, o pedir que se permita el binario.

### Instalar solo una parte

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

### Consultar

Ver lo que guardó:

```bash
engram tui
```

Buscar un texto:

```bash
engram search "<texto>"
```

Si `engram` no está en el `PATH`, usá su ruta completa:

```bash
# Windows (PowerShell)
& "$env:LOCALAPPDATA\engram\bin\engram.exe" tui

# macOS y Linux
~/.local/bin/engram tui
```

### Llevar a otra máquina

Todo vive en un solo archivo, `~/.engram/engram.db`, y pasa de una máquina a otra con un archivo que movés vos.
Los comandos andan igual en PowerShell, bash y zsh.

1. En la máquina de origen:

   ```bash
   cd ~
   engram export memoria.json --all
   ```

2. Copiá `memoria.json` (pendrive, mail, Drive) a la otra máquina, en la carpeta que abre este comando:

   ```bash
   # Windows (PowerShell)
   explorer $HOME

   # macOS
   open ~
   ```

3. En la otra máquina:

   ```bash
   cd ~
   engram import memoria.json
   ```

Importar suma a lo que ya hay y no duplica: se puede repetir sin borrar nada. Para dejar las dos iguales, hacelo
en los dos sentidos.

### Sincronizar

**Con GitHub (recomendado).** Un repo privado hace de pendrive compartido: cada máquina sube lo que anotó y baja
lo que anotaron las otras. No lleva código, solo memorias, pero tiene que ser **privado**: incluye lo que el
agente anotó de tus proyectos.

Una sola vez: creá en GitHub un repo privado vacío (por ejemplo, `engram-memorias`) y clonalo en cada máquina:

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

`engram sync --import` suma lo que todavía no tenías, sin borrar nada. `engram sync --status` muestra cuánto falta
importar. Dentro del repo de un proyecto, `engram sync` (sin `--all`) exporta solo las memorias de ese proyecto:
sirve para compartirlas con el equipo, y quien clone el repo las ve.

**Con Google Drive, OneDrive o Dropbox.** En la máquina de origen, exportá a la carpeta sincronizada:

```bash
engram export "G:\Mi unidad\engram\memoria.json" --all
```

En la otra máquina, importá desde ahí:

```bash
engram import "G:\Mi unidad\engram\memoria.json"
```

No pongas la base dentro de la carpeta sincronizada (tampoco con `ENGRAM_DATA_DIR`): es un SQLite que se escribe
mientras el agente trabaja, y el cliente de sincronización puede subirlo a medias y corromperlo.

**Con servidor propio.** `engram cloud` sincroniza contra un servidor que levantás vos (`engram cloud serve`, con
Postgres). No hay servicio alojado al que registrarse.

> [!WARNING]
> En los tres casos lo exportado va sin cifrar y tiene lo que el agente anotó de tus proyectos: usá un repo
> privado o una carpeta que solo veas vos.

### Cambiar la carpeta

Engram lee y escribe en una sola carpeta. Para usar otra en vez de `~/.engram`, definí `ENGRAM_DATA_DIR` y cerrá
y volvé a abrir el agente y la terminal:

```bash
# Windows
setx ENGRAM_DATA_DIR "D:\engram"

# macOS y Linux: en ~/.bashrc o ~/.zshrc
export ENGRAM_DATA_DIR="$HOME/datos/engram"
```

La carpeta nueva arranca vacía: exportá antes de cambiarla e importá después. `engram stats` muestra qué base está
usando.

No lee de varias carpetas a la vez. Para juntar memorias de varios lados, importá cada una (`engram import` con
cada JSON, o `engram sync --import` en cada carpeta que tenga un `.engram/`): todo queda en la misma base.

### Desactivar

No instalarla, o quitarla si estaba:

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install --no-memory
```

Volver a activarla:

```bash
npx -y --allow-git=root github:MRydex/mrydex-ai install --memory
```

## Revisión con evidencia

Un control que ata una revisión a un cambio exacto y deja constancia en un recibo. No revisa el código sola.
Corre dentro de un repo git.

> [!IMPORTANT]
> El recibo no autoriza commit, push ni PR: eso sigue siendo tuyo.

No hace falta escribir el comando: alcanza con pedírselo al agente ("hacé una revisión", "revisá esta rama contra
main"). Las instrucciones globales que deja `install` le indican seguir estos pasos cuando lo pedís, y también
solo cuando el cambio es de riesgo alto. En Claude Code, además, un hook se lo recuerda si termina un cambio de
riesgo alto sin recibo.

Los revisores son subagentes: el flujo completo corre en Claude Code y en Codex. Sin `mrydex-ai`, el agente puede
revisar igual, pero a su manera: sin medir el riesgo, sin revisores fijos y sin recibo.

| Paso | Comando | Qué hace |
| :---: | --- | --- |
| 1 | `assess` | Mide el riesgo del cambio (`passive`, `medium` o `high`) según lo que toca: datos, seguridad, contratos que otros consumen, concurrencia, entrega. |
| 2 | `start` | Congela el cambio (guarda el hash del diff) y dice qué revisores hacen falta. |
| 3 | `record` | Anota el resultado de cada revisor: un subagente que lee el diff y devuelve hallazgos. |
| 4 | `run -- <comando>` | Corre el build o los tests y ata el resultado a ese mismo cambio. |
| 5 | `approve` | Emite el recibo solo si están todos los revisores y la verificación, y el código no cambió después de congelarlo. |

Si se edita algo después de `start`, el hash cambia y la revisión empieza de nuevo. Si después de dos
correcciones los revisores siguen confirmando hallazgos, el agente deja de corregir y te informa lo que queda
abierto: decidís vos. Con riesgo `passive` o `medium` no hay revisión, salvo que la pidas.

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

## Comandos y opciones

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
| `--dry-run` | Muestra qué haría, sin escribir cambios. |
| `-v, --version` | Muestra la versión del paquete. |
| `-h, --help` | Muestra la ayuda. |

## Más detalle

Dónde instala, qué cambia en Claude Code, qué herramientas de terceros baja, los hooks, los subagentes y cómo se
publica una versión: [FUNCIONAMIENTO.md](./FUNCIONAMIENTO.md).

## Licencia

MIT. Ver [LICENSE](./LICENSE).
