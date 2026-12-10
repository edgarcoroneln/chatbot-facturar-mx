---
project: "asistente facturación"
---

# Definition of Done — asistente facturación

> Una tarea está **DONE** cuando cumple TODOS estos criterios.
> No hay excepciones. Si algo no aplica, justifícalo en el PR.

---

## Checklist obligatorio

### Código
- [ ] La funcionalidad implementada pasa todos los criterios de aceptación de la HU
- [ ] El código compila (`go build ./...`) y el servidor/worker levanta sin errores
- [ ] No hay `fmt.Print` de debugging olvidados en producción
- [ ] No hay secrets, API keys o tokens hardcodeados en el código (usar variables de entorno / `.env`)
- [ ] Arquitectura hexagonal respetada: dominio independiente de infraestructura y adaptadores

### Tests
- [ ] Tests escritos para el happy path (`go test ./...`)
- [ ] Tests escritos para al menos 1 caso borde o de error
- [ ] Todos los tests existentes siguen pasando
- [ ] CI en GitHub Actions pasa (verde)

### Documentación
- [ ] **DevLog actualizado** antes del push (`_Vault/_DevLog/YYYY-MM-DD-descripcion.md`)
- [ ] `_Vault/00_Start_Here/Current_Build_Target.md` refleja el estado actual
- [ ] Si se creó un endpoint/tool nuevo → documentado en `[[03_Architecture/API_Specification]]`
- [ ] Si se tomó una decisión arquitectónica → registrada en `[[03_Architecture/System_Design]]` (ADR)

### Git
- [ ] El trabajo está en una rama feature (`feat/`, `fix/`, `docs/`)
- [ ] Commits con mensajes descriptivos (`feat(auth): add JWT validation`)
- [ ] PR creado y mergeado a `main` (aunque seas tú solo quien lo aprueba)
- [ ] Rama feature eliminada después del merge

### Calidad
- [ ] El código fue revisado (aunque sea por ti mismo, como una segunda lectura)
- [ ] El cambio no rompe funcionalidad existente (smoke test manual)
- [ ] La IA no introdujo código fuera del scope de la tarea

---

## DevLog — requisito mínimo

Todo trabajo significativo con IA requiere una entrada en el DevLog. Usa este template:

```markdown
---
project: "asistente facturación"
date: "YYYY-MM-DD"
author_human: "Edgar Coronel"
agent: "Claude Code"
model: "nemotron-3.5-super-vl-120b-a12b"
session_duration: "1h"
tags: [devlog, sprint-1]
---

# DevLog — YYYY-MM-DD — Descripción

## Qué se hizo
- (lista de cambios)

## Decisiones autónomas del agente
- (qué decidió la IA sin que tú lo pidieras)

## Correcciones manuales
- (qué tuviste que arreglar después)

## Próximos pasos
- (qué sigue)
```
