---
project: "asistente facturación"
date: "2026-12-10"
author_human: "Edgar Coronel"
agent: "Claude Code"
model: "nemotron-3.5-super-vl-120b-a12b"
session_duration: "1.5h"
tags: [devlog, bpmn, diseno, arquitectura]
---

# DevLog — 2026-12-10 — Diagrama BPMN y stack técnico definido

## Qué se hizo
- Respondidas 8 preguntas de descubrimiento del requerimiento (Telegram, catálogo aprendido de tickets, credenciales solicitadas al usuario, CFDI ya timbrado en portales, Drive proporcionada por dueño, correo para comercios sin portal, stack Go+Playwright+Ollama/Gemini, persistencia SQLite)
- Creado ADR-001: Persistencia local con SQLite en `_Vault/03_Architecture/ADRs/`
- Creado diagrama BPMN 2.0 XML estándar en `_Vault/13_Reports/asistente_facturacion.bpmn`:
  - Proceso principal: Facturación CFDI (recepción Telegram → extracción → validación → catálogo comercios → navegación Playwright → reintentos ×2 → correo si no hay portal → descarga XML/PDF → Drive → Sheets → estado completada)
  - Proceso secundario: Reporte Ejecutivo Diario (cron 23:59 CDMX, solo si hay facturas nuevas)
  - 2 procesos, 11 service tasks, 5 send tasks, 1 receive task, 7 exclusive gateways, 2 start events, 3 end events, 1 intermediate catch event, 34 sequence flows
- Creado versión Mermaid del diagrama en `_Vault/13_Reports/BPMN_diagrama.md`
- Actualizado `Current_Build_Target.md` con estado y respuestas de descubrimiento

## Decisiones autónomas del agente
- Stack recomendado y adoptado: Go (hexagonal) + Playwright headless (navegación) + Ollama local (LLM costo mínimo) + Gemini (frontera estrictamente necesaria) + Docker
- Persistencia: SQLite local con volumen Docker, no Google Drive como base de datos
- Máximo 2 reintentos automáticos por falla de portal
- Reporte diario solo si hay facturas nuevas

## Correcciones manuales
- Reconstruido el archivo BPMN XML completo porque el `</bpmn:definitions>` se cerró prematuramente en una versión anterior
- Agregado namespace xsi para condition expressions

## Próximos pasos
- Configurar repositorio remoto en GitHub y hacer push
- Implementar esqueleto Go con arquitectura hexagonal (cmd/internal, api/infrastructure)
- Crear Dockerfile y docker-compose.yml
