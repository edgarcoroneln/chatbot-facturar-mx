---
project: "asistente facturación"
date: "2026-12-10"
status: "Iniciando"
---

# Current Build Target — asistente facturación

## Qué estamos construyendo ahora
Sistema de facturación CFDI (México) que recibe tickets y PDFs (por Telegram, futuro app de escritorio o web), genera facturas CFDI de acuerdo con la ley mexicana, navega autónomamente los sitios web de comercios (Playwright / Chrome DevTools / Google Computer Use API), envía facturas por correo cuando no hay portal, descarga XML y PDF organizados en Google Drive, los categoriza y nombra, y registra todo en Google Sheets.

Arquitectura: hexagonal en Go, contenedores Docker, agente configurable con múltiples LLMs (costo mínimo, modelo de frontera solo si es estrictamente necesario).

## Entregable inmediato
Diagrama BPMN que mapee procesos de comunicación, tools, actores, etc.

## Estado actual
- Carpeta creada: `/Users/ecoronel/Documents/GitHub/asistente facturación`
- Estructura de Vault aplicada
- CLAUDE.md creado
- Preguntas de descubrimiento respondidas (8 preguntas):
  1. Interfaz: Telegram (celular)
  2. Catálogo comercios: se aprende de los tickets, no predefinido
  3. Credenciales: el agente las solicita al usuario por comercio nuevo
  4. CFDI: los portales ya emiten CFDI timbrado (solo descarga)
  5. Google Drive: el dueño proporciona la carpeta, agente la usa
  6. Correo: sí, para comercios sin portal
  7. Stack: Go hexagonal + Playwright headless + Ollama local + Gemini frontera
  8. Persistencia: SQLite local en contenedor Docker
- Configuración inicial (onboarding) agregada al alcance:
  - Datos fiscales del usuario emisor (RFC, nombre, régimen, CP)
  - Carta de situación fiscal del SAT (opcional, auto-extracción)
  - Configuración Google Drive (carpeta destino, OAuth)
  - Configuración Google Sheets (registro de facturas)
  - Configuración Telegram Bot (token, chat_id)
- Stack decidido y documentado en ADR-001
- Diagrama BPMN creado: `_Vault/13_Reports/asistente_facturacion.bpmn` (3 procesos: Facturación CFDI, Reporte Ejecutivo Diario, Configuración Inicial; 55 sequence flows)
- Versión Mermaid: `_Vault/13_Reports/BPMN_diagrama.md`
- Historias de Usuario: 15 originales + 5 de configuración inicial = 20 HUs (75 story points)
- Esqueleto Go hexagonal implementado:
  - cmd/internal/main.go (wiring de dependencias)
  - internal/core/domain/ (entidades: Factura, Comercio, UsuarioEmisor, EstadoFactura)
  - internal/core/ports/ (interfaces de repositorios y servicios externos)
  - internal/core/services/ (FacturacionService, OnboardingService)
  - api/infrastructure/ (adaptadores: telegram, sqlite, playwright, googledrive, googlesheets, smtp)
  - Dockerfile (multi-stage, builder + alpine con Chromium)
  - docker-compose.yml (volumen persistente SQLite)
  - .env.example (todas las variables de entorno)
  - go.mod (dependencias listas)
- Modo polling para desarrollo local; webhook listo para producción en VPS
- NOTA: Go no instalado en este entorno, verificar compilación localmente con `go build ./...`
- Repositorio GitHub: https://github.com/edgarcoroneln/chatbot-facturar-mx.git (push pendiente)
