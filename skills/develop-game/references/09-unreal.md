# 9. Unreal Engine 5

Read the version in `EngineAssociation` of the `.uproject`. As of 14/12/2026 the stable one is 5.9. Do not upgrade the
version without a request: assets saved in a newer version do not open in the older one.

**It is not a .NET backend**: Unreal generates the `.sln` and the `*.Build.cs` / `*.Target.cs` are build configuration.
The rules of `develop-back` do not apply.

## 9.1 Files

- In the repo: the `.uproject`, `Config/`, `Content/`, `Source/` and `Plugins/` (without their binaries).
- Out: `Binaries/`, `Intermediate/`, `Saved/`, `DerivedDataCache/`, `*.sln`, `.vs/`. `Binaries/` is versioned only if the
  team decided to hand out binaries to whoever does not compile.
- `.uasset` and `.umap` are **binaries**: they are not read or edited as text, and they do not merge. Git LFS with file
  locking, or Perforce. One file, one person at a time.
- One File Per Actor reduces clashes in a level; it is on by default with World Partition.
- Move or rename assets from the editor, and then fix the redirectors.

**What the agent can do**: C++, `Config/*.ini`, editor Python and commands. For a Blueprint, material or widget,
deliver the exact steps (base class, nodes, variables) and say in the report that it still has to be done.

## 9.2 C++ and Blueprint

- C++ for systems, calculations, networking and what runs many times. Blueprint for content, values and effects. Base
  class in C++ with a Blueprint child; asset paths go in the Blueprint or in data, not written in C++.
- Expose the minimum: `BlueprintReadOnly` before `BlueprintReadWrite`; `BlueprintImplementableEvent` so the
  Blueprint can react.
- Prefixes: `A` actor, `U` object, `F` struct, `E` enum, `I` interface, `b` boolean. Assets: `BP_`, `WBP_`, `M_`, `MI_`,
  `T_`, `SM_`, `SK_`, `DA_`, `IA_`, or the repo's convention.

```cpp
// ❌ DON'T: the collector does not know this pointer; it can be left dangling
UInventoryComponent* Inventory;

// ✅ DO
UPROPERTY(VisibleAnywhere, BlueprintReadOnly, Category = "Inventory")
TObjectPtr<UInventoryComponent> Inventory;
```

- `TObjectPtr` without `UPROPERTY` does **not** protect from the collector. To observe without retaining:
  `TWeakObjectPtr`, and check it before using it. `IsValid()` on actors that may have been destroyed.
- No `new` for `UObject`: `NewObject`, `CreateDefaultSubobject` (only in the constructor), `SpawnActor`.
- The constructor also runs in the editor, for the default object: game logic goes in `BeginPlay`.
- Lambdas and timers: capture a weak pointer; clear the timers in `EndPlay`.
- Call `Super::` in every overridden engine function.
- **Renaming an exposed class, property or function loses asset data** without an entry in `[CoreRedirects]`
  of `Config/DefaultEngine.ini`.
- After changing a `.h` (properties, class layout), compile with the editor closed. Live Coding is left for
  function bodies.

## 9.3 Framework classes

| Data or rule | Where |
| --- | --- |
| Match rules | `GameMode` (exists only on the server) |
| State everyone sees | `GameState` |
| A player's public state | `PlayerState` |
| A player's input and UI | `PlayerController` |
| Body in the world | `Pawn` / `Character` |
| Lives across levels | `GameInstance` or `UGameInstanceSubsystem` |

- Singletons: subsystems, not actors looked up with `GetAllActorsOfClass`.
- Input: Enhanced Input (`IA_` + mapping context).
- `Tick` off by default (`PrimaryActorTick.bCanEverTick = false`); timers or events instead.
- Networking: replicated state, changes only with authority (`HasAuthority()`), `Server` RPC with validation (§6.2).
  Test with 2 clients and simulated latency.

## 9.4 Data, loading and saving

- `UPrimaryDataAsset` or `DataTable` for content. `TSoftObjectPtr` and async loading for heavy things: a hard
  reference loads everything that hangs from it. Check it with Reference Viewer and Size Map.
- `USaveGame` with its own version field (§2.3). `AsyncSaveGameToSlot` so the frame does not stall. Save ids, not pointers.
- Visible texts: `FText` with `LOCTEXT` / `NSLOCTEXT`, never `FString`.

## 9.5 Command line

```bash
"$UE/Engine/Build/BatchFiles/Build.bat" GameEditor Win64 Development -Project="C:/path/Game.uproject" -WaitMutex
"$UE/Engine/Binaries/Win64/UnrealEditor-Cmd.exe" "C:/path/Game.uproject" -ExecCmds="Automation RunTest Game;Quit" -ReportExportPath="C:/path/report" -unattended -nullrhi -nosplash -log
"$UE/Engine/Build/BatchFiles/RunUAT.bat" BuildCookRun -project="C:/path/Game.uproject" -platform=Win64 -clientconfig=Shipping -build -cook -stage -pak -archive -archivedirectory="C:/path/build"
```

- Read the test result from the `-ReportExportPath` JSON, not only from the exit code. Zero tests run is not a
  pass.
- Compiling and cooking take time: in the background, and read only the errors from the log.
- The cook detects broken references that the editor tolerates: run it before calling a content change done.
- Measure with `stat unit`, `stat game`, `stat gpu` and Unreal Insights, in a Test or Development build, not in the editor.
