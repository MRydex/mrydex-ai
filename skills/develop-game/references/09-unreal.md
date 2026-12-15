# 9. Unreal Engine 5

Leer la versión en `EngineAssociation` del `.uproject`. Al 14/12/2026 la estable es 5.9. No se sube de versión sin pedido:
los assets guardados en una versión nueva no abren en la anterior.

**No es un backend .NET**: el `.sln` lo genera Unreal y los `*.Build.cs` / `*.Target.cs` son configuración del build. No
aplican las reglas de `develop-back`.

## 9.1 Archivos

- Al repo: el `.uproject`, `Config/`, `Content/`, `Source/` y `Plugins/` (sin sus binarios).
- Fuera: `Binaries/`, `Intermediate/`, `Saved/`, `DerivedDataCache/`, `*.sln`, `.vs/`. `Binaries/` se versiona solo si el
  equipo decidió repartir binarios a quien no compila.
- `.uasset` y `.umap` son **binarios**: no se leen ni se editan como texto, y no se fusionan. Git LFS con bloqueo de
  archivos, o Perforce. Un archivo, una persona por vez.
- One File Per Actor reduce los choques en un nivel; viene activo con World Partition.
- Mover o renombrar assets desde el editor, y después arreglar los redirectores.

**Qué puede hacer el agente**: C++, `Config/*.ini`, Python del editor y comandos. Para un Blueprint, material o widget,
entregar los pasos exactos (clase base, nodos, variables) y decir en el reporte que falta hacerlo.

## 9.2 C++ y Blueprint

- C++ para sistemas, cálculos, red y lo que corre muchas veces. Blueprint para contenido, valores y efectos. Clase base
  en C++ con hijo en Blueprint; las rutas a assets, en el Blueprint o en datos, no escritas en C++.
- Exponer lo mínimo: `BlueprintReadOnly` antes que `BlueprintReadWrite`; `BlueprintImplementableEvent` para que el
  Blueprint reaccione.
- Prefijos: `A` actor, `U` objeto, `F` struct, `E` enum, `I` interfaz, `b` booleano. Assets: `BP_`, `WBP_`, `M_`, `MI_`,
  `T_`, `SM_`, `SK_`, `DA_`, `IA_`, o la convención del repo.

```cpp
// ❌ DON'T: el recolector no conoce este puntero; puede quedar colgado
UInventoryComponent* Inventory;

// ✅ DO
UPROPERTY(VisibleAnywhere, BlueprintReadOnly, Category = "Inventory")
TObjectPtr<UInventoryComponent> Inventory;
```

- `TObjectPtr` sin `UPROPERTY` **no** protege del recolector. Para observar sin retener: `TWeakObjectPtr`, y comprobarlo
  antes de usarlo. `IsValid()` sobre actores que pueden haberse destruido.
- Nada de `new` para `UObject`: `NewObject`, `CreateDefaultSubobject` (solo en el constructor), `SpawnActor`.
- El constructor corre también en el editor, para el objeto por defecto: la lógica de juego va en `BeginPlay`.
- Lambdas y timers: capturar un puntero débil; limpiar los timers en `EndPlay`.
- Llamar a `Super::` en cada función sobrescrita del motor.
- **Renombrar una clase, propiedad o función expuesta pierde datos de los assets** sin una entrada en `[CoreRedirects]`
  de `Config/DefaultEngine.ini`.
- Después de cambiar un `.h` (propiedades, layout de clase), compilar con el editor cerrado. Live Coding queda para
  cuerpos de funciones.

## 9.3 Clases del framework

| Dato o regla | Dónde |
| --- | --- |
| Reglas de la partida | `GameMode` (solo existe en el servidor) |
| Estado que ven todos | `GameState` |
| Estado público de un jugador | `PlayerState` |
| Input y UI de un jugador | `PlayerController` |
| Cuerpo en el mundo | `Pawn` / `Character` |
| Vive entre niveles | `GameInstance` o `UGameInstanceSubsystem` |

- Singletons: subsistemas, no actores buscados con `GetAllActorsOfClass`.
- Input: Enhanced Input (`IA_` + mapping context).
- `Tick` apagado por defecto (`PrimaryActorTick.bCanEverTick = false`); timers o eventos en su lugar.
- Red: estado replicado, cambios solo con autoridad (`HasAuthority()`), RPC `Server` con validación (§6.2).
  Probar con 2 clientes y latencia simulada.

## 9.4 Datos, carga y guardado

- `UPrimaryDataAsset` o `DataTable` para contenido. `TSoftObjectPtr` y carga asíncrona para lo pesado: una referencia
  dura carga todo lo que cuelga de ella. Revisarlo con Reference Viewer y Size Map.
- `USaveGame` con campo de versión propio (§2.3). `AsyncSaveGameToSlot` para no frenar el frame. Guardar ids, no punteros.
- Textos visibles: `FText` con `LOCTEXT` / `NSLOCTEXT`, nunca `FString`.

## 9.5 Línea de comandos

```bash
"$UE/Engine/Build/BatchFiles/Build.bat" JuegoEditor Win64 Development -Project="C:/ruta/Juego.uproject" -WaitMutex
"$UE/Engine/Binaries/Win64/UnrealEditor-Cmd.exe" "C:/ruta/Juego.uproject" -ExecCmds="Automation RunTest Juego;Quit" -ReportExportPath="C:/ruta/report" -unattended -nullrhi -nosplash -log
"$UE/Engine/Build/BatchFiles/RunUAT.bat" BuildCookRun -project="C:/ruta/Juego.uproject" -platform=Win64 -clientconfig=Shipping -build -cook -stage -pak -archive -archivedirectory="C:/ruta/build"
```

- El resultado de los tests se lee del JSON de `-ReportExportPath`, no solo del código de salida. Cero tests corridos
  no es un pase.
- Compilar y cocinar tarda: en segundo plano, y leer solo los errores del log.
- El cook detecta referencias rotas que el editor tolera: correrlo antes de dar por listo un cambio de contenido.
- Medir con `stat unit`, `stat game`, `stat gpu` y Unreal Insights, en un build Test o Development, no en el editor.
