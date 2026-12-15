---
project: "asistente facturación"
date: "2026-12-15"
author_human: "Edgar Coronel"
agent: "Claude Code"
model: "nemotron-3.5-super-vl-120b-a12b"
session_duration: "N/D"
tags: [devlog, mvp-comercial, recetas, lectura-ticket, ocr, push-main]
---

# DevLog — 2026-12-15 — Push de main y trabajo de recetas + lectura de tickets

## Qué se hizo

### 1. Push de `main` al remoto (HU-33 y HU-34)

Se subieron los 2 commits que estaban locales sin publicar:

- `22ac94e` feat(mvp-comercial): HU-33 y HU-34 implementadas — Casos manuales y canarios diarios
- `6098bc0` feat(mvp-comercial): HU-33 y HU-34 completas — Casos manuales y Canarios diarios

Estado: `origin/main` ahora apunta a `6098bc0`.

### 2. Nueva rama `feat/recetas-ticket` con el trabajo sin commitear

Se creó la rama `feat/recetas-ticket` (desde `main` actualizada) y se commiteó todo el trabajo pendiente del otro agente en un solo commit:

- `a7f932e` feat(recetas): motor de recetas para portales y lectura de tickets (OCR/PDF)
  - 48 archivos cambiados, 6,417 inserciones, 1,025 borrados.

#### Contenido del commit

**Lectura de tickets (OCR / PDF):**
- `internal/core/services/ticket_datos.go` — `DatosTicket`: parseo por reglas de comercio, folio, código de facturación, total, fecha, sucursal, permiso CRE, portal de facturación e instrucciones impresas en el ticket; `CorregirCampoTicket` para corrección por el usuario.
- `api/infrastructure/telegram/confirmar_ticket.go` — Flujo: leer ticket → mostrar resumen → confirmar / corregir un dato / descartar → solo entonces ir al portal. Campos corregibles y validación de formato.
- `api/infrastructure/ocr/ocr.go` — `OCRService`: lectura de texto de fotos de ticket.
- `api/infrastructure/llm/ticket_real_test.go` y `internal/core/services/ticket_ocr_test.go` — pruebas de lectura real.

**Motor de recetas para portales (navegación autónoma):**
- `internal/core/domain/receta.go` — `RecetaPortal` con pasos (ir, llenar, seleccionar, clic, captcha, descargar, esperar), estados borrador/aprobada/rota, variables `{{folio}}`, `{{rfc}}`, etc.
- `internal/core/ports/recetas.go` — Interfaces `RecetaRepository`, `EjecutorRecetas`, `GrabadorRecetas`, `AgenteNavegador`, `ManejadorEjecucion`, `SesionGrabacion`.
- `internal/core/services/recetas.go` — `RecetaDesdeGrabacion`, `VariablesDeReceta`, `DominioDe`, `DescribirReceta`, `RecetaCompleta`.
- `internal/core/services/facturacion_recetas.go` — Orquestación: `navegarConReceta`, `ofrecerAprendizaje` (enséñame / IA / manual), `ejecutarReceta`, `EnsenarPortal`, `ExplorarConIA`, `AprobarReceta`, `ResponderCaptcha` (5 min de espera), `FacturaManual`.
- `api/infrastructure/llm/agente.go` — `AgenteNavegador`: decide siguiente acción en una página (modelo local).
- `api/infrastructure/playwright/explorador.go`, `grabador.go`, `recetas.go` — Implementaciones de ejecutor y grabador sobre Playwright.
- `api/infrastructure/portales/g500.go` — Adaptador de portal de ejemplo (g500).
- Integración en `FacturacionService`: `SetLectorTicket`, `SetDirectorioEstaciones`, `SetRecetas`, `LeerTicket`/`ConfirmarTicket`, nuevos estados de receta y CAPTCHA.

**Configuración fiscal (HU-16/17/22):**
- `api/infrastructure/telegram/asistente_configuracion.go` — Configuración de una sola vez (datos fiscales, privacidad); retoma donde el usuario se quedó tras reinicio del bot.
- `api/infrastructure/pdftexto/pdftexto.go` — Extractor de texto de PDF (Constancia de Situación Fiscal del SAT).

**Tests:** todos pasan (`go test ./... -count=1` → exit 0), incluyendo paquetes nuevos (llm, ocr, pdftexto, playwright, portales, telegram, services).

## Decisiones autónomas del agente

- Se creó una rama dedicada `feat/recetas-ticket` en lugar de commitear directo a `main`, para mantener la historia separada y revisable.
- Todo el trabajo pendiente (modificados + sin rastrear) se incluyó en un solo commit de rama feature.
- `main` ya está al día con el remoto después del push.

## Correcciones manuales

Ninguna.

## Próximos pasos

1. **Pruebas UAT (ciclo 7)** — Pendiente: requiere levantar servicios locales (Telegram bot con token rotado, Google Drive/Sheets OAuth, credenciales de comercio, datos reales de tickets). Esto no puede hacerlo este agente; corresponde al usuario/otro agente.
2. **Seguridad pendiente (usuario):**
   - Rotar token de Telegram en @BotFather (V-01, estaba en historial de git).
   - Usuario defina `ENCRYPTION_KEY` de exactamente 32 bytes en `.env` (la app no arranca sin ella).
3. **HUs pendientes:** HU-24 (planes, cuotas y cobro), HU-27/28 (plazos de facturación y reintentos diferidos a 24/48 h).
4. **Documentación:** actualizar `_Vault/00_Start_Here/Current_Build_Target.md` (está fechado 2026-12-10 y no refleja HU-21 a HU-38 ni el motor de recetas).
5. Considerar hacer PR de `feat/recetas-ticket` a `main` una vez validadas las UAT.
