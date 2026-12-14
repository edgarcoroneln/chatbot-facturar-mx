---
project: "asistente facturación"
date: "2026-12-14"
author_human: "Edgar Coronel"
agent: "Claude Code"
model: "nemotron-3.5-super-vl-120b-a12b"
session_duration: "4h"
tags: [devlog, mvp-comercial, hua21, multiusuario, tenant, arquitectura-hexagonal]
---

# DevLog — 2026-12-14 — MVP Comercial: HU-21 Multiusuario (tenant por usuario)

## Qué se hizo

### 1. Arquitectura multiusuario (HU-21)
- **`internal/core/domain/factura.go`**: Agregado `TenantID`, `LinkDriveFoto`, `FormaPago`, `MetodoPago`, `UsoCFDI`, `EstatusSAT`, `UUID` a la entidad Factura.
- **`internal/core/domain/comercio.go`**: Agregado `TenantID`, `DominioOficial` (HU-32), `PlazoFacturacionDias` (HU-27), `TasaExito` (HU-34).
- **`internal/core/domain/usuario_emisor.go`**: Agregado `TenantID`, `ChatID`, `DriveCarpetaID`, `SheetsID`, `Plan`, `CuotaRestante` (HU-24), `ConsentimientoPrivacidad`, `FechaConsentimiento` (HU-22).
- **`internal/core/ports/repositorios.go`**: Todas las interfaces de repositorio ahora filtran por `tenantID`. Agregados métodos `ObtenerComercioPorPortal`, `ObtenerUsuarioPorChatID`, `ObtenerTenantPorChatID`.

### 2. Adaptador SQLite multiusuario
- **`api/infrastructure/sqlite/sqlite.go`**: Todas las tablas incluyen `tenant_id` con índices. Todas las consultas filtran por tenant. Nuevos métodos implementados.

### 3. Servicios de dominio
- **`internal/core/services/facturacion_service.go`**: `ProcesarTicket`, `procesarNavegacion`, `finalizarFactura`, `ContinuarFacturacionComercioNuevo`, `GenerarReporteDiario`, `ListarFacturasPorEstado`, `ListarComercios` ahora operan por `tenantID`. Agregados: `prevalidarReceptor` (HU-25), `detectarDuplicado` (HU-31), `esDominioValido` (HU-32), `consultarEstatusSAT` (HU-29).
- **`internal/core/services/onboarding_service.go`**: `ConfigurarUsuarioEmisor` acepta `chatID`. Nuevos métodos: `AceptarPrivacidad` (HU-22), `ActualizarPlan` (HU-24), `BorrarCuenta` (HU-22).

### 4. Bot de Telegram multiusuario
- **`api/infrastructure/telegram/telegram.go`**: `Bot` usa `ServiceFactory` en lugar de servicios directos. `getServiciosParaChat` resuelve tenant_id por chat_id. Nuevos comandos: `/privacidad`, `/mis_datos`, `/borrar_cuenta`, `/plan` (HU-22, HU-24). Nuevos callbacks: `btn_aceptar_privacidad`, `btn_confirmar_borrar`. `cmdEstado` y `cmdComercios` filtran por tenant.

### 5. cmd/internal/main.go
- Nueva `ServiceFactory` que crea servicios de dominio por `tenantID` y resuelve tenant por `chatID` mediante `GetOrCreateTenantServicesByChatID`.

### 6. Tests y mocks
- **`qa_mocks.go`**: Todos los mocks actualizados para implementar las nuevas firmas de interfaz con `tenantID`.
- **`services_qa_test.go`, `qa_massive_test.go`, `qa_subtests_massive_test.go`**: Actualizadas todas las llamadas a `NewFacturacionService`, `NewOnboardingService` y métodos de mock para incluir `tenantID` y `chatID`. Agregado `ConsentimientoPrivacidad: true` a usuarios de prueba.

### 7. Documentación
- **`_Vault/02_Requirements/Historias_de_Usuario.md`**: Agregadas HU-21 a HU-40 (MVP Comercial) con criterios de aceptación, esfuerzo y fase.

## Decisiones autónomas del agente
- Se usó `tenantID` en lugar de `chatID` como clave de aislamiento principal, permitiendo que un usuario tenga múltiples tenants si fuera necesario.
- El consentimiento de privacidad se valida antes de permitir facturar (HU-22).
- Los campos de forma de pago, método de pago y uso CFDI se guardan en la factura para futura validación fiscal (HU-30).

## Correcciones manuales
- Se corrigieron panics por type assertion de valores nil en `prevalidarReceptor` y creación de factura (agregado helper `stringOrVacio`).
- Se corrigieron firmas de mocks para coincidir con las interfaces actualizadas.

## Próximos pasos
1. Implementar HU-23: Cifrado de credenciales y tokens OAuth
2. Implementar HU-24: Integración real con proveedor de pagos
3. Implementar HU-26: CAPTCHA con intervención humana
4. Implementar HU-27: Plazos de facturación y alertas de vencimiento
5. Implementar HU-28: Reintento diferido 24/48h
6. Implementar HU-29: Consulta real de estatus SAT
7. Implementar HU-30: Alertas de no deducibilidad
8. Implementar HU-33: Cola de casos manuales y consola del operador
9. Implementar HU-34: Canarios diarios por portal
10. Conectar Google Drive/Sheets OAuth real (HU-11, HU-12, HU-18, HU-20)
11. Playwright real para navegación de portales (HU-07)
12. Descarga real de XML/PDF (HU-10)
13. Rotar token de Telegram expuesto en historial de git
14. Commit y push a GitHub