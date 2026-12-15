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

---

# Historias de Usuario — MVP Comercial (HU-21 a HU-40)

> Estas historias son necesarias para alcanzar el **MVP Comercial**: el punto en que el producto puede venderse, cobrarse y operar con múltiples usuarios de forma segura, con calidad fiscal y con tasa de éxito medible.
>
> Fuentes: `_Vault/13_Reports/Mercado autofacturación CFDI México.md` (sección "Treinta funcionalidades faltantes"), BPMN y reporte de mercado (fecha de corte: 14-dic-2026).

---

## MVP Comercial — Bloque 1: Habilitación para cobrar (HU-21 a HU-24)

### HU-21 — Multiusuario (tenant por usuario)

**Como** desarrollador del producto  
**Quiero** aislar los datos de cada usuario (tenant) y permitir alta autoservicio por Telegram  
**Para** poder vender el servicio a múltiples usuarios sin que sus datos se mezclen

### Criterios de aceptación
- [ ] Cada usuario tiene su propio `tenant_id` que aísla facturas, comercios, datos fiscales, Drive y Sheets
- [ ] El flujo de onboarding (HU-16 a HU-20) se ejecuta por usuario, no global
- [ ] OAuth de Google Drive y Google Sheets es por usuario (cada uno autentica su propia cuenta)
- [ ] Los repositorios filtran por `tenant_id` en todas las consultas
- [ ] El bot identifica al usuario por `chat_id` de Telegram y lo asocia a su tenant
- Prioridad: Alta | Story points: L (más de 3 semanas) | Fase: MVP comercial

---

### HU-22 — Aviso de privacidad, consentimiento expreso, derechos ARCO y borrado de cuenta

**Como** usuario del bot  
**Quiero** leer un aviso de privacidad, dar mi consentimiento expreso y ejercer mis derechos ARCO (acceso, rectificación, cancelación, oposición)  
**Para** cumplir con la LFPDPPP 2025 y los Términos de Servicio de Telegram

### Criterios de aceptación
- [ ] Comando `/privacidad` muestra el aviso de privacidad del bot
- [ ] Al iniciar el onboarding, el usuario debe aceptar explícitamente el aviso de privacidad y el tratamiento de datos
- [ ] Comando `/mis_datos` permite al usuario ver qué información se tiene de él
- [ ] Comando `/borrar_cuenta` elimina todos los datos del usuario (facturas, comercios, credenciales, archivos en Drive/Sheets asociados)
- [ ] Política de privacidad publicada en @BotFather (descripción del bot)
- Prioridad: Alta | Story points: S (hasta 1 semana) | Fase: MVP comercial

---

### HU-23 — Cifrado por usuario de credenciales de portales y tokens OAuth

**Como** usuario  
**Quiero** que mis credenciales de portales de comercio y tokens de Google estén cifrados  
**Para** que nadie (ni el desarrollador, ni un atacante que acceda a la base de datos) pueda leerlas

### Criterios de aceptación
- [ ] Las credenciales de comercio (usuario, contraseña) se cifran antes de guardar en SQLite (AES-256 o similar)
- [ ] Los tokens OAuth de Google Drive/Sheets se cifran antes de persistir
- [ ] Las credenciales se enmascaran en logs (nunca se escriben en texto plano)
- [ ] Cada usuario tiene su propia clave de cifrado derivada de su tenant
- Prioridad: Alta | Story points: S–M | Fase: MVP comercial

---

### HU-24 — Planes, cuotas y cobro (gratis, prepago, suscripción)

**Como** usuario  
**Quiero** elegir un plan de pago y pagar por las facturas que genero  
**Para** poder usar el servicio más allá del límite gratuito

### Criterios de aceptación
- [ ] Planes definidos: Gratis (3 facturas/mes), Prepago (paquete de facturas sin vencimiento), Profesional ($119/mes, 40 facturas), Negocio ($299/mes, 120 facturas), Despacho ($899/mes, 400 facturas)
- [ ] El bot muestra los planes disponibles y el plan actual del usuario
- [ ] Integración con un proveedor de pagos externo (Stripe, Mercado Pago, etc.) para cobro recurrente o prepago
- [ ] Se genera un CFDI propio al suscriptor por su pago (factura del servicio)
- [ ] Se aplican cuotas: si el usuario excede su plan, se le notifica y se le ofrece subir de plan
- Prioridad: Alta | Story points: M (1–3 semanas) | Fase: MVP comercial

