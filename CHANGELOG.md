# Changelog

## 5.0.12

- `develop-back` §13.3, `develop-front` §11.3 y `develop-game` §10.3: releer el propio código no es verificar (el
  fallo más repetido en las trazas que leyó LangChain), y girar en círculo corta igual que el mismo error tres veces:
  el mismo archivo editado sin que un chequeo avance pide cambiar de enfoque.
- `develop-back` §13.8 y `develop-front` §11.8: tabla para una falla que se repite (qué se ve, qué le faltó al agente,
  dónde se arregla), antes de sumar otra regla. Una lección que vuelve aunque ya está escrita se propone pasar a un
  chequeo con el arreglo en el mensaje de error, y el archivo de instrucciones queda como mapa corto (OpenAI, *Harness
  engineering: leveraging Codex in an agent-first world*, 11/02/2026, leído el 28/12/2026).
- `develop-back` y `develop-front` §14.3.1: el effort máximo en todo no rinde más (53,9% en `xhigh` contra 63,6% en
  `high`, por timeouts).
- `develop-back` y `develop-front` §14.3.4: costo del harness de tres agentes (6 h y $200 contra 20 min y $9: 18 veces
  el tiempo y 22 el costo), peso del harness con el modelo fijo (52,8% a 66,5%) y quitar refuerzos de a uno al cambiar
  de modelo, nunca las reglas `deny`. Fuentes: LangChain, *Improving Deep Agents with harness engineering*
  (17/02/2026) y Anthropic, *Harness design for long-running application development* (24/03/2026), leídas el
  27/12/2026.
- `FUENTES.md`: fila nueva para harness engineering fuera de Anthropic (LangChain y OpenAI), en las tres tablas.
- No se volcó, con motivo: migrar a Bun para test, lint y formato (la skill usa el runner que el repo ya tiene y
  Angular va sin archivos de test; los tiempos son de proyectos chicos de un tercero); las nueve piezas de un harness
  como glosario (la skill ya las aplica: subagentes, tope de intentos, reglas `deny`, memoria, revisión con
  evidencia); LangChain, *The Anatomy of an Agent Harness* (10/03/2026, leído el 28/12/2026): definiciones, sin cifras
  ni regla nueva; del post de OpenAI, las capas de arquitectura con linters propios, los agentes de limpieza y el
  merge con pocos bloqueos (los autores avisan que depende de su repo y de su volumen).

## 5.0.11

- `develop-front` §15.10 y `checklists.md`: cuatro avisos de `@angular/ssr` del 11 al 18/12/2026 que faltaban
  (GHSA-6f35-j6gv-mcmq, 38mp-g2hm-37rg, wvhj-7v3h-7wf6 y c9cv-2jpm-q459). En v21 el piso pasa de 21.2.33 a 21.2.34;
  20.x no tiene parche. Regla nueva: el `HttpClient` de `provideAppInitializer` atrapa su error. Corrección de un
  dato: la skill decía que 22.3.1, 22.3.2 y 21.2.34 eran endurecimiento sin aviso, y el `checklists.md` daba por
  bueno `@angular/ssr` 22.1.7. `npm audit` no los marca. Fuente: avisos de `angular/angular-cli`.
- `develop-front` §15.10, §18.7 y `checklists.md`: el piso de pnpm sube de 12.28.0 a 12.31.0 (arreglos de seguridad
  de 12.30.0 y 12.31.0 sin CVE) y se suman GHSA-288g-9q44-phgg (secretos del entorno, alto) y GHSA-r8h2-fw6m-qq88.
- `develop-front` §15.10 y `checklists.md`: el piso de `tar` sube de 8.1.12 a 8.2.1 (GHSA-q375-c72j-q2hj,
  25/12/2026). Corrección de un dato: GHSA-4fq2-59rh-c7cw ya está publicado.
- `develop-back` §22.15 y `checklists.md`: el piso de `tedious` sube de 20.4.1 a 20.6.0 (GHSA-wwm4-gmj2-446j,
  16/12/2026, alto) y se suma GHSA-wj7m-ffj3-574h (credenciales en claro). Corrección de un dato: 20.6.0 figuraba
  como sin aviso.
- `develop-back` §22.15 y `develop-front` §15.10: los cuatro DoS de diciembre de `ws` ya tienen GHSA; el piso no cambia.
- `develop-back` §10.1 y `checklists.md`: datos sensibles, `traceparent` / `baggage` de afuera, endpoints de métricas y
  cardinalidad en la telemetría (OWASP *Observability and Telemetry Pipeline Security Cheat Sheet*, 25/12/2026).
- Fecha "Repasado el" de §11.8 (back) y de §15.10 (front) al 26/12/2026.
- `FUENTES.md`: filas revisadas al 2026-12-26 y fila nueva para los avisos publicados solo en el repo del paquete.
  Fuera de la skill: psqlODBC 18.00.0010 (CVE-2026-159032 a 159039, 24/12) donde haya ODBC contra PostgreSQL, por
  ejemplo un linked server (DBA); KEV sin altas desde el 23/12; OpenSSL CVE-2026-120664 sigue sin arreglo publicado.
- No se volcó, con motivo: `@nestjs/microservices` GHSA-q5wq-qfpc-x3pf (la skill no trata microservicios);
  `@vitejs/plugin-legacy` GHSA-5wmx-27cc-3x7g (la skill no lo usa); `adalflow` de PyPI comprometida (no se usa); los
  cambios del 24 al 26/12 en los cheat sheets de OAuth2 (PKCE y redirect URI exacta ya están), agentes de IA, MCP,
  XSS y WebSocket (sin regla nueva); `angular/angular` `70ea353` y `nestjs/nest` del 24/12 (sin release).
- Pendiente: KB por versión de Windows y workaround de CVE-2026-145705 (MSRC fuera de la red); versión 12.x
  corregida de GHSA-288g-9q44-phgg; CVE o GHSA de DOMPurify 3.5.2; commits de `ws` (`facb62f`) y de DOMPurify
  (`1ae7e52`) sin release; versión corregida de Cursor para CVE-2026-156671 (afectado hasta 3.35.11); "Getting the
  most out of Opus 5.6" (`claude.dev`); instalador, lo decide una persona: retirar `--advisor` y `configureAdvisor`
  antes del 05/01/2027, `skills` 1.12.2, 10 de los 11 repos de `pinned` con HEAD más adelante, fijar `caveman` y
  `agent-browser`, y evaluar `"onFailure": "block"` en `guard-secrets`; NVD, MSRC, OSV, `postgresql.org`, Chrome
  Releases, blogs de .NET, Angular, TypeScript y Azure DevOps, y `claude.dev` sin revisar (hosts fuera de la red).

## 5.0.10

- `develop-front` §2.8 y §2.13.1: con SSR, `localStorage` no se lee directo en el constructor (también corre en el
  servidor): el método que llama el constructor lo lee adentro de `afterNextRender()`. Antes la regla chocaba con §9.7.
- `develop-front` §2.7: con SSR, un signal que se lee del storage al arrancar no se persiste con un `effect`: corre
  antes de la lectura y pisa la preferencia guardada.
- `develop-front` §9.7 y `checklists.md`: el `grep` de globales suma `screen`, `history`, `devicePixelRatio`,
  `indexedDB` y otros, y busca también en `projects/`, `apps/` y `libs/`. Un global que falta en el
  servidor da `404` o un `200` incompleto, nunca `500`: hay que mirar el log;
  `inject(DOCUMENT).cookie` lanza `NotYetImplemented`; `HTMLElement` y `Event` sí existen ahí. Medido con una app
  Angular 22.3 con SSR en Node 24, una ruta por global.

## 5.0.9

- `develop-front` §9.7 y `checklists.md`: pasar una app existente a SSR. Búsqueda de los globales del navegador y con
  qué se reemplaza cada uno; `inject(DOCUMENT).defaultView` y `typeof navigator` no sirven para eso (probado con
  `@angular/platform-server` 22.3.4 y Node 24).
- `develop-front` §9.7.1 y `checklists.md`: el transfer cache deja en el HTML la respuesta entera, no solo lo que
  muestra el template; el recorte va en el `Response` del back.

## 5.0.8

- `develop-back` y `develop-front` §14.3.5: el advisor nativo de Claude Code está deprecado y se apaga el 05/01/2027
  (20/01/2027 en Enterprise por AWS Marketplace, Claude Platform on AWS y Google Cloud): no se configura en nada nuevo.
  Se suma Sonnet 5.6 a los pareos. Corrección de un dato: la skill lo daba como experimental. Fuente:
  `code.claude.com/docs/en/advisor`, leída el 24/12.
- `develop-back` §11.2 y `checklists.md`: la vida máxima de una cookie de `AddCookie` pide `AllowRefresh = false` o
  `SlidingExpiration = false`; `ExpiresUtc` solo no alcanza. Fuente: `dotnet/AspNetCore.Docs`, commit `a275283` del
  23/12/2026.
- `develop-front` §10.8 y `checklists.md`: cinco typosquats maliciosos de `chrome-devtools-mcp` (MAL-2026-22257,
  22259, 22260, 22261 y 22263, 22/12/2026); el nombre de un paquete de `npx -y` se copia y se compara.
- `develop-back` y `develop-front` §14.9 y `checklists.md`: las dependencias empaquetadas en una skill son código sin
  revisar, y la revisión termina antes de que un agente la cargue (OWASP *AI Agent Security Cheat Sheet*, 24/12/2026);
  `claudeeyes` (PyPI, MAL-2026-22305) se suma a los paquetes que roban credenciales.
- `develop-front` §15.10 y `checklists.md`: fila nueva `domutils` 4.1.0 (seis avisos de DoS del 22/12/2026; llega por
  `beasties`). El piso de `tar` sube de 8.1.9 a 8.1.12 por GHSA-chm8-5wf2-8h5g (sin publicar; el repaso anterior lo dio
  por robustez: era un error).
- `develop-back` §22.15: `@nestjs/platform-ws` 12.7.6 y 11.2.15 ya fijan `ws` 8.23.4: se sube el padre y el
  `overrides` queda para quien no pueda.
- Fecha "Repasado el" de §11.8 (back) y de §15.10 (front) al 24/12/2026.
- `FUENTES.md`: filas revisadas al 2026-12-24. Fuera de la skill: IIS CVE-2026-105519 (en KEV, plazo vencido el
  13/12): el registro de Microsoft del 22/12 da los builds 2019 10.0.17763.9625, 2022 10.0.20348.6019 y 2025
  10.0.26100.34034; OpenSSL CVE-2026-120664 (baja), arreglo sin publicar; KEV del 22 y 23/12 sin nada del stack.
- No se volcó, con motivo: `axios` CVE-2026-139876 y CVE-2026-144616 (la skill no lo usa como dependencia);
  `chrome-devtools-axi` GHSA-x439-jhfh-v9x2 (la skill no lo nombra); `@fastify/jwt` CVE-2026-157213 (la skill usa
  `@nestjs/jwt`); cambio del cheat sheet de JWT sobre sesiones sin estado (no choca con §11.7); Vite 8.4.6 (sin
  seguridad).
- Pendiente: KB por versión de Windows y workaround de CVE-2026-145705 (MSRC fuera de la red); CVE o GHSA de los
  arreglos de `ws`, `tar` (8.1.9 y 8.1.12) y DOMPurify 3.5.2; commits de `ws` (22 y 23/12) y de DOMPurify (`1ae7e52`,
  24/12) todavía sin release; versión corregida de Cursor para CVE-2026-156671; informe de JFrog sobre
  LeaderboardCoup; instalador, lo decide una persona: retirar `--advisor` y `configureAdvisor` antes del 05/01/2027,
  `skills` 1.12.2, 10 de los 11 repos de `pinned` con HEAD más adelante, fijar `caveman` y `agent-browser`, y evaluar
  `"onFailure": "block"` en `guard-secrets`; notas de pnpm 12.30.1, `tedious` 20.6.0 y `@nestjs/core` 12.7.6 sin leer;
  NVD, MSRC, OSV, `postgresql.org`, Chrome Releases, blogs de .NET, Angular, TypeScript y Azure DevOps, y `claude.dev`
  sin revisar (hosts fuera de la red de la sesión).

## 5.0.7

- `develop-front` §15.10 y `checklists.md`: con SSR, el piso de `@angular/platform-server` sube a 22.3.4 / 21.2.28 por
  dos XSS de `domino` del 18/12/2026: GHSA-c5gg-3qwv-2g5v (alto) y GHSA-8w5q-8rmj-hq8m. 20.x no tiene parche.
  Corrección de un dato: el piso anterior, 22.3.3, sigue afectado por el primero, y 21.2.28 figuraba sin aviso de
  seguridad. Fuente: avisos de `angular/angular`.
- `develop-front` §15.10 y `checklists.md`: `zone.js` 0.16.4 como piso con SSR y Zone (CVE-2026-155331, mezcla de
  contexto entre pedidos), y GHSA-xv7p-c2jx-4fj7 de `@angular/upgrade` en la tabla: el texto decía que ese arreglo no
  tenía aviso publicado. Los pisos de las apps híbridas no cambian. GHSA-ffj9-42qx-f38h ya es CVE-2026-155343.
- `develop-front` §2.5: un `equal` en `computed()` que compara solo algunos campos deja la vista vieja cuando cambia
  otro.

## 5.0.6

- `develop-front` §9.6.4: el ejemplo de `PreloadingStrategy` selectiva no precarga con ahorro de datos (`saveData`) ni
  con red `2g` o `slow-2g`. `navigator.connection` solo existe en Chromium: en Safari y Firefox precarga normal.

## 5.0.5

- `develop-back` §11.6, `develop-front` §15.14 y `develop-game` (cierre de `06`): qué hacer cuando Claude frena un
  trabajo de seguridad autorizado. No se esquiva el bloqueo: se sigue con la revisión de código, se avisa y el área
  queda como "bloqueada por el modelo" en la cobertura. La salida es el Cyber Verification Program de Anthropic, que
  pide el usuario: sus tres niveles (Defense, Red Team y Specialized Access), quién puede pedir cada uno, lo que hay
  que avisar antes de recomendarlo (retención de datos, solo uso interno por defecto, controles exigidos y el cambio
  del 28/02/2027) y lo que ningún nivel habilita. Fuente: el artículo del centro de ayuda de Claude, versión del
  06/10/2026; fila nueva en `FUENTES.md`.

## 5.0.4

- `develop-back` §22.15 y `checklists.md`, y `develop-front` §15.10 y `checklists.md`: el piso de `ws` sube de 8.23.0
  a 8.23.4 (7.5.16, 6.2.9 y 5.2.10 en sus líneas). El `SECURITY.md` de `websockets/ws` suma cuatro DoS: buffers
  retenidos y `TypeError` sin atrapar al parsear frames (8.23.2, 09/12/2026), y event loop bloqueado al parsear frames
  y descompresión que sigue después de pasar `maxPayload` (8.23.4, 18/12/2026). Sin CVE ni GHSA al 22/12: `npm audit`
  no los marca. Corrección de un dato: el piso 8.23.0 de la 4.2.x ya no alcanzaba desde el 09/12, y el `overrides` de
  ejemplo para `@nestjs/platform-ws` pasa a 8.23.4 (12.7.4 sigue fijando 8.23.0). Fuente: `SECURITY.md`, commits
  `[security]` y tags del repo, leídos por git.
- `develop-back` §22.15: la fila de `mysql2` suma CVE-2026-139877 (GHSA-f763-mv98-7rv9, 21/12/2026; CVSS 3.1 7.4
  `AV:N/AC:H/PR:N/UI:N/C:H/I:H/A:N` y 4.0 9.1, asignados por VulnCheck; CWE-89): SQL injection por `query()` con `?`
  cuando el servidor tiene `NO_BACKSLASH_ESCAPES`, hasta 3.24.6; `execute()` no está afectado. El piso 3.26.5 ya lo
  cubría. Fuente: GitHub Advisory Database y registro del CVE en `cvelistV5`.
- `develop-back` §11.2 y `checklists.md`: el middleware automático de CSRF de .NET 11 no cubre una API JSON: solo
  evalúa endpoints con `IAntiforgeryMetadata` y `RequiresValidation = true`, y rechaza quien lee el formulario. Un
  endpoint con cookie que cambia estado sigue con `SameSite` y la validación de `Origin`. Fuente:
  `aspnetcore/security/anti-request-forgery.md` de `dotnet/AspNetCore.Docs`, commit `38a8d68` del 17/12/2026.
- `develop-front` §15.3 y `checklists.md` (app híbrida): tres CVE de AngularJS del 21/12/2026, sin parche por fin de
  vida (CNA: HeroDevs). CVE-2026-155758 (7.6, `AV:N/AC:L/PR:N/UI:R`, CWE-184): el `href` de un `<area>` no se sanea;
  CVE-2026-155759 (6.4, CWE-184): el `*` de `trustedResourceUrlList` cruza el userinfo; CVE-2026-133441 (4.3,
  CWE-1333): ReDoS con más de un `*`. Regla: sin URL de usuario en `<area>` y sin `*` en host ni puerto. Fuente:
  registros de `cvelistV5`.
- `develop-front` §15.3, §15.10 y `checklists.md`: el piso de DOMPurify con `SAFE_FOR_TEMPLATES` sube de 3.5.0 a 3.5.2
  (20/12/2026): el commit `ebaf408` cierra otro reensamblado de `{{…}}` cuando el parser reubica partes de tabla. Sin
  aviso publicado; se vuelca como piso, igual que los arreglos sin CVE de `mysql2`.
