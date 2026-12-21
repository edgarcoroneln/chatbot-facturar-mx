---
project: "asistente facturación"
date: "2026-12-16"
status: "En progreso — MVP Comercial"
---

# Current Build Target — asistente facturación

## Qué estamos construyendo ahora
Sistema de facturación CFDI (México) que recibe tickets y PDFs (por Telegram, futuro app de escritorio o web), genera facturas CFDI de acuerdo con la ley mexicana, navega autónomamente los sitios web de comercios (Playwright / Chrome DevTools / Google Computer Use API), envía facturas por correo cuando no hay portal, descarga XML y PDF organizados en Google Drive, los categoriza y nombra, y registra todo en Google Sheets.

Arquitectura: hexagonal en Go, contenedores Docker, agente configurable con múltiples LLMs (costo mínimo, modelo de frontera solo si es estrictamente necesario).

## Entregable inmediato
Implementar HU-51 (cuentas en portales que exigen registro) y HU-52 (Drive y Sheets reales con OAuth del usuario), cerrar la rama `feat/recetas-ticket` con PR a `main`, y preparar pruebas UAT del ciclo 7.

## Estado actual
- Carpeta creada: `/Users/ecoronel/Documents/GitHub/asistente facturación`
- Estructura de Vault aplicada
- CLAUDE.md creado
- Preguntas de descubrimiento respondidas (8 preguntas)
- Configuración inicial (onboarding) agregada al alcance
- Stack decidido y documentado en ADR-001
- Diagrama BPMN creado: `_Vault/13_Reports/asistente_facturacion.bpmn` (3 procesos; 55 sequence flows)
- Versión Mermaid: `_Vault/13_Reports/BPMN_diagrama.md`
- Historias de Usuario: HU-01 a HU-15 (originales) + HU-16 a HU-20 (configuración inicial) + HU-21 a HU-40 (MVP comercial) + HU-51 y HU-52 (registradas en `_Vault/02_Requirements/Historias_de_Usuario.md`)
- Esqueleto Go hexagonal implementado:
  - cmd/internal/main.go (wiring de dependencias, ServiceFactory por tenant)
  - internal/core/domain/ (entidades: Factura, Comercio, UsuarioEmisor, EstadoFactura, RecetaPortal, CuentaPortal)
  - internal/core/ports/ (interfaces de repositorios, servicios externos, RecetaRepository, EjecutorRecetas, GrabadorRecetas, AgenteNavegador)
  - internal/core/services/ (FacturacionService, OnboardingService, Recetas, FacturacionRecetas, CuentasPortal, ticket_datos)
  - api/infrastructure/ (adaptadores: telegram, sqlite, playwright, portales/g500, ocr, pdftexto, smtp; stubs googledrive/googlesheets pendientes de reemplazo real)
  - Dockerfile (multi-stage, builder + alpine con Chromium)
  - docker-compose.yml (volumen persistente SQLite)
  - .env.example (todas las variables de entorno)
  - go.mod (dependencias listas)
- Motor de recetas para portales implementado (rama feat/recetas-ticket, commit e37e357): RecetaDesdeGrabacion, VariablesDeReceta, RecetaCompleta, DescribirReceta, navegación con receta, modo Enséñame/IA/manual, CAPTCHA con espera de 5 min
- Lectura de tickets (OCR/PDF): ticket_datos.go, ocr.go, pdftexto.go, flujo confirmar_ticket en Telegram
- Multiusuario (tenant por usuario, HU-21): tenant_id en todas las tablas, filtrado por tenant, getServiciosParaChat por chat_id
- Seguridad (V-01 a V-05): ENCRYPTION_KEY obligatoria (32 bytes), lista blanca de chat_ids, rate limiting 30 msg/min, credenciales cifradas AES-256-GCM
- Modo polling para desarrollo local; webhook listo para producción en VPS
- Go instalado en este entorno: go1.27.5 darwin/arm64. `go build ./...` y `go test ./... -count=1` pasan (exit 0)
- Repositorio GitHub: https://github.com/edgarcoroneln/chatbot-facturar-mx.git
- Rama actual: main (commit 8a4d682, PR #2 mergeado y push a origin/main hecho; feat/recetas-ticket eliminada)
- Próximo: rotar token de Telegram (pendiente de usuario), definir ENCRYPTION_KEY (32 bytes) en .env, ejecutar UAT ciclo 7, implementar HU-24 y HU-27/28

## Pendientes críticos (seguridad)
- Rotar token de Telegram en @BotFather (estuvo en historial de git) — pendiente de usuario
- Usuario definir `ENCRYPTION_KEY` de exactamente 32 bytes en `.env` (la app no arranca sin ella)
