# 2. Saved game

Losing a saved game is the worst error in a game. Every change here is high risk (§10.3).

## 2.1 Design it from the start

- Decide the save when the first state that persists appears. Adding it at the end forces touching every system.
- **State** is saved, not scenes or engine objects: a dictionary / DTO with ids, numbers and text.
- Ids and quantities are saved, never what comes out of the definitions (cost, name, production): it is recalculated on
  load, so a rebalance reaches old saved games.
- Each system exposes `to_dict()` and `from_dict()`; a single module writes the file.
- Folder: the engine's user data folder, never the installed game's.

## 2.2 Write without breaking

1. Serialize everything in memory.
2. Write to `<file>.tmp`, **check the write error** and close.
3. Replace the real file with a rename.

- If a step fails, the previous file stays intact and the player is told.
- Autosave on an interval, plus at key moments: big purchase, level change, when closing the window and when going to
  the background (on mobile it may be the last notice).
- Never with the game half loaded or in the main menu.
- JSON has no `INF` or `NaN` (Godot writes `1e99999` and `null`): cap the numbers first (§3.2). 64-bit integers can come
  back as floats and lose precision above 2^53: they go as text.

## 2.3 Version and migration

- A `version` field from the first save. It goes up when the meaning of a field changes; next to the constant, a
  comment says what changed in each number.
- When opening an older version: **copy first** (`slot_1.json.v3.bak`), then migrate step by step
  (1 to 2, 2 to 3), then save.
- A version newer than the game is neither opened nor overwritten: the player is warned.
- A rebalance takes nothing from the player: it is converted to an equivalent value and explained on screen.
- A removed id is discarded on load without stopping the load.

## 2.4 Load with distrust

The file may be cut off, hand-edited or come from another person (§6.1).

- Check the type of each field before using it, with a default value if missing, and bound the range
  (level between 0 and the maximum of the current definition).
- Unreadable JSON: copy it to `.corrupt`, warn and offer the copy. Never create a new game on top of it.
- Load into a new structure and replace the current one at the end: an error in the middle does not leave half a game.

## 2.5 Slots and cloud

- The start screen picks the slot. Deleting asks for confirmation.
- Store cloud (Steam Cloud or another): on conflict, the player chooses, with the date and progress of each copy.
- Options (volume, language, controls) in a separate file: deleting the game does not delete them.
