# UAT Completo — asistente facturación CFDI (ciclo 7)

> Fecha: 2026-12-16
> Alcance: TODO el sistema (HU-01 a HU-52, MVP Comercial)
> Responsable: Usuario (Edgar Coronel) — el agente no puede ejecutar pruebas con servicios reales (Telegram token, Google OAuth, credenciales de comercio, tickets reales)
> Criterio de aprobado: todos los casos PASS o N/A con justificación

---

## 1. Módulo: Recepción y lectura de tickets (HU-01, HU-02, HU-03, HU-04)

| ID | Caso de prueba | Entrada | Resultado esperado | Estatus | Evidencia |
|----|----------------|---------|--------------------|---------|-----------|
| UAT-01 | Bot recibe foto JPG de ticket | Foto JPG enviada por Telegram | Bot confirma recepción y pasa al agente | | |
| UAT-02 | Bot recibe PDF de ticket | PDF enviado por Telegram | Bot confirma recepción y pasa al agente | | |
| UAT-03 | Bot rechaza archivo no legible | Imagen borrosa / ilegible | Bot informa que no es legible y solicita otro | | |
| UAT-04 | Extracción de datos del ticket | Foto de ticket válida | Se extraen: RFC, nombre comercio, monto, fecha, productos, correo | | |
| UAT-05 | Extracción con LLM local (Ollama) | Ticket simple | Se usa modelo local (costo mínimo) | | |
| UAT-06 | Fallback a Gemini (frontera) | Ticket complejo que Ollama no interpreta | Se usa Gemini solo si local falla | | |
| UAT-07 | Validación de datos críticos | Ticket sin RFC o monto | Flujo dirigido a solicitar datos al usuario | | |
| UAT-08 | Datos válidos → estado PENDIENTE | Ticket completo | Factura guardada en SQLite en estado PENDIENTE | | |
| UAT-09 | Solicitud de ticket legible | Ticket ilegible | Telegram solicita reenvío o datos faltantes | | |
| UAT-10 | Usuario reenvía ticket corregido | Ticket reenviado por chat | Flujo regresa a recepción y continúa | | |

---

## 2. Módulo: Catálogo de comercios y credenciales (HU-05, HU-06, HU-51)

| ID | Caso de prueba | Entrada | Resultado esperado | Estatus | Evidencia |
|----|----------------|---------|--------------------|---------|-----------|
| UAT-11 | Catálogo persiste en SQLite | Facturación realizada | Comercio guardado con portal, campos requeridos | | |
| UAT-12 | Comercio conocido reusa datos | Segundo ticket mismo comercio | Se usan datos almacenados, no se pide de nuevo | | |
| UAT-13 | Comercio nuevo solicita portal | Comercio no en catálogo | Telegram solicita URL del portal | | |
| UAT-14 | Comercio nuevo solicita credenciales | Portal requiere auth | Telegram solicita usuario y contraseña | | |
| UAT-15 | Facturación anónima | Portal sin credenciales | Se factura sin pedir credenciales | | |
| UAT-16 | Agente aprende del comercio | Facturación exitosa | Catálogo actualizado automáticamente | | |
| UAT-17 | Registro de cuenta en portal (HU-51) | Portal que requiere cuenta (ej. FacturaGAS) | Bot no navega; avisa, da enlace «Crear cuenta», ofrece registrar | | |
| UAT-18 | Comando /mis_portales | Usuario ejecuta /mis_portales | Lista portales con estado ✅/⚠️/❌ y permite agregar/actualizar/borrar | | |
| UAT-19 | Captura de cuenta por chat | Usuario da usuario + contraseña por chat | Bot borra mensaje de contraseña tras leerlo | | |
| UAT-20 | Captura de cuenta desde Enséñame | Modo 🎓 Enséñame | Se guarda usuario Y contraseña (no solo contraseña) | | |
| UAT-21 | Credenciales cifradas (HU-23) | Cuenta guardada | Usuario y contraseña cifrados en SQLite; nunca en logs ni IA | | |
| UAT-22 | Verificación al guardar | Credenciales nuevas | Bot hace login de prueba (CAPTCHA del usuario, HU-26); cuenta verificada/rechazada | | |
| UAT-23 | Reuso de cuenta por dominio | Múltiples sucursales mismo portal | Una cuenta sirve para todas las sucursales del dominio | | |
| UAT-24 | Cuenta específica por sucursal (permiso CRE) | Portal rechaza en sucursal concreta | Se permite cuenta específica para esa sucursal | | |
| UAT-25 | Contraseña vencida | Portal rechaza acceso al facturar | Cuenta marcada rechazada; bot avisa y ofrece actualizar sin perder ticket | | |
| UAT-26 | Borrar cuenta incluye portales (HU-22) | /borrar_cuenta | Cuentas de portales incluidas en borrado y revocación | | |
| UAT-27 | Métrica tickets detenidos por falta de cuenta | Portal sin cuenta guardada | Porcentaje de tickets detenidos por portal (HU-34) | | |