- `develop-front` §15.10 y `checklists.md`: el piso de `tar` sube de 8.0.2 a 8.1.9 (15/12/2026): el commit `c1fde64`
  corrige GHSA-4fq2-59rh-c7cw, un symlink que sale de la carpeta de extracción en POSIX. El aviso no está publicado al
  22/12: severidad sin asignar. La fila de `glob` suma CVE-2026-144291 (GHSA-c6wh-w8c3-cv3g, moderado, modificado el
  21/12), con el mismo piso 14.0.6.
- Fecha "Repasado el" de §11.8 (back) y de §15.10 (front) al 22/12/2026.
- `FUENTES.md`: 32 filas al 2026-12-22 y seis nuevas (`websockets/ws` en las dos tablas, arreglos sin aviso de
  `node-tar` y DOMPurify, CVE de AngularJS de HeroDevs, la doc de CSRF de ASP.NET Core y `claude.com/es/resources`).
  Fuera de la skill: Windows HTTP.sys CVE-2026-145705 (en KEV, el plazo venció el 19/12): el registro de Microsoft ya
  da los builds corregidos, Windows Server 2019 10.0.17763.9623, 2022 10.0.20348.6016 y 2025 10.0.26100.34029: DevOps
  compara el build de cada servidor IIS; Cursor CVE-2026-156671 (8.8, hasta 3.35.11, clic en un hover de blame que
  ejecuta un `command:` puesto en el autor de un commit): actualizar Cursor, y VS Code a 1.106 o más; KEV sin altas
  desde el 18/12.
- No se volcó, con motivo: `outputDir` del archivo de configuración de `dotnet ef` (pide `dotnet ef` 12.0, sin release
  estable); Angular 22.4.0-next.2 (solo `-next`); `typescript` 7.1.2 (la regla del equipo es 6.0.x); `YamlDotNet`
  18.1.2, `cron-parser` y `probe-image-size` (la skill no los nombra); curl CVE-2026-124332 (no es del stack); los dos
  artículos de `claude.com/es/resources` (lo que traen ya está en la skill).
- Pendiente: KB por versión de Windows y workaround de CVE-2026-145705 (MSRC fuera de la red de la sesión); CVE o GHSA
  de los arreglos de `ws`, `tar` 8.1.9 y DOMPurify 3.5.2, para sumar identificador y severidad; versión corregida de
  Cursor para CVE-2026-156671; instalador, lo decide una persona: `skills` 1.12.1 (`skillsCLI` sigue en 1.10.1), 10 de
  los 11 repos de `pinned` con HEAD más adelante, fijar `caveman` y `agent-browser`, y evaluar `"onFailure": "block"`
  (Claude Code 2.1.295 o superior) en el hook `guard-secrets`, que hoy sale con 0 si falla por dentro; notas de pnpm
  12.30.1, `mysql2` 3.27.0, `tedious` 20.6.0 y `@nestjs/core` 12.7.4 sin leer; NVD, MSRC, OSV, `postgresql.org`,
  Chrome Releases, blogs de .NET, Angular, TypeScript y Azure DevOps, y `claude.dev` sin revisar (hosts fuera de la
  red de la sesión).

## 5.0.3

- **Comando global roto tras `install` por npx** (`Error: Cannot find module ...\node_modules\mrydex-ai\bin\mrydex-ai.js`).
  `package.json` tenía un script `build`: con ese nombre npm corre un segundo `npm install` dentro del clon al
  instalar desde git, y en un `npm install -g` ese segundo también es global y deja `node_modules/mrydex-ai` sin
  `bin/`. El script pasa a llamarse `compile`, y `go run ./cmd/dev check` falla si vuelve un script `postinstall`,
  `build`, `preinstall`, `install`, `prepack` o `prepare`. Si el comando ya quedó roto:
  `npm install -g --allow-git=root github:MRydex/mrydex-ai`.
- `install` ya no da por instalado el comando global si npm termina sin error pero `npm ls -g` no muestra el paquete
  con su versión: avisa y deja el comando para instalarlo a mano.
- La versión del comando global se lee bien también cuando npm pinta su salida con color (`color=always`).

## 5.0.2

- `README.md` más corto, sin perder comandos: la memoria paso a paso (llevarla a otra máquina, sincronizarla, cambiar
  la carpeta) pasa a `MEMORIA.md`, que viaja en el paquete; las opciones de `install` y `uninstall`, el detalle de
  `guard-secrets` y cómo se dispara la revisión con evidencia pasan a `FUNCIONAMIENTO.md`. "Sin Node" e "Instalar solo
  una parte" quedan plegadas.
- `go run ./cmd/dev check` revisa también los links y anclas de `MEMORIA.md`.

## 5.0.1

- **develop-back** (§11.6, §20.9) y **develop-front** (§15.14): escáneres externos que se usan solo a pedido, sin
  que mrydex-ai instale nada. Semgrep Community Edition (análisis estático, con `--metrics off` y su límite de un
  archivo), Trivy (dependencias, secretos y configuración; fijado por commit SHA o digest por CVE-2026-33634),
  Gitleaks (ya cubierto por su skill) y los agentes de pentest Strix y Shannon (pedido explícito y destino
  confirmado, solo la app propia en un ambiente aislado).

## 5.0.0

El instalador, los hooks y la revisión con evidencia pasan de JavaScript a Go: un solo binario, sin dependencias.
Los comandos, las opciones y lo que escriben son los mismos.

- **Un binario.** `mrydex-ai` (`cmd/mrydex-ai`) trae adentro las skills, los templates y el mod de Claude Code.
  `install` y `sync` dejan una copia en `~/.mrydex-ai/bin`. Node ya no hace falta para instalar ni para los hooks:
  solo para `npx` y para las herramientas de terceros que se instalan con npm (caveman, skills externas,
  `agent-browser`); sin Node, esas se saltean con un aviso.
- **Hooks de Claude Code**: dejan de ser scripts de Node en `~/.claude/hooks/mrydex-ai/`. Son subcomandos del
  binario (`mrydex-ai hook guard-secrets | guard-rules | guard-spec | format-dotnet | format-prettier | session-start`
  y `mrydex-ai review hook-start | hook-stop`), registrados en `settings.json` con la ruta del binario instalado.
  El primer `install` o `sync` cambia los comandos, borra los scripts viejos y `~/.mrydex-ai/review.js`, y
  `restore` los devuelve. Fuera de Claude Code: `mrydex-ai hook guard-rules --reporte`.
- **Revisión con evidencia**: el bloque global nombra `<binario> review <command>` en lugar de
  `node ".../review.js" <command>`. Los recibos y las revisiones abiertas de la versión anterior siguen valiendo.
- **Distribución**: `npx github:MRydex/mrydex-ai` sigue igual. El paquete de npm es un lanzador
  (`bin/mrydex-ai.js`) que usa el binario de esta versión que ya esté en la máquina; si no, baja el del release de
  GitHub y lo verifica contra su SHA-256; si no lo consigue o no corre, lo compila con Go si está instalado. Sin
  Node: `install.ps1`, `install.sh` o `go install github.com/MRydex/mrydex-ai/cmd/mrydex-ai@main`.
- **Releases**: `.github/workflows/release.yml` publica, en cada push a `main` con una versión sin release, el
  binario de Windows, Linux y macOS (amd64 y arm64), `checksums.txt` y su `package.json`, después de pasar las
  pruebas. Como el binario lleva adentro las skills y los templates, todo cambio en ellos sube la versión: el CI
  frena el PR que cambia `cmd/`, `internal/`, `skills/`, `templates/` o `mods/` sin versión nueva. Mientras el
  release de una versión nueva todavía no está publicado, `npx` sin Go usa el del último release y lo avisa.
- **`update`**: por `npx` no cambia. Con el binario solo, baja el del último release, lo verifica contra su
  SHA-256, comprueba que corre, lo pone en su lugar con un rename y ejecuta su `install`. La última versión la lee del
  `package.json` del último release (por `npx`, del de `main`).
- **Sin red**: `MRYDEX_AI_RELEASE_URL` y `MRYDEX_AI_VERSION_URL` aceptan `file://`: el lanzador, `update` y los
  scripts instalan desde un release copiado a una carpeta.
- **Antivirus**: un antivirus corporativo puede frenar o borrar un ejecutable recién bajado que no conoce (visto con
  Symantec Endpoint Protection, que lo hizo con el binario bajado por Node, por curl y por el propio comando). El
  lanzador cae a compilar con Go; `update` e `install.ps1` lo dicen en su mensaje.
- **Paridad**: las reglas de `guard-secrets`, `guard-rules`, el redactado de `review run` y el cálculo de riesgo
  se compararon contra la versión en JavaScript con miles de textos generados (`internal/*/testdata`); los
  subagentes, el bloque global y el JSON de `settings.json` salen byte a byte iguales. `internal/jsre` traduce las
  regex de JavaScript y `internal/jsonx` conserva el orden de las claves y el formato de `JSON.stringify`.
- **Para quien mantiene el repo**: `npm test` corre `go vet`, `go run ./cmd/dev check` (suma el formato con
  gofmt) y `go test ./...`. `bin/check.js`, `bin/sync-version.js` y `bin/test.js` pasan a `cmd/dev` y a las pruebas
  de cada paquete. El CI prueba en Linux, Windows y macOS con Go 1.24 y el estable, y compila las seis plataformas.
  `.claude/hooks/on-stop.js` (hook de Stop de este repo en la nube) sigue en JavaScript.
- `doctor` chequea el binario de los hooks en lugar del script de revisión.
- `develop-front` §6.3 y `checklists.md`: lo que maneja el campo (`min`, `max`, `required`, `maxlength`, `disabled`,
  `readonly`, `value`, `name`) no se escribe en un elemento con `[formField]`: va en el schema; el build falla con
  NG8022. §6.1 ya no sugiere bindear esos atributos en controles nativos. §4.5: una ruta hija encadena con el
  resource de una ruta ancestro con `chain(ctx.resources()['x'] as Resource<T>)`. Fuente: `angular.dev/errors/NG8022`
  y `angular.dev/guide/routing/data-fetching-with-resources`.

## 4.2.9

- `develop-front` §15.10 y `checklists.md`, y `develop-back` §22.15 y `checklists.md`: el piso de Node en la línea 26
  sube de 26.15.0 a 26.15.1. CVE-2026-143945 (GHSA-x786-6gw9-p85p, 17/12/2026): use-after-free en el parser JSON de V8,
  `JSON.parse` de un documento mal formado y muy anidado; CVSS 3.0 9.8 (`AV:N/AC:L/PR:N/UI:N`, asignado por la CNA de
  OpenJS), CWE-416, ejecución de código demostrada al proyecto; afecta a Node 26.0.0 hasta 26.15.0, no a 22 ni a 24.
  Corrección de un dato: el piso de 26.15.0 de la 4.0.x ya no alcanza. Fuente: `nodejs.org/en/blog/vulnerability/december-2026-json-parse-vulnerability`
  y registro del CVE en `cvelistV5`.
- `develop-front` §15.10: `@angular/ssr` 21.2.34 y `@angular/platform-server` 21.2.28 (17/12/2026, según los
  changelogs; sin aviso de seguridad) para v21 con SSR. Fecha "Repasado el" de §15.10 (front) y §11.8 (back) al 19/12/2026.
- `FUENTES.md`: filas de .NET, Angular, Node, KEV y Advisory Database al 2026-12-19. Fuera de la skill: KEV del 16 al
  18/12 sin altas para el stack nuevas (Windows HTTP.sys CVE-2026-145705 ya anotado, límite 19/12: verificar con
  DevOps el parche en los servidores IIS); Mitel MiCollab, Barracuda ESG, Drupal y PingAM no están en el stack.
- No se volcó, con motivo: `typescript` 7.1.2 en `latest` (la regla del equipo es 6.0.x; sin cambio de guía todavía);
  Angular 22.4.0-next (solo `-next`).
- Pendiente: KB y build corregido de CVE-2026-145705 por versión de Windows (MSRC sin acceso desde la sesión);
  `skills` 1.11.0 (`SKILLS_CLI` sigue en 1.10.1); fijar `caveman` y `agent-browser`; NVD, MSRC, OSV, `postgresql.org`
  y Chrome Releases sin revisar; `lib/` sin revisar esta vez salvo `SKILLS_CLI`; malware de paquetes: las altas de `ossf/malicious-packages` desde el 16/12 se buscaron
  por nombre de las skills externas y del stack (caveman, agent-browser, engram, graphify, angular, nestjs, dapper, npgsql, anthropic): sin coincidencias.

## 4.2.8

Sale de una auditoría de las instrucciones (`/claude-api prompt-audit`) contra Claude Fable 5.2.

- Graphify: después de `graphify install`, el instalador corrige dos textos del `SKILL.md` que graphify escribe. La
  descripción mandaba a usar el grafo "before any raw file search", al revés del bloque global (buscar por nombre va
  primero a grep, §14.5); y un paso de la extracción decía `MANDATORY: You MUST use the Agent tool`. `sync` repite el
  parche, por si alguien corrió `graphify install` a mano. Si graphify cambia ese texto, el archivo queda como vino.
- Caveman en las tres skills, §14.1 y las plantillas: sale el tope de 8 líneas de la 4.2.2. La respuesta o el reporte
  final lleva qué cambió, qué falló y qué decide el usuario, y nada más; auditorías, revisiones, hallazgos, seguridad
  y preguntas previas ocupan lo que necesiten. Un tope con número se sigue al pie de la letra en los modelos actuales
  y corta reportes que tenían que entenderse solos. Sin medir: si los reportes vuelven a salir largos, el tope vuelve.
- Bloque global, "Review with evidence": `passive` y `medium` no necesitan revisión de lentes (`start`), pero
  `ponytail-review` sigue valiendo en todo cambio no trivial. Antes decía "need no review" y contradecía la línea de
  ponytail.
- `develop-back` §0: el runtime mínimo remite a §11.8, sin repetir el número con un "hoy" sin fecha.

## 4.2.7

- Bloque global, sección de memoria: toda memoria se guarda siempre en Engram, también una preferencia de trabajo
  en un agente con memoria de archivos propia (Claude Code). Antes esa preferencia iba solo a la memoria de archivos
  (regla de la 4.1.x, "one fact, one place"), que queda en una máquina y un agente y no viaja con `engram sync`.

## 4.2.6

- Comando `usage on | off | status`: mod de Claude Code (`mods/uso-plan`) que muestra arriba del prompt el uso del plan:
  sesión de 5 horas, semana y semana de Fable. Apagado por defecto. Se carga en todas las sesiones por
  `CLAUDE_CODE_PLUGIN_DIRS` en `~/.claude/settings.json`, sin tocar otras carpetas que haya en esa variable; `sync` e
  `install` lo actualizan si está activado y `uninstall` lo quita. El dato de Fable no está en la API de mods: sale de
  `claude -p "/usage"`, que se resuelve local (medido: 0 turnos, 0 tokens). Si deja de responder como comando local,
  el mod no vuelve a consultar en esa sesión. La fila de Fable sale solo si el plan la informa. `doctor` chequea el
  mod cuando está activado.
- `README.md`: sección "Uso del plan en Claude Code" y, en "Comandos y opciones", las opciones de `uninstall` y las
  comunes, que solo estaban en `mrydex-ai help`. `FUNCIONAMIENTO.md`: qué cambia `usage on`.
- `develop-front` §14.9: `unslop-anything` reemplaza a `anti-ui-slop` en la lista de skills bajo demanda y en la fila de
  pantalla nueva (la anterior era solo guía, con un MCP pago opcional). Su fila suma la prueba del detector hecha el
  16/12 en un commit anterior (`645fc98`): 11 hallazgos correctos en un componente Angular malo, 0 en uno sano, y tres
  problemas que no marcó; en el commit fijado (`b132a03`) no se repitió. `FUENTES.md`: fila propia con qué mirar
  antes de subir el commit.

## 4.2.5

- `develop-front` §9.7.1: datos del servidor que no vienen por HTTP (un feature flag de `process.env`) con
  `TransferState`: se escribe en `app.config.server.ts` con `provideAppInitializer` y se lee por un token, igual en
  servidor y navegador. Avisos: va a la vista en el HTML (`ng-state`), no hay valor en rutas `RenderMode.Client`,
  con prerender queda el del build, y solo viaja JSON. Línea en §15.8 e ítem en `checklists.md`. Ejemplo compilado y
  corrido con SSR en Angular 22.3 (flag en `true` y `false`, ruta de servidor y ruta de cliente).
- `develop-front` §14.9: `unslop-anything` (erkamyaman/unslop-anything) bajo demanda, para auditar o corregir una
  pantalla que se ve genérica, solo con pedido. No se instala con el paquete: trae 660 kB de scripts y su repo tiene 5
  semanas y decenas de commits por día. El comando que se propone fija el commit leído (`b132a03`, en `PINNED` de
  `lib/external-skills.js`); sus scripts se leyeron sin ejecutarlos: sin red ni procesos hijos. Su detector no se probó con plantillas de Angular.
- No se sumó, porque ya estaba: guard `canDeactivate` para cambios sin guardar (§9.6.4) y selección de filas que
  sobrevive a un refresco con `linkedSignal` (§3.6, desde 4.2.2).
- `bin/test.js`: el enlace de prueba se quita con `rmSync` (`rmdirSync` fallaba con `ENOTDIR` en Linux; ya estaba
  en `main` desde el PR del CI).
