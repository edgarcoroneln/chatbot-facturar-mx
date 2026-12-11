#!/bin/bash
# Script de inicio del Asistente de Facturación CFDI (México)
# Ejecutar desde la carpeta del proyecto

set -e

echo "========================================"
echo "  Asistente de Facturación CFDI (México)"
echo "========================================"
echo ""

# Verificar que existe el .env
if [ ! -f .env ]; then
    echo "❌ Archivo .env no encontrado. Copia .env.example a .env y configúralo."
    echo "   cp .env.example .env"
    exit 1
fi

# Cargar variables de entorno
export $(grep -v '^#' .env | xargs)

# Verificar token de Telegram
if [ -z "$TELEGRAM_BOT_TOKEN" ] || [ "$TELEGRAM_BOT_TOKEN" = "tu_token_de_bot_aqui" ]; then
    echo "❌ TELEGRAM_BOT_TOKEN no está configurado en .env"
    exit 1
fi

echo "✅ Token de Telegram configurado"
echo "✅ Modo: $TELEGRAM_MODE"
echo "✅ Base de datos: $DB_PATH"

# Verificar que el binario exista
if [ ! -f ./asistente-facturacion ]; then
    echo "🔨 Compilando binario..."
    go build -o asistente-facturacion ./cmd/internal
fi

echo "✅ Binario listo"

# Verificar Ollama (opcional)
if command -v ollama &> /dev/null; then
    if ollama list 2>/dev/null | grep -q "llama3.2"; then
        echo "✅ Ollama con llama3.2 disponible"
    else
        echo "⚠️  Ollama está instalado pero no tiene llama3.2. Ejecuta: ollama pull llama3.2:3b"
    fi
else
    echo "⚠️  Ollama no está instalado. El sistema funcionará con extracción manual de datos."
fi

# Configurar Playwright Browsers Path (macOS)
export PLAYWRIGHT_BROWSERS_PATH="/Users/ecoronel/Library/Caches/ms-playwright"
echo "✅ Playwright Browsers Path: $PLAYWRIGHT_BROWSERS_PATH"

echo ""
echo "🚀 Iniciando bot de Telegram..."
echo "   Presiona Ctrl+C para detener"
echo "========================================"
echo ""

# Ejecutar el bot
./asistente-facturacion
