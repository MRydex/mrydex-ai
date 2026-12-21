# La memoria de mrydex-ai (Engram)

Cómo consultar la memoria, llevarla a otra máquina, sincronizarla y cambiarla de carpeta. Qué es y cómo se activa o
desactiva está en el [README](./README.md#memoria).

- [Consultar](#consultar)
- [Llevar a otra máquina](#llevar-a-otra-máquina)
- [Sincronizar](#sincronizar)
- [Cambiar la carpeta](#cambiar-la-carpeta)

## Consultar

Ver lo que guardó:

```bash
engram tui
```

Buscar un texto:

```bash
engram search "<texto>"
```

Si `engram` no está en el `PATH`, usá su ruta completa.

Windows (PowerShell):

```powershell
& "$env:LOCALAPPDATA\engram\bin\engram.exe" tui
```

macOS y Linux:

```bash
~/.local/bin/engram tui
```

## Llevar a otra máquina

Todo vive en un solo archivo, `~/.engram/engram.db`, y pasa de una máquina a otra con un archivo que movés vos.
Los comandos andan igual en PowerShell, bash y zsh.

1. En la máquina de origen:

   ```bash
   cd ~
   engram export memoria.json --all
   ```

2. Copiá `memoria.json` (pendrive, mail, Drive) a la otra máquina, en la carpeta que abre este comando.

   Windows (PowerShell):

   ```powershell
   explorer $HOME
   ```

   macOS:

   ```bash
   open ~
   ```

3. En la otra máquina:

   ```bash
   cd ~
   engram import memoria.json
   ```

Importar suma a lo que ya hay y no duplica: se puede repetir sin borrar nada. Para dejar las dos iguales, hacelo
en los dos sentidos.

## Sincronizar

> [!WARNING]
> Sea cual sea el método, lo exportado va sin cifrar y tiene lo que el agente anotó de tus proyectos: usá un repo
> privado o una carpeta que solo veas vos.

### Con GitHub (recomendado)

Un repo privado hace de pendrive compartido: cada máquina sube lo que anotó y baja lo que anotaron las otras. No
lleva código, solo memorias, pero tiene que ser **privado**: incluye lo que el agente anotó de tus proyectos.

Una sola vez: creá en GitHub un repo privado vacío (por ejemplo, `engram-memorias`) y clonalo en cada máquina:

```bash
cd ~
git clone https://github.com/<tu-usuario>/engram-memorias.git
```

Subir lo de esta máquina:

```bash
cd ~/engram-memorias
engram sync --all
git add .engram/
git commit -m "sync engram"
git push
```

`engram sync --all` guarda en `.engram/` solo las memorias que todavía no subió, en un archivo nuevo cada vez: dos
máquinas que suben a la vez no se pisan.

Traer lo de las otras máquinas:

```bash
cd ~/engram-memorias
git pull
engram sync --import
```

`engram sync --import` suma lo que todavía no tenías, sin borrar nada. `engram sync --status` muestra cuánto falta
importar. Dentro del repo de un proyecto, `engram sync` (sin `--all`) exporta solo las memorias de ese proyecto:
sirve para compartirlas con el equipo, y quien clone el repo las ve.

### Con Google Drive, OneDrive o Dropbox

En la máquina de origen, exportá a la carpeta sincronizada:

```bash
engram export "G:\Mi unidad\engram\memoria.json" --all
```

En la otra máquina, importá desde ahí:

```bash
engram import "G:\Mi unidad\engram\memoria.json"
```

No pongas la base dentro de la carpeta sincronizada (tampoco con `ENGRAM_DATA_DIR`): es un SQLite que se escribe
mientras el agente trabaja, y el cliente de sincronización puede subirlo a medias y corromperlo.

### Con servidor propio

`engram cloud` sincroniza contra un servidor que levantás vos (`engram cloud serve`, con Postgres). No hay servicio
alojado al que registrarse.

## Cambiar la carpeta

Engram lee y escribe en una sola carpeta. Para usar otra en vez de `~/.engram`, definí `ENGRAM_DATA_DIR` y cerrá
y volvé a abrir el agente y la terminal.

Windows:

```powershell
setx ENGRAM_DATA_DIR "D:\engram"
```

macOS y Linux, en `~/.bashrc` o `~/.zshrc`:

```bash
export ENGRAM_DATA_DIR="$HOME/datos/engram"
```

La carpeta nueva arranca vacía: exportá antes de cambiarla e importá después. `engram stats` muestra qué base está
usando.

No lee de varias carpetas a la vez. Para juntar memorias de varios lados, importá cada una (`engram import` con
cada JSON, o `engram sync --import` en cada carpeta que tenga un `.engram/`): todo queda en la misma base.
