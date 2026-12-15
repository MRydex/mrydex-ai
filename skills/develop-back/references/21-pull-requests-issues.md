## 21. Pull requests e issues

Solo cuando el usuario lo pide: publicar un comentario, votar, aprobar, mergear, abrir o cerrar un issue
son acciones hacia afuera, y commit, push y release los decide el usuario (§13.3). Las reglas no dependen
de la herramienta (Azure DevOps, GitLab, Bitbucket, GitHub). Se usa su CLI o su API si ya está instalada y
autenticada (`az repos pr`, `glab`, `gh`); si no, se trabaja sobre la rama local
(`git diff origin/<base>...HEAD`) o se pide el diff. No se instala un CLI ni se pide un token para esto.

**Revisar un PR**

- Leer primero el título, la descripción y los comentarios que ya tiene: lo que la descripción afirma
  es lo que se verifica, y un comentario ya hecho no se repite.
- Leer entero cada archivo cambiado, no solo los hunks, y los llamadores de lo que cambió de
  comportamiento. La revisión es la de §13.3 según el riesgo, más [checklists.md](./checklists.md).
- Un hallazgo nombra la entrada concreta y el resultado incorrecto. Es **confirmado** (reproducido, o
  con la línea que lo prueba) o **plausible** (se dice qué lo confirmaría). Antes de reportarlo se
  intenta refutarlo: ¿se llega desde afuera?, ¿ya está manejado en otro lado? Lo que no es ni una cosa ni
  la otra se descarta.
- Lo que el PR no causó es `PREVIO`: no se pide en este PR. Se confirma en la rama base y se propone
  un issue aparte, uno por causa raíz.
- Nada se publica sin confirmación escrita del usuario en el chat: primero el reporte, después los
  comentarios. Un PR ajeno nunca se aprueba. Todo comentario publicado empieza con `AGENTE:`.
- Un cambio concreto se propone como sugerencia aplicable, si la herramienta la tiene.

**Responder a la revisión de un PR propio**

- Cada comentario, de una persona o de un bot, se verifica contra el código antes de actuar. El que
  vale se corrige; al que no, se le contesta con lo que se verificó.
- El arreglo de un hallazgo es un cambio nuevo: su diff pasa otra vez por §13.3. Ahí suele caer la
  ronda siguiente.
- Una ronda, un push: los arreglos van juntos, con build y lint corridos antes.
- CI en rojo: leer el log del paso que falló antes de reintentar. Se reintenta solo un flake conocido;
  si el mismo fallo vuelve, no era un flake.

**Mergear** (solo con pedido explícito)

- Todo sobre el commit actual de la rama, y chequeado de nuevo justo antes: checks en verde, revisión
  hecha sobre ese commit (la aprobación de un commit anterior no cuenta), sin hilos sin resolver, sin
  conflictos y sin un release o deploy en curso.
- El merge se ata al commit revisado: si el head cambió desde la revisión, no se mergea.
- Una consulta que falla, viene cortada o choca con un rate limit no prueba nada: no se mergea con eso.
- Nunca `push --force` sobre la rama de otra persona.

**Medir si la revisión automática encuentra los bugs** (solo con pedido explícito; Claude Code)

- `/eval-builder` arma un set con PRs viejos del repo que metieron un bug conocido y otros sanos, corre `/code-review`
  sobre ellos y dice cuántos bugs encontró y cuánto ruido hizo. Sirve antes y después de cambiar `REVIEW.md`.
- Gasta: por defecto, 3 revisiones en esfuerzo `high` por PR. Muestra la cantidad y un límite de costo antes de correr, y
  el total puede pasar ese límite: lo aprueba el usuario.
- Pide suscripción de Claude (no API key), Claude Code 2.1.346+, telemetría activa, clon completo y un historial con
  arreglos o reverts. Con menos de ~20 PRs con bug el puntaje es inestable: orienta, no prueba.
- Escribe en `.claude/code-review/eval/` y las reglas en `REVIEW.md`. `.claude/` está en `.gitignore`: compartir el set
  con el equipo pide una excepción, que decide el usuario.
- Mide `/code-review`, no la revisión con evidencia de mrydex-ai ni sus lentes. Está en beta pública.

**De un issue a un PR**

1. Ver que nadie lo tenga: un PR abierto o una rama con ese tema.
2. Verificar el reporte contra el código de la rama base. El síntoma suele ser real; la causa, el
   alcance o el arreglo sugerido muchas veces no. Reporte equivocado o ya resuelto: parar, sin PR, con
   la evidencia. Comentar o cerrar el issue lo decide el usuario.
3. Reproducir antes de tocar código: un test que falla por el motivo del
   reporte, o la request real contra la API local. Sin reproducción no hay arreglo que probar.
4. Arreglo mínimo en la capa que corresponde (§13.7), con un test que muerde (§13.3). Si hay una decisión de diseño, se
   pregunta con una recomendación (§13.6).
5. Verificar (§13.3). La descripción del PR dice qué estaba mal, cómo se reprodujo, qué cambió, qué se
   verificó y qué no.

Lo que aparece en el camino y no es del issue se anota y se ofrece al final (§13.5). Varios issues
en paralelo: se agrupan por el código que tocan, para que dos agentes no editen los mismos archivos, con
un worktree por agente ([14](./14-agent-efficiency.md) §14.3).