---

## 3. Módulo: Navegación autónoma y motor de recetas (HU-07, HU-08, HU-26, HU-28)

| ID | Caso de prueba | Entrada | Resultado esperado | Estatus | Evidencia |
|----|----------------|---------|--------------------|---------|-----------|
| UAT-28 | Navegación headless Chromium | Ticket válido, comercio conocido | Playwright navega portal y llena formulario | | |
| UAT-29 | Detección CFDI timbrada | Portal genera CFDI | Se detecta que la CFDI fue timbrada | | |
| UAT-30 | Comercio sin portal → correo | Comercio sin portal web | Se deriva a flujo de correo electrónico | | |
| UAT-31 | Reintento automático (intento 1 falla) | Error temporal de red/portal | Se reintenta tras breve intervalo (máx. 2 reintentos) | | |
| UAT-32 | Reintento automático (intento 2 falla) | Segundo fallo | Se notifica al usuario; cada intento registrado en SQLite | | |
| UAT-33 | CAPTCHA con intervención humana (HU-26) | Playwright detecta CAPTCHA | Se envía captura por Telegram; usuario resuelve; nunca servicio automático | | |
| UAT-34 | Reintento diferido 24h (HU-28) | Portal indica «ticket no cargado» | Se programa reintento a 24 h, registrado en SQLite | | |
| UAT-35 | Reintento diferido 48h (HU-28) | Fallo en reintento 24h | Se programa reintento a 48 h, registrado en SQLite | | |
| UAT-36 | Motor de recetas: aprender (Enséñame) | Usuario graba navegación | Se genera receta con variables {{folio}}, {{rfc}}, etc. | | |
| UAT-37 | Motor de recetas: ejecutar | Receta aprobada | Se ejecuta receta automáticamente con datos del ticket | | |
| UAT-38 | Motor de recetas: reparar (IA) | Portal cambió, receta rota | IA intenta reparar; si falla, estado «rota» y se vuelve a enseñar | | |
| UAT-39 | Receta descarga XML y PDF | Receta completa | Al menos un paso de descarga (xml o pdf) | | |

---

## 4. Módulo: Descarga y almacenamiento (HU-10, HU-11, HU-35, HU-36)

| ID | Caso de prueba | Entrada | Resultado esperado | Estatus | Evidencia |
|----|----------------|---------|--------------------|---------|-----------|
| UAT-40 | Descarga XML timbrado | Portal generó CFDI | XML descargado desde portal | | |
| UAT-41 | Descarga PDF de factura | Portal generó CFDI | PDF descargado desde portal | | |
| UAT-42 | Descarga adjuntos por correo | Factura por correo | Se descargan adjuntos XML y PDF recibidos | | |
| UAT-43 | Subida a Drive (stub → real) | XML y PDF generados | Archivos subidos a Google Drive (carpeta del usuario) | | |
| UAT-44 | Estructura Drive Año/Mes/RFC | Factura de diciembre 2026 | Carpeta `2026/12_Diciembre/RFC/` | | |
| UAT-45 | Nomenclatura Drive | Factura de comercio C, fecha F, RFC R | `Comercio_Fecha_RFC.xml` y `.pdf` | | |
| UAT-46 | Foto del ticket como evidencia (HU-36) | Foto original del ticket | Foto subida a Drive en misma carpeta; link en Sheets | | |
| UAT-47 | No duplicar archivo existente | Archivo con mismo nombre en Drive | Se agrega sufijo o se reemplaza (documentado) | | |
| UAT-48 | webViewLink real guardado | Subida exitosa | Links guardados en `link_drive_xml`, `link_drive_pdf`, `link_drive_foto` | | |
| UAT-49 | Corrección bug RFC como carpetaID | finalizarFactura | Se usa ID de carpeta real, no RFCReceptor | | |

---

## 5. Módulo: Google Sheets (HU-12, HU-35)