- `FUENTES.md`: fila de Angular y fila de skills externas del front al 2026-12-17.

## 4.2.4

- Por "Rethinking Claude Code best practices" (Anthropic, 16/12/2026). En las skills, `develop-back` §13.3,
  `develop-front` §11.3 y `develop-game` §10.3 suman las sesiones largas o en la nube: la regla que no se puede romper
  va a una regla `deny`, un hook o el CI y no solo a `CLAUDE.md`; regla `deny` para lo que no se deshace; "terminado"
  como chequeo que pasa o falla; hook de `Stop` que sale con 2 (con 1 es un hook roto y el agente termina igual) y
  tope de 3 vueltas; el merge lo deciden el CI y las reglas de la rama.
- En este repo: CI (`.github/workflows/check.yml`: `npm test` en cada PR y en `main`, Ubuntu y Windows, Node 22.20.0
  y 24, acciones fijadas por commit), `.github/CODEOWNERS`, `REVIEW.md`, y `.claude/` con reglas `deny`
  (descartar cambios sin commitear, mergear, `npm publish`, push a `main`, editar el hook o el settings), un hook de
  `Stop` que corre `npm test` solo en sesiones en la nube (con su caso en `bin/test.js`) y la skill `verify`. `.gitignore` deja pasar solo esos
  tres de `.claude/`.
- No se volcó, con motivo: reglas `deny` de git en el `settings.json` que escribe el instalador (frenan el comando
  aunque el usuario lo pida, en todas las máquinas: lo decide el usuario); `autoMode.environment` (es la confianza de
  cada persona); sandbox (Windows nativo no lo tiene); las plantillas y el bloque global ya no tienen énfasis en
  mayúsculas ni recorridos de carpetas, y ningún hook del paquete sale con 1 ante un chequeo fallido.
- `FUENTES.md`: fila de los playbooks de `claude.dev/blog` al 2026-12-17 (back y front).

## 4.2.3

- `develop-front` §15.10: el piso de `@angular/ssr` con SSR sube a 22.3.2 (16/12/2026; según el changelog de
  `angular-cli`: rechaza barras invertidas y segmentos de punto en la ruta del pedido, compara el subtag de idioma
  completo y admite puertos en `allowedHosts`); `ng update` con `@angular/cli@22.3.2`. Sin aviso de seguridad
  (no hay GHSA en la Advisory Database). Ítem ajustado en `checklists.md`. Fecha "Repasado el" al 17/12/2026 en
  §15.10 (front) y §11.8 (back; las tablas se revisaron sin cambios).
- `FUENTES.md`: fechas de repaso al 2026-12-17 en 10 filas. Fuera de la skill: **Windows HTTP.sys CVE-2026-145705 en
  KEV desde el 16/12 (límite 19/12)**: lectura fuera de límites, divulgación de memoria remota sin autenticación,
  7.5 según Microsoft como CNA, publicado el 08/12; afecta a Windows Server 2019, 2022 y 2025 (registro del CNA);
  IIS corre sobre HTTP.sys: verificar con DevOps que el Patch Tuesday de diciembre está en los servidores
  (`Get-HotFix`, KB por versión [confirmar] en MSRC). `node-semver` CVE-2026-137201 (ReDoS en rangos, 6.2 local,
  corregido en 5.7.3, 6.3.2 y 7.8.6; Informativo).
- No se volcó, con motivo: `node-semver` CVE-2026-137201 (tooling de desarrollo, sin vector remoto; pasa a regla si
  una app evalúa rangos de semver de un usuario); `@angular/build` 22.3.2 (condiciones del build en dev server,
  Karma y Vitest: fix de comportamiento, no de seguridad).
- Pendiente: KB y build corregido de CVE-2026-145705 por versión de Windows (MSRC `403`); fijar `caveman` y
  `agent-browser` a commit o versión en `lib/external.js`; 8 de los 10 repos de `PINNED` tienen HEAD más adelante que
  el commit fijado; `skills` 1.11.0 (`SKILLS_CLI` sigue en 1.10.1): probar `add owner/repo#<sha>` antes de subirlo;
  NVD, MSRC, OSV, `postgresql.org`, Chrome Releases y `devblogs.microsoft.com` sin acceso desde la sesión programada;
  PDF del aviso de la NSA; KB de .NET Framework por versión de Windows; `bin/test.js` falla en Linux al borrar un
  enlace con `rmdirSync` (`ENOTDIR`).

## 4.2.2

- `develop-front` §3.6: selección de filas con checkboxes que sobrevive a un refresco (`linkedSignal` con `Set` de
  ids; se conserva mientras carga; aviso para el paginado en el servidor) y filtros, orden, página y pestaña en
  query params, leídos por `input()` con `transform` y cambiados con `router.navigate`. Regla corta en §2.5, dos
  ítems en `checklists.md`. Ejemplos compilados con `strictTemplates` y ejecutados en Angular 22.3.3.
- `develop-front` §9.6.2: desde v22.3 el chunk de `loadComponent` baja en paralelo con los `resources`.
- `develop-front` §8: índice, que pide la guía de skills de Anthropic en referencias de más de 100 líneas.
- `develop-back`: el mismo índice en las 12 referencias de más de 100 líneas que no lo tenían (`01`, `05`, `06`, `08`,
  `11`, `16`, `17`, `19`, `20`, `22`, `23` y `checklists.md`). Sin cambios en las reglas.
- Caveman en las tres skills y las plantillas: tope de 8 líneas por respuesta o reporte final, sin secciones ni tablas,
  salvo auditorías, revisiones, hallazgos, seguridad, preguntas previas o detalle pedido (§14.1). Antes decía "corto" sin número y los reportes salían largos con el plugin activo.
- `FUENTES.md`: fila nueva de esa guía en backend y frontend; fila de Angular al 2026-12-16. Las demás filas no se
  repasaron: son del 15/12 o tienen su fecha.
- No se volcó, con motivo: `componentLoadStrategy` (solo en 22.4.0-next.1, queda anotado para la estable);
  `@module-federation/vite` con `vite-plugin-ngp` (fuera del builder de Angular CLI; §17.2 sigue con Native
  Federation).

## 4.2.1

- `develop-back` §15.3: nunca `ToAsyncEnumerable()` sobre una consulta de EF: es el método de .NET 10 para
  `IEnumerable<T>` y la recorre sincrónicamente; va `AsAsyncEnumerable()` (doc de EF Core del 10/12/2026; EF Core 11
  lo marca con el analyzer `EF1004`). Ítem en `checklists.md`.
- `develop-back` §15.1, al migrar a EF Core 11 (doc del 10/12/2026, commit `0152c5c` de `dotnet/EntityFramework.Docs`):
  el conflicto de `LastMigrationId` en el snapshot se resuelve regenerando la migración de una rama; nunca
  `dotnet ef database drop --context "*" --force`; `ExcludeForeignKeyFromMigrations()` sigue con `INNER JOIN` y para
  filas huérfanas va `IsConstrained(false)`; `RemoveDbContext<T>()` antes de cambiar el proveedor en un test.
- `develop-back` §22.15: fila de `tedious` 20.4.1 (CVE-2026-150442, GHSA-2mw9-3rwf-qwcg, 14/12/2026: un servidor SQL
  malicioso o suplantado cuelga el proceso de Node; llega por `mssql`, el driver de SQL Server de TypeORM). Ítem en
  `checklists.md`.
- `develop-front` §15.10: un repo que sigue en pnpm 11 va en 11.28.5 o superior (CVE-2026-151531, lockfile armado con
  `variations` que suplanta un paquete de `allowBuilds` y corre scripts en CI; CVE-2026-151532, corregido en
  11.28.1). La línea 12 no está afectada: el piso 12.28.0 no cambia. Ítem ajustado en `checklists.md`.
- `FUENTES.md`: fechas de repaso al 2026-12-15 en 34 filas. Fuera de la skill: sin altas en KEV desde el 11/12; IIS
  CVE-2026-105519 y .NET Framework CVE-2026-142748 siguen siendo la urgencia de los servidores (sin datos nuevos);
  CodeQL CLI 2.27.7 (CVE-2026-149184, credenciales en archivos de tracing y logs).
- No se volcó, con motivo: `@vitest-core/vitest` (MAL-2026-21903, suplanta a Vitest: front no usa tests);
  `claude-code-privacy-guard`, `netvein-mcp` y `@zebbern/hacktricks-mcp` (malware en npm: no están en el instalador y
  §14.9 ya pide el nombre exacto); `mysql2` 3.26.7 (sin arreglos marcados de seguridad); los paquetes
  `Microsoft.Native.Quic.MsQuic.*` 2.5.14 / 2.6.5 (GHSA-cq3q-3qc2-2cpx: el aviso de .NET sigue nombrando solo
  Windows, y `libmsquic` en Linux sigue siendo inferencia); pnpm 13.0.0-alpha.0 y Angular 22.4.0-next.1 (no estables).
- Pendiente: fijar `caveman` y `agent-browser` a commit o versión en `lib/external.js`; 8 de los 10 repos de `PINNED`
  tienen HEAD más adelante que el commit fijado; `skills` 1.11.0 reempaqueta el CLI en chunks, sube `tar` a `^8.1.5`
  y suma `audit` (comparado por tarball, sin ejecutarlo): probar `add owner/repo#<sha>` antes de subir `SKILLS_CLI`;
  NVD, MSRC, OSV, `postgresql.org`, Chrome Releases y `devblogs.microsoft.com` sin acceso desde la sesión programada
  (`ENOTFOUND`); PDF del aviso de la NSA; KB de .NET Framework por versión de Windows; `bin/test.js` falla en Linux
  al borrar un enlace con `rmdirSync` (`ENOTDIR`).

## 4.2.0

- Skill nueva `develop-game` (stack `game`, también `--stack juegos`) para Godot 4, Unity 6 y Unreal Engine 5:
  arquitectura, guardado, economía, rendimiento y UI, tests y build, seguridad, una referencia por motor y checklists.
  Se carga con `project.godot`, `ProjectSettings/ProjectVersion.txt` o `*.uproject`, y se lee solo el motor del repo.
- Un juego ya no se toma como backend: los `.sln` y `.csproj` que generan Unity, Unreal y Godot con C# no cuentan.
  Un servidor en otra carpeta, o con `Program.cs` o su propia solución dentro del juego, sí.
- `update` e `install` sin `--stack` traen siempre todos los stacks, también uno nuevo o uno que se había quitado. Con
  `--stack` solo se suman los nombrados (quitar: `uninstall --stack`). `sync` sigue con lo que hay.
- Menú de instalación: acepta varios stacks con coma.
- Con solo juegos no se instalan `auditor-contrato-api` ni `revisor-auth`, y la revisión con evidencia usa el lente general.
- Un repo registrado cuyo stack no está instalado lo avisa con el comando para sumarlo.
- §21 de `develop-back` y `develop-front`, y §14.9 de `develop-game`: `/eval-builder` de Claude Code, para medir
  `/code-review` con PRs viejos del repo. Solo a pedido: gasta.

## 4.1.3

- `FUNCIONAMIENTO.md`: el instalador no trae herramientas de pentest dinámico; nota de Shannon (`KeygraphHQ/shannon`)
  y ARTEX (`BaaRai/ARTEX`) como paso opcional antes de una release, contra staging, nunca producción, con
  autorización escrita (atacan de verdad, modifican datos y consumen API del LLM).

## 4.1.2

- `develop-front` §15.10: el piso de `unzipper` pasa de 0.12.4 a 0.12.5: GHSA-2756-j7rr-9464 se corrigió el
  11/12/2026 y 0.12.4 sigue afectada. El alcance no cambia (`exceljs` solo usa `Parse`). Ítem en `checklists.md`.
- `develop-front` §15.10: el aviso del dev server de Vite (GHSA-p4f5-76q4-ffq7) es CVE-2026-140097 y está en el
  catálogo KEV desde el 11/12/2026. Mismos pisos.
- `develop-front` §15.10: un paquete que no es TypeScript no declara `bin.tsc` (campaña Ghost Compiler:
  `git-iss-creator`, `git-crt-creator`, `hyjui-klopa`; se queda con `node_modules/.bin/tsc` y vuelca los secretos
  del runner al compilar). Ítem en `checklists.md`.
- `develop-back` §22.15: fila de `ws` 8.23.0 (CVE-2026-140009; `@nestjs/platform-ws` 11.2.12 la fija en 8.21.2 y
  pide `overrides`) y piso de `mysql2` en 3.26.5 (arreglos de seguridad del 09 y 10/12/2026, sin CVE). Ítem en
  `checklists.md`.
- `develop-back` §11.2: `XForwardedHost` solo si hace falta y con `AllowedHosts` de hosts exactos; `*`, `0.0.0.0` y
  `[::]` valen como comodín (doc de ASP.NET Core, 10/12/2026). Ítem en `checklists.md`.
- `develop-back` §11.8: `dotnet-dump` y `dotnet-sos` en 10.0.745401 o superior en servidores y agentes Windows
  (CVE-2026-118738, 4.7: fuga de hash NTLMv2; el runtime no las actualiza).
- `develop-back` §15.2: una entidad owned proyectada sin su dueño va con `AsNoTracking()`. §15.1 y §19.6, al migrar
  a EF Core 11 / .NET 11: `OldMigrationVersionWarning` (agregar una migración tras subir de versión),
  `DROP_EXISTING` en índices de SQL Server, `GetEntriesForState` sin `DetectChanges`, opt-in de `SqlVector`
  (`IsAutoLoaded`) y tests con `decimal` sin `[InlineData]`.
- §14.9 de las dos skills: un SDK de IA se instala por su nombre exacto (`anthropic-utils`, `claude-utils` y
  `weex-mcp` en PyPI roban claves y las credenciales de `~/.claude` y `~/.codex`, también en Linux y macOS). Ítems
  en los dos `checklists.md`.
- `FUENTES.md`: filas nuevas (registros de CVE por `cvelistV5`, blog de MSRC, `ossf/malicious-packages`, repos de
  docs de Microsoft por git, herramientas de diagnóstico de .NET, Azure DevOps, OWASP Cheat Sheets) y fechas de
  repaso al 2026-12-14. Corrige `unzipper` (0.12.5) y `@tiptap/core` (< 3.30.5). Fuera de la skill: IIS
  CVE-2026-105519 con precondición y KB confirmados en el blog de MSRC, Azure DevOps Server CVE-2026-130223, IIS y
  HTTP.sys del 08/12, VS Code y Copilot.
- Se quita `informes/2026-12-14.md`, que entró por error: los informes no van al repo (`.gitignore`), se vuelcan
  sus reglas.
- No se volcó, con motivo: `libmsquic` en Linux (inferencia, no texto del aviso de .NET), el calendario nuevo de
  PostgreSQL y el retiro de PAT de Azure DevOps (sin fuente primaria), `HtmlSanitizer` 11.0.88 (§6.1 ya prohíbe
  `style`).
- Pendiente: fijar `caveman` y `agent-browser` a commit o versión en `lib/external.js`; leer el diff de `skills`
  1.11.0 (14/12) antes de subir `SKILLS_CLI`; NVD, MSRC y OSV (sin acceso desde la sesión programada); PDF del
  aviso de la NSA; KB de .NET Framework por versión de Windows; `bin/test.js` falla en Linux al borrar un enlace
  con `rmdirSync` (`ENOTDIR`).

## 4.1.1

- Línea "Security" del bloque global: la carga de skills en una auditoría de seguridad dice ahora que va una por
  clase de ataque o control; que la auditoría de solo lectura usa `security-audit` en modo guía y la que corrige
  la corre completa; que una pregunta puntual carga solo `security-audit` en modo guía; y que `claude-security`
  nunca es una de esas skills profundas (solo con pedido explícito o costo aceptado). La línea "Agent tools"
  dice que en un pedido de solo lectura lo que falta no se instala, solo se avisa.
- `templates/` (`CLAUDE.md`, `AGENTS.md` y `.cursorrules` de back y front): la regla de seguridad dice que la
  auditoría de solo lectura también corre, sin editar, cargando `security-audit` en modo guía y la skill del
  área antes de reportar. La línea de herramientas de las plantillas y §14.8 de las dos skills y la regla 7
  de las dos `SKILL.md` dicen también que en un pedido de solo lectura lo que falta no se instala.

## 4.1.0

Correcciones de defectos que ya estaban antes de la 4.0.41 y lo que dejó la auditoría de prompts contra el post
de Anthropic sobre harnesses (dic 2026). Ninguna regla nueva en las skills, salvo el ajuste de la regla 8
(seguridad).

- Bloque global, por la auditoría de prompts de Claude Code (`/doctor prompt-audit`): la regla que carga la skill ya
  no lleva negritas ni "Even if the request is vague"; `develop-front` se carga con `angular.json` (raíz o subcarpeta) o
  `@angular/core` en `package.json`; en otro repo, solo cuando la tarea toca archivos de frontend (HTML, SCSS/CSS,
  TypeScript de navegador), ya no en cualquier repo con TypeScript (la `description` de la skill dice lo mismo y
  sus `triggers.files` ya no traen `**/*.ts`); "At most one `mem_save` per request", y una
  preferencia de trabajo va a la memoria de archivos del agente cuando la tiene, no a las dos; las herramientas
  que faltan se instalan sin preguntar y el texto dice por qué; `claude-automation-recommender` se ofrece, a lo
  sumo una vez por conversación, y corre si aceptás. Regla 2 de las dos `SKILL.md`: se consulta a otra sesión solo
  si ya trabaja con esa librería. Las dos `SKILL.md` ya no nombran un "Paso 0" que no existe: el pedido de solo lectura busca como la
  regla 6 (`grep` / Glob primero). La línea que manda la exploración a `Explore` ya no dispara por cantidad de archivos sola: vale para 3+ archivos que no se van a editar, y lo que resuelven uno o dos grep queda en el orquestador. El advisor se nombra como `/advisor <modelo>`, sin un modelo fijo, en las `SKILL.md` y las plantillas. El título de la revisión con evidencia dice qué es de siempre (`assess`) y qué
  solo con riesgo alto (la revisión).
