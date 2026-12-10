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
- Pendiente: preguntas de descubrimiento del requerimiento (una por una)
