---
project: "asistente facturación"
date: "2026-12-10"
author_human: "Edgar Coronel"
agent: "Claude Code"
model: "nemotron-3.5-super-vl-120b-a12b"
session_duration: "2h"
tags: [devlog, go, hexagonal, esqueleto, docker]
---

# DevLog — 2026-12-10 — Esqueleto Go con arquitectura hexagonal

## Qué se hizo
- Creada estructura de carpetas Go con arquitectura hexagonal (ports & adapters):
  - `cmd/internal/main.go` — punto de entrada, wiring de dependencias
  - `internal/core/domain/` — entidades: Factura, Comercio, UsuarioEmisor, EstadoFactura
  - `internal/core/ports/` — interfaces: repositorios, servicios externos (Telegram, Drive, Sheets, Correo, Playwright, LLM)
  - `internal/core/services/` — casos de uso: FacturacionService, OnboardingService
  - `api/infrastructure/` — adaptadores concretos: telegram, sqlite, playwright, googledrive, googlesheets, smtp
- Creado `Dockerfile` (multi-stage: builder + alpine con Chromium para Playwright)
- Creado `docker-compose.yml` con volumen persistente para SQLite
- Creado `.env.example` con todas las variables de entorno (Telegram, Google APIs, SMTP, LLM múltiple)
- Actualizado `go.mod` con dependencias (go-sqlite3, telegram-bot-api, google APIs, oauth2)
- Modo polling para desarrollo local; webhook listo para producción en VPS
- NOTA: Go no está instalado en este entorno, no se pudo compilar. Verificar en máquina local con `go build ./...`

## Decisiones autónomas del agente
- Arquitectura hexagonal: dominio independiente de infraestructura, fácil de probar y mantener
- SQLite con volumen Docker para persistencia local
- Playwright headless con Chromium en contenedor (no Computer Use API de Google, para costo mínimo)
- LLM múltiple: Ollama local primario, Gemini como frontera solo si es estrictamente necesario
- Multi-stage Dockerfile para imagen ligera en producción

## Correcciones manuales
- Corregido import de `time` en sqlite.go
- Conectados los servicios de dominio al bot de Telegram mediante `SetServicios`

## Próximos pasos
- Probar compilación en máquina local: `go build ./...`
- Probar en Docker: `docker-compose up --build`
- Implementar LLM service (Ollama + Gemini)
- Implementar handlers de Telegram (comandos /start, /config, recepción de fotos)
- Implementar Playwright real para navegación de portales
- Implementar Google Drive/Sheets OAuth
- Crear issues en GitHub a partir de las 20 HUs
