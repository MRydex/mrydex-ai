# 4. Rendimiento, UI, audio e idiomas

## 4.1 Presupuesto y medición

- Fijar objetivo y equipo mínimo: 60 FPS son 16,6 ms por frame; 30 FPS, 33,3 ms. Sin objetivo no hay "lento".
- **Medir antes de optimizar**, con el profiler del motor, en un build de release y en el equipo mínimo. El editor
  miente para los dos lados.
- Primero saber si el límite es CPU o GPU: si bajar la resolución mejora los FPS, es GPU.
- Mirar el peor frame, no el promedio: un tirón de 80 ms se nota y en el promedio desaparece.

## 4.2 Por frame, lo mínimo

- Nada por frame que pueda ir por evento, por timer o por tick (§1.4). Apagar la actualización de lo que no la usa.
- Física y fuerzas en el paso fijo; input y cámara en el frame.
- Buscar nodos, componentes o actores una vez, al iniciar. Nunca dentro del frame.
- Sin reservar memoria por frame en C#: textos concatenados, LINQ y listas nuevas terminan en pausas del recolector.
- Etiquetas con números que cambian siempre: refresco cada 0,1 s y solo si el texto cambió.
- Pool para lo que nace y muere muchas veces por segundo (balas, partículas, números de daño). Al devolverlo, resetear
  **todo** su estado. Para lo demás, crear y destruir es más simple.
- Muchos objetos iguales: instancing (`MultiMesh`, GPU instancing, Instanced Static Mesh), no miles de nodos.
- Carga de escenas grandes: asíncrona, con pantalla de carga. Precalentar shaders y partículas antes de jugar.

## 4.3 UI

- Anclas y contenedores, no posiciones en píxeles. Probar 16:9, 16:10, 21:9 y la resolución mínima; en móvil, también
  el área segura.
- Textos que crecen: alemán, números grandes y nombres de jugador al límite de largo.
- Todo se maneja con teclado y mando: foco inicial, orden de foco y botón de volver en cada panel.
- Pixel art: filtro nearest, escala entera y una sola resolución base.
- La UI del juego no es web: las reglas de HTML, SCSS y Angular no aplican.

## 4.4 Accesibilidad y opciones

- Controles reasignables, volumen por canal (general, música, efectos, voces), tamaño de texto, subtítulos.
- Nada que dependa solo del color. Opción para apagar temblor de cámara y destellos (riesgo de epilepsia).
- Límite de FPS, pantalla completa / ventana y FPS reducidos en segundo plano.
- Cada opción se aplica al momento. Un slider guarda al soltar, no en cada paso.

## 4.5 Idiomas

- Ningún texto visible escrito en el código desde el primer día, aunque haya un solo idioma: pasa por la función de
  traducción del motor. Sacarlos al final es caro.
- Frases enteras con variables (`"Pescaste %d peces"`), nunca pedazos concatenados: el orden cambia por idioma.
- Plurales con el sistema del motor. Formato de números y fechas según el idioma.
- Fuente con los caracteres de cada idioma que se ofrece: japonés, chino y coreano piden una fuente de reserva.
- Un chequeo automático falla si a un idioma le falta una clave (§5.2).

## 4.6 Audio

- Un módulo de audio con canales y un pool fijo de reproductores para efectos. Límite de repeticiones simultáneas del
  mismo sonido.
- Variar un poco tono y volumen en los efectos repetidos.
- Música con fundido: un solo fundido activo por canal; el nuevo cancela al anterior.
- Al salir, detener los sonidos antes de cerrar.