---

## MVP Comercial — Bloque 2: Calidad fiscal (HU-25, HU-29, HU-30, HU-31, HU-35, HU-36)

### HU-25 — Prevalidación del receptor contra la CSF y matriz régimen ↔ uso de CFDI

**Como** agente de facturación  
**Quiero** prevalidar que los datos del receptor (cliente) sean correctos antes de solicitar la factura al comercio  
**Para** evitar rechazos del SAT por errores CFDI 4.0 (40138, 40145, 40161)

### Criterios de aceptación
- [ ] Validar RFC del receptor contra el formato del SAT (12 o 13 caracteres, homoclave válida)
- [ ] Validar matriz régimen fiscal ↔ uso de CFDI (ej. G03 no es válido para asalariados)
- [ ] Traducir errores CFDI 40138, 40145 y 40161 a lenguaje claro para el usuario
- [ ] Si hay error de prevalidación, solicitar corrección al usuario antes de navegar al portal
- Prioridad: Alta | Story points: M | Fase: MVP comercial

---

### HU-29 — Validación del XML descargado y consulta de estatus en el SAT

**Como** agente de facturación  
**Quiero** validar que el XML descargado sea correcto y consultar su estatus en el servicio público del SAT  
**Para** entregar al usuario una factura válida y vigente

### Criterios de aceptación
- [ ] Validar campos del XML: RFC emisor, RFC receptor, régimen, CP, uso, forma de pago, método de pago, total contra el ticket
- [ ] Consultar estatus del CFDI en el servicio público del SAT sin credenciales (solo RFC y folio/UUID)
- [ ] Si el XML no coincide con el ticket, marcar la factura como requiere revisión
- Prioridad: Alta | Story points: M | Fase: MVP comercial

---

### HU-30 — Forma de pago veraz y alertas de no deducibilidad

**Como** agente de facturación  
**Quiero** registrar la forma de pago real del ticket y alertar si el gasto no es deducible  
**Para** evitar problemas fiscales al usuario (pagos en efectivo > $2,000, combustible en efectivo, etc.)

### Criterios de aceptación
- [ ] Detectar forma de pago del ticket (efectivo, tarjeta, transferencia)
- [ ] Alerta si pago en efectivo > $2,000 (Art. 27-III LISR)
- [ ] Alerta si combustible se pagó en efectivo (nunca deducible)
- [ ] Alerta si gastos médicos se pagaron en efectivo
- [ ] Guardar la forma de pago en el registro de la factura en Sheets
- Prioridad: Media | Story points: S | Fase: MVP comercial

---

### HU-31 — Detección de tickets duplicados o de terceros

**Como** sistema de facturación  
**Quiero** detectar si un ticket ya fue facturado o si pertenece a un tercero  
**Para** evitar CFDI falsos y cobros duplicados (riesgo de la reforma CFF 2026)

### Criterios de aceptación
- [ ] Detectar tickets duplicados por combinación de comercio + folio + monto + fecha
- [ ] Alertar si el RFC del comercio no coincide con el esperado
- [ ] Guardar la foto del ticket como evidencia de materialidad (véase HU-36)
- [ ] Si se detecta duplicado, notificar al usuario antes de continuar
- Prioridad: Media | Story points: S | Fase: MVP comercial

---

### HU-35 — Estructura de Drive por año/mes/RFC y columnas de Sheets enriquecidas

**Como** usuario  
**Quiero** que mis facturas estén organizadas en Drive por año/mes/RFC y que Sheets tenga columnas completas  
**Para** que mi contador pueda conciliar fácilmente

### Criterios de aceptación
- [ ] Estructura en Drive: `Año/Mes/RFC/` (ej. `2026/12_Diciembre/XEXX010101000/`)
- [ ] Nomenclatura estable: `Comercio_Fecha_RFC.xml` y `Comercio_Fecha_RFC.pdf`
- [ ] Columnas de Sheets: UUID, fecha, comercio, RFC receptor, monto, estatus, estatus SAT, forma de pago, método de pago, uso CFDI, link Drive XML, link Drive PDF, link foto ticket
- [ ] Refina las HU-11 y HU-12 existentes
- Prioridad: Media | Story points: S | Fase: MVP comercial

