# 10. Flujo de trabajo

## 10.1 Antes de editar

1. Motor, versión y proyecto activo (§7, §8 o §9). Leer solo la referencia de ese motor.
2. Buscar cómo el repo ya resuelve algo parecido y seguir ese patrón.
3. Leer el documento de diseño del sistema, si existe (§1.8), y `tasks/lessons.md`.
4. Preguntar de una vez lo que cambia el resultado: plataforma, mando, jugadores en red, idiomas, partidas publicadas
   que hay que respetar. Con una opción recomendada. No preguntar lo que está en el repo.

## 10.2 Tamaño de la tarea

- **Chica** (se retoma con el pedido y `git diff`): directo.
- **Grande**: `odd/tasks/<feature>.md` con L1 (pedido literal), Specs, Tasks con riesgo y Log; una tarea por vez; copia
  en Engram con `topic_key: odd/<feature>/tasks`. Commits de ~400 líneas sin contar assets.
- **Mecánica nueva**: primero jugable con formas simples y sin arte. Si no divierte, se tiró poco trabajo. El arte, el
  audio y el menú van después.
- No ampliar el alcance: una mecánica, un efecto o un sistema que nadie pidió se propone en una línea.

## 10.3 Verificación según riesgo

| Riesgo | Ejemplos | Qué correr |
| --- | --- | --- |
| Trivial | Texto, color, un número de un efecto | Importar y mirar el diff |
| Medio | Mecánica, panel, contenido nuevo | Lo anterior, tests, prueba en pantalla y `ponytail-review` |
| Alto | Guardado, migración, economía de un juego publicado, red, compras, versión del motor, borrar assets | Lo anterior, revisor independiente y copia o commit previo |

- Definir antes de empezar la comprobación que dice "terminado".
- Reporte: qué se probó, qué no, y qué tiene que mirar una persona jugando.
- Releer el propio código no es verificar: se corre la comprobación contra lo pedido.
- Después de 3 intentos fallidos con el mismo error: parar y reportarlo exacto. Lo mismo si el error cambia pero se
  edita el mismo archivo sin que ninguna comprobación avance: releer el pedido y cambiar de enfoque.
- Una corrección del usuario que sirve para otra sesión va a `tasks/lessons.md`.
- Sesión larga o en la nube (Claude Code): lo que no se deshace (descartar cambios sin commitear, borrar assets, mergear,
  publicar un build) va a una regla `deny` o a un chequeo del CI, no solo a `CLAUDE.md`. Un hook de `Stop` que corre los
  tests devuelve al agente con salida 2; con 1, Claude Code lo toma como hook roto y el agente termina igual.

## 10.4 Cuidado con el trabajo de la persona

- Con el editor abierto, avisar antes de tocar escenas, prefabs o assets. No cerrar su proceso.
- Nunca borrar ni pisar la partida guardada de la persona: los tests usan la suya (§5.2).
- Borrar un asset: buscar antes sus referencias por ruta, por nombre y por id (`uid://`, GUID). Las cargas armadas
  con texto no aparecen en la búsqueda.
- Código o assets generados: cambiar el generador y volver a correrlo, no el resultado.
- Commit, push y publicación: solo a pedido.
- Archivos de IA (`.claude/`, `CLAUDE.md`, `AGENTS.md`, `odd/tasks/`, `graphify-out/`) en `.gitignore`.

## 10.5 Auditoría

"Auditá" u "optimizá": recorrer [checklists.md](./checklists.md), seguridad (§6) y rendimiento medido (§4.1). Una línea por
hallazgo: `archivo:línea: [ALTO|MEDIO|BAJO] problema. arreglo.` Código sin uso: comprobar también escenas, prefabs,
animaciones y Blueprints, que llaman funciones por nombre.
