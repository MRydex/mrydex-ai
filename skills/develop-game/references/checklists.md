# Checklists

Only the points the change touches. Each point cites its section.

## Every change

- [ ] Follows the repo's pattern and the installed engine version (§10.1).
- [ ] New identifiers and comments in English; in the game's language, only the visible texts (`SKILL.md`, Scope).
- [ ] Imports and builds with no new errors; the output was read, not only the exit code (§5.3).
- [ ] The view does not write the game state; the rules do not know nodes (§1.1).
- [ ] New content as data, with a stable id and validated references (§1.2).
- [ ] Nothing depends on FPS; what is per frame cannot go per event (§1.4, §4.2).
- [ ] Visible texts go through the translation system (§4.5).
- [ ] No abstractions, plugins or systems the request does not need (§10.2).
- [ ] Test for new logic or a fixed bug (§5.1).

## Saving (high risk)

- [ ] `.tmp` and rename, with the write error checked (§2.2).
- [ ] Version bumped and migration from each published version, with a prior copy (§2.3).
- [ ] Truncated file, field with another type and nonexistent id do not break the load or overwrite the save (§2.4).
- [ ] The test uses its own slot (§5.2).

## Economy

- [ ] A single function per formula; the UI does not repeat it (§3.1).
- [ ] Exact amount, bulk purchase, cap before `INF` (§3.1, §3.2).
- [ ] Clock set back and set forward (§3.3).
- [ ] Curve simulated before and after (§3.4).

## Scene and UI

- [ ] New game and return to the menu carry over no state or pending calls (§5.2).
- [ ] Keyboard and gamepad, minimum resolution, 21:9 and long text (§4.3).
- [ ] Nothing depends on color alone; flashes and shake can be turned off (§4.4).
- [ ] Visual quality request: the eight techniques reviewed, each measured on the minimum-spec machine and with an
      option that turns it off (§4.7).

## Security

- [ ] No external file is loaded with a format that runs code (§6.1).
- [ ] On the network, the server validates and decides (§6.2).
- [ ] No keys in the executable or in the repo (§6.3).

## Engine

- [ ] Godot: `.uid` and `.import` in the commit; `is_inside_tree()` after a wait; `.remap` when listing (§7.1, §7.3, §7.5).
- [ ] Unity: each asset with its `.meta`; no `?.` on `UnityEngine.Object`; `static` reset; `FormerlySerializedAs`
  when renaming (§8.1, §8.2).
- [ ] Unreal: `UPROPERTY` with `TObjectPtr`; `CoreRedirects` when renaming; `Tick` turned off; Blueprint steps delivered
  (§9.1, §9.2, §9.3).

## Delivery

- [ ] The build comes from a clean clone, with no paths from one machine (§5.4).
- [ ] Tested without the engine installed and when updating from the published version (§5.5).
- [ ] License of each third-party asset noted (§1.7).