---

### HU-36 — Guardar la foto del ticket junto al XML y PDF como evidencia de materialidad

**Como** usuario  
**Quiero** que la foto original del ticket se guarde junto al XML y PDF  
**Para** demostrar la materialidad del gasto ante el SAT (reforma 2026)

### Criterios de aceptación
- [ ] La foto del ticket se sube a Google Drive junto al XML y PDF
- [ ] Se guarda en la misma carpeta del mes/comercio
- [ ] Se registra el link de la foto en Google Sheets
- Prioridad: Media | Story points: S | Fase: MVP comercial

---

## MVP Comercial — Bloque 3: Tasa de éxito (HU-26, HU-27, HU-28, HU-32, HU-33, HU-34)

### HU-26 — CAPTCHA con intervención humana

**Como** agente de facturación  
**Quiero** enviar el CAPTCHA al usuario por Telegram para que lo resuelva manualmente  
**Para** no violar los Términos de Servicio de los portales ni usar servicios automáticos de resolución de CAPTCHA

### Criterios de aceptación
- [ ] Cuando Playwright detecta un CAPTCHA, envía una captura de pantalla por Telegram al usuario
- [ ] El usuario responde con el texto del CAPTCHA o resuelve la imagen
- [ ] Nunca se usan servicios de terceros para resolver CAPTCHAs automáticamente
- [ ] Respaldar con un "enlace con datos precargados" como alternativa al CAPTCHA
- Prioridad: Alta | Story points: M | Fase: MVP comercial

---

### HU-27 — Plazo de facturación por comercio y alertas de vencimiento

**Como** usuario  
**Quiero** saber cuánto tiempo tengo para facturar cada ticket y recibir alertas antes de que venza  
**Para** no perder el derecho a la factura (plazos varían por comercio: 7 días Walmart, fin de mes, etc.)

### Criterios de aceptación
- [ ] El catálogo de comercios almacena el plazo de facturación por comercio
- [ ] Al recibir un ticket, calcular la fecha límite de facturación
- [ ] Enviar alerta por Telegram cuando falten 3 días y 1 día para el vencimiento
- [ ] Alerta el día del vencimiento
- Prioridad: Alta | Story points: S–M | Fase: MVP comercial

---

### HU-28 — Reintento diferido "ticket aún no cargado" a 24 y 48 h

**Como** agente de facturación  
**Quiero** reintentar la facturación automáticamente a las 24 y 48 horas si el ticket aún no aparece en el portal  
**Para** manejar el caso en que la venta tarda en reflejarse en el sistema del comercio

### Criterios de aceptación
- [ ] Si el portal indica que el ticket no está cargado, programar reintento a 24 h
- [ ] Si falla nuevamente, programar reintento a 48 h
- [ ] Cada reintento diferido se registra en SQLite
- [ ] Extiende la HU-08 (reintentos automáticos inmediatos)
- Prioridad: Media | Story points: S | Fase: MVP comercial

---

### HU-32 — Lista blanca de dominios oficiales por comercio

**Como** agente de facturación  
**Quiero** tener una lista blanca de dominios oficiales por comercio en el catálogo  
**Para** evitar sitios de phishing que imitan portales de facturación

### Criterios de aceptación
- [ ] El catálogo de comercios incluye el dominio oficial del portal (ej. `facturacion.walmart.com.mx`)
- [ ] Antes de navegar, verificar que el dominio coincida con la lista blanca
- [ ] Si el dominio no coincide, alertar al usuario y pedir confirmación manual
- Prioridad: Media | Story points: S | Fase: MVP comercial

---

### HU-33 — Cola de casos manuales y consola del operador

**Como** operador del sistema  
**Quiero** tener una consola para ver los casos que el bot no resolvió y escalarlos a humano  
**Para** ofrecer soporte con SLA de 24 h, como hacen todos los competidores

### Criterios de aceptación
- [ ] Cola de casos manuales: facturas en estado ESPERANDO_USUARIO o FALLIDA tras reintentos
- [ ] Consola del operador (endpoints HTTP o comando por Telegram) para listar y gestionar casos
- [ ] El operador puede tomar un caso, resolverlo y notificar al usuario
- [ ] SLA de 24 h visible en la consola
- Prioridad: Alta | Story points: M | Fase: MVP comercial

