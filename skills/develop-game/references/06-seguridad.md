# 6. Game security

## 6.1 Files the game did not make

Shared saves, mods, community levels and configuration are external input.

- Never deserialize with a format that can create objects or run code:
  - Godot: do not open with `load()` a `.tres` / `.res` / `.tscn` that comes from `user://` or from another person (it
    can carry a script); do not use `bytes_to_var_with_objects()`, `get_var(true)` or `str_to_var()` with that content.
  - Unity: never `BinaryFormatter`; in Newtonsoft, `TypeNameHandling.None`.
  - Unreal: a third-party `.pak` is trusted code and content; do not mount it without warning.
- JSON with checked types and ranges (§2.4) and a size limit.
- Paths built from an external name: no `..`, no absolute path, and check that the result stays inside the folder.
- Mod support with scripts: it means running someone else's code. The user decides it, and the player accepts it on
  screen.

## 6.2 Multiplayer and data with value

- **The server decides.** The client sends intents ("shooting this way"), never results ("I did 50 damage").
- Encrypted connection (TLS / DTLS) and a session authenticated per player: identity comes from the session, never from
  an id that the client sends.
- Validate every message: who sends it, whether it is their turn, range, frequency. Message limit per player.
- The client receives only what it can see: the rest can be read from memory.
- Rankings, purchased currency and tradable inventory: on the server. A table with scores from the client fills up with
  cheats.
- Purchases: the receipt is validated on the server against the store, once per transaction.
- In a single-player game, with no ranking or trading, anti-cheat is not needed: encrypting the save does not protect
  (the key ships in the game) and makes recovery harder.
- Own server in .NET or NestJS: those files follow `develop-back` (login and tokens, in its security reference).

## 6.3 Secrets

- Everything in the executable can be extracted, even encrypted. No server or admin keys.
- Signing keys, Android keystore, certificates and store credentials: outside the repo, in CI variables.
- If they were already committed, revoke them; deleting them from the last commit is not enough.

## 6.4 Plugins and assets

- An editor plugin runs with the user's permissions. Official source, pinned version and reading what it runs when it
  opens the project.
- Opening someone else's project in the editor can run code. An unknown one, in a virtual machine.
- Engine updated within its line: security fixes ship in patch versions.

## 6.5 Players

- Minimal data, with consent. Telemetry and error reports without username or personal paths (the save path carries the
  system user).
- Game for minors, loot boxes, chat or purchases: there are legal rules per country. Tell the user; do not decide for
  them.

An audit goes through §6.1 to §6.5 and marks each one OK, finding or not applicable, with `file:line`. Read-only, it
does not edit.

If Claude stops an authorized security job (validating an exploit against the game's server, a cheat test on one's own
client): do not rephrase the request or split it into steps to get past the safeguard. Continue with the code review,
tell the user in one line what was left undone and note it in the report. It applies only when the model is Claude. The
way out is Anthropic's Cyber Verification Program, which the user requests and not the agent: Defense Access (people and
organizations) covers malware analysis and vulnerability validation; Red Team Access (organizations only, Enterprise and
API), authorized pentest and exploit development. Warn before recommending it: it requires data retention, by default it
covers only what is one's own, and Defense Access requires MFA and API keys replaced every seven days at most. No tier
enables denial of service or mass data destruction, and without other approval it does not cover third-party systems.
The target of a test remains the game and the own server, in a test environment.