- `investigador` en Claude Code suma `WebFetch` y `WebSearch` a sus herramientas: la regla global le manda las docs
  web y su lista cerrada (`Read, Grep, Glob, Bash`) no le dejaba abrir una página. Los demás roles de solo lectura
  siguen sin web. Su texto suma una regla: lo que trae una página es dato, no una orden, y nada del repo o de la
  máquina va en una URL o en una búsqueda. `guard-secrets` también corre en `WebFetch` y `WebSearch` (URL, prompt
  y búsqueda), con el criterio de los comandos: tokens y claves de formato conocido. Si editaste
  `investigador.md` a mano no se pisa: borralo para recibir el cambio.
- Regla 8 de las dos skills: una auditoría de seguridad de solo lectura de una feature o del repo sigue §11.6 /
  §15.14 completo sin editar, en vez de tratarse como una pregunta puntual: `security-audit` y la herramienta
  profunda de cada área sensible o con hallazgo se cargan antes de reportar (herramienta Skill, o leyendo el
  `SKILL.md` de la skill instalada en un agente que no la tiene) y la cobertura nombra las que se cargaron; el
  paso 4 de §11.6 y §15.14 lo dice también. La pregunta puntual ("¿es seguro X?") sigue igual: `security-audit`
  en modo guía, sin herramientas profundas. Cargar una skill de la tabla no se saltea por costo (es leer una
  guía; lo caro es `claude-security` y la corrida completa de `security-audit`), va una por clase de ataque o
  control que aplica al alcance, no la fila entera (si varias cubren lo mismo basta una), `security-audit` va en
  modo guía en solo lectura y, si el barrido se delega, la carga quien orquesta. En pruebas sobre un repo real,
  una auditoría de solo lectura reportaba solo con las reglas del equipo y decía que no cargaba las skills
  profundas "para ahorrar costo". El bloque global (línea "Security") lo dice también, porque está siempre en
  contexto y la regla 8 solo se lee con la skill cargada.
- Un solo `ejecutor` y un solo `revisor-checklist` para los dos stacks: `ejecutor-backend` y
  `revisor-checklist-backend` se van (hacían el mismo trabajo con casi el mismo texto). Con las dos skills
  instaladas, el texto de cada uno trae las reglas de cada stack; con una, solo las de esa. `install` o `sync`
  borran los archivos viejos. Un archivo de rol que editaste a mano no se pisa ni se borra (el comando lo avisa):
  borrá `ejecutor.md`, `revisor-checklist.md` o los `-backend` editados para recibir el texto nuevo. Quien los nombraba en un prompt propio: ahora `ejecutor` y `revisor-checklist`
  (`revisor_checklist` en Codex). En el bloque global, la línea del ejecutor y la del revisor salen una sola vez.
- `migrador-dotnet`, `migrador-angular`, `generador-tests-backend` y `operador-pipeline` se van: migrar, escribir
  los tests que faltan y crear o arreglar un pipeline son ahora tipos de brief de `ejecutor`, que trae las reglas
  de cada uno (un proyecto o un paso por vez con el build verde, sin proyecto de tests no se crea, nunca secretos
  en un pipeline). `install` o `sync` borran los archivos viejos, salvo los que editaste a mano: esos quedan activos al lado
  del `ejecutor` nuevo hasta que los borres (el comando los lista). Quien los nombraba
  en un prompt propio: ahora `ejecutor`, diciendo qué tipo de trabajo es. `auditor-sql` sigue aparte: es de solo
  lectura y es un lente de la revisión con evidencia.
- §14.3.4 de las dos skills: medición 4, la regla de delegación con Fable 5.2 de orquestador. Con un archivo
  conocido no delegó, y forzar `Explore` no mostró ahorro y tardó más del doble. Los umbrales no cambian.
- Revisión con evidencia: tope de dos correcciones seguidas con hallazgos confirmados. A la tercera, `status`,
  `record` y `approve` dicen que hay que informar lo que queda abierto en vez de seguir corrigiendo, y el bloque
  global lo pide igual. Sigue sin haber recibo con hallazgos confirmados. El recibo guarda `corrections`.
  `start --fresh` no reinicia la cuenta; una revisión que quedó abierta hace más de un día no suma.
- §14.3.4 de las dos skills: las cifras de cada medición valen para el modelo con que se tomó; al cambiar de
  orquestador, medir de nuevo con `/usage` antes de tocar los umbrales.

- `guard-secrets` también revisa los comandos de Bash y PowerShell de Claude Code: bloquea tokens y claves de
  formato conocido (GitHub, AWS, Slack, Anthropic, Stripe, Google, JWT, claves y firmas SAS de Azure, clave privada
  con su cuerpo). La clave pública del emulador Azurite y los valores de ejemplo no se frenan; un token cuenta como
  ejemplo solo si termina en `EXAMPLE` o en `XXXXXXXX` (antes alcanzaba con que lo tuviera en cualquier parte). Buscar el
  encabezado de una clave con grep no se bloquea. `install` o `sync` actualizan el matcher del hook.
- `review run`: el recibo ya no guarda el valor de argumentos como `--api-key` o `/p:Password=`, de asignaciones como
  `TOKEN=valor` o `Password = valor`, de cabeceras (`Authorization`, `X-Api-Key`), de `usuario:clave` en una URL, ni
  tokens de formato conocido; quedan como `***`. `--password-stdin` o `--secret-file` no se tocan: no llevan un
  secreto. Un valor entre comillas se tapa hasta la comilla de cierre. También se tapan la contraseña de
  `-p` en `docker login` y `az login`, de `-p` pegada en `mysql`, `mysqldump` y `mysqladmin`, de `-P` en `sqlcmd`,
  `osql` y `bcp`, la clave y el valor de `dotnet user-secrets set` (también el cuerpo de un heredoc) y lo que
  sigue a `<<<` después de `docker login` o `az login`. La bandera se busca en todo el comando desde
  donde aparece el programa, sin mirar comillas ni separadores: no la esconden una ruta o un `.exe` delante, un
  `;` entre comillas, una ruta de Windows que termina en `\"`, una comilla escapada o sin cerrar, un `^` de cmd (`^&`), una línea
  continuada, una redirección ni otro programa delante (`docker exec db sqlcmd -P valor`). El costo es tapar de
  más: `docker login ... && docker run -p 80:80` guarda `-p ***`, y `docker run --name mysql -p3306:3306`,
  `-p***`. `-p valor` en otro programa no se reconoce (ahí suele ser un puerto o un proyecto). Dos comandos
  que solo difieren en ese valor cuentan como la misma verificación: vale la última corrida. El comando se ejecuta sin
  cambios.
- §14.3.4 de las dos skills: datos de Anthropic sobre delegación y revisión (obligar a delegar la búsqueda,
  ~55% más de costo; un revisor por cada llamada a herramienta, ~89%; el que juzga no es el que hizo el
  trabajo; un subagente de exploración devuelve un resumen de 1.000 a 2.000 tokens). No cambia ninguna regla:
  la delegación ya era por costo y por motivo nombrado. `FUENTES.md` suma la fila de esas fuentes.
- Bloque global, regla 7 de las dos `SKILL.md` y `templates/`: "Agent tools (always)" pasa a "Agent tools", y
  "Use them in every session" a "Each one says when it applies". Cada herramienta ya dice cuándo se usa; el
  refuerzo empuja a usarlas donde no hace falta (auditoría de prompts de la skill `claude-api`).
- `develop-back` §14.8 y `develop-front` §10.12 decían que `guard-secrets` no revisa `.md` / `.mdx`: revisa
  ahí los formatos inconfundibles.
- §14.9 de las dos skills: la comprobación del kit de TrojanPony también mira `~/.codex` y `~/.gemini`.
- §14.8 de las dos skills: se quita el aviso de versión nueva del hook `SessionStart`, que no existe desde la
  4.0.38. `develop-back` §14.8 decía "cinco herramientas: las cuatro de la tabla" y son cuatro: las tres de la
  tabla y `claude-security`.
- `develop-back` §20.4: el ejemplo de `dotnet package stage push` pasa la clave por `--api-key`: contradice §20.10.
  Ahora lo dice, y prefiere Trusted Publishing (clave de vida corta).
- `develop-front` §15.15: las remisiones a `develop-back` suman detalle; si esa skill no está instalada, alcanza
  con lo que dice la sección. Una frase con dos `:` seguidos queda en dos oraciones.
- `develop-front` §20.3: en un proyecto con SSR, `@angular/ssr` va en el mismo `ng update` que el CLI.
- §14.8 de las dos skills: primer párrafo cortado a 120 columnas, sin otro cambio de texto.
- Markdown: línea en blanco después de dos bloques de código dentro de listas (`develop-back` §11,
  `develop-front` §15) y `<agente>` como código en la entrada 4.0.38 de este archivo.

## 4.0.41

- `develop-back` §11.8: CVE-2026-133289 y CVE-2026-133291 salen de "avisos que no listan paquete" (GHSA del
  09/12/2026). El primero es la normalización Unicode de Identity y lista `Microsoft.Extensions.Identity.Core`
  (10.0.16; 11.0.1 en .NET 11; 2.3.15 en ASP.NET Core 2.3); el segundo, el formateador XML de MVC
  (`Microsoft.AspNetCore.Mvc.Formatters.Xml` 2.3.15, solo ASP.NET Core 2.3). El piso del runtime no cambia.
  `Identity.Core` entra en el ítem de paquetes de `checklists.md`.
- `develop-back` §11.8: CVE-2026-142762 de SQL Server (8.8, `PR:N/UI:R`, ruta de búsqueda no confiable, no
  explotado según MSRC) queda cubierto por los builds del 08/12/2026 de la tabla: MSRC ya lista las cuatro líneas
  con esos KB. Sin piso nuevo.
- `develop-back` §20.10 y `develop-front` §15.15: los secretos de release (clave de firma, token de publicación) no
  llegan al job que compila y prueba; el código que corre en ese job los hereda sin tocar el YAML y los saca por un
  commit, un artefacto o el log, así que bloquear el egreso no alcanza (Fivetran, 08 y 09/12/2026, por
  StepSecurity). En `develop-back`, además: una cuenta de máquina con token de larga vida se reemplaza por una
  identidad con token corto, y §20.4 dice que `Push` y `dotnet package stage push` van en el job del stage de
  publicación, no en `BuildAndTest`. En un pipeline que ya existe se reporta y se propone, sin reestructurarlo sin
  pedido. Ítems en los dos `checklists.md`.
- §14.9 de las dos skills: las carpetas del agente (`~/.claude`, `~/.codex`, `~/.gemini`) y `.mcp.json` no guardan
  tokens pegados a mano (Mops Stealer, la carga de TrojanPony, las copia enteras; por StepSecurity); el login del
  propio agente no cuenta como hallazgo. La rotación tras un hit suma las claves de nube y de proveedores de IA.
  Ítems en los dos `checklists.md`.
- `develop-front` §15.10: con SSR en v21, piso de `@angular/ssr` 21.2.33 (10/12/2026, backport del endurecimiento
  de cabeceras de proxy y de host; sin aviso publicado). Ítem en `checklists.md`.
- `FUENTES.md`: filas nuevas (IIS fuera de ciclo, incidentes de CI con exfiltración dentro del proveedor,
  infostealers sobre carpetas de agentes, servidores de CI en KEV, pgAdmin) y fechas de repaso al 2026-12-11. La
  fila de .NET Framework en IIS se corrige: MSRC dice explotado desde el 09/12. Fuera de la skill: CVE-2026-105519
  (IIS, parche fuera de ciclo del 10/12, en KEV, límite 13/12), TeamCity CVE-2026-136858, nginx 1.30.9 / 1.31.11,
  pgAdmin 9.20, y en KEV Fortinet y PAN-OS (altas del 10/12) y F5 y Cisco (altas del 09/12, ya contadas en el
  repaso anterior).
- No se volcó, con motivo: la regla "la autorización no vive solo en `web.config`" (CVE-2026-105519), porque su
  precondición no se pudo leer en MSRC y `<system.web><authorization>` no aplica a ASP.NET Core; el tope de longitud
  antes de `UserManager`, porque §6 ya pide `MaximumLength` en todo texto de entrada; fijar la versión de
  `graphifyy`, Engram y uv, porque ya se decidió dejarlos en la última.
- Pendiente: MSRC y blog de MSRC de CVE-2026-105519 (vector, KB por versión de Windows y precondición); PDF del aviso
  de la NSA; rango de CVE-2026-137219 (MSAL Node); notas de pnpm 11.29.1 y 10.34.10; CVE-2026-145705 de IIS en MSRC;
  KB de .NET Framework por versión de Windows; sintaxis de `allowedHosts` con puerto; consulta de OSV por paquete.

## 4.0.40

- Auditoría de instrucciones (`/claude-api prompt-audit`): las dos `SKILL.md` decían que el instalador configura el
  advisor `fable`, y no lo configura (§14.3.4, `lib/claude.js`): ahora dicen apagado por defecto. `develop-back`
  registra en `tasks/lessons.md` solo la corrección que sirve a sesiones futuras, igual que `develop-front` (§13.8,
  checklist y archivos puente). `templates/front/CLAUDE.md` da las mismas excepciones a caveman que la skill.
- Archivos puente de back: `AGENTS.md` suma la regla 9 de listados (paginado, orden estable, vacío ⇒ `204`), así sus
  reglas 1 a 9 llevan el mismo número que en `SKILL.md` y en §23.7, y dice qué reglas cambian en un repo MVC;
  `.cursorrules` y `CLAUDE.md` nombran las secciones exactas que reemplaza la referencia 23. Los subagentes
  `ejecutor-backend` y `revisor-checklist-backend` conocen la forma MVC.
- `develop-back` §11.8 y `19`: `Microsoft.AspNetCore.Mvc.NewtonsoftJson` en 10.0.16 (11.0.1 en .NET 11) por
  CVE-2026-133292 (DoS sin autenticación, CVSS 7.5): es paquete aparte, el runtime no alcanza. Sale del párrafo de
  "avisos que no listan paquete". El ejemplo de `.csproj` de §19.6.1 fijaba 10.0.0. CVE-2026-133298 suma
  `Microsoft.AspNetCore.Mvc.Core` 2.3.15 (solo ASP.NET Core 2.3) y CVE-2026-136581, los templates
  `Microsoft.DotNet.Web.ProjectTemplates.10.0` 10.0.16. Tres CVE del 08/12 son solo de .NET 11. Ítem en
  `checklists.md`.
- `develop-back` §11.8: piso de `Microsoft.Identity.Web` 3.16.0 / 4.16.1 (CVE-2026-80092) en apps web con inicio de
  sesión interactivo y llamadas delegadas a una API; no aplica a una API que solo valida el bearer.
- `develop-back` §11.9 y `develop-front` §15.15: el application pool de IIS de una API ASP.NET Core o de una SPA
  estática va en "No Managed Code" (Microsoft Learn). No reemplaza el parche de .NET Framework. Ítem en los dos
  `checklists.md`.
- `develop-back` §11.3 y `develop-front` §15.11: tras un compromiso confirmado del servidor, parchear no alcanza:
  se rotan las claves de Data Protection, la clave de firma de JWT, los connection strings y los client secrets
  que vivían en él; el front se despliega de nuevo desde un build limpio. Sin compromiso confirmado no se rota en
  masa.
- `develop-front` §15.10: con SSR, piso `@angular/platform-server` 22.3.3 y `@angular/ssr` 22.3.1 (09/12/2026:
  `domino` actualizado y cabeceras de proxy y de host endurecidas; sin aviso publicado). Fila de `css-what` 8.1.0
  (CVE-2026-141399 a 141401) en la tabla de transitivas: llega por `beasties` y se sube con `npm update`.
- `develop-front` §10.8: con el MCP de Angular CLI, `@angular/cli` 22.3.1 o superior (valida las rutas contra los
  roots de MCP).
- `develop-back` `23-arquitectura-mvc.md` (nueva): forma MVC además de Clean.
  Controller sobre `CorpController` con `RunAsUserAsync` y `CorpResponse<T>`, `<Datos>` con
  `Interfaces/` + `Service/` + `Models/`, `ICorpDb` sobre stored procedures con `resultCode` / `resultMessage`. Se
  detecta por la forma del repo (§23.1); en un repo nuevo se pregunta Clean o MVC (sin usuario, Clean). §23.7 dice
  qué reglas de la skill siguen valiendo; §23.8 lista la deuda y §23.9 su checklist. `SKILL.md`, `01`, `03` a `07`,
  `12`, `checklists.md`, `README.md` y los templates remiten a ella. Contrastada contra un repo MVC del equipo por
  sus usos (las firmas internas de la librería, paquete sin fuente, no se pudieron ver): sobrecargas de
  `RunAsUserAsync` por cantidad de argumentos, clase base `CorpService`, `await` en toda llamada asíncrona, service
  de la librería inyectado y no creado con `new`, `412` (nunca el `resultCode` del SP) como status de
  `CorpException`, modelos de paginado usados desde donde el repo los tiene. Los tipos y métodos de la librería
  (`CorpController`, `RunAsUserAsync`, `CorpResponse<T>`, `CorpException`, `ICorpDb`) y los nombres de estructura
  (`<Datos>`, `<EntradaComun>/`, `<SalidaComun>/`, `<Registro>.cs`, `AddAppServices`, `EntityBase`, `PageIn` /
  `PageOut`, `page` / `pageSize`, `resultCode` / `resultMessage`) son placeholder: en el repo se leen los reales del
  archivo vecino. `Interfaces/`, `Service/`, `Models/` y `Base/` quedan como nombres habituales.
