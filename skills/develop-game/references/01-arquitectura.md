# 1. Arquitectura de un juego

Vale para los tres motores. Los nombres concretos de cada uno están en [07-godot.md](./07-godot.md),
[08-unity.md](./08-unity.md) y [09-unreal.md](./09-unreal.md).

## 1.1 Simulación separada de la vista

La regla que más paga: las reglas del juego (economía, combate, turnos, progreso) no conocen nodos, escenas, sprites
ni pantallas.

| Capa | Qué es | Godot | Unity | Unreal |
| --- | --- | --- | --- | --- |
| Definición | Dato fijo de diseño: costo, nombre, curva | `Resource` (`.tres`) o JSON | `ScriptableObject` | `UDataAsset` / `DataTable` |
| Instancia | Estado que cambia en la partida | `RefCounted` | clase C# común | `USTRUCT` / `UObject` |
| Sistema | Reglas que avanzan las instancias | autoload o `RefCounted` | clase C# común | subsistema / componente |
| Vista | Muestra el estado y manda pedidos | `Node` + escena | `MonoBehaviour` + prefab | `AActor` / widget |

- La vista lee el estado y pide cambios; nunca escribe el estado en forma directa. "Comprar" es una función del
  sistema que valida, cobra y avisa. El botón no resta monedas.
- El estado de la partida no se guarda dentro de una definición: es compartida por todas las instancias, y en el
  editor de Unity el cambio además queda escrito en el asset.
- Lo que queda sin nodos se prueba sin abrir el juego (§5.1) y se guarda sin recorrer la escena (§2.1).
- En un juego chico alcanza con separar funciones en el mismo archivo. No crear las cuatro capas para una mecánica de
  30 líneas.

```gdscript
# ❌ DON'T: la vista decide, cobra y pinta
func _on_buy_pressed() -> void:
    GameManager.gold -= 50
    gold_label.text = str(GameManager.gold)

# ✅ DO: la vista pide; el sistema valida y avisa; la vista escucha
func _on_buy_pressed() -> void:
    Shop.buy(item_id)            # devuelve false si no alcanza
func _on_gold_changed(gold: float) -> void:
    gold_label.text = NumberFormatter.format_number(gold)
```

## 1.2 Contenido como datos

- Agregar un enemigo, una mejora o un diálogo es agregar un dato, no un `match` / `switch` nuevo.
- **Un id estable por elemento** (`snake_case`). El id va al guardado: no se renombra ni se reutiliza sin migración
  (§2.3). El nombre visible es otro campo, traducible (§4.5).
- **Validar al cargar**, con el archivo y el id en el mensaje: campos obligatorios, ids duplicados y referencias a ids
  que no existen. Una referencia rota es un **error que corta el test** (§5.2), no un aviso que se pierde en la consola.
- **Una sola fuente de verdad.** Si un editor externo o un script genera los datos, escribe directo en la carpeta del
  juego. Dos copias que se sincronizan a mano terminan distintas.
- Formato: el nativo del motor si lo edita quien usa el motor; JSON / CSV si lo edita una herramienta externa o se
  genera por script. No mantener los dos para el mismo dato.

## 1.3 Eventos

- **Directo hacia abajo, evento hacia arriba**: un padre llama a su hijo; el hijo avisa con una señal / evento / delegate.
- Un bus global es para avisos que cruzan sistemas (`building_completed`, `language_changed`). Entre dos objetos que ya
  se conocen, señal directa.
- Nombres: hecho ocurrido en pasado (`gold_changed`); pedido de la UI aparte (`build_requested`).
- Emitir solo si el valor cambió. Quien se suscribe se desuscribe al morir, salvo que el motor lo haga solo.
- Con más de ~100 señales en un bus, dividirlo por dominio: nadie sabe ya quién escucha qué.

## 1.4 Orden de actualización

- Si un sistema depende de otro (producción, después consumo, después eventos), un solo lugar los llama en orden y un
  comentario dice por qué. Suscribir cada sistema por su cuenta al mismo tick deja el orden librado a la carga.
- Simulación de gestión o incremental: tick propio (día, semana, 0,1 s) con acumulador, no una cuenta por frame. La
  UI se refresca una vez al final del tick, no una vez por cambio.
- Todo lo que avanza con el tiempo usa el `delta`. El resultado no puede depender de los FPS.
- Azar: un generador propio con semilla por partida si hay que reproducir un error o un nivel.

## 1.5 Estados

- Un `enum State` y una función de transición, en lugar de varios booleanos (`is_jumping`, `is_attacking`,
  `is_dead`) que admiten combinaciones imposibles.
- Subir a una clase o nodo por estado recién cuando los estados tienen lógica propia larga.
- Pausa, pantalla de inicio y cinemática son estados del juego: definir qué sigue corriendo en cada uno.

## 1.6 Singletons

- Autoload / singleton solo para lo que vive toda la ejecución y es único: audio, guardado, opciones, bus.
- Lo que nace y muere con la partida se puede reiniciar entero. Al empezar una partida nueva o volver al menú no queda
  nada de la anterior: es un error típico, con test propio (§5.2).
- El orden de carga de los singletons es parte del contrato: el que usa a otro va después.
- Un manager que pasa de ~400 líneas se divide por dominio (tienda, prestigio, estadísticas), no por tipo de función.

## 1.7 Estructura del repo

```text
juego/            proyecto del motor (solo lo que usa el juego)
docs/ o gdd/      diseño
arte/             fuentes editables (.blend, .psd, proyectos de audio)
herramientas/     generadores y editores de datos, con un README que dice cómo correrlos
```

- Las fuentes editables van fuera del proyecto del motor: si no, las importa y alargan cada apertura.
- Dentro del proyecto, por feature (`tienda/` con su escena, su script y sus datos), no `scripts/` gigante.
- Un repo, un proyecto activo. La versión vieja queda en el historial de git, no en una carpeta `old/`: el agente y las
  búsquedas la confunden con la vigente. Si ya existe, preguntar cuál es la activa antes de editar.
- Binarios grandes: Git LFS **antes** del primer commit de ese tipo de archivo.
- Assets de terceros: origen y licencia en un archivo del repo. Sin licencia clara no entra.

## 1.8 Documento de diseño (GDD)

Un archivo por sistema, corto, que se lee antes de tocar ese sistema:

```markdown
# Sistema de <nombre>
## Propósito         qué decisión le da al jugador
## Reglas            fórmulas y tablas, con unidades
## Interacciones     qué otros sistemas lee o modifica
## Estado actual     implementado / pendiente, con la ruta del código
```

Si el código y el GDD no coinciden, mostrar las dos versiones y preguntar cuál vale. No elegir en silencio. Los números
de balance viven en los datos (§1.2); el GDD explica la intención.
