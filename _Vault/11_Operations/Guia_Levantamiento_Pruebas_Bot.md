# Guía de Levantamiento y Pasos de Prueba — Bot Telegram CFDI

> **Para:** Usuario (Edgar Coronel)
> **Rama:** `feat/mvp-comercial`
> **Estado:** Código listo, tests pasando, servicios para levantar localmente

---

## 0. Nota Importante

El token de Telegram anterior (`9086632354:...`) estuvo expuesto en historial de git. **Debes rotarlo en @BotFather** antes de iniciar cualquier prueba. Luego configúralo en tu `.env`.

El código **sí tiene commits** en la rama `feat/mvp-comercial` (2 commits realizados hoy). Todo vive localmente.

---

## 1. Paso a Paso para Levantar los Servicios

### 1.1 Clonar o verificar la rama
```bash
cd "/Users/ecoronel/Documents/GitHub/asistente facturación"
git checkout feat/mvp-comercial
git pull origin feat/mvp-comercial  # si hay remoto
```

### 1.2 Configurar el archivo `.env`
Copia `.env.example` a `.env` y edita los valores mínimos:

```bash
cp .env.example .env
```

Edita `.env` con al menos estas variables:
```env
TELEGRAM_BOT_TOKEN=TU_TOKEN_NUEVO_DE_BOTFATHER
TELEGRAM_CHAT_ID=TU_CHAT_ID
TELEGRAM_MODE=polling
LLM_PRIMARIO_URL=http://localhost:11434
LLM_PRIMARIO_MODEL=llama3.2:3b
LLM_FRONTERA_SOLO_SI_ESTRICTAMENTE_NECESARIO=true
PLAYWRIGHT_BROWSERS_PATH=/Users/ecoronel/Library/Caches/ms-playwright
HEADLESS=true
DB_PATH=./data/asistente.db
ENCRYPTION_KEY=una_clave_de_exactamente_32_bytes_aqui
```

**IMPORTANTE:** `ENCRYPTION_KEY` debe tener exactamente 32 caracteres (bytes).

### 1.3 Instalar dependencias de Go
```bash
go mod tidy
```

### 1.4 Iniciar Ollama (modelos LLM)
En otra terminal, asegúrate de que Ollama esté corriendo:
```bash
ollama serve
```

Y descarga los modelos necesarios:
```bash
ollama pull llama3.2:3b
ollama pull llava:7b
```

Verifica que respondan:
```bash
ollama list
```

### 1.5 Compilar y ejecutar el bot
```bash
go build ./...
go run ./cmd/internal
```

Verás logs como:
```
Iniciando Asistente Facturación CFDI (México) - MVP Comercial
Modo polling activado (local)
Ollama conectado correctamente
Bot de Telegram iniciado en modo polling. Esperando mensajes...
```

El bot quedará esperando mensajes. No cierres esta terminal.

---

## 2. Pasos de Prueba para el Usuario (UAT)

Abre Telegram y busca tu bot (por el token que configuraste). Envía los comandos en este orden:

### Paso A: Onboarding (HU-16 a HU-20, HU-21, HU-22)
1. `/start` → Menú principal
2. `/config` → Flujo de 7 pasos: RFC, Nombre, Régimen, CP, Correo, Drive ID, Sheets ID
3. `/privacidad` → Lee el aviso de privacidad
4. Botón "✅ Aceptar privacidad" → Registra consentimiento
5. `/mis_datos` → Verifica que tus datos se guardaron correctamente
6. `/plan` → Verifica tu plan actual (gratis, 3 cuotas)

### Paso B: Facturación de Ticket (HU-01 a HU-10)
7. Envía una **foto de ticket** (JPG/PNG) por Telegram
8. Si es un **comercio nuevo**, el bot te pedirá la URL del portal y credenciales
9. Espera a que procese. Deberías recibir:
   - "✅ Ticket recibido y en proceso de facturación."
   - O "✅ Factura CFDI generada correctamente: [Comercio] - $[Monto]"

### Paso C: Verificación de Seguridad (HU-23)
10. Verifica que la contraseña del comercio **no aparece en texto plano** en los logs (`bot.log`)
11. `/borrar_cuenta` → Confirma borrado → Tus datos se eliminan

### Paso D: Estado y Comercios
12. `/estado` → Muestra conteo de facturas por estado
13. `/comercios` → Muestra catálogo de comercios aprendidos

### Paso E: Reporte Diario (HU-14)
14. Si es después de las 23:59 CDMX y hay facturas nuevas, recibirás el reporte automático.
    O puedes forzar revisando manualmente.

---

## 3. Qué Verificar en Cada Paso

| Paso | Qué buscar |
|------|-----------|
| Onboarding | Sin errores, RFC válido aceptado, CP de 5 dígitos |
| Privacidad | Mensaje de aviso, botón de aceptación funcional |
| Ticket foto | Bot reconoce la imagen, intenta extraer datos |
| Comercio nuevo | Te pide portal y credenciales, los guarda |
| Factura exitosa | Recibes confirmación con nombre de comercio y monto |
| Seguridad | No hay contraseñas en `bot.log`, credenciales cifradas |
| Borrar cuenta | Datos eliminados, puedes registrarte de nuevo |

---

## 4. Si Algo Falla

1. Revisa los logs en la terminal donde ejecutaste `go run`
2. Revisa `bot.log` si se generó
3. Verifica que Ollama esté corriendo: `ollama list`
4. Verifica que el token de Telegram sea el nuevo (rotado)
5. Confirma que `ENCRYPTION_KEY` tiene exactamente 32 caracteres

---

## 5. Comandos Útiles del Bot

| Comando | Descripción |
|---------|-------------|
| `/start` | Menú principal |
| `/config` | Configurar datos fiscales y Drive/Sheets |
| `/estado` | Estado de facturas (pendientes, completadas, fallidas) |
| `/comercios` | Catálogo de comercios aprendidos |
| `/ayuda` | Texto de ayuda |
| `/privacidad` | Aviso de privacidad y consentimiento |
| `/mis_datos` | Ver tus datos registrados |
| `/plan` | Ver plan actual y cuota restante |
| `/borrar_cuenta` | Eliminar tu cuenta (derecho al olvido) |

---

## 6. Después de las Pruebas

Cuando termines de probar:
1. Detén el bot (`Ctrl+C` en la terminal)
2. Rotar el token de Telegram en @BotFather si se usó durante pruebas
3. Reportar cualquier defecto encontrado
4. Si todo pasa, el MVP Comercial está listo para piloto