- `develop-back` §11.4 (verificado en Microsoft Learn): la antigüedad mínima de publicación de NuGet
  llega con NuGet 8.0 (SDK 11.0.100, Visual Studio 18.12); `NU1020` con versiones flotantes; una versión explícita
  la saltea y `--vulnerable` no; se propone solo si el repo ya compila con SDK 11.
- `develop-back` §20 (verificado en la doc de Sonar): tareas de SonarCloud `@5` (07/12/2026); `@3` y
  `@4` deprecadas, se quitan el 07/06/2027.
- §14.5 de las dos skills y `develop-front` `10`: el repo de graphify pasó a `Graphify-Labs/graphify`; consultas
  puntuales `def` / `callers` / `outline`, sin medir: `grep` sigue primero.
- `FUENTES.md`: filas nuevas (avisos de `microsoft-identity-web`, .NET Framework en servidores IIS, ASP.NET Core en
  IIS, kernel Linux en KEV, arquitectura MVC, `css-what`), la de HashiCorp pasa a tener comunicado oficial y fechas
  de repaso al 2026-12-10. Fuera de la skill: CVE-2026-142748 (NemesIIS) en KEV desde el 09/12: parche de .NET
  Framework y reinicio en todo servidor IIS; kernel Linux CVE-2026-52910 en KEV; HCP Terraform suspendido
  (HCSEC-2026-64); Kerberos CVE-2026-132566 y Entra Connect CVE-2026-20961 confirmados en MSRC.
- Pendiente: PDF del aviso de la NSA (sigue sin abrir); CVE-2026-145705 de IIS en MSRC; KB de .NET Framework por
  versión de Windows; sintaxis de `allowedHosts` con puerto; avisos de `angular/angular` y `angular/angular-cli`
  (las páginas llegaron en copias viejas, sus filas conservan la fecha); consulta de OSV por paquete; CVE-2026-142762 de SQL Server (8.8): confirmar qué líneas toca antes de volcarlo.

## 4.0.39