| ID | Caso de prueba | Entrada | Resultado esperado | Estatus | Evidencia |
|----|----------------|---------|--------------------|---------|-----------|
| UAT-50 | Registro en Sheets (stub → real) | Factura completada | Fila agregada a Google Sheets | | |
| UAT-51 | Columnas Sheets enriquecidas | Hoja vacía | Encabezados: UUID, fecha, comercio, RFC receptor, monto, estatus, estatus SAT, forma de pago, método de pago, uso CFDI, link Drive XML, link Drive PDF, link foto ticket | | |
| UAT-52 | No duplicar fila en reintento | Re-subida misma factura | Se busca por UUID antes de agregar | | |
| UAT-53 | Cada fila representa una factura | Múltiples facturas | Una fila por factura con estatus actual | | |

---

## 6. Módulo: Notificaciones y reportes (HU-13, HU-14)

| ID | Caso de prueba | Entrada | Resultado esperado | Estatus | Evidencia |
|----|----------------|---------|--------------------|---------|-----------|
| UAT-54 | Notificación fallo tras 2 reintentos | Factura fallida | Telegram avisa fallo; solicita revisión manual; estado FALLIDA en SQLite | | |
| UAT-55 | Reporte ejecutivo diario (cron) | 23:59 CDMX | Se envía si hay facturas nuevas; incluye comercio, monto, fecha, estatus | | |
| UAT-56 | Reporte solo si hay facturas nuevas | Día sin facturas | No se envía mensaje | | |

---

## 7. Módulo: Persistencia y multiusuario (HU-15, HU-21)

| ID | Caso de prueba | Entrada | Resultado esperado | Estatus | Evidencia |
|----|----------------|---------|--------------------|---------|-----------|
| UAT-57 | SQLite con volumen persistente | Reinicio contenedor | Datos persisten entre sesiones | | |
| UAT-58 | Tabla de facturas con tenant_id | Nueva factura | Registra tenant_id; estados PENDIENTE/COMPLETADA/FALLIDA/ESPERANDO_USUARIO | | |
| UAT-59 | Tabla de comercios con tenant_id | Nuevo comercio | Credenciales cifradas; filtrado por tenant | | |
| UAT-60 | Aislamiento por tenant (HU-21) | Dos usuarios distintos | Datos de usuario A no visibles para usuario B | | |
| UAT-61 | Asociación chat_id ↔ tenant | Usuario inicia sesión | Bot identifica chat_id y lo asocia a su tenant | | |
| UAT-62 | OAuth por usuario (HU-21) | Dos usuarios Google | Cada uno autentica su propia cuenta; tokens independientes | | |

---

## 8. Módulo: Seguridad (HU-22, HU-23, V-01 a V-05)

| ID | Caso de prueba | Entrada | Resultado esperado | Estatus | Evidencia |
|----|----------------|---------|--------------------|---------|-----------|
| UAT-63 | No secrets hardcodeados | Revisión de código | No hay API keys/tokens en código fuente | | |
| UAT-64 | ENCRYPTION_KEY obligatoria | App arranca sin ENCRYPTION_KEY | App falla al arrancar (log.Fatal) | | |
| UAT-65 | ENCRYPTION_KEY 32 bytes | Clave de menos/más de 32 bytes | App falla al arrancar | | |
| UAT-66 | Lista blanca de chat_ids | Chat no autorizado | Solo /start permite registro inicial | | |
| UAT-67 | Rate limiting | >30 mensajes/min por chat | Bot advierte y descarta mensajes excedentes | | |
| UAT-68 | Credenciales cifradas (AES-256-GCM) | Credenciales guardadas | Cifradas en SQLite; enmascaradas en logs | | |
| UAT-69 | Aviso de privacidad (HU-22) | Usuario inicia onboarding | /privacidad muestra aviso; consentimiento explícito requerido | | |
| UAT-70 | Comandos ARCO (HU-22) | /mis_datos, /borrar_cuenta | /mis_datos muestra info; /borrar_cuenta elimina datos (incl. Drive/Sheets, revoca token Google) | | |
| UAT-71 | Rotar token de Telegram | Token expuesto en git | Token rotado en @BotFather (pendiente de usuario) | | |

---

## 9. Módulo: Calidad fiscal (HU-25, HU-29, HU-30, HU-31)

| ID | Caso de prueba | Entrada | Resultado esperado | Estatus | Evidencia |
|----|----------------|---------|--------------------|---------|-----------|
| UAT-72 | Validar RFC receptor (SAT) | RFC 12/13 caracteres | Homoclave válida; formato correcto | | |
| UAT-73 | Matriz régimen ↔ uso CFDI | Régimen + uso CFDI | G03 no válido para asalariados; errores traducidos | | |
| UAT-74 | Errores CFDI 40138, 40145, 40161 | Error de prevalidación | Traducido a lenguaje claro; solicita corrección antes de navegar | | |
| UAT-75 | Validar XML descargado | XML contra ticket | RFC emisor, receptor, total coinciden con ticket | | |
| UAT-76 | Consulta estatus SAT (público) | RFC + UUID | Estatus del CFDI en SAT sin credenciales | | |
| UAT-77 | Forma de pago veraz (HU-30) | Pago en efectivo > $2,000 | Alerta no deducible (Art. 27-III LISR) | | |
| UAT-78 | Combustible en efectivo | Gasolina pagada en efectivo | Alerta nunca deducible | | |
| UAT-79 | Detección duplicados | Comercio + folio + monto + fecha repetido | Alerta duplicado antes de continuar | | |
| UAT-80 | Ticket de tercero | RFC comercio no coincide | Alerta de posible tercero | | |

