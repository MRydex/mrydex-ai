# mrydex-ai

Instalador único de las skills `develop-back`, `develop-front` y `develop-game`. Reemplaza a los repos
`skills-backend-mrydex` y `skills-frontend-mrydex`.

- Si el pedido es revisar, actualizar o poner al día una skill o el instalador: leer primero
  `FUENTES.md` y repasar **todas** las filas del stack pedido (todas las tablas si no nombra uno).
- Lo que cambia entre stacks vive en `lib/stacks.js`, `lib/roles.js` y `lib/external-skills.js`. El resto de
  `lib/` es común: no agregar ahí un `if` por stack.
- Todo archivo que también es del usuario se escribe con `writeFileSafe` / `removeFile` de `lib/state.js`
  (dejan snapshot). Todo archivo propio se registra con `track`, o con `writeOwned` si el usuario puede querer
  editarlo (guarda su hash y no lo pisa), así `uninstall` y la poda lo encuentran.
- Rutas por agente: solo en `lib/agents.js`. Nunca crear la carpeta de un agente que no está instalado.
- Antes de terminar un cambio: `npm test`. La prueba corre en un home temporal; nunca probar `install` real
  contra el home de la máquina sin que el usuario lo pida.
- `main` es el release: `npx github:MRydex/mrydex-ai` instala lo que hay ahí. El merge y el push a `main` los hace
  el usuario; el CI (`.github/workflows/check.yml`) corre `npm test` en cada PR.
- `hooks/review.js` se copia suelto a `~/.mrydex-ai/` y a los hooks de Claude Code: no puede importar nada de `lib/`.
- Sin dependencias: Node 22.20+ y la biblioteca estándar.
- `templates/*/CLAUDE.md`, `AGENTS.md` y `.cursorrules` son plantillas que el instalador copia a otros repos:
  al leerlas o editarlas, sus reglas de .NET, Angular y juegos no valen para este repo.
