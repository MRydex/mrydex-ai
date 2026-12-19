---
name: verify
description: Comprueba un cambio de mrydex-ai corriendo el instalador de verdad en un home descartable. Usar antes de dar por terminado un cambio en cmd/, internal/, bin/, skills/ o templates/.
---

# Verificar un cambio de mrydex-ai

Sin dependencias que instalar: alcanza con Go 1.24+ y git (Node solo para la prueba del lanzador de npx). Todo corre desde la raíz del repo, sin pantalla.

## 1. La prueba del paquete

```bash
npm test
```

Tarda unos minutos. Corre `go vet`, revisa links, anclas, `§N.M`, versión de los `.md` y formato del código
(`go run ./cmd/dev check`), y corre las pruebas: instala, sincroniza, desinstala y restaura en un home temporal con el
binario de verdad. Sale con 0 si todo pasa. Las pruebas de `update`, del lanzador de npx y de
`install.sh` / `install.ps1` leen el release de una carpeta (`file://`), sin red; se saltean solo si falta
Node o no se puede armar un `PATH` con Node y sin Go (la del lanzador), o si falta el shell o `curl` del script (la
de `install.sh` / `install.ps1`).

## 2. La parte que cambió, con el CLI

En un home descartable y con `--dry-run`. Sin `--dry-run`, `install` en Windows también limpia variables de entorno
`HEADROOM_*` y una tarea programada de la máquina real aunque el home sea temporal: un `install` real solo si el
usuario lo pide.

```bash
tmp=$(mktemp -d)
go build -o "$tmp/mrydex-ai" ./cmd/mrydex-ai   # en Windows: "$tmp/mrydex-ai.exe"
run() { HOME="$tmp" USERPROFILE="$tmp" MRYDEX_AI_HOME="$tmp/.mrydex-ai" CODEX_HOME= COPILOT_HOME= XDG_CONFIG_HOME= "$tmp/mrydex-ai" "$@"; }

run install --dry-run --no-external --global --agent claude --stack back   # cambiar stack y agente por los tocados
run doctor
```

- Cambio en una skill o plantilla: leer en la salida que el archivo tocado figura entre lo que se copiaría.
- Cambio en un hook de `internal/hooks`: correrlo suelto con el JSON del evento por stdin y mirar salida y código:
  `echo '<json del evento>' | run hook <nombre>; echo "salida=$?"`. La forma del JSON de cada hook está en sus casos
  de `internal/hooks/hooks_test.go`. Un hook que frena responde por stdout y sale con 0; sin salida, dejó pasar.

## 3. Algo que tiene que fallar

```bash
run install --dry-run --stack no-existe; echo "salida=$?"
```

Tiene que avisar del stack inválido y salir distinto de 0. Para un cambio en una validación, probar la entrada que
esa validación rechaza.

## 4. Reporte

Mostrar la salida de cada paso y los códigos de salida. Decir qué no se pudo probar (otro sistema operativo, un
agente que no está instalado, un `install` real).
