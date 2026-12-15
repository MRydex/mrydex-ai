# 2. Guardado de partida

Perder una partida es el peor error de un juego. Todo cambio acá es de riesgo alto (§10.3).

## 2.1 Diseñarlo desde el principio

- Decidir el guardado cuando aparece el primer estado que persiste. Agregarlo al final obliga a tocar cada sistema.
- Se guarda **estado**, no escenas ni objetos del motor: un diccionario / DTO con ids, números y texto.
- Se guardan ids y cantidades, nunca lo que sale de las definiciones (costo, nombre, producción): se recalcula al
  cargar, y así un rebalanceo llega a las partidas viejas.
- Cada sistema expone `to_dict()` y `from_dict()`; un solo módulo escribe el archivo.
- Carpeta: la de datos de usuario del motor, nunca la del juego instalado.

## 2.2 Escribir sin romper

1. Serializar todo en memoria.
2. Escribir a `<archivo>.tmp`, **comprobar el error de escritura** y cerrar.
3. Reemplazar el archivo real con un rename.

- Si falla un paso, el archivo anterior queda intacto y el jugador se entera.
- Autoguardado con intervalo, más en los momentos clave: compra grande, cambio de nivel, al cerrar la ventana y al pasar
  a segundo plano (en móvil puede ser el último aviso).
- Nunca con la partida a medio cargar ni en el menú principal.
- JSON no tiene `INF` ni `NaN` (Godot escribe `1e99999` y `null`): poner un tope a los números antes (§3.2). Los enteros de 64 bits pueden volver como
  flotantes y perder precisión arriba de 2^53: van como texto.

## 2.3 Versión y migración

- Campo `version` desde el primer guardado. Sube cuando cambia el significado de un campo; junto a la constante, un
  comentario dice qué cambió en cada número.
- Al abrir una versión anterior: **copia primero** (`slot_1.json.v3.bak`), después migrar paso a paso
  (1 a 2, 2 a 3), después guardar.
- Una versión más nueva que el juego no se abre ni se pisa: se avisa.
- Un rebalanceo no le quita nada al jugador: se convierte a un valor equivalente y se le explica en pantalla.
- Un id eliminado se descarta al cargar sin cortar la carga.

## 2.4 Cargar con desconfianza

El archivo puede estar cortado, editado a mano o venir de otra persona (§6.1).

- Comprobar el tipo de cada campo antes de usarlo, con un valor por defecto si falta, y acotar el rango
  (nivel entre 0 y el máximo de la definición actual).
- JSON ilegible: copiarlo a `.corrupt`, avisar y ofrecer la copia. Nunca crear una partida nueva encima.
- Cargar en una estructura nueva y reemplazar la actual al final: un error en el medio no deja media partida.

## 2.5 Ranuras y nube

- La pantalla de inicio elige la ranura. Borrar pide confirmación.
- Nube de la tienda (Steam Cloud u otra): ante conflicto, elige el jugador, con fecha y progreso de cada copia.
- Opciones (volumen, idioma, controles) en un archivo aparte: borrar la partida no las borra.
