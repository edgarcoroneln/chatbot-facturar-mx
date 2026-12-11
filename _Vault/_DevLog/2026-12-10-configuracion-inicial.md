---
project: "asistente facturación"
date: "2026-12-10"
author_human: "Edgar Coronel"
agent: "Claude Code"
model: "nemotron-3.5-super-vl-120b-a12b"
session_duration: "1.5h"
tags: [devlog, configuracion-inicial, onboarding, bpmn, requirements]
---

# DevLog — 2026-12-10 — Configuración inicial y corrección de alcance

## Qué se hizo
- Identificada omisión crítica: faltaba la configuración inicial del usuario (datos fiscales, Google Drive, Google Sheets, Telegram bot)
- Creado `_Vault/02_Requirements/Configuracion_Inicial.md` con 5 nuevas Historias de Usuario (HU-16 a HU-20):
  - HU-16: Datos fiscales del usuario emisor (RFC, nombre, régimen, CP)
  - HU-17: Carta de situación fiscal del SAT (opcional, auto-extracción)
  - HU-18: Configuración inicial de Google Drive (carpeta destino, OAuth)
  - HU-19: Configuración del bot de Telegram (token, chat_id)
  - HU-20: Configuración de Google Sheets (registro de facturas)
- Agregado proceso "Configuración Inicial" al BPMN XML en `_Vault/13_Reports/asistente_facturacion.bpmn`:
  - 3er proceso: Configuración Inicial / Onboarding
  - Total: 3 procesos, 17 service tasks, 10 send tasks, 7 receive tasks, 9 gateways, 55 sequence flows
- Validado XML BPMN: bien formado y sin errores
- Actualizado `Current_Build_Target.md` con el nuevo alcance y estado
- Total revisado: 20 Historias de Usuario, 75 story points
- Commit y push a GitHub (rama main)

## Decisiones autónomas del agente
- La carta de situación fiscal es opcional; si no se sube, el usuario captura datos manualmente
- Google Drive y Google Sheets se configuran una sola vez en el onboarding
- Los datos fiscales del emisor son obligatorios antes de cualquier facturación
- No se guardan secrets (FIEL, CSD, tokens) en el repo, solo variables de entorno

## Correcciones manuales
- Reconstruido el BPMN XML completo para agregar el 3er proceso sin romper los existentes
- Agregado namespace xsi para condition expressions en los nuevos flows

## Próximos pasos
- Implementar esqueleto Go con arquitectura hexagonal (cmd/internal, api/infrastructure)
- Crear Dockerfile y docker-compose.yml (Playwright/Chromium, Go, volumen SQLite)
- Crear `.env.example` con variables de entorno (Telegram, Google APIs, SMTP)
- Crear issues en GitHub a partir de las 20 HUs