---

### HU-34 — Canarios diarios por portal y métricas de éxito por comercio

**Como** desarrollador del producto  
**Quiero** ejecutar canarios diarios contra los portales de los comercios principales y medir la tasa de éxito  
**Para** detectar cuando un portal cambia y romper la navegación automática

### Criterios de aceptación
- [ ] Canario diario: navegación de prueba contra cada portal del catálogo con datos de prueba
- [ ] Métricas de éxito por comercio: porcentaje de facturación automática exitosa
- [ ] Alertar si la tasa de éxito de un comercio cae por debajo de un umbral (ej. 80%)
- [ ] Tablero interno simple para ver métricas
- Prioridad: Alta | Story points: M | Fase: MVP comercial

---

## Resumen de esfuerzo estimado — MVP Comercial

### HUs originales (HU-01 a HU-15): 57 story points

### Configuración inicial (HU-16 a HU-20): 18 story points

### MVP Comercial — Bloque 1: Habilitación para cobrar

| HU | Título | Prioridad | Story Points | Fase |
|----|--------|-----------|--------------|------|
| HU-21 | Multiusuario (tenant por usuario) | Alta | L | MVP comercial |
| HU-22 | Aviso de privacidad, consentimiento, ARCO | Alta | S | MVP comercial |
| HU-23 | Cifrado de credenciales y tokens OAuth | Alta | S–M | MVP comercial |
| HU-24 | Planes, cuotas y cobro | Alta | M | MVP comercial |

### MVP Comercial — Bloque 2: Calidad fiscal

| HU | Título | Prioridad | Story Points | Fase |
|----|--------|-----------|--------------|------|
| HU-25 | Prevalidación del receptor contra CSF | Alta | M | MVP comercial |
| HU-29 | Validación XML + consulta estatus SAT | Alta | M | MVP comercial |
| HU-30 | Forma de pago veraz y alertas no deducibilidad | Media | S | MVP comercial |
| HU-31 | Detección de tickets duplicados o de terceros | Media | S | MVP comercial |
| HU-35 | Estructura Drive año/mes/RFC + columnas Sheets | Media | S | MVP comercial |
| HU-36 | Foto del ticket como evidencia de materialidad | Media | S | MVP comercial |

### MVP Comercial — Bloque 3: Tasa de éxito

### HU-26 — CAPTCHA con intervención humana

**Como** agente de facturación  
**Quiero** enviar el CAPTCHA al usuario por Telegram para que lo resuelva manualmente  
**Para** no violar los Términos de Servicio de los portales ni usar servicios automáticos de resolución de CAPTCHA

### Criterios de aceptación
- [ ] Cuando Playwright detecta un CAPTCHA, envía una captura de pantalla por Telegram al usuario
- [ ] El usuario responde con el texto del CAPTCHA o resuelve la imagen
- [ ] Nunca se usan servicios de terceros para resolver CAPTCHAs automáticamente
- [ ] Respaldar con un "enlace con datos precargados" como alternativa al CAPTCHA
- Prioridad: Alta | Story points: M | Fase: MVP comercial

### HU-27 — Plazo de facturación por comercio y alertas de vencimiento

**Como** usuario  
**Quiero** saber cuánto tiempo tengo para facturar cada ticket y recibir alertas antes de que venza  
**Para** no perder el derecho a la factura (plazos varían por comercio: 7 días Walmart, fin de mes, etc.)

### Criterios de aceptación
- [ ] El catálogo de comercios almacena el plazo de facturación por comercio
- [ ] Al recibir un ticket, calcular la fecha límite de facturación
- [ ] Enviar alerta por Telegram cuando falten 3 días y 1 día para el vencimiento
- [ ] Alerta el día del vencimiento
- Prioridad: Alta | Story points: S–M | Fase: MVP comercial

### HU-28 — Reintento diferido "ticket aún no cargado" a 24 y 48 h

**Como** agente de facturación  
**Quiero** reintentar la facturación automáticamente a las 24 y 48 horas si el ticket aún no aparece en el portal  
**Para** manejar el caso en que la venta tarda en reflejarse en el sistema del comercio

