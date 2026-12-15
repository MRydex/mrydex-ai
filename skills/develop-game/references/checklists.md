# Checklists

Solo los puntos que el cambio toca. Cada punto cita su sección.

## Todo cambio

- [ ] Sigue el patrón del repo y la versión del motor instalada (§10.1).
- [ ] Importa y compila sin errores nuevos; la salida se leyó, no solo el código de salida (§5.3).
- [ ] La vista no escribe el estado de la partida; las reglas no conocen nodos (§1.1).
- [ ] Contenido nuevo como dato, con id estable y referencias validadas (§1.2).
- [ ] Nada depende de los FPS; lo que es por frame no puede ir por evento (§1.4, §4.2).
- [ ] Textos visibles por el sistema de traducción (§4.5).
- [ ] Sin abstracciones, plugins ni sistemas que el pedido no necesita (§10.2).
- [ ] Test para lógica nueva o bug arreglado (§5.1).

## Guardado (riesgo alto)

- [ ] `.tmp` y rename, con el error de escritura comprobado (§2.2).
- [ ] Versión subida y migración desde cada versión publicada, con copia previa (§2.3).
- [ ] Archivo cortado, campo con otro tipo e id inexistente no rompen la carga ni pisan la partida (§2.4).
- [ ] El test usa su propia ranura (§5.2).

## Economía

- [ ] Una sola función por fórmula; la UI no la repite (§3.1).
- [ ] Monto justo, compra en lote, tope antes de `INF` (§3.1, §3.2).
- [ ] Reloj atrasado y adelantado (§3.3).
- [ ] Curva simulada antes y después (§3.4).

## Escena y UI

- [ ] Partida nueva y vuelta al menú no arrastran estado ni llamadas pendientes (§5.2).
- [ ] Teclado y mando, resolución mínima, 21:9 y texto largo (§4.3).
- [ ] Nada depende solo del color; destellos y temblor se apagan (§4.4).

## Seguridad

- [ ] Ningún archivo externo se carga con un formato que ejecuta código (§6.1).
- [ ] En red, el servidor valida y decide (§6.2).
- [ ] Sin claves en el ejecutable ni en el repo (§6.3).

## Motor

- [ ] Godot: `.uid` e `.import` en el commit; `is_inside_tree()` después de una espera; `.remap` al listar (§7.1, §7.3, §7.5).
- [ ] Unity: cada asset con su `.meta`; sin `?.` sobre `UnityEngine.Object`; `static` reiniciado; `FormerlySerializedAs`
  al renombrar (§8.1, §8.2).
- [ ] Unreal: `UPROPERTY` con `TObjectPtr`; `CoreRedirects` al renombrar; `Tick` apagado; pasos de Blueprint entregados
  (§9.1, §9.2, §9.3).

## Entrega

- [ ] El build sale de un clon limpio, sin rutas de una máquina (§5.4).
- [ ] Probado sin el motor instalado y actualizando desde la versión publicada (§5.5).
- [ ] Licencia de cada asset de terceros anotada (§1.7).
