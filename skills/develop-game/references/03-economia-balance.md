# 3. Economía y balance

Leer solo si el juego tiene monedas, mejoras, progreso o ganancias con el tiempo.

## 3.1 Fórmulas

| Qué | Fórmula | Nota |
| --- | --- | --- |
| Costo de la unidad `n` | `base * r^n` | `r` entre 1,07 y 1,15 es lo habitual en incrementales |
| Comprar `k` de una vez | `base * r^n * (r^k - 1) / (r - 1)` | Con `r = 1`: `base * k`. Sin bucles |
| Máximo comprable | `floor(log(oro * (r - 1) / (base * r^n) + 1) / log(r))` | Con `r = 1`: `floor(oro / base)`. Comprobar el costo después: el redondeo puede pasarse por 1 |
| Moneda de prestigio | `floor(raiz(progreso / umbral) + 1e-9)` | Raíz cuadrada o cúbica: frena el crecimiento. El `1e-9` evita perder una unidad justo en el umbral |

- Cada fórmula en **una** función del sistema. La UI muestra el resultado de esa función; no la reescribe.
- Orden de los multiplicadores escrito y fijo: `(base + planos) * porcentajes * prestigio * ambiente`.
- Sumar los porcentajes del mismo tipo y multiplicar entre tipos. Multiplicar todo con todo explota sin aviso.
- Un bonus temporal no se guarda como si fuera permanente.

## 3.2 Números grandes

- `double` llega a 1,8e308 con 15 a 17 dígitos. Alcanza para casi todo con un tope explícito antes de `INF`.
- Una librería de números grandes solo si el diseño supera ese tope.
- Plata de otro jugador, de un servidor o dinero real: enteros, nunca flotantes.
- Formato en un solo lugar: `999,5K` no debe verse como `1000K`; sufijos y después notación científica.

## 3.3 Ganancias sin jugar

- `tiempo = limitar(ahora - guardado, 0, tope)`. El mínimo 0 cubre un reloj atrasado; el tope (8 h, por ejemplo), uno
  adelantado.
- Sin fecha guardada no hay ganancia. Debajo de un mínimo (60 s) no se muestra el mensaje.
- Calcular con la fórmula cerrada, no simulando cada tick.
- El reloj local se puede cambiar: si la ganancia tiene valor entre jugadores, la hora la pone el servidor (§6.2).

## 3.4 Balancear con datos

- Un script chico simula la curva sin abrir el juego: minutos hasta cada hito, con un jugador activo y uno pasivo. Se
  corre antes y después de tocar un número, y los dos resultados van en el reporte.
- Cambiar un grupo de números por vez.
- Un rebalanceo con partidas existentes pide migración (§2.3).
- El agente propone números; si se siente bien lo decide quien juega. Decirlo en el reporte.
