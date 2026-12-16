## 8. Sin archivos de test

**Índice**: 8.1 Angular CLI: `skipTests` por defecto · 8.2 Proyectos con tests existentes · 8.3 Cómo se verifica
sin archivos de test.

**Regla**: el frontend **no tiene archivos de test**. Nunca generar `*.spec.ts`, `*.test.ts`,
carpetas `tests/` / `__tests__/`, mocks de test ni configuración de test runner. Tampoco
"de paso", ni aunque el ejemplo de una librería o de la documentación de Angular los incluya.
Única excepción: el usuario los pide explícitamente; entonces se hacen.

**Sin archivos de test no es sin probar.** Todo cambio se verifica funcionando antes de darlo por
terminado: build, lint y la prueba del flujo en la app (§8.3). Lo único que no se hace es guardar
tests en el repo.

### 8.1 Angular CLI: `skipTests` por defecto

`ng generate` crea un `.spec.ts` por defecto. Desactivarlo una vez por proyecto en `angular.json`:

```json
"projects": {
  "<proyecto>": {
    "schematics": {
      "@schematics/angular:component": { "skipTests": true },
      "@schematics/angular:service": { "skipTests": true },
      "@schematics/angular:directive": { "skipTests": true },
      "@schematics/angular:pipe": { "skipTests": true },
      "@schematics/angular:guard": { "skipTests": true },
      "@schematics/angular:interceptor": { "skipTests": true },
      "@schematics/angular:resolver": { "skipTests": true },
      "@schematics/angular:class": { "skipTests": true }
    }
  }
}
```

- Proyecto nuevo: `ng new <nombre> --skip-tests`.
- Si `angular.json` todavía no tiene `skipTests`, agregarlo o pasar `--skip-tests` en cada
  `ng generate`.

### 8.2 Proyectos con tests existentes

- No crear ni actualizar ningún `*.spec.ts` salvo pedido explícito del usuario.
- Borrar specs, el target `test` de `angular.json` y las dependencias de test (`vitest`,
  `jasmine`, `karma`, `@angular/build:unit-test`) **solo si el usuario lo confirma**: es un cambio
  que afecta al equipo.
- Si un cambio rompe un spec existente, avisar al usuario. No arreglar el spec por cuenta propia.
- Proyecto que **ya tiene** config de Karma o Vitest, o specs: no borrar la config ni los specs salvo
  que el usuario lo pida, y no sumar specs nuevos. Verificá el estado de los tests antes de empezar
  (§11.3); si tu cambio rompe uno, avisá, no lo arregles por tu cuenta.
- En Claude Code, el hook `guard-spec` ([10](./10-environment-tooling.md) §10.12) le pide confirmación
  al usuario antes de crear `*.spec.ts` / `*.test.ts` en repos Angular. Si el usuario no pidió tests,
  no intentar crearlos.

### 8.3 Cómo se verifica sin archivos de test

"Terminado" = compila, pasa lint y, salvo riesgo trivial (§11.3), se probó en la app. Es lo que piden las fuentes
originales sin guardar tests: un chequeo que el agente corre y que da bien o mal (Claude Code, *Give Claude a check
to run*), con evidencia observada antes de marcar nada (ODD de gentle-ai), en un navegador real (Chrome DevTools
MCP de Google) y con `ng build` antes de dar algo por hecho (skill `angular-developer` del equipo de Angular).

**El ciclo**: el chequeo se define antes de programar (la spec de §11.2). Antes de cambiar, se reproduce: el bug
se ve o la falta se ve. Después se cambia, se corre el chequeo, se lee la salida, se corrige y se repite hasta que
da bien. Una falla que se reporta se reproduce antes de decidir que ya anda.

1. `ng build` sin errores ni warnings nuevos. Con el MCP de Angular CLI (§10.8), `devserver_start` y
   `devserver_wait_for_build` muestran el error de compilación mientras se edita.
2. Lint sin errores (`ng lint` o el linter del proyecto). Proyecto sin linter configurado: no se instala uno
   sin pedido; el reporte dice que lint no corrió.
3. Prueba manual en el navegador del flujo tocado: caso feliz, errores, estados vacío y de carga.
   Si el cambio toca layout, tipografía o un texto (de largo variable o en un contenedor de ancho acotado),
   también en las condiciones difíciles que puede romper: ancho de 320 px sin scroll horizontal (WCAG
   1.4.10; no aplica a lo que necesita dos dimensiones: tablas de datos, mapas, editores), zoom del
   navegador al 200 % (WCAG 1.4.4) y el texto más largo que puede llegar (§13.5). Otro idioma o RTL, solo
   si la app tiene i18n.
   Si toca algo interactivo (control, diálogo, menú, formulario), una pasada solo con teclado: Tab y
   Shift+Tab llegan a todo en un orden lógico, el foco siempre se ve, Enter, Espacio y Escape hacen lo
   esperado, y al cerrar un diálogo el foco vuelve a lo que lo abrió (WCAG 2.1.1, 2.4.3 y 2.4.7). Un
   escaneo automático (axe) no la reemplaza.
4. En el navegador, además de lo que se ve:
   - **Consola** sin errores nuevos. Se buscan patrones (`ERROR`, `NG0`, el nombre del componente), no se vuelca
     todo: el log puede ser largo.
   - **Red**: salen los pedidos esperados, con el método, el cuerpo y el estado esperados; sin pedidos duplicados
     ni 4xx / 5xx que no sean el caso que se prueba.
   - **Accesibilidad**: axe (o la auditoría de accesibilidad de Lighthouse) sin violaciones nuevas en la pantalla
     tocada; el prompt de IA de angular.dev pide pasar todos los chequeos de AXE y WCAG AA.
   - **Rendimiento**, solo si el cambio toca la carga o el render de una página (lista larga, imágenes,
     `@defer`): traza antes y después, sin empeorar LCP, INP ni CLS (§9).
   - Para el comportamiento se usa el árbol de accesibilidad (`take_snapshot`, `browser_snapshot`); para el
     aspecto, la captura. Si hay diseño (Figma, captura de referencia), la captura va al lado y se listan las
     diferencias.
5. Para seguridad: probar a mano los payloads de [15-security.md](./15-security.md) §15.12.

**Evidencia** en el reporte: el comando y su salida, lo que dijeron consola y red, y las capturas. "Compila" o
"anda" solos no son evidencia.

Quién hace la prueba manual:

- Si el agente tiene un navegador que puede manejar, la hace él: levanta `ng serve`, recorre el flujo y deja la
  evidencia de arriba. En orden: Chrome DevTools MCP con la skill `browser-testing-with-devtools` (consola, red,
  accesibilidad y trazas, §10.8), Playwright MCP, la CLI `agent-browser` (la instala el instalador) o Claude in
  Chrome. Manejar el navegador no es escribir tests: no se guarda ningún script ni archivo de test en el repo.
- El navegador del agente va contra `ng serve` o un ambiente de prueba, con un usuario de prueba. Nunca un
  flujo que escribe en producción. Claude in Chrome usa la sesión real del usuario: no se abre producción ni
  un sitio ajeno al cambio. En las capturas no quedan tokens ni datos personales: se tapan o no se adjuntan.
- Si no tiene navegador, lo dice en el reporte y le deja al usuario los pasos concretos a probar
  (URL, datos, qué debería verse). Nunca reportar "probado" sin haberlo probado (§11.3).

---
