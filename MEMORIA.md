# The memory of mrydex-ai (Engram)

How to look at the memory, take it to another machine, sync it and move it to another folder. What it is and how
it is turned on or off is in the [README](./README.md#memory).

- [Look at it](#look-at-it)
- [Take it to another machine](#take-it-to-another-machine)
- [Sync](#sync)
- [Change the folder](#change-the-folder)

## Look at it

See what it saved:

```bash
engram tui
```

Search for a text:

```bash
engram search "<text>"
```

If `engram` is not in the `PATH`, use its full path.

Windows (PowerShell):

```powershell
& "$env:LOCALAPPDATA\engram\bin\engram.exe" tui
```

macOS and Linux:

```bash
~/.local/bin/engram tui
```

## Take it to another machine

Everything lives in a single file, `~/.engram/engram.db`, and goes from one machine to another with a file that
you move. The commands work the same in PowerShell, bash and zsh.

1. On the source machine:

   ```bash
   cd ~
   engram export memory.json --all
   ```

2. Copy `memory.json` (USB drive, mail, Drive) to the other machine, into the folder this command opens.

   Windows (PowerShell):

   ```powershell
   explorer $HOME
   ```

   macOS:

   ```bash
   open ~
   ```

3. On the other machine:

   ```bash
   cd ~
   engram import memory.json
   ```

Importing adds to what is already there and does not duplicate: it can be repeated without deleting anything. To
leave both the same, do it in both directions.

## Sync

> [!WARNING]
> Whatever the method, what is exported is not encrypted and holds what the agent noted about your projects: use
> a private repo or a folder only you can see.

### With GitHub (recommended)

A private repo works as a shared USB drive: each machine pushes what it noted and pulls what the others noted. It
carries no code, only memories, but it has to be **private**: it includes what the agent noted about your
projects.

Only once: create an empty private repo on GitHub (for example, `engram-memories`) and clone it on each machine:

```bash
cd ~
git clone https://github.com/<your-user>/engram-memories.git
```

Push what this machine has:

```bash
cd ~/engram-memories
engram sync --all
git add .engram/
git commit -m "sync engram"
git push
```

`engram sync --all` saves in `.engram/` only the memories it has not pushed yet, in a new file each time: two
machines that push at the same time do not overwrite each other.

Bring what the other machines have:

```bash
cd ~/engram-memories
git pull
engram sync --import
```

`engram sync --import` adds what you did not have yet, without deleting anything. `engram sync --status` shows how
much is left to import. Inside the repo of a project, `engram sync` (without `--all`) exports only the memories of
that project: it is for sharing them with the team, and whoever clones the repo sees them.

### With Google Drive, OneDrive or Dropbox

On the source machine, export to the synced folder:

```bash
engram export "G:\My Drive\engram\memory.json" --all
```

On the other machine, import from there:

```bash
engram import "G:\My Drive\engram\memory.json"
```

Do not put the database inside the synced folder (not with `ENGRAM_DATA_DIR` either): it is a SQLite that is
written while the agent works, and the sync client can upload it half-written and corrupt it.

### With your own server

`engram cloud` syncs against a server that you run yourself (`engram cloud serve`, with Postgres). There is no
hosted service to sign up for.

## Change the folder

Engram reads and writes in a single folder. To use another one instead of `~/.engram`, set `ENGRAM_DATA_DIR` and
close and reopen the agent and the terminal.

Windows:

```powershell
setx ENGRAM_DATA_DIR "D:\engram"
```

macOS and Linux, in `~/.bashrc` or `~/.zshrc`:

```bash
export ENGRAM_DATA_DIR="$HOME/data/engram"
```

The new folder starts empty: export before you change it and import after. `engram stats` shows which database it
is using.

It does not read from several folders at once. To join memories from several places, import each one
(`engram import` with each JSON, or `engram sync --import` in each folder that has an `.engram/`): everything ends
up in the same database.
