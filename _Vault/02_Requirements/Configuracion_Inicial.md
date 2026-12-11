# Configuración Inicial — Historias de Usuario (Onboarding)

> Estas historias faltaban en el alcance inicial. Son previas a cualquier facturación y configuran al usuario emisor, Google Drive y el bot de Telegram.

---

## HU-16 — Registro de datos fiscales del usuario (emisor)

**Como** usuario del sistema  
**Quiero** registrar mis datos fiscales una sola vez  
**Para** que el agente los use al generar/solicitar las CFDI en mi nombre

### Datos requeridos
- RFC (con homoclave)
- Nombre o razón social
- Régimen fiscal (SAT)
- Código postal (domicilio fiscal)
- Correo electrónico para notificaciones

### Criterios de aceptación
- [ ] El bot de Telegram solicita estos datos al iniciar el sistema por primera vez
- [ ] Los datos se guardan en SQLite local (tabla `usuario_emisor`)
- [ ] Se valida que el RFC tenga el formato correcto de México (12 o 13 caracteres)
- [ ] El usuario puede editar sus datos fiscales en cualquier momento por Telegram
- [ ] Nunca se guardan secrets (FIEL, CSD, contraseñas) en el repo, solo en variables de entorno

### Prioridad: Alta
### Story points: 3

---

## HU-17 — Carga de carta de situación fiscal (opcional)

**Como** usuario  
**Quiero** subir mi carta de situación fiscal del SAT  
**Para** que el agente extraiga mis datos fiscales automáticamente y no tenga que teclearlos

### Criterios de aceptación
- [ ] El usuario puede enviar PDF de la carta de situación fiscal por Telegram
- [ ] El agente extrae: RFC, nombre, régimen fiscal, código postal, fecha de alta
- [ ] Los datos extraídos se prellenan en el registro del usuario (HU-16)
- [ ] El usuario confirma o corrige los datos antes de guardarlos
- [ ] Si no se sube la carta, el flujo continua con captura manual

### Prioridad: Media
### Story points: 5

---

## HU-18 — Configuración inicial de Google Drive

**Como** usuario  
**Quiero** indicar al agente en qué carpeta de Google Drive guardar mis facturas  
**Para** que los XML y PDF se almacenen en mi Drive, no en una carpeta genérica

### Criterios de aceptación
- [ ] El agente solicita al usuario el ID o URL de la carpeta de Google Drive destino
- [ ] Se autentica con Google Drive API usando OAuth del usuario (credenciales no se commitean)
- [ ] Se crea automáticamente la estructura de carpetas por mes (ej. `2026-12_Diciembre`)
- [ ] Se prueba escritura en la carpeta antes de continuar
- [ ] El ID de la carpeta se guarda en SQLite/Variables de entorno para uso posterior

### Prioridad: Alta
### Story points: 5

---

## HU-19 — Configuración del bot de Telegram

**Como** usuario  
**Quiero** configurar el bot de Telegram con mi token y chat_id  
**Para** recibir notificaciones y enviar tickets

### Criterios de aceptación
- [ ] Se solicita el Telegram Bot Token (de @BotFather)
- [ ] Se obtiene el chat_id del usuario para enviarle notificaciones directas
- [ ] Se prueba el envío de un mensaje de bienvenida
- [ ] El token y chat_id se guardan de forma segura (variables de entorno, no en código)

### Prioridad: Alta
### Story points: 2

---

## HU-20 — Configuración de Google Sheets (registro de facturas)

**Como** usuario  
**Quiero** indicar en qué hoja de Google Sheets registrar las facturas  
**Para** llevar el control mensual automático

### Criterios de aceptación
- [ ] El usuario proporciona el ID o URL de la hoja de cálculo de Google Sheets
- [ ] Se crean automáticamente las columnas si no existen: fecha, comercio, RFC, monto, estatus, link Drive, XML, PDF
- [ ] Se prueba escritura de una fila de prueba
- [ ] El ID de la hoja se guarda para uso posterior

### Prioridad: Alta
### Story points: 3

---

## Resumen de esfuerzo adicional

| HU | Título | Prioridad | Story Points |
|----|--------|-----------|--------------|
| HU-16 | Datos fiscales del emisor | Alta | 3 |
| HU-17 | Carta de situación fiscal | Media | 5 |
| HU-18 | Google Drive inicial | Alta | 5 |
| HU-19 | Bot de Telegram | Alta | 2 |
| HU-20 | Google Sheets inicial | Alta | 3 |
| **Subtotal** | | | **18** |

**Total revisado:** 57 (HUs originales) + 18 (configuración inicial) = **75 story points**