### Criterios de aceptación
- [ ] Si el portal indica que el ticket no está cargado, programar reintento a 24 h
- [ ] Si falla nuevamente, programar reintento a 48 h
- [ ] Cada reintento diferido se registra en SQLite
- [ ] Extiende la HU-08 (reintentos automáticos inmediatos)
- Prioridad: Media | Story points: S | Fase: MVP comercial

### HU-32 — Lista blanca de dominios oficiales por comercio

**Como** agente de facturación  
**Quiero** tener una lista blanca de dominios oficiales por comercio en el catálogo  
**Para** evitar sitios de phishing que imitan portales de facturación

### Criterios de aceptación
- [ ] El catálogo de comercios incluye el dominio oficial del portal (ej. `facturacion.walmart.com.mx`)
- [ ] Antes de navegar, verificar que el dominio coincida con la lista blanca
- [ ] Si el dominio no coincide, alertar al usuario y pedir confirmación manual
- Prioridad: Media | Story points: S | Fase: MVP comercial

### HU-33 — Cola de casos manuales y consola del operador (SLA 24 h)

**Como** operador del sistema  
**Quiero** tener una consola para ver los casos que el bot no resolvió y escalarlos a humano  
**Para** ofrecer soporte con SLA de 24 h, como hacen todos los competidores

### Criterios de aceptación
- [ ] Cola de casos manuales: facturas en estado ESPERANDO_USUARIO o FALLIDA tras reintentos
- [ ] Consola del operador (comandos por Telegram) para listar y gestionar casos
- [ ] El operador puede tomar un caso, resolverlo y notificar al usuario
- [ ] SLA de 24 h visible en la consola (alerta cuando un caso está por vencer)
- [ ] Los casos vencidos se marcan como VENCIDO y requieren atención prioritaria
- Prioridad: Alta | Story points: M | Fase: MVP comercial

### HU-34 — Canarios diarios y métricas de éxito por comercio

**Como** desarrollador del producto  
**Quiero** ejecutar canarios diarios contra los portales de los comercios principales y medir la tasa de éxito  
**Para** detectar cuando un portal cambia y romper la navegación automática

### Criterios de aceptación
- [ ] Canario diario: navegación de prueba contra cada portal del catálogo con datos de prueba
- [ ] Métricas de éxito por comercio: porcentaje de facturación automática exitosa
- [ ] Alertar si la tasa de éxito de un comercio cae por debajo de un umbral (ej. 80%)
- [ ] Tablero interno simple para ver métricas por comercio
- Prioridad: Alta | Story points: M | Fase: MVP comercial

| HU | Título | Prioridad | Story Points | Fase |
|----|--------|-----------|--------------|------|
| HU-26 | CAPTCHA con intervención humana | Alta | M | MVP comercial |
| HU-27 | Plazos de facturación y alertas de vencimiento | Alta | S–M | MVP comercial |
| HU-28 | Reintento diferido 24/48 h | Media | S | MVP comercial |
| HU-32 | Lista blanca de dominios oficiales | Media | S | MVP comercial |
| HU-33 | Cola de casos manuales y consola del operador | Alta | M | MVP comercial |
| HU-34 | Canarios diarios y métricas de éxito | Alta | M | MVP comercial |

**Total MVP Comercial:** 75 (originales + configuración) + ~35–45 (nuevas) = **110–120 story points**

---

## Siguientes pasos sugeridos

1. Implementar HU-21 (Multiusuario) — cambios en dominio, repositorio, servicios y bot
2. Implementar HU-22 (Privacidad/ARCO) — comandos `/privacidad`, `/mis_datos`, `/borrar_cuenta`
3. Implementar HU-23 (Cifrado) — servicio de cifrado para credenciales y tokens
4. Implementar HU-24 (Planes y cobro) — planes, cuotas, integración con proveedor de pagos
5. Implementar HU-25, HU-29, HU-30, HU-31 (calidad fiscal)
6. Implementar HU-35, HU-36 (estructura Drive/Sheets y evidencia)
7. Implementar HU-26, HU-27, HU-28, HU-32, HU-33, HU-34 (tasa de éxito)
8. Probar flujo end-to-end con ticket real por Telegram
9. Rotar token de Telegram expuesto en historial de git
10. Commit y push a GitHub en rama `feat/mvp-comercial`
