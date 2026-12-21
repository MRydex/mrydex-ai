# mrydex-ai

Instalador único de las skills `develop-back`, `develop-front` y `develop-game`. Reemplaza a los repos
`skills-backend-mrydex` y `skills-frontend-mrydex`.

- Si el pedido es revisar, actualizar o poner al día una skill o el instalador: leer primero
  `FUENTES.md` y repasar **todas** las filas del stack pedido (todas las tablas si no nombra uno).
- El instalador es un binario de Go: `cmd/mrydex-ai` despacha a `internal/installer` (comandos), `internal/hooks`
  (`mrydex-ai hook <nombre>`) e `internal/review` (`mrydex-ai review <comando>`). `bin/mrydex-ai.js` es solo el
  lanzador de npx: consigue el binario y le pasa los argumentos.
- Lo que cambia entre stacks vive en `stacks.go`, `roles.go` y `externalskills.go` de `internal/installer`. El resto
  del paquete es común: no agregar ahí un `if` por stack.
- Todo archivo que también es del usuario se escribe con `writeFileSafe` / `removeFile` de `internal/installer/state.go`
  (dejan snapshot). Todo archivo propio se registra con `track`, o con `writeOwned` si el usuario puede querer
  editarlo (guarda su hash y no lo pisa), así `uninstall` y la poda lo encuentran.
- Rutas por agente: solo en `internal/installer/agents.go`. Nunca crear la carpeta de un agente que no está instalado.
- Antes de terminar un cambio: `npm test`. La prueba corre en un home temporal; nunca probar `install` real
  contra el home de la máquina sin que el usuario lo pida.
- `main` es el release: `npx github:MRydex/mrydex-ai` instala lo que hay ahí. El merge y el push a `main` los hace
  el usuario; el CI (`.github/workflows/check.yml`) corre `npm test` en cada PR. `release.yml` publica los
  binarios de cada versión nueva de `main` en un release `vX.Y.Z`. Un cambio en `cmd/`, `internal/`, `skills/`,
  `templates/` o `mods/` sube la versión de `package.json` (`npm version patch`): sin versión nueva no hay release
  y el cambio no le llega a nadie; el CI frena ese PR.
- `internal/hooks` e `internal/review` corren en cada sesión de quien instaló: no importan `internal/installer`, y un
  hook que falla por dentro sale con 0.
- Las reglas que nacieron como regex de JavaScript se compilan con `internal/jsre`; los JSON del usuario se leen y
  escriben con `internal/jsonx` (conserva el orden de las claves y el formato que dejaba Node).
- Sin dependencias: Go 1.24+ y la biblioteca estándar. `skills/`, `templates/`, `mods/` y `package.json` van
  embebidos en el binario (`embed.go`); la versión sale de `package.json`.
- Herramientas de desarrollo: `go run ./cmd/dev check [--online]` y `go run ./cmd/dev sync-version`.
- `.claude/hooks/on-stop.js` sigue en JavaScript: es el hook de Stop de este repo en las sesiones en la nube, no parte
  del paquete.
- `templates/*/CLAUDE.md`, `AGENTS.md` y `.cursorrules` son plantillas que el instalador copia a otros repos:
  al leerlas o editarlas, sus reglas de .NET, Angular y juegos no valen para este repo.
