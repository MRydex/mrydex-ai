---
name: verify
description: Comprueba un cambio de mrydex-ai corriendo el instalador de verdad en un home descartable. Usar antes de dar por terminado un cambio en bin/, lib/, hooks/, skills/ o templates/.
---

# Verificar un cambio de mrydex-ai

Sin dependencias que instalar: alcanza con Node 22.20+ y git. Todo corre desde la raíz del repo, sin pantalla.

## 1. La prueba del paquete

```bash
npm test
```

Tarda cerca de 80 s. Instala, sincroniza, desinstala y restaura en un home temporal, y revisa links, anclas, `§N.M`
y versión de los `.md`. Termina con `test: ciclo de vida OK` y sale con 0.

## 2. La parte que cambió, con el CLI

En un home descartable y con `--dry-run`. Sin `--dry-run`, `install` en Windows también limpia variables de entorno
`HEADROOM_*` y una tarea programada de la máquina real aunque el home sea temporal: un `install` real solo si el
usuario lo pide.

```bash
tmp=$(mktemp -d)
run() { HOME="$tmp" USERPROFILE="$tmp" MRYDEX_AI_HOME="$tmp/.mrydex-ai" CODEX_HOME= COPILOT_HOME= XDG_CONFIG_HOME= node bin/cli.js "$@"; }

run install --dry-run --no-external --global --agent claude --stack back   # cambiar stack y agente por los tocados
run doctor
```

- Cambio en una skill o plantilla: leer en la salida que el archivo tocado figura entre lo que se copiaría.
- Cambio en un hook de `hooks/`: correrlo suelto con el JSON del evento por stdin y mirar salida y código:
  `echo '<json del evento>' | node hooks/<hook>.js; echo "salida=$?"`. La forma del JSON de cada hook está en sus casos
  de `bin/test.js`. Un hook que frena responde por stdout y sale con 0; sin salida, dejó pasar.

## 3. Algo que tiene que fallar

```bash
run install --dry-run --stack no-existe; echo "salida=$?"
```

Tiene que avisar del stack inválido y salir distinto de 0. Para un cambio en una validación, probar la entrada que
esa validación rechaza.

## 4. Reporte

Mostrar la salida de cada paso y los códigos de salida. Decir qué no se pudo probar (otro sistema operativo, un
agente que no está instalado, un `install` real).
