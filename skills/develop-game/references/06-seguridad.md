# 6. Seguridad en juegos

## 6.1 Archivos que no hizo el juego

Guardados compartidos, mods, niveles de la comunidad y configuración son entrada externa.

- Nunca deserializar con un formato que pueda crear objetos o ejecutar código:
  - Godot: no abrir con `load()` un `.tres` / `.res` / `.tscn` que venga de `user://` o de otra persona (puede traer un
    script); no usar `bytes_to_var_with_objects()`, `get_var(true)` ni `str_to_var()` con ese contenido.
  - Unity: nunca `BinaryFormatter`; en Newtonsoft, `TypeNameHandling.None`.
  - Unreal: un `.pak` de terceros es código y contenido confiado; no se monta sin avisar.
- JSON con tipos y rangos comprobados (§2.4) y límite de tamaño.
- Rutas armadas con un nombre externo: sin `..`, sin ruta absoluta, y comprobar que el resultado quede en la carpeta.
- Soporte de mods con scripts: es ejecutar código ajeno. Lo decide el usuario, y el jugador lo acepta en pantalla.

## 6.2 Multijugador y datos con valor

- **El servidor decide.** El cliente manda intenciones ("disparo hacia acá"), nunca resultados ("hice 50 de daño").
- Conexión cifrada (TLS / DTLS) y sesión autenticada por jugador: la identidad sale de la sesión, nunca de un id que manda
  el cliente.
- Validar cada mensaje: quién lo manda, si le toca, rango, frecuencia. Límite de mensajes por jugador.
- El cliente recibe solo lo que puede ver: lo demás se puede leer de la memoria.
- Rankings, monedas compradas e inventario intercambiable: en el servidor. Una tabla con puntajes del cliente se llena de
  trampas.
- Compras: el recibo se valida en el servidor contra la tienda, una sola vez por transacción.
- En un juego de un jugador, sin ranking ni comercio, no hace falta antitrampas: cifrar el guardado no protege
  (la clave viaja en el juego) y complica la recuperación.
- Servidor propio en .NET o NestJS: esos archivos se rigen por `develop-back` (login y tokens, en su referencia de seguridad).

## 6.3 Secretos

- Todo lo que está en el ejecutable se puede extraer, también cifrado. Ni claves de servidor ni de administración.
- Claves de firma, keystore de Android, certificados y credenciales de tienda: fuera del repo, en variables del CI.
- Si ya se commitearon, se revocan; borrarlas del último commit no alcanza.

## 6.4 Plugins y assets

- Un plugin de editor corre con los permisos del usuario. Origen oficial, versión fija y lectura de qué ejecuta al
  abrir el proyecto.
- Abrir un proyecto ajeno en el editor puede ejecutar código. Uno desconocido, en una máquina virtual.
- Motor actualizado dentro de su línea: los arreglos de seguridad salen en las versiones de parche.

## 6.5 Jugadores

- Datos mínimos, con consentimiento. Telemetría y reportes de error sin nombre de usuario ni rutas personales (la ruta
  del guardado trae el usuario del sistema).
- Juego para menores, cajas de botín, chat o compras: hay reglas legales por país. Avisarlo al usuario; no
  decidir por él.

Una auditoría recorre §6.1 a §6.5 y marca cada una OK, hallazgo o no aplica, con `archivo:línea`. Con solo lectura, no
edita.

Si Claude frena un trabajo de seguridad autorizado (validar un exploit contra el servidor del juego, una prueba de
trampas sobre el cliente propio): no reformular el pedido ni partirlo en pasos para pasar la salvaguarda. Seguir con la
revisión de código, decirle al usuario en una línea qué quedó sin hacer y anotarlo en el reporte. Vale solo cuando el
modelo es Claude. La salida es el Cyber Verification Program de Anthropic, que pide el usuario y no el agente:
Defense Access (personas y organizaciones) cubre análisis de malware y validación de vulnerabilidades; Red Team
Access (solo organizaciones, Enterprise y API), pentest autorizado y desarrollo de exploits. Avisar antes de
recomendarlo: exige retención de datos, cubre por defecto solo lo propio, y Defense Access exige MFA y claves de API
reemplazadas cada siete días como mucho. Ningún nivel habilita denegación de servicio ni destrucción masiva de datos,
y sin otra aprobación no cubre sistemas de terceros. El destino de una prueba sigue siendo el juego y el servidor
propios, en un ambiente de prueba.