---

## 10. Módulo: Tasa de éxito y canarios (HU-27, HU-32, HU-33, HU-34)

| ID | Caso de prueba | Entrada | Resultado esperado | Estatus | Evidencia |
|----|----------------|---------|--------------------|---------|-----------|
| UAT-81 | Plazo de facturación por comercio | Ticket recibido | Se calcula fecha límite según comercio | | |
| UAT-82 | Alerta vencimiento (3 días, 1 día, día del vencimiento) | Factura próxima a vencer | Alerta por Telegram en cada hito | | |
| UAT-83 | Lista blanca de dominios (HU-32) | Portal no en lista blanca | Alerta al usuario; pide confirmación manual | | |
| UAT-84 | Cola de casos manuales (HU-33) | Factura FALLIDA/ESPERANDO_USUARIO | Aparece en consola del operador (Telegram) | | |
| UAT-85 | Operador resuelve caso (HU-33) | Operador toma caso | Resuelve y notifica al usuario; SLA 24 h | | |
| UAT-86 | Canarios diarios (HU-34) | Navegación de prueba portal | Detecta cuando portal cambia; métrica de éxito | | |
| UAT-87 | Alerta tasa éxito < 80% | Comercio con baja tasa | Alerta al desarrollador | | |

---

## 11. Módulo: Planes y cobro (HU-24)

| ID | Caso de prueba | Entrada | Resultado esperado | Estatus | Evidencia |
|----|----------------|---------|--------------------|---------|-----------|
| UAT-88 | Planes definidos | Usuario consulta planes | Gratis (3/mes), Prepago, Profesional ($119), Negocio ($299), Despacho ($899) | | |
| UAT-89 | Bot muestra plan actual | Usuario consulta su plan | Se muestra plan actual y cuota restante | | |
| UAT-90 | Integración proveedor pagos | Usuario elige plan de pago | Se integra con Stripe/Mercado Pago (o similar) | | |
| UAT-91 | CFDI por pago de suscripción | Usuario paga plan | Se genera CFDI propio al suscriptor | | |
| UAT-92 | Cuota excedida | Usuario supera su plan | Notificación y oferta de subir de plan | | |

---

## 12. Flujo end-to-end (ticket real por Telegram)

| ID | Caso de prueba | Entrada | Resultado esperado | Estatus | Evidencia |
|----|----------------|---------|--------------------|---------|-----------|
| UAT-93 | E2E completo | Foto de ticket real por Telegram | Recepción → extracción → validación → catálogo → navegación → descarga → Drive → Sheets → notificación Telegram | | |
| UAT-94 | E2E con comercio nuevo | Ticket de comercio nunca visto | Se solicitan credenciales; se aprende; se factura | | |
| UAT-95 | E2E con error de portal | Portal caída | Reintentos; notificación fallo tras 2 intentos | | |
| UAT-96 | E2E sin portal (correo) | Comercio sin portal | Correo solicitando factura; adjuntos recibidos; Drive y Sheets | | |

---

## 13. Criterios de aprobado del UAT

- Todos los casos de **build, tests unitarios y de integración** deben pasar (`go build ./...` y `go test ./... -count=1 → exit 0`).
- Los casos que requieren servicios reales (Telegram con token rotado, Google OAuth real, credenciales de comercio reales, tickets reales) se marcan como **pendiente de usuario** y se ejecutan en el ciclo 7 con el usuario.
- Ningún secreto (token, API key, credencial) debe aparecer en el repositorio ni en los logs.
- La app no arranca sin `ENCRYPTION_KEY` de 32 bytes.
- Cada factura completa debe llegar primero por Telegram (XML y PDF), incluso si Drive/Sheets fallan.

---

## 14. Firmas

| Rol | Nombre | Fecha | Estatus |
|-----|--------|-------|---------|
| Desarrollador | Edgar Coronel | 2026-12-16 | Build y tests OK |
| Usuario / Product Owner | (pendiente) | | Pendiente ejecución UAT con servicios reales |
