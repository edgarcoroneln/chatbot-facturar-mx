---
project: "asistente facturación"
date: "2026-12-11"
author_human: "Edgar Coronel"
agent: "Claude Code"
model: "nemotron-3.5-super-vl-120b-a12b"
session_duration: "3h"
tags: [devlog, hua02, hua05, hua06, ollama, llava, implementacion, playwrigh, chromium]
---

# DevLog — 2026-12-11 — HU-02, HU-05, HU-06 implementadas con Ollama/llava

## Qué se hizo

### 1. HU-02 — Extracción de datos del ticket con llava (visión)
- `api/infrastructure/llm/ollama_client.go`: Agregado campo `Images []string` a `OllamaRequest` y nuevo método `GenerarConImagen()` para enviar imágenes base64 a Ollama (modelos visión como llava:7b).
- `api/infrastructure/llm/llm.go`: `ExtraerDatosTicket()` ahora convierte la imagen a base64 y la envía a `llava:7b` con prompt de extracción CFDI. Ya no es un stub.
- Ollama `llava:7b` instalado y verificado funcionando (4.1 GB descargado, responde correctamente).

### 2. HU-05 — Catálogo de comercios aprendido
- `internal/core/services/facturacion_service.go`: Agregado campo `comercioDetectado` y método `ContinuarFacturacionComercioNuevo()` que registra el comercio en SQLite (catálogo) y continúa la facturación con navegación del portal.
- `ProcesarTicket()` detecta comercio nuevo, guarda factura en estado ESPERANDO_USUARIO y establece `comercioDetectado`.

### 3. HU-06 — Credenciales de comercio nuevo por Telegram
- `api/infrastructure/telegram/telegram.go`: Nuevos estados `EstadoEsperaPortalComercio` y `EstadoEsperaCredencialesComercio`.
- Métodos `procesarPortalComercio()`, `procesarCredencialesComercio()`, `finalizarComercioNuevo()` para capturar URL del portal y credenciales (usuario|contraseña|campos_formulario).
- Callback `btn_credenciales_saltar` para comercio sin credenciales (facturación anónima).
- `manejarFoto()` verifica `ObtenerComercioDetectado()` después de `ProcesarTicket` y entra al flujo de configuración de comercio si aplica.

### 4. HU-04 — Solicitud de ticket legible
- Cuando faltan datos críticos, `validarDatos()` retorna los campos faltantes y el usuario puede reenviar la foto; el flujo se reinicia en `manejarFoto`.

### 5. Servicio en producción local
- Binario recompilado y ejecutándose (PID 51760) en modo polling.
- Todos los componentes verificados: SQLite, Telegram, Playwright/Chromium, Ollama (llama3.2:3b + llava:7b).

## Decisiones autónomas del agente
- Se usó llava:7b para extracción de datos de tickets (visión local, costo cero).
- El formato de credenciales es `usuario|contraseña|campos_formulario` (opcional).
- Si el usuario salta credenciales, se registra como comercio sin autenticación.

## Próximos pasos
1. **Probar HU-02 end-to-end**: Enviar foto real de ticket por Telegram y verificar extracción con llava.
2. **Probar HU-05/HU-06 end-to-end**: Enviar ticket de comercio nuevo, configurar portal y credenciales, verificar facturación continua.
3. **Probar HU-07**: Navegación real de Playwright contra un sitio de comercio (Walmart, Amazon México, etc.).
4. **HUs bloqueadas por credenciales externas**: HU-09 (SMTP real), HU-11/HU-12/HU-18/HU-20 (Google OAuth real), HU-17 (PDF real).
5. **Crear issues en GitHub** para las HUs restantes.
6. **HU-14**: Reporte ejecutivo diario ya implementado, probar con datos reales.
