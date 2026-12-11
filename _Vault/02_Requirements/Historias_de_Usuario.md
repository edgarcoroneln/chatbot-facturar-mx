# Historias de Usuario — asistente facturación CFDI

> Origen: Diagrama BPMN en `_Vault/13_Reports/asistente_facturacion.bpmn` y `_Vault/13_Reports/BPMN_diagrama.md`
> Stack: Go (hexagonal), Playwright headless, Ollama local, Gemini (frontera), SQLite, Google Drive/Sheets, Telegram, SMTP/Gmail API

---

## HU-01 — Recepción de ticket por Telegram

**Como** usuario del chat de Telegram  
**Quiero** enviar una foto o PDF de un ticket al bot  
**Para** iniciar el proceso de facturación CFDI de ese comercio

### Criterios de aceptación
- [ ] El bot recibe archivos de imagen (JPG, PNG) y PDF por Telegram
- [ ] El bot confirma recepción al usuario
- [ ] El archivo se pasa al agente para extracción de datos
- [ ] Si el archivo no es legible, se informa al usuario

### Prioridad: Alta
### Story points: 3
### Nodo BPMN: `recepcion_ticket` (Receive Task)

---

## HU-02 — Extracción de datos del ticket

**Como** agente de facturación  
**Quiero** extraer automáticamente los datos del ticket (RFC, nombre del comercio, monto, fecha, productos, correo si aplica)  
**Para** tener la información necesaria para generar la CFDI

### Criterios de aceptación
- [ ] Extracción usando LLM local (Ollama) para clasificación y extracción simple
- [ ] Se extrae: RFC cliente, nombre cliente, monto total, fecha, lista de productos, nombre comercio, correo electrónico si está impreso
- [ ] Costo mínimo: solo se usa Gemini si el modelo local no puede interpretar el ticket
- [ ] Los datos extraídos se pasan al siguiente paso de validación

### Prioridad: Alta
### Story points: 5
### Nodo BPMN: `extraccion_datos` (Service Task)

---

## HU-03 — Validación de datos extraídos

**Como** agente de facturación  
**Quiero** validar que los datos extraídos del ticket sean completos y correctos  
**Para** no intentar facturar con información faltante

### Criterios de aceptación
- [ ] Se verifica presencia de RFC, nombre, monto y fecha
- [ ] Si faltan datos críticos, el flujo se dirige a solicitar al usuario
- [ ] Si los datos son válidos, se guarda la factura en estado PENDIENTE en SQLite

### Prioridad: Alta
### Story points: 2
### Nodo BPMN: `validacion_datos` (Exclusive Gateway)

---

## HU-04 — Solicitud de ticket legible o datos faltantes

**Como** usuario  
**Quiero** que el bot me pida un ticket más legible o los datos que faltan  
**Para** que el agente pueda continuar con la facturación

### Criterios de aceptación
- [ ] Telegram envía mensaje solicitando ticket legible o datos específicos faltantes
- [ ] El usuario puede reenviar el ticket o proporcionar los datos por chat
- [ ] El flujo regresa a recepción una vez el usuario responde

### Prioridad: Media
### Story points: 2
### Nodo BPMN: `solicitar_ticket` (Send Task)

---

## HU-05 — Catálogo de comercios aprendido

**Como** agente de facturación  
**Quiero** consultar y aprender el catálogo de comercios (nombre, portal de facturación, campos requeridos)  
**Para** navegar autónomamente los portales de comercios conocidos sin preguntar cada vez

### Criterios de aceptación
- [ ] El catálogo se persiste en SQLite local
- [ ] Si el comercio ya existe en el catálogo, se usan sus datos almacenados
- [ ] Si el comercio es nuevo, se solicita al usuario el portal y credenciales
- [ ] El agente "aprende" de cada facturación realizada y actualiza el catálogo

### Prioridad: Alta
### Story points: 5
### Nodo BPMN: `catalogo_comercio` (Exclusive Gateway), `guardar_comercio` (Service Task)

---

## HU-06 — Solicitud de credenciales de comercio nuevo

**Como** usuario  
**Quiero** proporcionar al agente el portal de facturación y credenciales de un comercio nuevo  
**Para** que el agente pueda navegar y facturar en ese sitio

