# Plan de Pruebas Intensivas QA & UAT — Bot Telegram CFDI

> **Objetivo:** Validar el bot end-to-end antes de que el usuario lo pruebe. Metodología iterativa QA + UAT en 7 ciclos.
> **Rama:** `feat/mvp-comercial` | **Estado:** Código compilado y tests pasando

---

## 0. Requisitos Previos (Criterios de Entrada Global)

- [ ] `go build ./...` sin errores
- [ ] `go test ./...` pasando
- [ ] Ollama corriendo con `llama3.2:3b` y `llava:7b`
- [ ] Token de Telegram nuevo (de @BotFather, rotado)
- [ ] Archivo `.env` configurado (ver guía de levantamiento)
- [ ] Chrome/Chromium para Playwright (opcional en ciclos 1-3)

---

## 1. Ciclo 1 — Smoke Test

| ID | Caso | Paso | Resultado esperado |
|----|------|------|-------------------|
| S-01 | Bot arranca | `go run ./cmd/internal` | Logs: "Iniciando Asistente Facturación CFDI", "Modo polling activado" |
| S-02 | Comando /start | Enviar `/start` por Telegram | Menú principal con 6 botones |
| S-03 | Comando /config | Enviar `/config` | Inicia flujo de 7 pasos (RFC, Nombre, Régimen, CP, Correo, Drive, Sheets) |
| S-04 | Comando /estado | Enviar `/estado` | Muestra conteo de facturas por estado |
| S-05 | Comando /comercios | Enviar `/comercios` | Muestra catálogo (vacío inicialmente) |
| S-06 | Comando /ayuda | Enviar `/ayuda` | Muestra texto de ayuda |

**Criterio de salida:** Todos los casos S-01 a S-06 pasan.

---

## 2. Ciclo 2 — Onboarding y Multiusuario (HU-16 a HU-21)

| ID | Caso | Paso | Resultado esperado |
|----|------|------|-------------------|
| O-01 | Configurar RFC válido | Enviar RFC `XEXX010101000` | Aceptado, pide nombre |
| O-02 | Configurar RFC inválido | Enviar `ABC` | Rechazado con mensaje de error |
| O-03 | Configurar CP inválido | Enviar `1234` | Rechazado (debe ser 5 dígitos) |
| O-04 | Completar onboarding | Llenar 7 pasos | "Configuración completada" |
| O-05 | Comando /privacidad | Enviar `/privacidad` | Muestra aviso de privacidad |
| O-06 | Aceptar privacidad | Botón "Aceptar privacidad" | Consentimiento registrado |
| O-07 | Comando /mis_datos | Enviar `/mis_datos` | Muestra datos fiscales registrados |
| O-08 | Comando /plan | Enviar `/plan` | Muestra plan actual y cuota |
| O-09 | Multiusuario | Dos chat_ids diferentes | Datos aislados por tenant |

**Criterio de salida:** Onboarding completo, privacidad aceptada, aislamiento por chat_id.

---

## 3. Ciclo 3 — Facturación de Ticket (HU-01 a HU-10)

| ID | Caso | Paso | Resultado esperado |
|----|------|------|-------------------|
| F-01 | Enviar foto de ticket | Enviar imagen JPG/PNG | "Foto recibida. Procesando ticket..." |
| F-02 | Enviar PDF de ticket | Enviar documento .pdf | "PDF recibido. Procesando ticket..." |
| F-03 | Datos incompletos | Ticket sin RFC legible | Pide ticket legible o datos faltantes |
| F-04 | Comercio nuevo | Ticket de comercio no conocido | Pide URL del portal de facturación |
| F-05 | Configurar comercio | Proveer portal + credenciales | Comercio guardado, facturación continúa |
| F-06 | Comercio sin portal | Ticket de comercio sin portal | Deriva a flujo de correo (HU-09) |
| F-07 | Fallo tras 2 reintentos | Portal falla 2 veces | Notificación de fallo, estado FALLIDA |
| F-08 | Reporte diario | Esperar a las 23:59 o forzar | Reporte por Telegram si hay facturas nuevas |

