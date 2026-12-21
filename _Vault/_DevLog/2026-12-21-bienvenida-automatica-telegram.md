---
project: "asistente facturación"
date: "2026-12-21"
author_human: "Edgar Coronel"
agent: "Claude Code"
model: "nemotron-3.5-super-vl-120b-a12b"
session_duration: "N/D"
tags: [devlog, uat, telegram, bienvenida, feat/uat-ciclo-7]
---

# DevLog — 2026-12-21 — Bienvenida automática en Telegram (rama UAT ciclo 7)

## Qué se hizo

En rama `feat/uat-ciclo-7` (commit `2a43e0b`), se modificó `api/infrastructure/telegram/telegram.go`:

### 1. Nueva función `enviarBienvenida(chatID)`
Mensaje de bienvenida amigable que explica qué hace el bot y ofrece un botón inline "🚀 Iniciar cuenta" (callback `btn_iniciar`) para arrancar el flujo de `/start` sin tener que teclear el comando.

### 2. Reemplazo del mensaje frío de autorización
Cuando un usuario no autorizado envía cualquier cosa (texto, foto, PDF, comando distinto de `/start`/`/config`), el bot ya no responde solo con "No estás autorizado... Envía /start". Ahora envía la bienvenida con el botón de iniciar.

### 3. Callback `btn_iniciar`
En `manejarCallback`, cuando `getServiciosParaChat` falla (usuario sin registrar) y llega `btn_iniciar`:
- Registra el chat como autorizado (`registrarChatIDAutorizado`)
- Vuelve a intentar obtener servicios del tenant
- Llama a `cmdStart(chatID, onboardingSvc)` que arranca (o retoma) el onboarding

### Verificación
- `go build ./...` → exit 0
- `go test ./... -count=1` → todos los paquetes OK (incluido `api/infrastructure/telegram`)

## Decisiones autónomas del agente
- Se colocó `btn_iniciar` dentro del bloque `if err != nil` de `manejarCallback` (donde ya se permiten `menu_principal` y `btn_config` para usuarios no registrados).
- Se mantuvo la opción de escribir `/start` a mano para usuarios que prefieran el comando.

## Correcciones manuales
- Ninguna.

## Próximos pasos
- Crear PR de `feat/uat-ciclo-7` a `main` y hacer merge tras validar en UAT ciclo 7.
- Rotar token de Telegram en @BotFather (pendiente de usuario).
- Usuario definir `ENCRYPTION_KEY` (32 bytes) en `.env`.
