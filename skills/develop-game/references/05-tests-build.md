# 5. Tests, build and delivery

## 5.1 What is tested

| What | How |
| --- | --- |
| Rules: economy, damage, inventory, conditions | Automated test of the simulation, without a scene (§1.1) |
| Save | Round trip, old version, truncated file, field with another type (§2) |
| Data | Load all the content and validate ids, references and icons (§1.2) |
| Startup | Smoke test: opens the main scene, performs one action and exits with code 0 |
| Feel, difficulty, art | A person playing. The agent leaves the concrete steps and what to look at |

- The runner is the one the repo already has. With no runner, the engine's own smoke test is enough to start; adding a
  framework is asked about.
- New test for new logic with a branch, a formula or a saved format, and for every bug fix. Not for a visual change.
- The test exits with a code other than 0 if it fails. Check it by breaking an assertion once.

## 5.2 Cases that always fail

- New game after another: no state from the previous one is left (§1.6).
- Going back to the menu or reloading the scene with a deferred call, a timer or a tween pending: the object is no
  longer in the scene. Check that it is still alive before using it.
- Purchase with the exact amount, with one less and in bulk (§3.1).
- Clock set back and set forward (§3.3).
- Language: the test sets its own, it does not depend on the system. Untranslated keys.
- **Tests never touch the real save**: their own slot or folder, chosen by argument.
- Unassigned node, prefab or reference in a scene: loading each scene in a test detects it.

## 5.3 Agent verification

1. Import and compile from the command line. Read the output: several engines print errors and exit with code 0.
2. Run the tests headless.
3. Open the game if the change is visible, and save a screenshot. With no screen access, concrete steps for the person
   and "not tested on screen" in the report.
4. Count only the new errors compared with the previous state.

**Scenes, prefabs and assets**: they are editor files. With the editor open, an outside change can be lost or overwrite
what the person has not saved: warn first. `.uasset` and `.umap` are binaries: they are not edited as text; the steps
are passed to the person or the editor scripting is used.

## 5.4 Build

- A versioned script does the full build from a clean clone. No machine paths: the engine path goes in an environment
  variable, with a clear message if it is missing.
- Engine version fixed for the whole team and written in the repo. Upgrading it is a separate task, with a backup and a
  prior commit.
- The necessary export configuration goes in the repo; the signing keys do not (§6.3).
- The script fails if the executable does not exist or is old, not only if the command returned an error.
- Tests and debug tools do not go in the final build.
- Version visible in the game and in the file name. Keep the debug symbols of each published version.

## 5.5 Before publishing

Install on a clean machine, without the engine: open, play, save, close, open and continue. Then update from the
previous published version with a real save. Publishing to a store is the person's job, never the agent's.
