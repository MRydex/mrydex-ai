# 7. Godot 4.x

Read the version in `config/features` of `project.godot` and use the APIs of that version. As of 14/12/2026 the stable one
is 4.8; 4.8 and 4.7 have full support, 4.6 only security and platform fixes. Do not upgrade the version without a request.

## 7.1 Files

- To the repo: `project.godot`, `.tscn`, `.tres`, `.gd`, **`.uid`** (since 4.4: without them references break on clone),
  `.import` next to each asset and `export_presets.cfg`.
- Out: `.godot/` (includes `export_credentials.cfg`, with passwords), `*.translation` and the builds.
- `export_presets.cfg` in `.gitignore` is a leftover from Godot 3 and 4.0, which stored keys there. Since 4.1 it goes to
  the repo: without it a clean clone cannot export. Before adding it, check that it has no old keys.
- Moving or renaming a script with git carries its `.uid` along. Better from the editor, which updates the references.
- Do not invent a `uid://`: when creating a file outside the editor, omit it and run `--import`.

## 7.2 GDScript

- Everything typed: variables, parameters, return and `Array[Type]`. In a new project, the warning
  `debug/gdscript/warnings/untyped_declaration` at Warn or Error (ignored by default). In an existing one, ask.
- `class_name` in PascalCase, files and functions in `snake_case`, constants in UPPERCASE, private with `_`.
- `&"id"` (`StringName`) for ids. JSON returns `String`: convert on load.
- `@onready` or `%UniqueName`; no long paths (`$"../../Panel/VBox/Label"`).
- `@export` for what is tuned in the editor.
- Connect in code with the typed signal: `boton.pressed.connect(_on_pressed)`, not with text.
- C#: it does not export to web. If the game ships in a browser, GDScript.

## 7.3 Scenes and nodes

- One scene per reusable thing. Inherit scenes with care; compose first.
- `queue_free()`, not `free()`: the node stays accessible until the end of the frame.
- **After an `await`, `call_deferred`, timer or tween, the node may no longer be in the scene** and `get_tree()` returns
  null. It is the typical crash when reloading the scene or restarting the game:

```gdscript
func apply_skin() -> void:
    if not is_inside_tree():
        return
```

- Check what `change_scene_to_file()` returns.
- Autoloads survive the scene change: reset their state by hand (§1.6).
- A loaded `Resource` is **the same object** for everyone. To modify it per instance: `duplicate(true)` or
  `resource_local_to_scene`. `duplicate()` with no argument shares what is nested.
- `set_process(false)` on what does not need a frame. Physical movement in `_physics_process`.
- With physics interpolation on, `reset_physics_interpolation()` after teleporting.

## 7.4 UI

- Inside a `Container`, position and size are set by the container: use `custom_minimum_size` and size flags. Assigning
  `size` by hand gets lost or leaves a fixed size that does not adapt.
- Scale: `display/window/stretch/mode` at `canvas_items`. Pixel art: Nearest filter
  (`default_texture_filter` = 0) and `scale_mode` at `integer`; or the scene in a `SubViewport` at base resolution and the
  UI outside, sharp.
- One project `Theme`, not styles repeated node by node.
- `mouse_filter` at Ignore on decorative panels: otherwise they swallow clicks.

## 7.5 Data, saving and languages

- When listing a `res://` folder in the exported game, the `.tres` files show up as `.tres.remap`:
  `trim_suffix(".remap")` before comparing the extension. It works in the editor and fails exported: test it in the build.
- Saving (§2.2): `store_string()` returns `bool` since 4.4: check it, `close()` and then
  `DirAccess.rename_absolute()`, which replaces the destination.
- **Opening someone else's `.tres` runs the script it carries** and `str_to_var()` can create objects (both tested in
  4.7.2): save in JSON, not in `Resource` (§6.1).
- `JSON.parse_string()` returns every number as `float`: convert with `int()`.
- Translation CSV in UTF-8, added in Project Settings > Localization. `tr()` in code; `Control` nodes translate
  by themselves if the text is a key. Plurals with `tr_n()`.

## 7.6 Command line

```bash
"$GODOT" --headless --path game --import
"$GODOT" --headless --path game --check-only --script res://shop/shop.gd
"$GODOT" --headless --path game res://tests/smoke_test.tscn -- --test
"$GODOT" --headless --path game --export-release "Windows Desktop" ../build/Game.exe
```

- On Windows, the `*_console.exe` executable: the other one does not show the output.
- **A script error at runtime prints `SCRIPT ERROR` and exits with code 0** (tested in 4.7.2). The code alone proves
  nothing: look for `SCRIPT ERROR` and `ERROR:` in the output. A syntax error with `--script` does exit with 1.
- The export path is relative to `project.godot`, and the folder has to exist. Check that the executable is new.
- Own arguments go after `--` and are read with `OS.get_cmdline_user_args()`. An unknown flag is ignored without warning.
- `exclude_filter="tests/*"` in the preset so the tests are not published.
- With a framework: GUT (`--headless -s addons/gut/gut_cmdln.gd -gdir=res://test/unit -gexit`; exits 1 on failure) or
  GdUnit4 (`addons/gdUnit4/runtest -a <folder>`; exits 100 on failure). Each version works for certain Godot versions:
  look at the table in its repo before installing.
- "Resources still in use at exit" with audio: stop the players and wait a few frames before `quit()`.

## 7.7 When upgrading versions

One minor version at a time, with a prior commit, reading its guide (`tutorials/migrating`). What stands out most: 4.4 adds
the `.uid` files; 4.5 changes the skeleton importer and Area3D with Jolt; 4.6 makes Jolt the default in new 3D projects
and changes `current_animation` to `StringName`.