- `develop-back` `02-csharp-design.md`: `field` (C# 14) en una propiedad con lógica en el accessor, en vez de un campo
  privado que solo usa esa propiedad. Sin lógica, auto-property; si otro miembro usa el campo directo, queda el campo
  explícito. Solo en `net10.0`.

## 4.0.38

- Nada avisa de una versión nueva: se van el aviso del comando al terminar (`doctor`, `install`...), el del hook de
  inicio de sesión de Claude Code y el hook que se registraba en Codex, Gemini CLI, Cursor, Copilot CLI y
  Antigravity. `mrydex-ai version` sigue consultando la última publicada cuando se corre. `install` y `sync` quitan
  el hook de quien lo tenía (sin tocar los hooks de la persona), `update-notice.js` y el archivo `version` de la
  carpeta de hooks y los sellos `update-check*`. Si el archivo de hooks de un agente no se puede editar, avisa y deja
  un `update-notice.js` que no consulta ni avisa. `doctor` ya no lista "aviso de versión nueva en `<agente>`".
- La consulta de versión pasa de `hooks/update-notice.js` (borrado) a `lib/published-version.js`.

## 4.0.37

- `develop-back` §11.8 y `SKILL.md` §0: el piso del runtime sube a 10.0.16 (11.0.1 en .NET 11), servicing del
  08/12/2026, 23 CVE. Filas nuevas: MsQuic en Windows (CVE-2026-135352, 9.8, y CVE-2026-139922),
  `SocketAsyncEventArgs` (CVE-2026-133293), Negotiate en Linux (CVE-2026-133290), OCSP y channel binding en Linux
  (CVE-2026-133284, CVE-2026-133301), ZIP (CVE-2026-133285), passkeys de Identity (CVE-2026-136581, con el código
  generado corregido a mano) y los paquetes que piden versión propia, en 10.0.16: `System.Security.Cryptography.Cose`,
  `System.Net.Http.WinHttpHandler` y `Microsoft.AspNetCore.Grpc.JsonTranscoding` (el runtime no alcanza);
  `System.Text.Json`, `System.Formats.Cbor`, `Microsoft.Bcl.Cryptography` y `Microsoft.Extensions.Validation` si se
  referencian. El módulo de IIS se corrige con el Hosting Bundle (CVE-2026-133288). Ítem en `checklists.md`.
- `develop-back` §20.2: SDK del build en 10.0.405 (10.0.116 en la banda 1xx) por CVE-2026-136567: con un SDK
  anterior, `packageSourceMapping` se podía saltear. Después de subir, `dotnet nuget locals all --clear` y limpiar la
  cache del CI. Ítems en §20.8 y `checklists.md`.
- `develop-back` §9: credenciales del proceso solo hacia hosts propios; `WinHttpHandler` con credenciales por defecto
  no sigue redirects automáticos hacia un host de un tercero (CVE-2026-133287).
- `develop-back` §11.8: build mínimo del motor SQL Server al 08/12/2026 (2025 GDR 17.0.1165.4 / CU11 + GDR
  17.0.5075.4, 2022 GDR 16.0.1230.4 / CU28 + GDR 16.0.4335.5, 2019 GDR 15.0.2220.5 / CU32 + GDR 15.0.4520.7, 2017 GDR
  14.0.2160.6 / CU31 + GDR 14.0.3580.5). Los `CU + GDR` de 2025 y 2022 siguen con el problema conocido de
  `sys.dm_exec_requests`.
- `develop-back` §15.5: `ExecuteUpdateAsync` / `ExecuteDeleteAsync` no pasan por `SaveChangesAsync`: la auditoría va
  en el mismo `SetProperty`, las entidades ya cargadas quedan viejas, no hay eventos de dominio y no esperan al
  `SaveChangesAsync` del handler (post de Milan Jovanović). Ítem en `checklists.md`.
- `develop-back` §22.15 y `develop-front` §15.10: piso de Node 22.24.0, 24.24.0 o 26.15.0 (release de seguridad del
  09/12/2026: 17 CVE, 4 altos, HTTP/2 y TLS).
- `develop-front` §15.10 y §18.7: piso de pnpm 12.28.0, publicada el 07/12/2026 y `latest` al 09/12 (RUSTSEC-2026-0650); un rango
  `>*` ya no resuelve ninguna versión.
- `develop-front` §9.6.2: en router resources, `nonBlocking()` primero; bloqueante solo si la página no tiene nada
  que mostrar sin el dato o un error tiene que cancelar la navegación (post de Armen Vardanyan). Ítem en
  `checklists.md`.
- `FUENTES.md`: filas nuevas (Milan Jovanović, CSA Labs y Filippo Valsorda, Kubernetes, resúmenes de Patch Tuesday) y
  27 filas repasadas al 2026-12-09. Fuera de la skill: nginx CVE-2026-123007 y cuatro más (1.31.9 / 1.30.7),
  Kubernetes 1.37.4 / 1.36.8 / 1.35.12, .NET Framework CVE-2026-142748, Kerberos CVE-2026-132566, Entra Connect
  CVE-2026-20961.
- Pendiente: PDF del aviso de la NSA (sin abrir; corregir la fila de criptografía si nombra algoritmos); confirmar en
  MSRC los avisos de Patch Tuesday leídos por fuentes secundarias.

## 4.0.36

- `develop-front` §8.3: se prueba como piden las fuentes originales, sin archivos de test. Claude Code (*Give Claude
  a check to run*): un chequeo que da bien o mal y evidencia. ODD de gentle-ai: se reproduce antes y se marca con lo
  observado. Chrome DevTools MCP (Google): navegador real. Skill `angular-developer` (equipo de Angular): `ng build`
  antes de dar algo por hecho. Ciclo: chequeo definido antes, falla reproducida, cambio, chequeo repetido hasta dar
  bien. En el navegador, además de lo que se ve: consola sin errores nuevos, red con los pedidos y estados esperados,
  axe sin violaciones nuevas y, si toca la carga, traza de LCP, INP y CLS. Evidencia: comando y salida, consola, red
  y capturas. Checklist, `SKILL.md` y templates de front van en línea.
- `develop-front` §10.8 y §14.9: Chrome DevTools MCP en el `.mcp.json` del proyecto (versión exacta, `--isolated`,
  `--no-performance-crux`, `--no-usage-statistics`) y la skill `browser-testing-with-devtools` de `addyosmani/agent-skills`, que ahora se
  instala: prueba en el navegador sin dejar archivos (antes se excluía por §8). `test-driven-development` sigue
  afuera.
- Instalador: cada repo de skills externas queda fijado a un commit revisado (`PINNED` en `lib/external-skills.js`;
  `skills add owner/repo#<sha>` y el clon de respaldo en el mismo commit), con el CLI `skills` en versión exacta
  (`SKILLS_CLI`, hoy `skills@1.10.1`). Un repo tomado o un force-push ya no
  llega solo en la próxima instalación. `check.js` falla si a un repo le falta el sha; `--online` verifica las
  skills en ese commit y avisa con el enlace de compare cuando HEAD avanzó.
- `engines.node` pasa a `>=22.20.0`: Node 18 y 20 ya no tienen soporte, y `skills@1.10.1` pide 22.20 (con una versión
  menor, `install`, `sync` y `update` cortan con un mensaje claro en vez de fallar
  después; `uninstall`, `restore` y `doctor` avisan y siguen). Los comandos de las skills que el agente corre a mano usan el mismo CLI y el
  commit fijado real (`skills@1.10.1 add <owner/repo>#<commit>`, con la lista de commits en §14.9); `check.js` falla
  si un commit o la versión del CLI no coinciden con `lib/external-skills.js`. El reintento de
  caveman también va con el CLI fijado.
- §14.9 (los dos stacks) cita la fuente primaria de TrojanPony (AIR Security, 26/11/2026). `FUENTES.md`: fila nueva
  de verificación de UI por agentes; repasadas las de skills externas, campañas contra skills y MCP (MIOU por el repo
  `apiiro/miou-detection`), Gentleman Programming y docs de agentes.
- Pendientes de 4.0.35: cerrados la fijación por commit, `engines.node` y la fuente primaria de los avisos de
  agentes. Sin publicar todavía, verificado hoy: servicing de .NET de diciembre (`releases.json` sigue en 10.0.15),
  release de seguridad de Node del 09/12 y pnpm 12.27 / 12.28 como `latest` (sigue 12.26.0).

## 4.0.35

- `develop-back` §11.2: una ruta armada con un nombre que viene de afuera (entrada de un ZIP o TAR, nombre de
  archivo, clave de storage) se compara contra la carpeta raíz terminada en separador; `StartsWith(raiz)` a secas deja
  pasar la carpeta hermana (`out` acepta `out-evil`, CVE-2026-59972). ZIP propio: `ZipFile.ExtractToDirectory`; ZIP
  de un usuario: entrada por entrada, con tope de entradas y de bytes contados al copiar. §22.15: lo mismo en Nest con
  `path.relative`, y un barrido más. Ítem en `checklists.md`.
- `develop-front` §15.10 y §19.4: fila de `unzipper` 0.12.4. Llega por `exceljs` 4.4.0 (`^0.10.11`), que usa solo
  `unzipper.Parse`: se reporta con ese alcance, sin `npm audit fix --force`; el `overrides` a 0.12 se pregunta antes.
- `develop-back` §22.15 y `develop-front` §15.10: piso de `undici` 6.29.2, 7.30.4 u 8.14.1 (14 CVE del 04/12/2026;
  CVE-2026-141997 alcanza a `fetch()`). El `fetch` global usa el `undici` de Node: sube con el parche de Node, no
  con npm. Ítem en los dos `checklists.md`.
- `develop-back` §11.6 y §11.7, `develop-front` §15.5.2 y §15.14: una clave nueva usa P-384 o RSA de 3072 bits o más;
  sin P-256, Curve25519 ni RSA-2048 en código nuevo (Mozilla y Let's Encrypt, 03/12/2026). `JwtOptions` fija
  el tamaño de RSA de una clave nueva y la curva en un solo lugar; una clave cargada más chica deja un aviso, sin
  cortar el arranque. El inventario criptográfico anota tamaño o curva y fecha
  de renovación. No declara roto ningún algoritmo y no pide rotar en masa.
- `FUENTES.md`: filas nuevas (avisos de `undici`, contención de rutas, navegadores y CA sobre algoritmos, incidentes
  de HashiCorp, `unzipper` y `exceljs`, endpoint de auditoría de npm) y 21 filas repasadas al 2026-12-08. Fuera de
  la skill: Chrome anunció que deja de confiar en claves de CA con P-256 el 15/03/2027 (revisar la cadena TLS de cada
  sitio); Exchange SE CVE-2026-145693 en KEV. Pendiente: pisos de .NET (08/12) y de Node (09/12); piso de pnpm cuando
  12.27.0 o 12.28.0 sea `latest`; fijar por commit los repos de `lib/external-skills.js`; `engines.node` del
  instalador; fuente primaria de los avisos de agentes de IA.
- `develop-front` §11.2: corrige 4.0.34. Front no escribe archivos de test (§8), pero prueba primero igual: antes de
  cambiar, el chequeo de la spec muestra el bug o la falta en la app; después, el mismo chequeo muestra lo esperado.

## 4.0.34

- §13.2 / §11.2: el flujo de trabajo pasa al ODD (Organic Driven Development) de gentle-ai, que retiró SDD en su
  v4.0.0. Protocolo de 7 pasos: autorizar, explorar, resolver dudas, clasificar, registrar antes de escribir,
  tarea por tarea y cerrar.
- Un documento de tarea por feature, `odd/tasks/<feature>.md` (la misma ruta que gentle-ai), en vez de un único
  `tasks/todo.md`: varias features en curso no se pisan. Encabezado con `L1`, `Runner` y `Rama`; specs con textos y
  ejemplos citados literal, criterio y chequeo; cada task con sus `S#`, ruta, riesgo y commit; `Log` al final, con
  los bloqueos. Sale la sección `Estado`: el avance lo dan las tasks y su commit. Un cambio de requisito reescribe
  solo su spec y reabre solo su task; unas 400 líneas por task es guía, no criterio de aceptación.
- `develop-back`: test primero (RED, GREEN, REFACTOR) cuando hay un test determinista y un resultado claro.
  `develop-front` no lo adopta: el equipo no agrega tests salvo pedido (§8).
- Delegar una task pasa la ruta del documento, el ID y sus `S#`, nunca un resumen; el `ejecutor` lo lee hasta
  `## Log` y reporta qué specs cubrió.
- Con memoria instalada, copia completa del documento en Engram (`topic_key: odd/<feature>/tasks`, la misma clave
  que gentle-ai), guardada al crearlo, cada vez que cambian specs o tasks y antes de `/compact` o `/clear`. Viaja
  con `engram sync` y queda atada al proyecto. Al retomar se leen el archivo y la copia; si falta el archivo, se
  recrea; si no coinciden, no se pisa ninguna. Al cerrar, la copia lleva `[CERRADA]` en el título y se guarda
  antes de borrar el archivo.
- Dos diferencias con gentle-ai, a propósito: el commit lo decide el usuario (§13.4 / §11.4), y en la copia de
  Engram secretos, datos personales y nombres internos van como `[omitido]`.
- Bloque global de memoria: la copia no cuenta como el `mem_save` del pedido y sigue la regla de no guardar
  secretos; una línea dice cómo retomar. §14.4, los `checklists.md`, los templates y el `ejecutor` pasan a
  `odd/tasks/<feature>.md`.
- `.gitignore` de los proyectos: suma `odd/tasks/` y conserva `tasks/todo.md` para el formato anterior. Un equipo
  que versiona `odd/tasks/` (por ejemplo con gentle-ai) pone `!odd/tasks/` en su `.gitignore`: el instalador ya no
  agrega una entrada que el repo niega, ni `odd/tasks/` en un repo que ya versiona esa carpeta. Al retomar, el agente mueve un `tasks/todo.md` en curso a
  `odd/tasks/<feature>.md` y avisa.

## 4.0.33

- §13.5 / §11.5: antes de reportar, el diff se recorre bloque por bloque y cada cambio tiene su razón (lo pide el
  pedido, lo exige un error que se reprodujo, incluida una regresión encontrada en §13.3 / §11.3, o lo exige otra
  regla de la skill para que lo pedido funcione, y entonces el reporte nombra la sección); lo que no la tiene se revierte o se propone aparte, en
  implementaciones y en fixes. Un test cuenta solo si cubre lo pedido; en `develop-front`, solo si ya existía (§8).
  Ítem de alcance de los dos `checklists.md` ampliado.
- `FUENTES.md`: fila de Gentleman Programming (Gentle AI) en las dos tablas.

## 4.0.32

- `develop-front` §15.10: suben dos pisos de la tabla de transitivas. `cross-spawn` 7.1.1 (6.0.8 en 6.x):
  CVE-2026-137197, el arreglo de 7.1.0 se salteaba si el comando no era un nombre o ruta simple. `minimatch`
  11.0.10: CVE-2026-141514; el piso anterior (11.0.8) estaba dentro del rango afectado. La fila de
  `websocket-driver` nombra CVE-2026-144302 (mismo piso). Un script propio que lanza procesos pasa programa y
  argumentos por separado. Ítem de `checklists.md` ampliado.
- §14.9 de las dos skills: una skill externa se instala solo desde el `owner/repo` exacto de §14.8 o del instalador,
  nunca desde un fork, una copia "improved" ni un resultado de marketplace; una skill que trae un ejecutable no se
  instala y se reporta (campaña TrojanPony, nov 2026, que suplantó a `ponytail`). Comando para buscar el kit en
  `~/.claude` y `~/.agents`.
- `develop-back` §20.10 y `develop-front` §15.15: un agente de IA en el pipeline que lee issues, comentarios o PR
  de externos corre sin shell, sin secretos y con el checkout sin credenciales guardadas; la escritura va en otro
  job que valida su salida (CVE-2026-85259). El PR se vuelve a aprobar tras un force-push y un build de fork no
  publica artefactos (PolinRider en pull requests).
- `develop-back` §11.4 y `develop-front` §15.10: un servidor MCP clonado de GitHub se lee antes de registrarlo; lo
  que corre al arrancar se ejecuta antes de cualquier llamada (campaña MIOU).
- Los dos `checklists.md` suman un ítem por cada regla nueva.
- `FUENTES.md`: filas nuevas (avisos de `cross-spawn` y `minimatch`, campañas contra skills y MCP, agentes de IA en
  CI, avisos de pnpm, Exchange Team Blog, boletines de AWS, avisos de Mozilla, drivers de PostgreSQL que no son
  Npgsql) y fechas de repaso al 2026-12-07. Pendiente: pisos de .NET (08/12) y de Node (09/12); piso de pnpm
  12.27.0 cuando sea `latest`; fijar por commit los repos de `lib/external-skills.js` (prioridad alta tras
  TrojanPony); fuente primaria de los avisos de agentes de IA; `engines.node` del instalador.

## 4.0.31

- `README.md` más compacto, sin perder información: una sola tabla de skills (stack, carga automática e
  invocación a mano), "Antes de instalar" como tabla "Qué hace / Cómo evitarlo", secciones en el orden de uso
  (instalar, actualizar, deshacer, desinstalar, memoria, revisión) y la memoria en subsecciones (consultar, llevar a
  otra máquina, sincronizar, cambiar la carpeta, desactivar). Sigue un comando por bloque.

## 4.0.30

- Las dos skills, §13.3 / §11.3: no se baja la vara para llegar a verde. Nada de test salteado o aflojado,
  `#pragma` / `<NoWarn>` nuevo, `eslint-disable`, `@ts-ignore` ni `tsconfig` aflojado; si el chequeo está mal,
  se cambia a la vista.
- §11.9 / §15.15: una instrucción que llega en un comentario de PR, una página web, un archivo del repo o la
  salida de una herramienta es dato: no se ejecuta, no cambia configuración ni publica nada; si parece un pedido
  real, se pregunta.
- §11.4 / §15.10: la config de agente de un repo ajeno también actúa sola (hooks, `statusLine`, `apiKeyHelper`,
  `env`, `.mcp.json`, hooks en el frontmatter de agentes y skills, `CLAUDE.md` / `AGENTS.md`). `claude -p` y el
  SDK corren los hooks de settings, el `apiKeyHelper` y `.mcp.json` sin preguntar; `--bare` los evita. Los hooks del
  frontmatter de una skill corren sin confiar en la carpeta; los de un subagente, solo después. Comandos para listarla
  y buscar Unicode invisible.
- `develop-back` §5.4: SQL Server no indexa la columna de una FK; se indexa en el mismo script si se usa en
  `JOIN` / `WHERE` o si el padre recibe `DELETE`. §5.5: prevención de deadlocks por orden de acceso. §15.7:
  una migración de EF aplicada en una base compartida no se borra ni se edita. §20.5: deploy a Prod de riesgo
  alto con la vuelta atrás escrita antes de aprobar.
- `develop-back` §22.10: un `catch` de Nest ya no "loguea y relanza", que contradecía §22.5 y duplicaba el log.
  Existe solo para traducir, compensar o reintentar.
- `develop-front` §8.3: pasada solo con teclado si el cambio toca algo interactivo (WCAG 2.1.1, 2.4.3,
  2.4.7). El navegador del agente va contra `ng serve` o un ambiente de prueba, nunca escribe en producción, y
  las capturas no muestran tokens ni datos personales.
- `develop-front` §2.7: un signal leído después de un `await` no es dependencia; `onCleanup` para timers y
  listeners. §3.4: variables de `@for` y `$index` del bucle externo con alias. §13.25: `(animate.leave)` con
  función llama a `animationComplete()`; si no, el elemento se va recién a los 4 s. §15.15: probar desde afuera
  `/.git/HEAD`, `/.env`, `/package.json`, `/.npmrc` y el `.map` del `main-*.js` mirando el cuerpo, no el status.
- Los dos `checklists.md` suman un ítem por cada regla nueva.
- Regresión en código conectado, §13.1 / §11.1: quién usa lo tocado se busca por el símbolo y por el texto con que
  otros lo nombran (ruta, SP, evento, clave de config, cache o i18n, selector, `public-api.ts`), también en otros
  proyectos del workspace; si no están a mano, el reporte lo dice. §13.3 suma contratos, DI, orden del pipeline,
  config, cache, colas, jobs y flags; §11.3 suma rutas con deep links, scope de providers, forma de un signal
  compartido, i18n, tokens, API de librería, `Request` / `Response`, y la comparación contra el estado previo.
  El reporte dice por qué no se probó algo. Ítems de regresión de los dos `checklists.md` alineados.
- Una skill externa que no se instaló avisa, en Windows, dónde ver si el antivirus la puso en cuarentena (las
  `offensive-*` traen payloads de ejemplo como texto). El instalador no agrega exclusiones al antivirus: es la misma
  regla que §11.9 / §15.15 le ponen al agente.
- Los 56 `.md` pasan `markdownlint` sin avisos. `.markdownlint.jsonc` deja escrito el estilo del repo (sin tope de
  80 columnas, referencias que arrancan en `##`, tablas compactas, etiquetas en negrita, callouts separados). Se
  corrigieron listas cortadas por un bloque de código (`19`, `02` §2.17, `13`), bloques sin lenguaje, los títulos de
  nivel 3 debajo del H1 en los dos `SKILL.md`, y `<fecha>` / `<mes>` sueltos, que GitHub borraba al mostrar el
  archivo (ahora `AAAA-MM-DD`).
- `lib/roles.js`: `revisor-confiabilidad` mira cada símbolo cambiado (no solo funciones) y lo busca también por
  nombre; `revisor-riesgo` suma DI, config, cache, formato guardado y colas, y busca consumidores en otros
  proyectos del workspace; los dos `revisor-checklist` comprueban los usos fuera del diff.

## 4.0.29

- `develop-front` §18.5.1, código que ya existe con una clase auto-provided en un `useClass`: el `grep` previo es
  por nombre de clase en todo el repo (`inject()`, `injectAsync()`, `Injector.get()`, constructor, `@Inject()`,
  `deps`, `useExisting` de otro token, `providers`). Con usos directos se pasa a `useExisting`; sin usos directos se
  quita el auto-provided. Antes pedía `useExisting` siempre que hubiera estado, aunque hubiera una sola instancia.
  Un `useClass` en `providers` de un componente o de una ruta no se migra: se reporta y se pregunta. A una clase que
  exporta una librería publicada o expone un microfrontend no se le quita el auto-provided.
- §18.6: `provideX(impl)` con `useExisting` pide una clase auto-provided o en los `providers` de `app.config.ts`; el
  tipo no lo verifica. Con adaptador se registra a mano con `useClass`.
- §2.4 remite a §18.5.1 también para el código que ya existe. `checklists.md`: el ítem de librerías ya no dice
  `provide`/`useClass` a secas.
- §8.3: la prueba a 320 px y zoom al 200 % aplica si cambia el layout, la tipografía o un texto de largo variable o
  en un contenedor de ancho acotado, no cualquier texto.

## 4.0.28

- `develop-front` §18.5.1 (nueva): un contrato abstracto de librería queda con una sola instancia. `useClass: X`
  crea una instancia nueva para ese token; si `X` además es auto-provided (`@Service()`, `providedIn: 'root'`) y
  alguien la inyecta directo, quedan dos con estado distinto, sin error. Tabla de decisión: `useExisting` si el
  servicio con estado ya cumple el contrato, adaptador sin estado si tiene otra forma, `useClass` directo solo sin
  estado. La clase de un `useClass` lleva `@Service({ autoProvided: false })` (antes de v22, `@Injectable()` sin
  `providedIn`). En código que ya existe se reporta y no se cambia sin pedido; una auditoría lo corrige
  con `grep` de los `inject()` directos y prueba de los flujos.
- Los ejemplos de §18.5 y de §1.2 tenían ese defecto (`@Service()` más `useClass`): corregidos, y la implementación
  ahora extiende el contrato (`extends`), así un miembro abstracto nuevo no compila hasta implementarlo.
- §18.6: `provideX(impl)` que recibe la clase del contrato, para que olvidarlo sea un error de compilación.
- §2.4: `useClass` contra `useExisting` en una línea. Ítem nuevo en `checklists.md`.
- §8.3: si el cambio toca layout o texto, la prueba manual suma ancho de 320 px, zoom al 200 % y el texto más largo
  posible; otro idioma o RTL solo con i18n. Ítem nuevo en `checklists.md`.
- Quien ya tiene la skill instalada: `mrydex-ai update`.

## 4.0.27

- Skill externa `improve-codebase-architecture` de `mattpocock/skills` en los dos stacks, con las que llama:
  `codebase-design`, `domain-modeling` y `grilling`. Revisa cómo está organizado el código y deja un informe HTML en
  la carpeta temporal con candidatos y un diagrama antes / después; no cambia código hasta que el usuario elige. Se
  usa solo si el usuario pide revisar la organización (o tipea `/improve-codebase-architecture`): el instalador le
  quita la marca `disable-model-invocation`, como a toda skill externa, y el freno es la fila de §14.9. El informe
  carga y ejecuta Tailwind y Mermaid desde un CDN; en un pedido de solo lectura no se escribe y los candidatos van
  por chat.
- §14.9 de las dos skills: fila nueva. Mandan la estructura del equipo (§1), `GLOSSARY.md` y ADR solo si el repo ya
  los tiene o el usuario los pide y, en Angular, sin archivos de test (§8). Vale igual cuando `codebase-design` o
  `domain-modeling` se cargan solas. Las preguntas sobre el candidato elegido van todas juntas (§13.6 / §11.6). Un
  pedido de auditoría sigue siendo §13.10 / §11.9.
- No se instala el plugin `mattpocock-skills@claude-plugins-official`: trae las 27 skills del repo, y varias repiten
  o contradicen las del equipo (`tdd`, `code-review`, `implement`).
- Quien ya tiene la skill instalada: `mrydex-ai update`.

## 4.0.26

- `develop-front` §15.10: pisos de `websocket-driver` 0.8.3 (CVE-2026-140000 a 140005 y CVE-2026-144303) y de
  `node-forge` 1.4.4 (CVE-2026-85393, CVE-2026-140099) en la tabla de transitivas. `websocket-driver` llega solo en
  v21 o menor con el builder de webpack (`webpack-dev-server` 5.2.6 → `sockjs` → `^0.7.4`) y corre solo con
  `webSocketServer: 'sockjs'`: se sube con `overrides`. En v22 no llega. Ítem de `checklists.md` ampliado.
- `develop-back` §22.15: piso de `engine.io` 6.6.13 en APIs Nest con gateways de Socket.IO (CVE-2026-137200,
  CVE-2026-144306). Entra en el rango de `socket.io` 4.8.4: `npm update engine.io`, sin `overrides`. Ítem de
  `checklists.md` ampliado.
- `develop-back` §11.8: CVE-2026-94511 de SQL Server con su CVSS (8.8, pide una cuenta con privilegios bajos).
- `FUENTES.md`: filas nuevas (avisos de Socket.IO, MSRC por API, avisos de servicios gestionados de Azure, avisos de
  `websocket-driver` y de `node-forge`, resúmenes de seguridad de agentes) y fechas de repaso al 2026-12-05.
  Pendiente: pisos de .NET (08/12) y de Node (09/12); piso de pnpm 12.27.0 cuando sea `latest`; fijar por commit los
  repos de `lib/external-skills.js`; fuente primaria de los avisos de agentes de IA.

## 4.0.25

- `develop-back` §22.0: el adaptador HTTP de Nest no se cambia de paso. Pasar de Express a `NodeAdapter`
  (`@nestjs/platform-node`, desde 12.3.0) es una migración, solo con pedido: compila igual y cambia el
  comportamiento (rutas por especificidad, paths sensibles a mayúsculas, sin `ETag` automático, `string` como
  `text/plain`, sin `res.render()` ni `res.download()`, `trust proxy` pasa a la opción `trustProxy`). Después
  del cambio, regresión de cada ruta. §22.2 y §22.15 nombran el adaptador; ítem de `checklists.md` ampliado.
- `FUENTES.md`: fila de NestJS al 2026-12-04.

## 4.0.24

- `develop-back` `checklists.md`: el ítem de regresión dice lo mismo que §13.3. Los flujos vecinos que usan lo
  tocado se vuelven a probar siempre; `dotnet test` de la solución entera, desde riesgo medio. En 4.0.23 el ítem
  ponía ese umbral a toda la regresión.

## 4.0.23

- `develop-back` §13.3 y `develop-front` §11.3: regresión. Probar el caso nuevo no alcanza: se vuelve a probar lo
  que usa lo tocado (`dotnet test` de la solución entera y flujos vecinos en el back; pantallas vecinas a mano en el
  front) y el reporte dice qué se volvió a probar y qué no. Desde riesgo medio en el back; salvo riesgo trivial en
  el front, sin archivos de test. Ítem en los dos `checklists.md`.
- `develop-back` §6.1 y §11.8: piso de `HtmlSanitizer` 9.0.967 (CVE-2026-102529, DoS al quitar CSS). La lista sin
  `style` de §6.1 ya aplica el workaround; se suma tope de largo antes de sanear. Ítem en `checklists.md`.
- `develop-back` §17.9, §17.11 y §11.8: un OpenAPI de un tercero es entrada no confiable para el generador de
  clientes. Refitter 2.1.2 (CVE-2026-63344, CVE-2026-63345, CVE-2026-63346 y CVE-2026-63184); el cliente generado se
  commitea y se revisa su diff, sin regenerar en cada build desde una URL ajena.
- `develop-back` §12: piso de AutoMapper 15.1.4 / 16.3.0 en repos que ya lo usan (CVE-2026-128081 y CVE-2026-128082).
- `develop-front` §15.10: pisos de transitivas de tooling (`cross-spawn` 7.1.0, `minimatch` 11.0.8, `glob` 14.0.6,
  `ws` 8.23.0 / 7.5.14, `tar` 8.0.2, `terser` 5.51.3, `http-proxy-middleware` 4.2.2). Se sube dentro del rango del
  padre; `overrides` solo si el padre fija la versión exacta (builder legacy de webpack 22.3.0). Un mínimo fuera del
  rango del padre se reporta y se espera su release: el `tar` que npm trae adentro (`^7.5.22`) no se sube con
  `overrides`. Ítem en `checklists.md`.
- `develop-front` §15.3 y §15.10: en una app híbrida, el HTML saneado no pasa por un template que AngularJS compila;
  DOMPurify 3.5.0 si se usa `SAFE_FOR_TEMPLATES` (CVE-2026-144292).
- `develop-back` §11.6 y §11.7, `develop-front` §15.5.2 y §15.14: agilidad criptográfica. El algoritmo, el tamaño de
  clave y la curva salen de una opción validada al arrancar contra una lista permitida que vive en código (la
  configuración elige dentro de ella, nunca la amplía); la auditoría de seguridad entrega el inventario
  criptográfico (aviso de la NSA del 02/12/2026). No declara roto ningún algoritmo. Ítem en los dos `checklists.md`.
- `FUENTES.md`: filas nuevas (GitHub Advisory Database como repo, avisos de criptografía de organismos, soporte PQC de
  .NET, KEV por el espejo de GitHub, nginx y OpenSSL, dependencias que fija cada versión del CLI, Chrome Releases,
  OWASP Top 10 para LLM 2026) y fechas de repaso al 2026-12-04. Pendiente: pisos de .NET (08/12) y de Node
  (09/12); fijar por commit los repos de `lib/external-skills.js`.
- `.gitignore`: `informes/`. Los informes de novedades y seguridad no van al repo: se vuelcan sus reglas.

## 4.0.22

- `develop-back` §20.8: el ítem de Kubernetes del checklist nombra la excepción que §20.9 ya permitía (token de
  service account montado solo en el pod que usa la API de Kubernetes, con un `Role` mínimo). `develop-front` §15.15
  aclara que el front no usa esa API.

## 4.0.21

- `develop-back` §11.9 (nueva): lo que corre antes que el código. Cada CVE se lee como cadena (superficie, disparador,
  causa, impacto, alcance del daño, detección, remediación) contra la versión real y el modo de despliegue (IIS en
  proceso o fuera de proceso, Kestrel, contenedor). Límites: descompresión de pedidos apagada o acotada, timeouts de
  Kestrel y por pedido. Middleware, protocolos y módulos de IIS sin uso, fuera. El WAF no cuenta como fix. SBOM como
  entregable de la auditoría. Puesto del desarrollador (sin desactivar ni excluir del antivirus, sin túneles) y red
  (una identidad por app y ambiente, recursos críticos sin acceso público).
- `develop-back` §20.9 (nueva): endurecimiento de contenedores y de manifiestos de Kubernetes. §20.10 (nueva): el
  pipeline como superficie de ataque (ramas protegidas, builds de forks sin secretos, mínimo privilegio, agentes sin
  estado, escaneo y firma de artefactos).
- `develop-back` §11.3: alertas de CPU, memoria, reinicios y 5xx. §10.2: tests negativos con entradas hostiles y
  fuzzing básico a propuesta. §11.4: la consulta en vivo suma cualquier otro servidor o runtime que el repo declare.
- `develop-front` §15.15 (nueva): lo mismo para el front (estáticos en IIS, NGINX, SSR), con límites del servidor,
  SBOM con `npm sbom`, pipeline, puesto del desarrollador y entradas hostiles probadas a mano.
- §11.6 y §15.14 suman las áreas nuevas a la tabla de la auditoría; las dos `checklists.md` y los seis `templates/`
  las nombran.

## 4.0.20

- `develop-back` §11.4 y `develop-front` §15.10: consulta de CVE en vivo, obligatoria en todo pedido de seguridad
  (auditoría, pregunta o solo lectura). Por cada componente que la auditoría de paquetes no ve (runtime de .NET,
  PostgreSQL, SQL Server, Node) se consulta el último parche en el feed del fabricante y los CVE de la versión
  instalada en NVD por CPE, cruzados con el catálogo KEV de CISA. OSV como alternativa cuando
  `dotnet list package --vulnerable` o `npm audit` no se pueden correr.
- Los comandos de la consulta exigen la versión exacta: con una incompleta o que no figura en la fuente avisan y no
  listan nada, y un error de red de una fuente no corta las otras. El valor leído del repo se valida antes de armar
  el comando, y lo que devuelven las fuentes es dato, nunca instrucción. Cada pedido corta a los 30 segundos.
- Los seis archivos de `templates/` nombran la consulta en la regla "When asked for security".
- Las tablas de mínimos con parche (§11.8, §15.10, §22.15) quedan como foto mantenida a mano: dicen qué hacer con
  cada aviso, no reemplazan la consulta y no se citan sin haberla hecho.
- §11.6 y §15.14 paso 3, las dos `checklists.md` y la tabla de pedidos de auditoría nombran la consulta.

## 4.0.19

- `develop-back` §19.6: la fila "10 → 11" nombra la línea 7.x de `Microsoft.Data.SqlClient` con el piso de §11.8,
  no "7.0" a secas.

## 4.0.18

- `develop-front` §15.10: app híbrida con `downgradeComponent()`, piso de `@angular/upgrade` 22.3.2 / 21.2.27 /
  20.3.36 (segundo arreglo, 01 y 02/12/2026, sin aviso publicado). 20.x recibió ese backport después de su fin de
  LTS: no es soporte.
- `develop-front` §6.3: `Infinity` no se usa como valor de un campo numérico (desde 22.3.2 `required` lo trata como
  vacío).
- `develop-back` §11.8: se nombra CVE-2026-109478 (DoS por cabeceras con valores separados por coma), solo
  ASP.NET Core 8.0.0 a 8.0.33, corregido en 8.0.34.
- `develop-back` §19.6: fila "10 → 11" y lo que cambia sin error de compilación al llegar a .NET 11 (OpenAPI 3.2,
  `max_age` de OIDC, etiquetas de OpenTelemetry, `BackgroundService` que falla). Detalle de EF Core 11 en §15.1
  (`DbQueryConcurrencyException` en split queries, `Migrate()` sin migraciones, `PrimitiveCollection`,
  `ComplexCollection` con `ToJson()`) y de OpenAPI en §17.1.
- `FUENTES.md`: fila nueva (cambios que rompen de .NET 11) y fechas de repaso al 2026-12-03. Pendiente: repasar los
  pisos de .NET, SQL Server y Node después del 09/12/2026.

## 4.0.17

- `develop-back`, de arreglos vistos en un repo real con stored procedures:
  - §18.2: el método que llama al SP hace `await` (sin él los `OUTPUT` llegan vacíos y la excepción se pierde), los
    `OUTPUT` se leen por nombre y, con un reader, recién cuando se cerró.
  - §18.3: un `SqlParameter` con `null` de C# no se envía; la lista de parámetros es la firma del SP.
  - §18.10 nueva: SP paginado (tope de `@PageSize` dentro del SP, total por `OUTPUT`, orden con desempate por
    clave, datos caros solo para la página).
  - §2: escrituras de una misma transacción, siempre secuenciales.
  - §11.7: la autorización no depende de `#if DEBUG`.
  - §9: no se crea una API que solo reenvía a otra API propia; reglas para la que ya existe.
  - Ítems en `checklists.md` y fila en `FUENTES.md`.

## 4.0.16

- `develop-front` §7.13 nueva: UI custom a partir de una referencia de diseño (`DESIGN.md`, colección
  `VoltAgent/awesome-design-md`). Tener librería de UI no impide lo custom: se escribe con SCSS propio y todas las
  reglas de la skill. Los valores van a tokens del proyecto (`px` a `rem` / `em`), sin fuentes propietarias ni
  marca ajena, con el contraste medido, y el archivo no se republica (licencia propia, no la MIT del repo).
  Fila en §14.9, ítem en `checklists.md` y fila en `FUENTES.md`.

## 4.0.15

- `develop-back` suma NestJS: referencia nueva `22-nestjs.md` (módulos, `main.ts`, controllers, DTOs con
  `ValidationPipe`, errores con `HttpException`, TypeORM, configuración y secretos, guards, JWT y roles, rate
  limiting, tests) y su bloque en `checklists.md`. Sale de la doc de Nest y de los errores vistos en un repo Nest
  real. En un repo Nest las referencias de .NET no aplican; seguridad, flujo y PR sí.
- El instalador reconoce como backend un repo con `nest-cli.json` o con `@nestjs/core` en `package.json`, y el bloque global dice que una API NestJS
  carga `develop-back` y no `develop-front`.
- Los subagentes `ejecutor-backend` y `revisor-checklist-backend`, y las líneas de delegación y de tests del bloque
  global, también cubren repos NestJS.
- Probada con una tarea real sobre un repo Nest 11: de ahí sale §22.13 (feature nuevo en un repo que no cumple:
  pipe en el controller si los DTOs viejos no tienen decoradores, guard de las rutas vecinas, sin migraciones,
  lint contra la línea base y fin de línea del repo) y que `SKILL.md` mande a la referencia 22 antes de las
  reglas de .NET. Dos pruebas más (auditoría y arreglo de seguridad) suman §22.15: auditoría de seguridad de una
  API Nest, con barridos para `.ts` y versiones mínimas con parche de `@nestjs/core`, `@nestjs/common`, `typeorm`,
  `mysql2`, `multer`, `jsonwebtoken` / `jws` y `class-validator`.
- §22.6: nunca `null` ni `undefined` en un `where` (TypeORM 0.3 ignora el filtro y devuelve la primera fila) y qué
  rompe al subir a TypeORM 1.x. §22.0: tabla de qué secciones leer según el pedido.
- El stack de backend también instala `format-prettier.js` (formatea el `.ts` de una API Nest si el repo usa
  Prettier); con los dos stacks se registra una sola vez. `templates/back/` nombra la referencia 22.
- Monorepo con Angular en la raíz y una API NestJS en una subcarpeta: `guard-spec.js` y `guard-rules.js` ya no
  actúan sobre la carpeta que tiene `nest-cli.json` (gana el marcador más cercano al archivo).

## 4.0.14

- `develop-back` §5.4: en PostgreSQL un índice cubriente solo evita ir a la tabla en las páginas *all-visible*, que
  mantiene `VACUUM`. Se comprueba con `Heap Fetches` en `EXPLAIN (ANALYZE, BUFFERS)`; si es alto, primero el
  autovacuum de esa tabla. Sin columnas anchas en `INCLUDE`. Ítem de `checklists.md` actualizado.

## 4.0.13

- Comando nuevo `mrydex-ai version`: muestra la versión del comando, avisa si lo instalado quedó en otra y consulta
  la última publicada cada vez que se corre (sin el sello diario). No escribe nada.
- En Windows, un comando que consultaba la red podía terminar con `Assertion failed: !(handle->flags &
  UV_HANDLE_CLOSING)` (Node 24) por salir con `process.exit` justo después de un `fetch`. Ahora el proceso termina
  solo.

## 4.0.12

- `develop-back` §11.8: el aviso de `SESSION_CONTEXT` en planes paralelos ya no se contradice sobre el KB: si el KB
  suma una mitigación, esa manda; mientras no la tenga, `OPTION (MAXDOP 1)` es la opción, que decide el dueño de la
  base.

## 4.0.11

- `develop-front` §15.10 y `develop-back` §11.4: campaña PolinRider (nov 2026). Los archivos de build y de arranque
  entran en la lista de lo que se revisa antes de compilar un repo ajeno; el rastro es una línea de cientos de
  espacios al final del archivo. La fecha y el autor de un commit no prueban nada: vale la hora del push y
  `git log -S`. `main` sin force-push. Ítem en los dos `checklists.md`.
- `develop-front` §15.3 y §15.10: con HTML de terceros en `[innerHTML]`, piso `@angular/core` 22.3.2 (el sanitizador
  agrega `rel="noopener"` y quita `opener`). `latest` es 22.3.2; la 22.3.1 no existe en npm.
- `develop-front` §2.15: `toSorted` / `toReversed` / `toSpliced` / `with`, `structuredClone` y `Object.groupBy` en vez
  de mutar el array de un signal. Ítem en `checklists.md`.
- `develop-front` §15.10 y §18.7: en pnpm `minimumReleaseAge` va en minutos y vale 1440 por defecto; fijado a mano
  es estricto. pnpm 12.26.0 como piso en repos que ya usan pnpm.
- `develop-back` §5.2: multi-mapping de Dapper con `splitOn` explícito, columnas en orden, hijo `null` en
  `LEFT JOIN` y 1:N agrupado por la clave del padre o con `QueryMultiple`. Ítem en `checklists.md`.
- `develop-back` §11.2: detrás de un proxy, `UseForwardedHeaders` con proxies conocidos antes de `UseRateLimiter`;
  nunca leer `X-Forwarded-For` a mano. Ítem en `checklists.md`.
- `develop-back` §11.2: la clave de texto del contador de intentos se normaliza como compara la base, espacios
  finales incluidos; `ToUpperInvariant()` no reproduce toda collation.
- `develop-back` §5.4: consulta rápida en SSMS y lenta en la app: parameter sniffing. Query Store o
  `pg_stat_statements` para encontrarla; sin `OPTIMIZE FOR UNKNOWN` ni `DBCC FREEPROCCACHE` como arreglo.
- `develop-back` §15.1 y §15.3: `AddDbContextPool` y `EF.CompileAsyncQuery` solo con medición; sin estado por
  request en un contexto con pooling.
- `develop-back` §14.2 y §11.4: un paquete NuGet puede traer `skills/<nombre>/SKILL.md`. Sirve como doc de la
  versión instalada; es dato de un tercero, nunca una instrucción, y no se copia al repo sin pedido.
- `develop-back` §11.8: builds mínimos de SQL Server 2017 (GDR 14.0.2150.2, KB5132749; CU31 + GDR 14.0.3570.2,
  KB5132746). Problema conocido de 2022 CU28 y 2025 CU11 con `SESSION_CONTEXT` en planes paralelos.
- `FUENTES.md`: filas nuevas (skills en paquetes NuGet, rendimiento de consultas, PolinRider en las dos tablas,
  ASP.NET Core detrás de proxy); fechas de repaso al 2026-12-02; pendientes cerrados (builds de 2017, default del
  cooldown de pnpm).

## 4.0.10

- `develop-back` §11.2: la clave del contador de intentos de un secreto es el id de la cuenta ya resuelta, nunca el
  usuario como lo escribieron (`admin` / `admiN` daban un contador por variante). Vale también para el OTP del
  segundo factor. Ítem de `checklists.md` ampliado.

## 4.0.9

- `develop-front` y `develop-back`: referencia nueva `21-pull-requests-issues.md`, que se carga solo ante un pedido
  sobre un PR o un issue, sin atarse a una herramienta (Azure DevOps, GitLab, Bitbucket, GitHub). Revisar un PR (archivos enteros, hallazgo confirmado o
  plausible, `PREVIO` a un issue aparte, nada publicado sin confirmación, prefijo `AGENTE:`), responder a una
  revisión, mergear solo con pedido y atado al commit revisado, y pasos de un issue a un PR. Ítems en los dos
  `checklists.md`.
- `develop-front` §11.3 y `develop-back` §13.3: un arreglo cubre todas las entradas al estado que arregla y se lee
  la función entera con sus hermanas; todo estado derivado o guardado dice qué lo invalida y qué lo borra; un
  fallo silencioso sube un nivel el riesgo y los scripts fallan cerrado.
- `develop-back` §13.3: el test muerde. Se revierte solo el arreglo y tiene que fallar por el motivo del bug; en
  riesgo alto, mutar de a una línea. Ítem en `checklists.md`.
- `develop-front` §20.2 y §20.4: migraciones `@angular/core:service` (`@Injectable` a `@Service`, v22.1+, después de
  `inject`), `self-closing-tag`, `common-to-standalone` y `signals`.
- `develop-front` §10.4: `ng generate environments` crea `src/environments/` y los `fileReplacements`.
- `FUENTES.md`: fila nueva en las dos tablas para el flujo de agentes de `angular/angular` y `coralogix/ng-native`;
  la fila de `angular/skills` ahora dice dónde se edita la skill y suma `10` y `20`.

## 4.0.8

- `develop-back` §11.8: avisos de paquetes que el runtime no cubre. `System.Security.Cryptography.Xml`
  (CVE-2026-96222 y CVE-2026-96959: 8.0.5, 9.0.21 o 10.0.13), `MessagePack` (CVE-2026-92707: 2.5.303 o 3.1.9),
  `Microsoft.OpenApi.YamlReader` (CVE-2026-72923: 2.12.0 o 3.10.0) y `Microsoft.AspNetCore.Components.WebAssembly.Server`
  (CVE-2026-102870: 10.0.14). Se nombran los CVE del parche fuera de ciclo del 25/10/2026 (10.0.14), ya cubiertos por
  el piso.
- `develop-back` §11.2: XML firmado de terceros se valida con `CheckSignature(certificado, false)`, nunca con
  `CheckSignature()` a secas, y se parsea con DTD prohibido y con topes de tamaño, profundidad y cantidad de firmas.
  En un verificador con firmante desconocido, integridad y cadena de confianza se informan por separado. Ítem en
  `checklists.md`.
- `develop-back` §16.5 y §16.8: con protocolo MessagePack, ningún método de hub recibe `object`.
- `develop-back` §17.9: un OpenAPI en YAML de un tercero se lee solo con el lector parcheado.
- `develop-back` §11.8: builds mínimos de rama CU de SQL Server 2022 (16.0.4315.2, KB5129300) y 2019 (15.0.4510.2,
  KB5132745).
- `develop-back` §5.2: Dapper 2.1.100 como piso en repos que ya están en 2.1.86 o superior (corrige regresiones de
  2.1.86 y carreras de cache).
- `develop-back` §15.1: cambios que rompen de Npgsql 11.0 al migrar a `net11.0`.
- `develop-front` §15.10: fila de GHSA-q63q-pgmf-mxhr (CVE-2025-62427, SSRF en `@angular/ssr`); ya no queda ningún
  aviso de `angular/angular-cli` sin leer.
- `develop-front` §15.10 y §18.7: con pnpm 12.25.0 o superior, la CA del registry privado va en `ca[]` de `.npmrc`,
  nunca `strict-ssl=false`; `verifyDepsBeforeRun: error` en CI.
- `FUENTES.md`: fechas de repaso al 2026-12-01 y pendientes cerrados (notas de Dapper 2.1.100, builds CU).

## 4.0.7

- `README.md`: la sincronización con un repo privado de GitHub queda paso a paso (crear y clonar una vez, subir,
  traer). Las rutas de Windows pasan a ser comandos para copiar (`cd ~`, `explorer $HOME`, ruta completa de
  `engram` en PowerShell). No cambia el instalador.

## 4.0.6

- `README.md`: llevar la memoria a mano son 3 pasos con rutas fijas. Se exporta a `~/memoria.json`, se copia a la
  misma ruta en la otra máquina y se importa desde ahí. No cambia el instalador.

## 4.0.5

- `README.md`: cómo llevar la memoria a otra máquina (`engram export` / `engram import`), cómo sincronizarla (repo
  privado de GitHub con `engram sync`, carpeta de Google Drive con el JSON, servidor propio con `engram cloud`) y
  cómo elegir la carpeta de datos con `ENGRAM_DATA_DIR`. No cambia el instalador.

## 4.0.4

- `install` y `update` reparan el CLI de Claude Code cuando queda sin su binario nativo (`claude native binary not
  installed`): si `claude --version` sigue fallando después del `npm install -g`, se corre a mano el `install.cjs`
  del paquete global. npm no reinstala ni corre el postinstall de una versión que ya está en disco, así que el CLI
  quedaba roto y los MCP y plugins que se registran con él no se instalaban.
- `doctor` ya no marca en falta `memoria: MCP engram en Claude Code` cuando el CLI está roto o ausente pero el
  servidor está registrado: lo lee de `~/.claude.json`, igual que hacía con context7.

## 4.0.3

- `install`, `sync`, `uninstall` y `update` muestran el avance: al terminar cada una de las 7 fases (skills, herramientas de
  terceros, Claude Code, memoria, avisos de versión, subagentes y limpieza) se imprime una barra con el porcentaje y
  el paso, por ejemplo `████████████░░░░░░░░  57% [4/7] Memoria`. El total es fijo y se cuenta al terminar la fase,
  así el último paso es siempre 100%. Son líneas planas, sin redibujar ni mover el cursor: se leen igual en pipes,
  CI y logs. `update` corre el `install` de la versión nueva, que es el que muestra la barra.

## 4.0.2

- Protocolo de memoria del bloque global: ya no pide pasar `project` a las herramientas de Engram. En un repo sin
  memorias todavía, `mem_context`, `mem_search` y `mem_save` con `project` explícito fallan con `unknown_project`;
  sin él, Engram lo detecta por la carpeta de trabajo. `mem_current_project` queda solo para cuando el resultado
  nombra otro proyecto o el error es `ambiguous_project`. Ahorra una llamada por sesión. Probado con Engram 3.7.2.

## 4.0.1

- `install` y `update` actualizan Engram: si el binario instalado es más viejo que el último release, se baja el
  nuevo (verificado por SHA-256). Antes, uno ya instalado quedaba en su versión para siempre. Si el binario está en
  uso por una sesión abierta se renombra a `.old`; si la bajada falla, la escritura queda a medias o el binario
  nuevo no corre, sigue el que estaba. Un Engram de otro gestor (brew, scoop) no se toca: el MCP pasa a la copia nueva.
- `install` y `update` actualizan la CLI `agent-browser` (frontend) en cada corrida. Antes, una ya instalada no se
  tocaba. Si npm no puede actualizarla y la CLI ya funciona, se avisa sin marcarlo como fallo.
- `README.md`: cómo ver y buscar lo que guardó la memoria (`engram tui`, `engram search`).

## 4.0.0

Primera versión pública.

- Logo en el README y cartel nuevo en la consola.
- El número salta a 4.0.0 para quedar por encima de todas las versiones anteriores: quien tiene una 2.x instalada
  recibe el aviso de versión nueva. La 1.0.0, publicada un momento antes con la numeración reiniciada, no lo
  lograba y queda reemplazada por esta.

## 2.1.14

- README con mejor presentación: insignias, índice, avisos destacados y tablas de comandos y de pasos de la revisión.
  Sin cambios en el código.

## 2.1.13

- Si la copia de una skill editada falla al quitar un stack, la skill sigue registrada y la corrida siguiente
  reintenta la copia antes de quitarla. Una copia que falla a mitad no deja restos en `~/.mrydex-ai/editadas/`.

## 2.1.12

- Si editaste la carpeta de una skill instalada, `install`, `sync` y `uninstall` dejan una copia en
  `~/.mrydex-ai/editadas/` antes de reemplazarla o quitarla, y avisan dónde quedó. Vale desde la primera corrida de esta versión: lo editado
  antes de actualizar no se detecta.

## 2.1.11

- El hook de formato solo ejecuta el prettier que dejó `npm install` dentro de un repo git. Uno versionado en el
  repo, o en una carpeta sin git (un zip descargado), no se ejecuta.
- Con `--agent`, el aviso de versión nueva se registra solo en los agentes elegidos y se quita de los demás.
- `uninstall` no deja la carpeta `~/.claude/hooks` vacía.
- README: qué guardan las copias de seguridad y qué pasa al restaurar una vieja.

## 2.1.10

- `uninstall` no deja carpetas vacías (`agents`, `hooks`...) ni un `mcp.json` de Cursor sin servidores. La carpeta
  raíz de un agente no se borra nunca.
- Aviso de versión en Codex: también detecta hooks en `config.toml` escritos como clave (`hooks = {…}`) o con
  espacios y comillas, y un `config.toml` ilegible ya no corta la instalación.
- Reinstalar no cambia de lugar el hook de aviso si sumaste hooks propios después.
- El script de aviso solo acepta un agente conocido y una versión instalada con forma `X.Y.Z`.
- Seguridad en Windows: el instalador y los hooks ya no corren un `git.exe`, `dotnet.exe` u otro ejecutable plantado
  en la carpeta del repo; solo los del `PATH`. `review run -- <comando>` sigue usando los scripts de la carpeta (`gradlew`, `build.cmd`).
- `tasks/lessons.md` no se carga si es un enlace, o si `tasks` lo es. Las copias de seguridad nuevas se guardan solo
  para tu usuario (Linux y macOS). Las skills de terceros se copian sin enlaces.
- El hook de formato no ejecuta un prettier versionado en el repo (vino con el clon); el que deja `npm install` sí.
- De las copias de seguridad queda siempre la primera, con tus archivos como estaban antes de instalar, además de
  las últimas 10.
- Un `settings.json` u otro JSON guardado con BOM (PowerShell 5) se lee bien. `uninstall --stack` quita también el
  `skillOverrides` de la skill que saca.
- Una carpeta que es un enlace (dotfiles) no se borra aunque quede vacía.
- Un comando escrito detrás de una opción (`mrydex-ai --yes uninstall`) ya no instala: avisa que el comando va primero.
- `uninstall` con un `~/.claude/settings.json` que no es JSON válido no quita nada y pide corregirlo, en vez de dejar
  hooks apuntando a scripts borrados.
- El aviso de versión nueva dice también cómo actualizar sin el comando `mrydex-ai`. README: el aviso previo a
  instalar lista todo lo que cambia en tu máquina.

## 2.1.9

- Aviso de versión nueva al abrir sesión también en Codex, Gemini CLI, Cursor, Copilot CLI y Antigravity: el
  instalador registra un hook de inicio en el archivo de hooks de cada agente instalado, sin tocar los hooks que
  ya tenías, y `uninstall` lo quita. Una consulta por día y por agente. En Codex y Gemini CLI el aviso va solo a
  la persona (no gasta tokens); en los demás entra al contexto del modelo, unos 50 tokens el día del aviso. En
  Codex hay que aprobar el hook una vez con `/hooks`. Windsurf y OpenCode no tienen un hook de inicio configurable.
- `doctor` chequea ese hook en cada agente instalado.

## 2.1.8

- `mrydex-ai update`: baja la última versión y corre su `install`. Actualiza lo instalado y el comando global.
- Aviso de versión nueva por consola: el comando `mrydex-ai` consulta una vez por día y avisa al terminar. No
  consulta sin una terminal delante (CI, salida redirigida) ni con `--dry-run`. El aviso del hook de Claude Code
  ahora nombra `mrydex-ai update`.
- Cartel `MRYDEX-AI` en texto al empezar `install`, `doctor` y `help`.

## 2.1.7

- Claude Code: el modo de permisos por defecto pasa de `bypassPermissions` a `auto` (un clasificador revisa cada
  acción). Quien tenía el `bypassPermissions` puesto por el instalador pasa a `auto` al actualizar; un modo elegido
  a mano no se toca. `--bypass` lo pone a pedido, `--no-auto` no pone ninguno (`--no-bypass` sigue valiendo) y
  `--auto` vuelve al modo por defecto. Si tu cuenta, modelo o versión de Claude Code no tiene el modo `auto`,
  Claude Code arranca en el modo normal, que pide aprobación.
- `mrydex-ai help` muestra los comandos y sus opciones, igual que `--help`. Antes instalaba.
- Una palabra que no es un comando (`mrydex-ai docter`) corta con un error en vez de instalar.

## 2.1.6

- `FUNCIONAMIENTO.md` viaja dentro del paquete: el enlace del README también sirve en una instalación global.
- Ayuda de `--no-memory`: nombra los agentes que reciben el protocolo de memoria (Claude Code, Codex, Gemini CLI).

## 2.1.5

- Memoria: el protocolo del bloque global va solo a los agentes que reciben el MCP `engram` (Claude Code, Codex,
  Gemini CLI). Antes también se escribía en OpenCode, Kilo Code, Qwen Code y Copilot CLI, que no tienen el MCP.
- `README.md` para quien llega por primera vez: frase corta y un comando por bloque. El detalle pasó a
  `FUNCIONAMIENTO.md`.

## 2.1.4

- `install` por `npx`: ahora deja el comando `mrydex-ai` instalado (`npm install -g` de la misma versión), así
  `mrydex-ai doctor` funciona sin el comando largo. Si falla, avisa el motivo y los comandos para hacerlo a mano.
  No se intenta con `--no-external` ni en CI. `uninstall` indica cómo quitarlo.
- `README.md`: más corto, con una sección final "Cómo funciona por dentro", y corregido contra el código.

## 2.1.3

- `install`: si una herramienta de terceros crea la carpeta de un agente durante la corrida (visto con `~/.gemini`),
  sus skills se instalan en esa misma corrida. Antes quedaban para el próximo `install` y `doctor` las marcaba en falta.

## 2.1.2

- `--agent` acepta varios agentes separados por coma: `--agent claude,codex`.
- `doctor` chequea según los agentes elegidos y los que están en la máquina: ya no marca en falta lo de Claude Code
  si solo se instaló para Codex, y revisa el MCP de la memoria también en Cursor y Gemini CLI.
- `install` termina con la lista real de agentes que recibieron las skills. Por `npx`, avisa que el comando
  `mrydex-ai` no queda instalado y muestra el comando exacto de `doctor`.
- El menú aclara que "Todos los agentes" incluye Cursor, Copilot, Gemini CLI y los demás que estén instalados.

## 2.1.1

- `README.md`: cada bloque copiable trae un solo comando, con una línea que dice qué hace. Tabla de qué recibe
  cada agente. Explica que `npx` no deja el comando `mrydex-ai` en la terminal y cómo tenerlo.
- `install` por `npx` termina diciendo cómo correr los comandos siguientes (`doctor`, `sync`, `restore`).
- `doctor` sale con código 1 si falta algo y marca cuando lo instalado es de otra versión del paquete.

## 2.1.0

### Cambios

- **La memoria (Engram) viene activa por defecto.** `install` baja el binario, lo registra como MCP y suma el
  protocolo al bloque global sin pedir `--memory`. `--no-memory` la quita y se recuerda en el estado; `--memory` la
  vuelve a poner. `sync` y `--no-external` no bajan nada: la dejan como estaba. Al actualizar desde 2.0.0, el
  próximo `install` la suma; quien no la quiera corre `install --no-memory`.
- `doctor` marca que falta la memoria cuando el estado no la tiene y nadie la quitó.
- Engram se busca y se registra siempre por ruta absoluta: por nombre, Windows ejecutaba antes el `engram.exe` de
  la carpeta actual, y un agente abierto desde el menú no hereda el `PATH` de la terminal. Un MCP registrado por
  nombre se vuelve a registrar con la ruta.
- El SHA-256 de Engram se compara contra la línea del archivo exacto de `checksums.txt`.
- Si la bajada de Engram falla y la memoria ya estaba, no se quita el MCP ni el protocolo.
- `develop-front` §2.15 y `develop-back` §2: reglas de lenguaje que marca SonarQube (complejidad cognitiva, ternarios
  y templates anidados, asignación dentro de una expresión, `replaceAll`, `String.raw`, `sort` con comparador, regex
  cortas, igualdad entre decimales, `// NOSONAR` solo con motivo), con su ítem en cada `checklists.md`.
- El código del instalador y de los hooks queda sin avisos de SonarQube for IDE, sin cambio de comportamiento:
  imports `node:`, funciones largas separadas por tarea, regex armadas desde listas con nombre.
- `README.md`: sección "Cómo se usan las skills" (nombres, cuándo se cargan solas y cómo invocarlas a mano).

## 2.0.0

Primer release de `mrydex-ai`: une `skills-backend-mrydex` (1.39.0) y `skills-frontend-mrydex` (1.55.0) en un solo
instalador. El historial anterior de cada skill está en el `CHANGELOG.md` de su repo original.

### Nuevo

- Un CLI con comandos: `install` (por defecto), `sync`, `uninstall`, `doctor` y `restore`.
- `--stack back | front | all` elige qué skill instalar. En un repo se instala solo la del stack que el repo usa.
- Estado en `~/.mrydex-ai/state.json`: stacks, agentes, repos, archivos propios y claves de `settings.json` que
  agregó el instalador.
- Snapshots en `~/.mrydex-ai/backups/` antes de cambiar o borrar un archivo que también es del usuario. Reemplazan
  al `.bak` único por archivo. `restore --list | latest | <id>` los devuelve.
- `uninstall`, total o por stack. Saca de `settings.json` solo lo que agregó el instalador.
- `sync` no baja nada de terceros y es idempotente: la segunda corrida no cambia nada ni deja snapshot.
- `install --memory`: memoria persistente con Engram (binario local verificado por SHA-256, MCP en Claude Code,
  Codex, Cursor y Gemini CLI, protocolo corto en el bloque global). `--no-memory` la quita.
- Agentes nuevos con `--agent all`, solo si están instalados: skills en OpenCode, Kilo Code, Qwen Code, Windsurf,
  Kiro, Cursor, Gemini CLI y Copilot CLI; bloque global en OpenCode, Kilo Code, Qwen Code y Copilot CLI.
- Se respetan `CODEX_HOME`, `COPILOT_HOME` y `XDG_CONFIG_HOME`.
- Ledger SHA-256 de subagentes y archivos puente: uno editado por el usuario no se pisa ni se borra.
- Si una corrida falla, los archivos ya cambiados vuelven a como estaban.
- Reglas deny nuevas: credenciales de `gh` y del sistema, escritura sobre `~/.ssh` y `~/.aws/credentials`,
  `rm -rf` de la raíz o del home.
- Revisión con evidencia: comando `review` (`assess`, `start`, `run`, `record`, `approve`, `status`, `mode`). Ata la
  revisión al hash del cambio y deja un recibo con riesgo, lentes y comandos corridos. Lentes nuevos
  `revisor-confiabilidad`, `revisor-riesgo` y `refutador` en todos los agentes con subagentes (Claude Code, Codex,
  Cursor, Gemini CLI, Antigravity, Copilot). En Claude Code, hooks `SessionStart` y `Stop` que recuerdan la revisión
  de un cambio de alto riesgo hecho en la sesión.
- Claude Code: `permissions.defaultMode: "bypassPermissions"` si no había un modo elegido. `--no-bypass` lo saca y
  se recuerda; `--bypass` lo vuelve a poner.
- Subagentes: la descripción va entre comillas en el frontmatter. Sin comillas, una descripción con `:` y un espacio no era YAML
  válido y un parser estricto (Gemini CLI, Cursor, Copilot) descartaba el agente: pasaba en 9 de los 12 que ya existían.
- `uninstall --all`: quita los plugins con el id del marketplace desde el que están activos (el oficial cambió de
  nombre) y, si no queda ningún stack, también las skills externas de un stack que se había quitado antes sin `--all`.
- Plugins de Claude Code: si el directorio integrado no lista un plugin oficial (`claude-security` falta en una
  instalación nueva), se agrega el marketplace `anthropics/claude-plugins-official` y se reintenta.
- Aviso de versión nueva con el repo privado: si la lectura pública de `package.json` falla, el hook lee los tags
  `vX.Y.Z` con `git ls-remote`, que usa las credenciales de git.
- Reglas deny de borrado: suma `rm -rf /*`, `rm -rf ~/`, `rm -rf ~/*` y `rm -rf $HOME` (las de Bash comparan el
  comando exacto).
- Revisión con evidencia: un problema que ya estaba antes del cambio y que el cambio no empeora va como `PREVIO`.
  Se informa y no frena el recibo: en una sesión real, dos problemas anteriores al cambio lo bloqueaban.
- Prueba de punta a punta del ciclo de vida en un home temporal (`bin/test.js`, corre en `npm test`).

### Cambios respecto de los dos paquetes

- Un solo bloque global (`<!-- mrydex-ai:start -->`) para los dos stacks: graphify, herramientas y delegación van
  una vez. Reemplaza a los bloques `skills-backend-mrydex` y `skills-frontend-mrydex` del stack que se instala.
- Hooks en `~/.claude/hooks/mrydex-ai/`. `session-start` y `guard-secrets` quedan con una sola entrada.
- `investigador`, `auditor-contrato-api`, `revisor-auth` y `Explore` se escriben una vez: ya no los pisa el último
  instalador que corrió.
- Skills externas: con los dos stacks se instala la unión, una sola vez por repo de origen.
- Una skill sin cambios no se vuelve a copiar.
- Con `--agent all`, la carpeta de Antigravity (`~/.gemini/config`) ya no se crea si Antigravity no está: antes
  eso hacía aparecer `~/.gemini` y se instalaban subagentes de Gemini CLI sin tenerlo.
- `--target <ruta>` copia a `<ruta>/<skill>` y no configura nada más.
- `--bridge` equivale a `--workspace`.
- Versión única para el paquete y las dos skills.