**Criterio de salida:** Flujo completo funciona con datos de prueba (mocks o portal real).

---

## 4. Ciclo 4 — Calidad Fiscal (HU-25, HU-29, HU-30, HU-31)

| ID | Caso | Paso | Resultado esperado |
|----|------|------|-------------------|
| Q-01 | RFC receptor inválido | Ticket con RFC de 10 caracteres | Error de prevalidación |
| Q-02 | Uso G03 para asalariado | Régimen asalariado + uso G03 | Error: G03 no válido |
| Q-03 | Ticket duplicado | Mismo comercio+monto+fecha | Detectado como duplicado |
| Q-04 | Forma de pago efectivo >$2,000 | Ticket efectivo $2,500 | Alerta de no deducibilidad |
| Q-05 | Combustible en efectivo | Ticket de gasolina pagado en efectivo | Alerta: combustible nunca en efectivo |

**Criterio de salida:** Validaciones fiscales funcionan y alertan correctamente.

---

## 5. Ciclo 5 — Seguridad y Cifrado (HU-22, HU-23)

| ID | Caso | Paso | Resultado esperado |
|----|------|------|-------------------|
| S-01 | Cifrado de contraseña | Configurar comercio con contraseña | Contraseña cifrada en SQLite (no texto plano) |
| S-02 | Borrar cuenta | Enviar `/borrar_cuenta` + confirmar | Datos eliminados (derecho al olvido) |
| S-03 | Logs sin secrets | Revisar `bot.log` | No hay contraseñas ni tokens en texto plano |
| S-04 | Sin consentimiento | Intentar facturar sin /privacidad | Bloqueado con mensaje de privacidad |

**Criterio de salida:** Credenciales cifradas, derechos ARCO funcionales, logs limpios.

---

## 6. Ciclo 6 — Tasa de Éxito (HU-26, HU-27, HU-28, HU-32, HU-33, HU-34)

| ID | Caso | Paso | Resultado esperado |
|----|------|------|-------------------|
| T-01 | CAPTCHA detectado | Simular CAPTCHA en navegación | Captura enviada por Telegram para resolución humana |
| T-02 | Plazo de facturación | Comercio con plazo 7 días | Alerta a los 3 días, 1 día y día del vencimiento |
| T-03 | Reintento diferido | Ticket no cargado en portal | Reintento programado a 24h y 48h |
| T-04 | Dominio no oficial | Portal con dominio diferente a lista blanca | Advertencia al usuario |
| T-05 | Caso manual | Factura FALLIDA tras reintentos | Aparece en cola de casos manuales |

**Criterio de salida:** Mecanismos de tasa de éxito operativos.

---

## 7. Ciclo 7 — UAT (User Acceptance Testing)

El usuario ejecuta este ciclo con su propio equipo:

| ID | Caso | Paso | Resultado esperado |
|----|------|------|-------------------|
| U-01 | Flujo completo real | Enviar ticket real de su comercio | CFDI generada, XML/PDF en Drive |
| U-02 | Registro en Sheets | Verificar hoja de Google Sheets | Fila con datos de la factura |
| U-03 | Reporte diario | Verificar reporte a las 23:59 | Mensaje con resumen del día |
| U-04 | Cambio de plan | Solicitar cambio de plan | Cuota actualizada |
| U-05 | Prueba de recuperación | Factura fallada → intervención manual | Resolución y notificación |

**Criterio de salida:** Usuario aprueba el MVP Comercial para uso piloto.

---

## 8. Registro de Defectos

| ID | Ciclo | Caso | Descripción | Severidad | Estado |
|----|-------|------|-------------|-----------|--------|
| | | | | | |

---

## 9. Criterios de Aprobación para MVP Comercial

- [ ] Ciclos 1-6 pasan al 100%
- [ ] Ciclo 7 (UAT) aprobado por el usuario
- [ ] Token de Telegram rotado
- [ ] No hay defects críticos abiertos
- [ ] Documentación de DevLog actualizada