### Criterios de aceptación
- [ ] Telegram solicita al usuario la URL del portal de facturación
- [ ] Si el sitio requiere autenticación, se solicitan usuario y contraseña
- [ ] Muchos sitios permiten facturación anónima (sin credenciales)
- [ ] Los datos se guardan en el catálogo de SQLite para futuras facturas

### Prioridad: Alta
### Story points: 3
### Nodo BPMN: `solicitar_credenciales` (Send Task)

---

## HU-07 — Navegación autónoma del portal del comercio

**Como** agente de facturación  
**Quiero** navegar el portal web del comercio con Playwright headless  
**Para** llenar el formulario de facturación y generar la CFDI timbrada

### Criterios de aceptación
- [ ] Navegación headless con Chromium en contenedor Docker
- [ ] Se llenan los campos extraídos del ticket (RFC, nombre, monto, etc.)
- [ ] Se detecta si el comercio generó la CFDI y la timbró
- [ ] Si el comercio no tiene portal, se deriva al flujo de correo electrónico

### Prioridad: Alta
### Story points: 8
### Nodo BPMN: `navegar_portal` (Service Task)

---

## HU-08 — Reintentos automáticos de navegación

**Como** agente de facturación  
**Quiero** reintentar automáticamente la navegación si falla  
**Para** manejar errores temporales de red o del portal del comercio

### Criterios de aceptación
- [ ] Máximo 2 reintentos automáticos
- [ ] Si falla el primer intento, se espera un breve intervalo y se reintenta
- [ ] Si falla el segundo intento, se notifica al usuario
- [ ] Cada intento se registra en SQLite con su estado

### Prioridad: Media
### Story points: 3
### Nodo BPMN: `reintento_1`, `reintento_2` (Service Tasks), `reintento_1_resultado`, `reintento_2_resultado` (Gateways)

---

## HU-09 — Solicitud de factura por correo electrónico

**Como** usuario con un comercio que no tiene portal  
**Quiero** que el agente envíe un correo solicitando la factura  
**Para** obtener el CFDI de comercios sin portal web de facturación

### Criterios de aceptación
- [ ] Se envía correo mediante SMTP / Gmail API
- [ ] El correo incluye los datos del ticket y solicitud de factura CFDI
- [ ] Se espera respuesta del comercio con XML y PDF adjuntos
- [ ] Si no hay respuesta, se notifica al usuario

### Prioridad: Media
### Story points: 5
### Nodo BPMN: `enviar_correo` (Service Task), `correo_respuesta` (Exclusive Gateway)

---

## HU-10 — Descarga de XML y PDF

**Como** agente de facturación  
**Quiero** descargar el XML y PDF de la factura generada  
**Para** almacenarlos y entregarlos al usuario

### Criterios de aceptación
- [ ] Descarga del XML timbrado desde el portal del comercio
- [ ] Descarga del PDF de la factura desde el portal del comercio
- [ ] Si vino por correo, se descargan los adjuntos recibidos
- [ ] Los archivos se pasan al flujo de almacenamiento

### Prioridad: Alta
### Story points: 3
### Nodo BPMN: `descargar_archivos` (Service Task)

---

## HU-11 — Almacenamiento en Google Drive

**Como** usuario  
**Quiero** que el XML y PDF se guarden en mi Google Drive, organizados por mes y nombrados correctamente  
**Para** tener un respaldo ordenado de mis facturas

### Criterios de aceptación
- [ ] El agente usa la carpeta de Google Drive que el dueño proporcionó
- [ ] Los archivos se organizan en carpetas por mes (ej. `2026-12_Diciembre`)
- [ ] Nombrado: `Comercio_Fecha_RFC.xml` y `Comercio_Fecha_RFC.pdf`
- [ ] Se usa Google Drive API con autenticación del dueño

### Prioridad: Alta
### Story points: 5
### Nodo BPMN: `subir_drive` (Service Task)

---

## HU-12 — Registro en Google Sheets

**Como** usuario  
**Quiero** que cada factura quede registrada en una hoja de Google Sheets  
**Para** llevar un control mensual automático de mis facturas

### Criterios de aceptación
- [ ] Se registra: comercio, monto, fecha, RFC, estatus, link a Drive
- [ ] El registro se hace tras subir los archivos a Drive
- [ ] La hoja de cálculo es la que el dueño ya tiene o se crea automáticamente
- [ ] Cada fila representa una factura con su estatus actual

