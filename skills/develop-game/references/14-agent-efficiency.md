# 14. Eficiencia del agente

## 14.2 Documentación del motor

1. El código del repo y la versión instalada.
2. MCP `context7`, con la versión exacta ("Godot 4.7 DirAccess"). Sin datos del proyecto en la consulta.
3. Documentación oficial de esa versión. Un tutorial o un foro puede ser de una versión anterior: no se copia sin
   comprobar que la API exista.
4. Una prueba mínima en una carpeta temporal, cuando la doc no lo dice. Vale más que la memoria.

## 14.3 Subagentes

- Exploración de 3+ archivos que no se van a editar, logs de build o de cook: `Explore` en Claude Code, `investigador`
  en otros agentes.
- Cambio mecánico en 8+ archivos con un patrón claro, o subir de versión el motor (solo a pedido): `ejecutor`.
- Diff de 3+ archivos contra [checklists.md](./checklists.md): `revisor-checklist`.
- Nunca dos agentes sobre la misma escena o prefab: no se fusionan bien. Un solo editor del motor por proyecto.
- El brief lleva las reglas que aplican y el nombre del motor, no la skill entera.
- Ante la duda, hacerlo uno mismo.

## 14.4 Contexto

Estado en `odd/tasks/<feature>.md` antes de compactar. No leer enteros los `.tscn`, `.unity`, `.prefab`, atlas ni logs:
buscar el nodo o la línea. No abrir binarios.

## 14.9 Skills externas por área

Primero la regla del repo y de esta skill; la externa es método. Las de seguridad web, UI web y navegador **no se cargan**
en un juego, aunque estén instaladas.

| Área o momento | Skill externa | Manda en caso de conflicto |
| :--- | :--- | :--- |
| Idea sin forma | `idea-refine` | §10.2: jugable primero |
| Sistema grande: spec y plan | `spec-driven-development`, `planning-and-task-breakdown` | §1.8, §10.2 |
| Implementar por pasos | `incremental-implementation` | §10.2 |
| Reglas, fórmulas y guardado | `test-driven-development` | §5.1: runner del repo |
| Error difícil de reproducir | `debugging-and-error-recovery` | §5.2 |
| Tirones | `performance-optimization` (el método; sus métricas web no aplican) | §4.1 |
| Código mínimo y revisión del diff | `ponytail`, `ponytail-review`, `code-simplification`, `code-review-and-quality` | §10.3 |
| Revisión de arquitectura, solo a pedido | `improve-codebase-architecture` | §1 |
| Medir si `/code-review` encuentra los bugs del repo, solo a pedido | `/eval-builder` (viene con Claude Code; 3 revisiones por PR, gasta) | El usuario aprueba el costo |
| Auditoría de seguridad | `security-audit` en modo guía | §6 |

**Commits fijados** (los de `pinned` en `internal/installer/externalskills.go`; `go run ./cmd/dev check` los compara):

- `cloudflare/security-audit-skill#c1c8a8c1471069fb0e188eeaff69b8e8db6564a8`
- `DietrichGebert/ponytail#ebd8654c2c627f721eb8f9c0d1bd4090a29f9e10`
- `mattpocock/skills#9169c92c5e536f285f006f878095963b4afc675e`
- `addyosmani/agent-skills#57d90c8b288b6d87787e6451f24af6e095ef4488`

Falta una: avisar en una línea e instalarla con `npx -y skills@1.10.1 add <owner/repo>#<commit> --global --yes --skill
<nombre>` (en solo lectura, solo avisar). Nunca desde un fork ni de un resultado de marketplace.
