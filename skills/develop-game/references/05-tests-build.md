# 5. Tests, build y entrega

## 5.1 Qué se prueba

| Qué | Cómo |
| --- | --- |
| Reglas: economía, daño, inventario, condiciones | Test automático de la simulación, sin escena (§1.1) |
| Guardado | Ida y vuelta, versión vieja, archivo cortado, campo con otro tipo (§2) |
| Datos | Cargar todo el contenido y validar ids, referencias e íconos (§1.2) |
| Arranque | Prueba de humo: abre la escena principal, hace una acción y sale con código 0 |
| Sensación, dificultad, arte | Persona jugando. El agente deja los pasos concretos y qué mirar |

- El runner es el que ya tiene el repo. Sin runner, una prueba de humo propia del motor alcanza para empezar; sumar un
  framework se pregunta.
- Test nuevo para lógica nueva con una rama, una fórmula o un formato guardado, y para todo arreglo de un bug. No para
  un cambio visual.
- El test sale con código distinto de 0 si falla. Comprobarlo rompiendo una aserción una vez.

## 5.2 Casos que siempre fallan

- Partida nueva después de otra: no queda estado de la anterior (§1.6).
- Volver al menú o recargar la escena con una llamada diferida, un timer o un tween pendiente: el objeto ya no está en la
  escena. Comprobar que siga vivo antes de usarlo.
- Compra con el monto justo, con uno menos y en lote (§3.1).
- Reloj atrasado y adelantado (§3.3).
- Idioma: el test fija el suyo, no depende del sistema. Claves sin traducir.
- **Los tests nunca tocan la partida real**: ranura o carpeta propia, elegida por argumento.
- Nodo, prefab o referencia sin asignar en una escena: cargar cada escena en un test lo detecta.

## 5.3 Verificación del agente

1. Importar y compilar por línea de comandos. Leer la salida: varios motores imprimen errores y salen con código 0.
2. Correr los tests headless.
3. Abrir el juego si el cambio se ve, y guardar una captura. Sin acceso a pantalla, pasos concretos para la persona y
   "sin probar en pantalla" en el reporte.
4. Contar solo los errores nuevos respecto del estado anterior.

**Escenas, prefabs y assets**: son archivos del editor. Con el editor abierto, un cambio por fuera puede perderse o
pisar lo que la persona no guardó: avisar antes. Los `.uasset` y `.umap` son binarios: no se editan como texto; se le
pasan los pasos a la persona o se usa el scripting del editor.

## 5.4 Build

- Un script versionado hace el build completo desde un clon limpio. Nada de rutas de una máquina: la ruta del motor va
  en una variable de entorno, con un mensaje claro si falta.
- Versión del motor fija para todo el equipo y escrita en el repo. Subirla es una tarea aparte, con copia y commit
  previo.
- La configuración de export necesaria va al repo; las claves de firma, no (§6.3).
- El script falla si el ejecutable no existe o es viejo, no solo si el comando dio error.
- Los tests y las herramientas de debug no van en el build final.
- Versión visible en el juego y en el nombre del archivo. Guardar los símbolos de debug de cada versión publicada.

## 5.5 Antes de publicar

Instalar en un equipo limpio, sin el motor: abrir, jugar, guardar, cerrar, abrir y continuar. Después actualizar desde la
versión publicada anterior con una partida real. Publicar en una tienda es de la persona, nunca del agente.