### Prioridad: Alta
### Story points: 5
### Nodo BPMN: `registrar_sheets` (Service Task)

---

## HU-13 — Notificación de fallo tras 2 reintentos

**Como** usuario  
**Quiero** que el bot me avise por Telegram si una factura falló después de 2 reintentos  
**Para** poder revisar manualmente el comercio o proporcionar una alternativa

### Criterios de aceptación
- [ ] Telegram envía mensaje indicando fallo tras 2 reintentos
- [ ] Se solicita al usuario que revise manualmente o pase una solución/alternativa
- [ ] La factura queda en estado FALLIDA en SQLite esperando intervención

### Prioridad: Media
### Story points: 3
### Nodo BPMN: `notificar_fallo` (Send Task), `espera_manual` (Intermediate Catch Event)

---

## HU-14 — Reporte ejecutivo diario por Telegram

**Como** usuario  
**Quiero** recibir un reporte ejecutivo diario por Telegram con el estatus de las facturas del día  
**Para** tener visibilidad de qué se facturó y qué falló

### Criterios de aceptación
- [ ] Se ejecuta diariamente a las 23:59 CDMX (cron)
- [ ] Solo se envía si hay facturas nuevas ese día
- [ ] El reporte incluye: comercio, monto, fecha, estatus (completada, fallida, pendiente)
- [ ] Si no hay facturas nuevas, no se envía ningún mensaje

### Prioridad: Media
### Story points: 3
### Nodo BPMN: Proceso `Reporte_Ejecutivo_Diario` (start event cron, send task `enviar_reporte`)

---

## HU-15 — Persistencia de estado en SQLite

**Como** sistema de facturación  
**Quiero** persistir el estado de cada factura y el catálogo de comercios en SQLite local  
**Para** mantener trazabilidad y aprendizaje entre sesiones

### Criterios de aceptación
- [ ] Base de datos SQLite dentro del contenedor Docker con volumen persistente
- [ ] Tabla de facturas: id, comercio, rfc, monto, fecha, estatus, fecha_creacion, fecha_actualizacion, link_drive
- [ ] Tabla de comercios: nombre, portal_url, requiere_credenciales, usuario, contrasena (encriptado), campos_formulario
- [ ] Los estados son: PENDIENTE, COMPLETADA, FALLIDA, ESPERANDO_USUARIO

### Prioridad: Alta
### Story points: 5
### Nodo BPMN: `guardar_estado`, `guardar_comercio`, `consultar_catalogo` (Service Tasks)

---

## Resumen de esfuerzo estimado

| HU | Título | Prioridad | Story Points |
|----|--------|-----------|--------------|
| HU-01 | Recepción de ticket por Telegram | Alta | 3 |
| HU-02 | Extracción de datos del ticket | Alta | 5 |
| HU-03 | Validación de datos extraídos | Alta | 2 |
| HU-04 | Solicitud de ticket legible | Media | 2 |
| HU-05 | Catálogo de comercios aprendido | Alta | 5 |
| HU-06 | Solicitud de credenciales | Alta | 3 |
| HU-07 | Navegación autónoma del portal | Alta | 8 |
| HU-08 | Reintentos automáticos | Media | 3 |
| HU-09 | Solicitud por correo electrónico | Media | 5 |
| HU-10 | Descarga de XML y PDF | Alta | 3 |
| HU-11 | Almacenamiento en Google Drive | Alta | 5 |
| HU-12 | Registro en Google Sheets | Alta | 5 |
| HU-13 | Notificación de fallo | Media | 3 |
| HU-14 | Reporte ejecutivo diario | Media | 3 |
| HU-15 | Persistencia en SQLite | Alta | 5 |
| **Total** | | | **57** |

---

## Siguientes pasos sugeridos

1. Crear issues en GitHub para cada HU
2. Implementar esqueleto Go con arquitectura hexagonal (`cmd/internal`, `api/infrastructure`)
3. Crear `Dockerfile` y `docker-compose.yml`
4. Configurar variables de entorno (`.env.example`) para Telegram, Google APIs, SMTP
5. Implementar HU-15 (SQLite) como base, luego HU-01 y HU-02
