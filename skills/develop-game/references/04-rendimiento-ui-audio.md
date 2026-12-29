# 4. Performance, UI, audio and languages

## 4.1 Budget and measurement

- Set a target and a minimum-spec machine: 60 FPS is 16.6 ms per frame; 30 FPS, 33.3 ms. Without a target there is no
  "slow".
- **Measure before optimizing**, with the engine's profiler, in a release build and on the minimum-spec machine. The
  editor lies both ways.
- First find out whether the limit is CPU or GPU: if lowering the resolution improves FPS, it is GPU.
- Look at the worst frame, not the average: an 80 ms hitch is noticeable and disappears in the average.

## 4.2 Per frame, the minimum

- Nothing per frame that can go per event, per timer or per tick (§1.4). Turn off updates for what does not use them.
- Physics and forces in the fixed step; input and camera in the frame.
- Look up nodes, components or actors once, at start. Never inside the frame.
- No memory allocation per frame in C#: concatenated strings, LINQ and new lists end in garbage collector pauses.
- Labels with numbers that always change: refresh every 0.1 s and only if the text changed.
- Pool for what is born and dies many times per second (bullets, particles, damage numbers). When returning it, reset
  **all** its state. For the rest, creating and destroying is simpler.
- Many identical objects: instancing (`MultiMesh`, GPU instancing, Instanced Static Mesh), not thousands of nodes.
- Loading large scenes: asynchronous, with a loading screen. Pre-warm shaders and particles before playing.

## 4.3 UI

- Anchors and containers, not pixel positions. Test 16:9, 16:10, 21:9 and the minimum resolution; on mobile, the safe
  area too.
- Text that grows: German, big numbers and player names at the maximum length.
- Everything is operable with keyboard and gamepad: initial focus, focus order and a back button in each panel.
- Pixel art: nearest filter, integer scale and a single base resolution.
- The game's UI is not web: the HTML, SCSS and Angular rules do not apply.

## 4.4 Accessibility and options

- Remappable controls, volume per channel (master, music, effects, voices), text size, subtitles.
- Nothing that depends on color alone. Option to turn off camera shake and flashes (epilepsy risk).
- FPS limit, fullscreen / windowed and reduced FPS in the background.
- Graphics quality in tiers when the game uses expensive effects: each one can be turned off or lowered (§4.7).
- Each option applies immediately. A slider saves on release, not on every step.

## 4.5 Languages

- No visible text written in the code from day one, even with a single language: it goes through the engine's
  translation function. Extracting them at the end is expensive.
- Whole sentences with variables (`"Pescaste %d peces"`), never concatenated pieces: the order changes per language.
- Plurals with the engine's system. Number and date format according to the language.
- A font with the characters of each language offered: Japanese, Chinese and Korean need a fallback font.
- An automatic check fails if a language is missing a key (§5.2).

## 4.6 Audio

- An audio module with channels and a fixed pool of players for effects. A limit on simultaneous repeats of the same
  sound.
- Vary pitch and volume slightly on repeated effects.
- Music with fade: a single active fade per channel; the new one cancels the previous one.
- On exit, stop the sounds before closing.

## 4.7 Visual quality in 3D

A request for "más realista", "mejor calidad" or "que se vea mejor", and the visual pass of a new 3D game, are read as
this entire list, not as a single effect. Go through all eight and say which are already there, which get added and
which do not apply. First, ask (§10.1): realistic or stylized, platform and minimum-spec machine.

| Technique | What it gives | Godot 4 | Unity 6 | Unreal 5 |
| :--- | :--- | :--- | :--- | :--- |
| Procedural instancing | Grass, trees, rocks and crowds in a single draw call | `MultiMeshInstance3D` | `Graphics.RenderMeshInstanced` or GPU instancing in the material | Instanced Static Mesh / HISM, PCG |
| Directional light | Sun or moon with shadows | `DirectionalLight3D` | Directional Light with cascades | Directional Light |
| Skinned 3D mesh | Characters animated by bones | `Skeleton3D` + `AnimationTree` | `SkinnedMeshRenderer` + `Animator` | Skeletal Mesh + Animation Blueprint |
| PBR textures | Materials that respond to light: base color, normal, roughness, metal | `StandardMaterial3D` / `ORMMaterial3D` | URP or HDRP Lit shader | Material with Metallic and Roughness |
| Planar reflections | Water, mirrors, polished floors | no node of its own: SSR, `ReflectionProbe` or a second camera in a `SubViewport` | Planar Reflection Probe (HDRP) | Planar Reflection, or Lumen reflections |
| Emissive bloom | Glow around what emits light | `Environment` glow | Volume Bloom override | Post Process Volume Bloom |
| Volumetric light | Light rays and lit fog | `Environment` volumetric fog + `FogVolume` (Forward+ only) | Volumetric Fog (HDRP) | Exponential Height Fog with Volumetric Fog |
| Color grading | The final tone of the image | `Environment` adjustments and tonemap | Tonemapping and Color Adjustments overrides | Post Process Volume Color Grading |

Names change between versions and between render pipelines: confirm them in the docs of **that** version (§14.2). If
the repo's pipeline does not ship a technique, say so and propose the alternative; changing pipeline is the user's
decision.

- **Order**: first PBR materials, directional light and meshes; then instancing; last reflections, volumetric light,
  bloom and color grading. Color grading goes last: it is tuned on top of the lighting once closed.
- **One at a time and measuring**: each technique is turned on alone, the GPU ms are measured on the minimum-spec
  machine (§4.1) and a quality option is left that turns it off or lowers it (§4.4). It follows the playable before
  pretty rule (§10.2).
- **Procedural instancing**: fixed seed, so the world is the same on every load; the seed is saved, not the instances
  (§2). LOD and distance culling; collision only on what is nearby.
- **Directional light**: a single one with shadows, with the cascades tuned to the camera distance. Without ambient or
  sky light, the shadows come out black.
- **Skinned mesh**: up to 4 bones per vertex, LOD and animation off outside the camera. The simulation does not read
  bones or animations (§1.1).
- **PBR**: base color in sRGB; normal, roughness and metal in linear. No painted light or shadows in the base color.
  Same texel density across the whole scene, with compression and mipmaps.
- **Planar reflections**: they draw the scene again. A single flat surface, at reduced resolution and without the layers
  that go unnoticed; for the rest, SSR or probes.
- **Bloom**: needs HDR and emission above 1. A threshold so that only emissives glow, not the whole screen white.
  Flashes respect the option of §4.4.
- **Volumetric light**: one or two lights and at low resolution; it is among the most expensive on the list.
- **Color grading**: tonemap before LUT, and start from a neutral LUT.
- **2D and pixel art**: from the list, bloom, color grading and 2D lights apply. Do not force PBR or reflections.
- Whether it came out pretty is judged by a person: before and after screenshots with the same camera (§10.3).
