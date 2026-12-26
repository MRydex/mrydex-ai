---
name: develop-game
description: >
  Convenciones del equipo para desarrollar juegos con Godot 4, Unity 6 o Unreal Engine 5 (simulación separada de la vista, contenido como datos, guardado con versión y migración, economía y balance, rendimiento, UI, audio, idiomas, tests headless, export y seguridad) y forma de trabajar del agente. Usar siempre, antes de la primera herramienta, en cualquier repo con project.godot, ProjectSettings/ProjectVersion.txt o *.uproject, en la raíz o en una subcarpeta, para cualquier pedido: preguntas, explicaciones, revisión, depuración, refactor o cambios. Incluye GDScript, C# de Unity, C++ y Blueprints; escenas, prefabs, nodos, actores y shaders; mecánicas, niveles, enemigos, tiendas, prestigio, progreso offline, diálogos y misiones; multijugador; diseño (GDD) y balance. No usar en APIs .NET ni en webs Angular.
metadata:
  version: 5.0.11
  triggers:
    files:
      - "**/project.godot"
      - "**/ProjectSettings/ProjectVersion.txt"
      - "**/*.uproject"
      - "**/*.gd"
      - "**/*.tscn"
    keywords:
      - godot
      - unity
      - unreal
      - gdscript
      - blueprint
      - juego
      - escena
      - prefab
      - guardado
      - balance
      - gdd
---

# Desarrollo de Juegos — Buenas Prácticas del Equipo

Convenciones para Godot, Unity y Unreal. Este archivo alcanza para orientarse; el detalle vive en `references/`.

## Primero: qué motor es

| Archivo | Motor | Leer |
| :--- | :--- | :--- |
| `project.godot` | Godot 4 | [07-godot.md](./references/07-godot.md) |
| `ProjectSettings/ProjectVersion.txt` | Unity 6 | [08-unity.md](./references/08-unity.md) |
| `*.uproject` | Unreal 5 | [09-unreal.md](./references/09-unreal.md) |

**Solo la del motor del repo**, nunca las tres. Si hay más de un proyecto, preguntar cuál es el activo. Proyecto nuevo sin
motor elegido: proponer uno según plataforma, 2D o 3D, lenguaje que conoce el equipo y licencia; decide el usuario.

> **Alcance**:
>
> - `develop-back` y `develop-front` no rigen los archivos del juego, aunque haya `.csproj` o `.sln` (los genera el
>   motor). Un servidor .NET o una web en el mismo repo sí tienen su skill, solo en su carpeta.
> - Los ejemplos no son el código del proyecto. Responder con lo que existe en el repo (`archivo:línea`).
> - Si el repo ya resuelve algo de otra manera, el código nuevo sigue su patrón. No bajan nunca: no perder partidas
>   (reglas 3 y 4) y la seguridad.
> - Solo lectura (pregunta, revisión, "solo reportá"): no editar, no instalar, no escribir archivos.
> - Ni el código ni sus comentarios citan esta skill.

## Las reglas que más se violan (leer siempre)

1. **La simulación no conoce la vista.** Reglas y estado en clases sin nodos; la escena muestra y pide. §1.1
2. **Contenido como datos** con id estable, validado al cargar. Un enemigo nuevo no es un `match` nuevo. §1.2
3. **Guardado que no se rompe**: archivo temporal y rename, número de versión, copia antes de migrar, tipos comprobados.
   §2.2 a §2.4
4. **Los tests y el agente nunca tocan la partida real de la persona.** §5.2
5. **Nada depende de los FPS**: `delta` o paso fijo. Nada por frame que pueda ir por evento. §1.4, §4.2
6. **Después de una espera, el objeto puede no existir** (cambio de escena, reinicio): comprobarlo. §5.2
7. **El código de salida 0 no prueba nada**: leer la salida del motor y buscar errores. §5.3
8. **Archivos del editor con cuidado**: `.uid` y `.import`, `.meta`, `.uasset`. Ids nunca inventados; avisar si el editor
   está abierto. §5.3 y la referencia del motor
9. **Nunca abrir datos ajenos con un formato que ejecuta código** (`.tres`, `BinaryFormatter`). En red, decide el
   servidor. §6.1, §6.2
10. **Medir antes de optimizar, jugable antes que lindo, sin sistemas "por si acaso".** §4.1, §10.2

## Modo de operación del agente

- **Caveman**: respuestas cortas (qué cambió, qué falló, qué decide el usuario), con términos, código y errores exactos. Auditorías,
  revisiones, hallazgos, seguridad y preguntas previas ocupan lo que necesiten. Prosa normal en seguridad, acciones
  irreversibles, código, commits y docs.
- **Preguntar todo antes** en tareas no triviales, de una vez y con una opción recomendada. §10.1
- **Verificar**: importar, tests headless y prueba en pantalla. Lo que no se probó se dice. Lo divertido, difícil o lindo lo
  juzga una persona jugando. §10.3
- **Delegar solo si ahorra**: exploración de 3+ archivos, cambios mecánicos en 8+, revisión de un diff grande. §14.3
- **Documentación del motor**: las APIs cambian entre versiones menores. Ante la duda, context7 o la doc de **esa**
  versión, no la memoria. §14.2
- **Búsqueda**: `grep` / Glob por nombre, también dentro de `.tscn`, `.tres`, `.prefab` y `.unity`. Excluir `.godot/`,
  `Library/`, `Intermediate/` y `Saved/`.
- **Commit, push y publicación**: solo a pedido.

## Índice de referencias

Leer solo la de la tarea.

| Archivo | Cuándo leerlo |
| :--- | :--- |
| [01-arquitectura.md](./references/01-arquitectura.md) | Sistema nuevo, carpetas, eventos, estados, singletons, GDD. |
| [02-guardado.md](./references/02-guardado.md) | Todo lo que escribe o lee la partida. |
| [03-economia-balance.md](./references/03-economia-balance.md) | **Solo** con monedas, mejoras, prestigio o ganancias offline. |
| [04-rendimiento-ui-audio.md](./references/04-rendimiento-ui-audio.md) | Tirones, UI, accesibilidad, opciones, idiomas, audio. |
| [05-tests-build.md](./references/05-tests-build.md) | Tests, verificación, build y entrega. |
| [06-seguridad.md](./references/06-seguridad.md) | Red, mods, archivos externos, compras, claves, auditoría. |
| [07-godot.md](./references/07-godot.md) | **Solo** en un repo Godot. |
| [08-unity.md](./references/08-unity.md) | **Solo** en un repo Unity. |
| [09-unreal.md](./references/09-unreal.md) | **Solo** en un repo Unreal. |
| [10-flujo-de-trabajo.md](./references/10-flujo-de-trabajo.md) | Tarea grande, riesgo, auditoría. |
| [14-agent-efficiency.md](./references/14-agent-efficiency.md) | Subagentes, documentación y skills externas. |
| [checklists.md](./references/checklists.md) | Antes de entregar o al revisar un diff. |
