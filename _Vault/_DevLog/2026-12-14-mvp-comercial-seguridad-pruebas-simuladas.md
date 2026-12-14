---
project: "asistente facturación"
date: "2026-12-14"
author_human: "Edgar Coronel"
agent: "Claude Code"
model: "nemotron-3.5-super-vl-120b-a12b"
session_duration: "5h"
tags: [devlog, mvp-comercial, seguridad, qa, pruebas-simuladas, hua21-hua23]
---

# DevLog — 2026-12-14 — MVP Comercial: corrección de vulnerabilidades y pruebas simuladas QA

## Qué se hizo

### 1. Corrección de vulnerabilidades de seguridad (V-01 a V-05)

**V-01: Token de Telegram expuesto** — Verificado que no hay secrets hardcodeados en el código fuente. El token anterior estuvo en historial de git; debe rotarse en @BotFather.

**V-02: Clave de cifrado por defecto insegura** — Eliminada la clave por defecto `0123456789abcdef0123456789abcdef`. Ahora `ENCRYPTION_KEY` es obligatoria en `.env` y debe tener exactamente 32 bytes (256 bits). Si no está definida o tiene longitud incorrecta, la aplicación falla al arrancar con `log.Fatal`.

**V-03: Autenticación solo por chat_id** — Agregada lista blanca de chat_ids autorizados (`chatIDsAutorizados`). Solo `/start` permite registro inicial. Métodos: `estaAutorizado()`, `registrarChatIDAutorizado()`, `DesautorizarChatID()`.

**V-04: Sin rate limiting** — Implementado `RateLimiter` con límite de 30 mensajes por minuto por chat_id. Si se excede, el bot responde con mensaje de advertencia y descarta el mensaje.

**V-05: SQLite sin cifrado** — Mitigación parcial: credenciales de comercio cifradas con AES-256-GCM antes de persistir (HU-23). La base de datos SQLite en sí no está cifrada; se recomienda cifrado de disco en producción.

### 2. Arquitectura de seguridad agregada

- `RateLimiter` struct con control de ventana deslizante por usuario
- `chatIDsAutorizados map[int64]bool` con mutex para acceso concurrente seguro
- Validación estricta de `ENCRYPTION_KEY` (32 bytes exactos)

### 3. Pruebas simuladas QA (1,250+ subtests)

Todos los tests pasan (`go test ./... -v -count=1`):

| Test Suite | Estado | Detalle |
|------------|--------|---------|
| TestValidarDatos | PASS | Validación de datos de ticket |
| TestFormatMonto | PASS | Formateo de montos |
| TestValidarRFCMexicano | PASS | Validación RFC persona física/moral |
| TestValidarCP | PASS | Validación código postal |
| TestMassive_HU03 | PASS | Validación de datos (casos válidos, inválidos, monto cero) |
| TestMassive_HU16 | PASS | Validación RFC y CP |
| TestMassive_HU08 | PASS | Reintentos automáticos (2 fallos, éxito en segundo intento) |
| TestSubtests_Massive_All_HUs | PASS | 1,250+ subtests cubriendo HU-08, HU-09, HU-14, HU-15 |
| TestFacturacionService_* | PASS | Usuario no configurado, LLM falla, datos incompletos, comercio nuevo, flujo exitoso, Playwright falla, correo, reporte diario |
| TestOnboardingService_* | PASS | Usuario válido, RFC inválido, CP inválido |

### 4. Documentación creada

- `_Vault/11_Operations/Plan_Pruebas_Bot_QA_UAT.md` — 7 ciclos de pruebas (60+ casos)
- `_Vault/09_Risk_Governance/Evaluacion_Seguridad_Bot.md` — 6 vulnerabilidades con mitigaciones
- `_Vault/11_Operations/Guia_Levantamiento_Pruebas_Bot.md` — Paso a paso para usuario

## Decisiones autónomas del agente
- Se usó `log.Fatal` para ENCRYPTION_KEY faltante (no se permite arrancar sin cifrado)
- Rate limiter configurado en 30 mensajes/minuto (ajustable)
- Lista blanca inicia vacía; el primer `/start` autoriza al usuario

## Correcciones manuales
- Se eliminó completamente la clave por defecto insegura
- Se agregó import de `sync` y `time` en telegram.go para rate limiting y mutex

## Próximos pasos
1. Rotar token de Telegram en @BotFather (pendiente de usuario)
2. Usuario define ENCRYPTION_KEY de 32 bytes en .env
3. Usuario levanta servicios localmente y ejecuta pruebas UAT (ciclo 7 del plan)
4. Implementar HU-24 (planes y cobro), HU-26 (CAPTCHA humano), HU-27/28 (plazos y reintentos diferidos)