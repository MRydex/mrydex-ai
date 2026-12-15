# 7. Godot 4.x

Leer la versión en `config/features` de `project.godot` y usar las APIs de esa versión. Al 14/12/2026 la estable es
4.8; 4.8 y 4.7 tienen soporte completo, 4.6 solo arreglos de seguridad y plataforma. No se sube de versión sin pedido.

## 7.1 Archivos

- Al repo: `project.godot`, `.tscn`, `.tres`, `.gd`, **`.uid`** (desde 4.4: sin ellos se rompen las referencias al
  clonar), `.import` junto a cada asset y `export_presets.cfg`.
- Fuera: `.godot/` (incluye `export_credentials.cfg`, con contraseñas), `*.translation` y los builds.
- `export_presets.cfg` en `.gitignore` es un resto de Godot 3 y 4.0, que guardaban claves ahí. Desde 4.1 va al repo: sin
  él un clon limpio no exporta. Antes de sumarlo, comprobar que no tenga claves viejas.
- Mover o renombrar un script con git arrastra su `.uid`. Mejor desde el editor, que actualiza las referencias.
- No inventar un `uid://`: al crear un archivo por fuera, omitirlo y correr `--import`.

## 7.2 GDScript

- Todo tipado: variables, parámetros, retorno y `Array[Tipo]`. En proyecto nuevo, la advertencia
  `debug/gdscript/warnings/untyped_declaration` en Warn o Error (por defecto se ignora). En uno existente se pregunta.
- `class_name` en PascalCase, archivos y funciones en `snake_case`, constantes en MAYÚSCULAS, privados con `_`.
- `&"id"` (`StringName`) para ids. JSON devuelve `String`: convertir al cargar.
- `@onready` o `%NombreUnico`; no rutas largas (`$"../../Panel/VBox/Label"`).
- `@export` para lo que se ajusta en el editor.
- Conectar por código con la señal tipada: `boton.pressed.connect(_on_pressed)`, no con texto.
- C#: no exporta a web. Si el juego sale en navegador, GDScript.

## 7.3 Escenas y nodos

- Una escena por cosa reutilizable. Heredar escenas con cuidado; primero, componer.
- `queue_free()`, no `free()`: el nodo sigue accesible hasta el final del frame.
- **Después de un `await`, `call_deferred`, timer o tween, el nodo puede ya no estar en la escena** y `get_tree()` da
  null. Es el choque típico al recargar la escena o reiniciar la partida:

```gdscript
func apply_skin() -> void:
    if not is_inside_tree():
        return
```

- Comprobar lo que devuelve `change_scene_to_file()`.
- Los autoloads sobreviven al cambio de escena: su estado se reinicia a mano (§1.6).
- Un `Resource` cargado es **el mismo objeto** para todos. Para modificarlo por instancia: `duplicate(true)` o
  `resource_local_to_scene`. `duplicate()` sin argumento comparte lo anidado.
- `set_process(false)` en lo que no necesita frame. Movimiento físico en `_physics_process`.
- Con interpolación de física activa, `reset_physics_interpolation()` después de teletransportar.

## 7.4 UI

- Dentro de un `Container`, posición y tamaño los fija el contenedor: usar `custom_minimum_size` y size flags. Asignar
  `size` a mano se pierde o deja un tamaño fijo que no se adapta.
- Escala: `display/window/stretch/mode` en `canvas_items`. Pixel art: filtro Nearest
  (`default_texture_filter` = 0) y `scale_mode` en `integer`; o la escena en un `SubViewport` a resolución base y la UI
  afuera, nítida.
- Un `Theme` del proyecto, no estilos repetidos nodo por nodo.
- `mouse_filter` en Ignore en los paneles decorativos: si no, se comen los clics.

## 7.5 Datos, guardado e idiomas

- Al listar una carpeta de `res://` en el juego exportado, los `.tres` aparecen como `.tres.remap`:
  `trim_suffix(".remap")` antes de comparar la extensión. Funciona en el editor y falla exportado: probarlo en el build.
- Guardado (§2.2): `store_string()` devuelve `bool` desde 4.4: comprobarlo, `close()` y después
  `DirAccess.rename_absolute()`, que reemplaza el destino.
- **Abrir un `.tres` ajeno ejecuta el script que trae** y `str_to_var()` puede crear objetos (los dos probados en
  4.7.2): guardar en JSON, no en `Resource` (§6.1).
- `JSON.parse_string()` devuelve todo número como `float`: convertir con `int()`.
- CSV de traducciones en UTF-8, sumado en Project Settings > Localization. `tr()` en código; los `Control` traducen
  solos si el texto es una clave. Plurales con `tr_n()`.

## 7.6 Línea de comandos

```bash
"$GODOT" --headless --path juego --import
"$GODOT" --headless --path juego --check-only --script res://tienda/tienda.gd
"$GODOT" --headless --path juego res://tests/smoke_test.tscn -- --test
"$GODOT" --headless --path juego --export-release "Windows Desktop" ../build/Juego.exe
```

- En Windows, el ejecutable `*_console.exe`: el otro no muestra la salida.
- **Un error de script en ejecución imprime `SCRIPT ERROR` y sale con código 0** (probado en 4.7.2). El código solo no
  prueba nada: buscar `SCRIPT ERROR` y `ERROR:` en la salida. Un error de sintaxis con `--script` sí sale con 1.
- La ruta de export es relativa a `project.godot`, y la carpeta tiene que existir. Comprobar que el ejecutable sea nuevo.
- Los argumentos propios van después de `--` y se leen con `OS.get_cmdline_user_args()`. Un flag desconocido se ignora
  sin aviso.
- `exclude_filter="tests/*"` en el preset para no publicar los tests.
- Con framework: GUT (`--headless -s addons/gut/gut_cmdln.gd -gdir=res://test/unit -gexit`; sale 1 si falla) o GdUnit4
  (`addons/gdUnit4/runtest -a <carpeta>`; sale 100 si falla). Cada versión sirve para ciertas versiones de Godot: mirar la
  tabla de su repo antes de instalar.
- "Resources still in use at exit" con audio: detener los reproductores y esperar unos frames antes de `quit()`.

## 7.7 Al subir de versión

Una versión menor por vez, con commit previo, leyendo su guía (`tutorials/migrating`). Lo que más se nota: 4.4 agrega los
`.uid`; 4.5 cambia el importador de esqueletos y Area3D con Jolt; 4.6 pone Jolt por defecto en proyectos 3D nuevos y pasa
`current_animation` a `StringName`.
