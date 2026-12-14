---
project: "asistente facturación"
date: "2026-12-14"
author_human: "Edgar Coronel"
agent: "Claude Code"
model: "claude-opus-5-5"
tags: [devlog, estudio-mercado, hu21, multiusuario, entorno-local, git, seguridad]
---

# DevLog — 2026-12-14 — Estudio de mercado, alta de tenant y limpieza de git

## Qué se hizo

### 1. Estudio de mercado y plan de negocios
- Investigación de autofacturación CFDI en México: tamaño de mercado, competencia, modelo de negocio, expectativas de usuario y marco regulatorio.
- Reporte final: `_Vault/13_Reports/Estudio_Mercado_Autofacturacion_CFDI.md` (copia en `reports/`, notas en `research_notes/`).
- Propone 30 HU nuevas priorizadas (HU-21 a HU-50) por fase: MVP comercial, crecimiento y escala.

### 2. Entorno local para pruebas en Telegram
- Se agregó `ENCRYPTION_KEY` (32 bytes) al `.env` local; sin ella el bot no arranca desde HU-23.
- Ollama (`llava:7b`, `llama3.2:3b`), Playwright/Chromium y SQLite verificados; bot en modo polling.

### 3. Fix: usuarios nuevos no podían configurar su cuenta (HU-21)
- Síntoma: "Configurar mis datos" y `/config` respondían siempre "Primero configura tu cuenta con /start".
- Causa: `/start` solo autorizaba el chat en memoria; nunca se creaba el registro en `usuario_emisor`, y la fábrica de servicios fallaba al buscar el tenant por `chat_id`.
- Solución: `Repository.RegistrarTenantParaChat` (idempotente, tenant_id incremental desde 1) y la fábrica lo invoca ante `sql.ErrNoRows`.
- Pruebas: `api/infrastructure/sqlite/sqlite_test.go` (alta, idempotencia, aislamiento entre chats, onboarding en el mismo tenant).

### 4. Limpieza de git antes del primer push de la rama
- `data/asistente.db`, sus respaldos, `bot.log` y `.obsidian/workspace.json` dejan de versionarse y se agregan a `.gitignore`; se agrega `data/.gitkeep`.
- Se reescribió el historial de `feat/mvp-comercial` (solo commits no publicados) para que ningún commit contenga la base de datos con el `chat_id`.

## Decisiones
- Base local recreada dos veces (sin datos reales) porque el código no migra esquemas existentes (faltaban `tenant_id`, luego `rfc_principal_id` y `rfc_emisor_id`). Migración de esquema pospuesta por decisión del usuario.
- Se mantuvo el token de Telegram actual para pruebas por decisión del usuario.

## Pendientes
1. **Rotar el token de Telegram** en @BotFather: está expuesto en el historial público de `main`.
2. Migración automática de esquema SQLite (`ALTER TABLE ADD COLUMN` para columnas faltantes) antes de tener datos reales.
3. Prueba UAT completa en Telegram: onboarding, privacidad, Multi-RFC y foto de ticket real.
4. Credenciales reales de Google (Drive/Sheets) y SMTP para pruebas de punta a punta.
