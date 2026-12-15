# 8. Unity 6

Leer la versión en `ProjectSettings/ProjectVersion.txt` y los paquetes en `Packages/manifest.json`. Al 14/12/2026 la LTS
vigente es 6.7 (9/12/2026). Proyecto nuevo: LTS. No se sube de versión sin pedido.

**No es un backend .NET**: los `.sln` y `.csproj` los genera Unity. No se editan, no van al repo y no aplican las reglas de
`develop-back`. `dotnet build` no reemplaza la compilación del editor.

## 8.1 Archivos

- Al repo: `Assets/`, `Packages/` (con `packages-lock.json`) y `ProjectSettings/`.
- Fuera: `Library/`, `Temp/`, `Logs/`, `UserSettings/`, `Obj/`, builds, `*.sln`, `*.csproj`.
- **Cada archivo de `Assets/` va con su `.meta`**, en el mismo commit. El `.meta` tiene el GUID: borrarlo o regenerarlo
  rompe las referencias. Mover un asset es mover los dos, mejor desde el editor. Nunca inventar un GUID.
- Asset Serialization en Force Text. Para conflictos de escenas y prefabs, `UnityYAMLMerge`.
- Escenas y prefabs (`.unity`, `.prefab`): cambio chico de un valor, como texto; algo estructural, desde el editor o con
  un script de editor.

## 8.2 C#

- `[SerializeField] private` en lugar de campos públicos. Renombrar un campo serializado pide
  `[FormerlySerializedAs("viejo")]`: sin eso se pierde el valor en cada escena y prefab.
- **`?.`, `??` e `is null` no sirven con `UnityEngine.Object`**: un objeto destruido no es `null` para C#. Usar
  `if (objeto != null)` o `if (objeto)`.
- `GetComponent` en `Awake` y guardado; `TryGetComponent` si puede faltar. Nada de `Find` en `Update`.
- `FindObjectOfType` está obsoleto: `FindAnyObjectByType` (más rápido) o `FindFirstObjectByType`. Mejor, una referencia
  asignada.
- Suscribir en `OnEnable`, desuscribir en `OnDisable`.
- Asíncrono: `Awaitable` con `destroyCancellationToken`, guardado en una variable antes de que se destruya el objeto.
  `async void` solo en eventos. La API de Unity se usa en el hilo principal.

```csharp
private async Awaitable FadeAsync(CanvasGroup group, float seconds, CancellationToken token)
{
    for (float t = 0f; t < seconds; t += Time.deltaTime)
    {
        group.alpha = 1f - t / seconds;
        await Awaitable.NextFrameAsync(token);
    }
    group.alpha = 0f;
}
```

- **Estado estático**: desde 6.6, los proyectos nuevos entran en Play sin recargar el dominio y los `static` conservan el
  valor de la corrida anterior. Reiniciarlos con `[AutoStaticsCleanup]` (6.6+, clase `partial`) o con
  `[RuntimeInitializeOnLoadMethod(RuntimeInitializeLoadType.SubsystemRegistration)]`. Mejor, no tener `static` mutable.
- Assembly definitions (`.asmdef`) por módulo grande y para los tests. No una por carpeta.

## 8.3 Datos y guardado

- `ScriptableObject` para definiciones, de solo lectura en ejecución: en el editor, un cambio queda escrito en el asset.
- Guardado en `Application.persistentDataPath`. `PlayerPrefs` solo para opciones.
- `JsonUtility` no guarda diccionarios ni propiedades. Para eso, `com.unity.nuget.newtonsoft-json` con
  `TypeNameHandling.None`. Nunca `BinaryFormatter`.
- Contenido pesado u opcional: Addressables, liberando cada handle. No la carpeta `Resources` para todo.

## 8.4 Render, input y física

- Proyecto nuevo: URP. El Built-in Render Pipeline está deprecado desde 6.5, con soporte durante 6.7 LTS. Migrar uno
  existente se pregunta: cambia materiales y shaders.
- Input System en proyectos nuevos. Si el repo usa el Input Manager viejo, se sigue con ese.
- `FixedUpdate` para fuerzas y `Rigidbody.linearVelocity`; leer el input en `Update`. No mover un `Rigidbody` por
  `transform`. Interpolación activada en lo que sigue la cámara.
- Sin reservas por frame: `NonAlloc`, listas reutilizadas, `UnityEngine.Pool.ObjectPool<T>` (§4.2).
- UI: un `Canvas` aparte para lo que cambia seguido. `Raycast Target` apagado en lo decorativo.

## 8.5 Línea de comandos

```bash
"$UNITY" -batchmode -projectPath juego -runTests -testPlatform EditMode -testResults results.xml -logFile -
"$UNITY" -batchmode -quit -projectPath juego -buildTarget StandaloneWindows64 -executeMethod BuildScripts.BuildWindows64 -logFile -
```

- **Nunca `-quit` con `-runTests`**: cierra el editor antes de que terminen los tests.
- No abre un proyecto que ya está abierto en otro editor: pedir que lo cierren, no matar el proceso.
- Lógica pura en tests EditMode (rápidos); escenas y tiempo, en PlayMode.
- El método de build, en una carpeta `Editor`, lanza una excepción si `BuildReport` no dio éxito: así sale con error.
- Compilar con IL2CPP antes de publicar: elimina código que solo se usa por reflexión (`link.xml` o `[Preserve]`).
