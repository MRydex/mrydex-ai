# Instrucciones de revisión

Una falla en este repo es que el instalador pise, borre o deje sin poder restaurar un archivo del usuario
(`settings.json`, `CLAUDE.md`, `AGENTS.md`, `.gitignore`), o que deje en el home o en un repo algo que `uninstall`
no encuentra. Eso siempre es Important: `main` es lo que instala `npx github:MRydex/mrydex-ai`, así que lo que se
mergea llega a todas las máquinas.

- Una afirmación sobre el comportamiento lleva archivo y línea como evidencia.
- Si un bug es parte de un patrón, decirlo, así se corrigen todos los casos.
- Cuando cambia algo que escribe en disco (`lib/state.js`, `lib/claude.js`, `lib/project.js`, `lib/subagents.js`):
  comprobar que cada escritura pasa por `writeFileSafe`, `removeFile`, `track` o `writeOwned`, y que `uninstall` y
  `restore` la deshacen.
- Cuando cambia `hooks/`: `hooks/review.js` no importa nada de `lib/`, y un hook que falla por dentro sale con 0
  (no frena la sesión de quien lo tiene instalado).
- Un `if` por stack fuera de `lib/stacks.js`, `lib/roles.js` y `lib/external-skills.js` es Important. Una dependencia
  de npm nueva, también: el paquete no tiene ninguna.
- No revisar `CHANGELOG.md` ni lo que ya chequea `npm test` (links, anclas, referencias `§N.M`, versión).
- Estilo y nombres son Nit. Reportar cinco como máximo.
