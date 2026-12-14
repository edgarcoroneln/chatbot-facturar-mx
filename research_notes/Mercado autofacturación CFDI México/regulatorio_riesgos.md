# Marco regulatorio, fiscal y riesgos legales/operativos de un servicio de autofacturación CFDI en México (vigente a dic-2026)

> Alcance: agente de IA que recibe fotos de tickets, guarda credenciales de portales de comercios del usuario, navega esos portales (Playwright headless), descarga XML/PDF y los guarda en Google Drive del usuario. Investigación hecha el 14-dic-2026 con ~15 consultas web; varias fuentes son despachos/blogs y no el DOF directamente. Se marca **[CAMBIO RECIENTE]** lo que cambió en 2025-2026.

## 1. Reglas CFDI 4.0 para el receptor, plazos para pedir factura y cambios RMF/reforma 2026

### Takeaway
El receptor debe dar 4 datos que el SAT valida contra su padrón (RFC, nombre/razón social, CP del domicilio fiscal y régimen) más un Uso de CFDI compatible con ese régimen. No hay en la ley un "plazo del cliente" para pedir factura. El comercio emite CFDI en 24 h o mete la venta en una factura global con RFC genérico, y si después el cliente la pide, el comercio cancela o ajusta la global. En la práctica los portales fijan su propia ventana: casi siempre el mismo mes y, como máximo, el ejercicio. La reforma al CFF 2026 (DOF 7-nov-2025) amplió el plazo de cancelación y endureció las reglas contra CFDI falsos, y eso también alcanza a los receptores.

### Cited Findings
**Datos del receptor (CFDI 4.0)**
- El SAT valida 4 campos del receptor contra sus registros: RFC, nombre o razón social, código postal y régimen fiscal. En la práctica se toman de la Constancia de Situación Fiscal (CSF) — [SiempreAlDía, CFDI 4.0 para contadores 2026](https://siemprealdia.co/mexico/fiscal/cfdi-4-0/)
- El CP es el del domicilio fiscal registrado ante el SAT, no el comercial — [SiempreAlDía](https://siemprealdia.co/mexico/fiscal/cfdi-4-0/)
- El régimen fiscal del receptor es nuevo en 4.0 y debe ser compatible con el Uso de CFDI según el catálogo c_UsoCFDI. Si no lo es, el timbrado puede rechazarse o el CFDI puede quedar no deducible — [SiempreAlDía](https://siemprealdia.co/mexico/fiscal/cfdi-4-0/); [Anexo 20 guía 2026, SiempreAlDía](https://siemprealdia.co/mexico/fiscal/anexo-20-sat-cfdi-4-0/)
- Ejemplo de incompatibilidad: no se puede emitir uso "G03 Gastos en general" a un receptor del régimen de sueldos y salarios — [El Contribuyente](https://www.elcontribuyente.mx/2022/05/como-funcionara-la-validacion-del-regimen-fiscal-del-receptor-en-la-factura-4-0/)
- Uso S01 "Sin efectos fiscales" es válido, pero no permite deducir — [SiempreAlDía](https://siemprealdia.co/mexico/fiscal/cfdi-4-0/)
- Los datos del receptor deben coincidir exactamente con el registro del SAT — [El Contribuyente](https://www.elcontribuyente.mx/2022/02/datos-del-receptor-en-la-factura-4-0-deben-coincidir-con-rfc-sat/). La obligatoriedad de exhibir la CSF para obtener la factura se ha discutido (PRODECON recomienda verificar el régimen en la constancia) — [IDC](https://idconline.mx/fiscal-contable/2023/07/02/obligatorio-exhibir-csf-para-que-le-expidan-un-cfdi); [El Contribuyente/PRODECON](https://www.elcontribuyente.mx/2023/06/prodecon-recomienda-verificar-el-regimen-del-contribuyente-en-la-constancia-fiscal/)

**Plazos y factura global**
- El art. 39 del Reglamento del CFF pide enviar el CFDI a timbrar dentro de las 24 h siguientes a la operación — [El Contribuyente, feb-2025](https://www.elcontribuyente.mx/2025/02/el-sat-aclara-los-plazos-para-emitir-facturas-cuanto-tiempo-tienes-realmente)
- En un comunicado del 5-ene-2022, el SAT calificó como indebido negarse a facturar una operación cuya factura no se pidió en el momento, y señaló como límite el mismo ejercicio en que ocurrió la operación — [El Contribuyente](https://www.elcontribuyente.mx/2025/02/el-sat-aclara-los-plazos-para-emitir-facturas-cuanto-tiempo-tienes-realmente)
- Regla 2.7.1.21 RMF: las operaciones que el cliente no pide facturar pueden incluirse en un CFDI global con RFC genérico XAXX010101000, con periodicidad diaria, semanal, mensual o bimestral. Si el cliente pide después la factura nominativa, se emite y se cancela o ajusta la global — [El Contribuyente](https://www.elcontribuyente.mx/2025/02/el-sat-aclara-los-plazos-para-emitir-facturas-cuanto-tiempo-tienes-realmente)
- Cuando el cliente pide factura nominativa de una operación ya incluida en la global, el emisor cancela la global con motivo "04 Operación nominativa relacionada en la factura global" y la reemite sin esa operación. El esquema de cancelación del SAT indica que la global solo puede cancelarse en el mes en que se generó — [Resumen de búsqueda sobre documentos SAT: Esquema de cancelación](https://www.sat.gob.mx/minisitio/Factura/documentos/EsquemaCancelacionCFDI.pdf); [FAQ cancelación SAT ago-2026](https://www.sat.gob.mx/minisitio/Factura/documentos/PreguntasFrecuentes_CancelacionFactura25082026.pdf)
- Las fuentes de despacho recomiendan cerrar la global dentro del mismo mes — [El Contribuyente](https://www.elcontribuyente.mx/2025/02/el-sat-aclara-los-plazos-para-emitir-facturas-cuanto-tiempo-tienes-realmente)

**[CAMBIO RECIENTE] Reforma CFF 2026 (DOF 7-nov-2025, vigente 1-ene-2026)**
- Cancelación de CFDI (art. 29-A): se amplía el plazo hasta el mes en que debe presentarse la declaración anual del ISR del ejercicio de emisión, siempre que el receptor acepte — [IDC Online](https://idconline.mx/fiscal-contable/2025/11/11/alerta-fiscal-publican-reformas-2026-de-cff-y-liesps)
- La RMF 2026 elimina la antigua regla 2.7.1.46 sobre plazos de cancelación, porque el plazo pasa al art. 29-A CFF — [Sovos, RMF 2026](https://sovos.com/mx/blog/iva/rmf-2026-cambios-cfdi/)
- CFDI falsos (art. 29-A): los CFDI que no amparen operaciones existentes, verdaderas o actos jurídicos reales se consideran falsos — [IDC Online](https://idconline.mx/fiscal-contable/2025/11/11/alerta-fiscal-publican-reformas-2026-de-cff-y-liesps); [Holland & Knight](https://www.hklaw.com/en/insights/publications/2025/11/reforma-fiscal-para-2026-en-mexico)
- Receptores (art. 17-H Bis): el SAT puede restringir temporalmente el CSD del receptor de CFDI falsos que no corrija su situación con complementarias en 30 días naturales — [IDC Online](https://idconline.mx/fiscal-contable/2025/11/11/alerta-fiscal-publican-reformas-2026-de-cff-y-liesps)
- Procedimiento exprés (art. 49 Bis): visita y suspensión del CSD, con resolución en un máximo de 24 días hábiles; los CFDI declarados falsos se publican en el portal del SAT y en el DOF — [IDC Online](https://idconline.mx/fiscal-contable/2025/11/11/alerta-fiscal-publican-reformas-2026-de-cff-y-liesps)
- Los CFDI de venta de hidrocarburos deben incluir el número de permiso vigente. Esto importa para tickets de gasolina — [IDC Online](https://idconline.mx/fiscal-contable/2025/11/11/alerta-fiscal-publican-reformas-2026-de-cff-y-liesps)
- Art. 30-B (nuevo): los prestadores de servicios digitales deben dar al SAT acceso en línea y en tiempo real a su información fiscal. Si no lo hacen, el SAT puede bloquear temporalmente el servicio ("apagón digital") — [IDC Online](https://idconline.mx/fiscal-contable/2025/11/11/alerta-fiscal-publican-reformas-2026-de-cff-y-liesps)
- La propuesta original incluía prisión de 2 a 9 años (art. 113 Bis) y prisión preventiva oficiosa por CFDI falsos — [SiempreAlDía (propuesta)](https://siemprealdia.co/mexico/fiscal/ajustes-en-el-cfdi-en-el-paquete-economico/). **No pude confirmar con el texto publicado qué parte penal quedó**: el resumen de IDC del texto final no lo menciona.
- La Primera Modificación a la RMF 2026 trae más cambios de CFDI para empresas — [Sovos](https://sovos.com/mx/blog/iva/primera-modificacion-rmf-2026-principales-cambios-cfdi-empresas/); resumen general de la RMF 2026 en [PwC](https://www.pwc.com/mx/es/impuestos/novedades-fiscales/resolucion-miscelanea-fiscal-rmf-2026.html)

### Inferences
- El producto debe tomar los datos del receptor de la CSF (idealmente subida o leída una vez) y validar la compatibilidad régimen↔uso de CFDI antes de llenar cualquier portal. Es la causa principal de rechazos o de CFDI no deducibles.
- Por la mecánica de la global, la ventana de valor del producto es procesar el ticket rápido, idealmente el mismo día y sin pasar del fin de mes. Muchos portales de comercios cortan al cierre del mes (dato de práctica de mercado no verificado aquí). Conviene alertar al usuario de "tickets por vencer" el último día del mes.
- La regla de "CFDI falsos" no afecta al producto si solo factura compras reales, pero subraya un punto: el agente nunca debe facturar tickets ajenos o encontrados, ni duplicarlos. Conviene detectar tickets duplicados o de terceros.
- Que el receptor pueda aceptar cancelaciones hasta el mes de la declaración anual abre una función útil: monitorear si un comercio cancela una factura ya descargada.

### Gaps
- No obtuve el texto literal de la regla 2.7.1.21 RMF 2026 ni confirmé que su numeración o contenido no cambiaron frente a 2025.
- No confirmé si el comunicado SAT de 2022 ("mismo ejercicio") sigue vigente como criterio oficial en 2026.
- No verifiqué el estatus final de las sanciones penales (art. 113 Bis, prisión preventiva) en el decreto publicado.
- No revisé los cambios específicos de la Primera Modificación RMF 2026 más allá de su existencia.

## 2. Deducciones personales y requisitos de deducibilidad (PyMEs/RESICO): qué debe validar el agente

### Takeaway
Deducciones personales (art. 151 LISR): el tope global es el menor entre 5 UMAs anuales (≈ $213,973.20 en 2026) y el 15 % de los ingresos totales. Hay excepciones fuera del tope (donativos, aportaciones de retiro, colegiaturas por decreto). Para gastos de negocio (art. 27-III LISR): todo gasto mayor a $2,000 (monto total del CFDI, IVA incluido) debe pagarse por un medio distinto del efectivo, y combustibles nunca en efectivo. El agente debe validar forma de pago, uso de CFDI y régimen.

### Cited Findings
- Tope global: el menor entre 5 veces la UMA anual y el 15 % del total de ingresos, incluidos los exentos (art. 151, último párrafo, LISR) — [Praxium](https://praxiumconsultores.com/blog/tope-global-de-deducciones-personales-5-uma-o-15)
- 2026: UMA diaria $117.31 ([Facturama](https://facturama.mx/blog/que-significa/deducciones-personales/)). UMA anual $42,794.64 y 5 UMAs = $213,973.20 ([Praxium, topes 2026](https://praxiumconsultores.com/blog/topes-de-deducciones-personales-2026)). Otra fuente publica $218,973, cifra que parece un error de cálculo — [SiempreAlDía](https://siemprealdia.co/mexico/fiscal/deducciones-personales-que-pueden-aplicar-las-personas-fisicas-sat/)
- La lista de conceptos del art. 151 no cambió entre 2025 y 2026; solo se actualizan los topes ligados a la UMA — [Praxium, 2025 vs 2026](https://praxiumconsultores.com/blog/deducciones-personales-por-ejercicio-2025-vs-2026-que-cambio)
- Fuera del tope global: donativos (fr. III) y aportaciones de retiro (fr. V, con tope propio del 10 % de ingresos acumulables sin exceder 5 UMAs) — [Praxium calculadora](https://praxiumconsultores.com/herramientas/calculadora-deducciones-personales)
- Las colegiaturas son un estímulo por decreto (DOF 26-dic-2013), no parte del art. 151, y tienen topes por nivel (p. ej. $14,200 preescolar en la cifra histórica; la búsqueda reportó $27,000 para 2026 en una fuente, dato a verificar) — [SiempreAlDía](https://siemprealdia.co/mexico/fiscal/deducciones-personales-que-pueden-aplicar-las-personas-fisicas-sat/)
- Pago en efectivo no aceptado para conceptos del art. 151 fr. I (honorarios médicos, dentales, hospitalarios) — [Praxium, art. 151](https://praxiumconsultores.com/blog/art-151-lisr-deducciones-personales); también [Milenio](https://www.milenio.com/negocios/finanzas-personales/pagos-efectivo-deducibles-sat-declaracion-anual)
- Art. 27-III LISR: el gasto debe ampararse con CFDI, y los pagos mayores a $2,000 deben hacerse por transferencia, cheque nominativo, o tarjeta de crédito, débito o de servicios — [AMCP DF](https://amcpdf.org.mx/pago-en-efectivo-y-deducciones-fiscales-el-limite-de-2000-pesos-el-iva-y-la-postura-del-sat/); [texto LISR, Justia](https://mexico.justia.com/federales/leyes/ley-del-impuesto-sobre-la-renta/titulo-ii/capitulo-ii/seccion-i/)
- El límite de $2,000 se mide sobre el total del CFDI con IVA. Un pago de $2,000 o menos en efectivo sí es deducible con CFDI — [AMCP DF](https://amcpdf.org.mx/pago-en-efectivo-y-deducciones-fiscales-el-limite-de-2000-pesos-el-iva-y-la-postura-del-sat/)
- Combustibles: no pueden pagarse en efectivo sin perder la deducción, sin importar el monto — [IDC](https://idconline.mx/fiscal-contable/2024/07/22/pagos-en-efectivo-son-deducibles-para-impuestos); [ElConta](https://elconta.mx/efectos-fiscales-pagos-efectivo-deducciones-fiscales/)
- Desde 2026 la reforma pide demostrar la materialidad de las operaciones, más allá de emitir correctamente el CFDI — [IDC, jun-2026](https://idconline.mx/fiscal-contable/2026/06/18/falta-de-trazabilidad-fiscal-pone-en-riesgo-a-las-pymes-ante-nuevas-reglas-del-sat?facet=app&mode=dark)

### Inferences
Checklist de validaciones que el agente debería hacer antes y después de facturar:
1. **Forma de pago del ticket** (leída del ticket por OCR/LLM): si es efectivo y el total es mayor a $2,000, o si es combustible, o si es un gasto médico de persona física, avisar "no deducible". Seleccionar en el portal la forma de pago real (01 efectivo, 03 transferencia, 04 tarjeta de crédito, 28 tarjeta de débito); declarar otra sería falso.
2. **Uso de CFDI según perfil**: asalariado (régimen 605) solo D01–D10 o S01; PyME/RESICO uso G03 o I0x; validar la matriz régimen↔uso.
3. **Datos del receptor** idénticos a la CSF (nombre sin "SA de CV" en 4.0, CP fiscal).
4. **Post-descarga**: parsear el XML y comprobar RFC, régimen, CP, uso, forma y método de pago (PUE vs PPD), y que el total coincida con el ticket.
5. **Tablero de tope de deducciones personales**: acumular D01–D10 contra 5 UMAs / 15 % de ingresos declarados por el usuario.
6. **Materialidad**: guardar la foto del ticket junto al XML/PDF en Drive como evidencia de operación real.

### Gaps
- No obtuve el texto literal vigente 2026 del art. 151 penúltimo párrafo (medios electrónicos para gastos médicos, etc.) ni la lista exacta de fracciones fuera del tope.
- No verifiqué reglas específicas para RESICO personas físicas (art. 113-E y siguientes) ni si les aplica el mismo requisito de $2,000. Asumo que sí, por remisión a los requisitos del art. 27, pero no está confirmado.
- El tope de colegiaturas 2026 por nivel no quedó confirmado en fuente primaria.

## 3. Validación de CFDI, cancelaciones y descarga masiva del SAT: ¿puede ofrecerlo un tercero?

### Takeaway
La verificación de estatus del CFDI (vigente/cancelado) es un servicio público del SAT que no requiere credenciales: basta RFC emisor, RFC receptor, total y UUID, así que el producto puede usarlo sin problema. La descarga masiva por web service (v1.5, vigente desde el 30-may-2025) sí requiere la e.firma del contribuyente. Muchos terceros la ofrecen, pero custodiar la e.firma (archivo .key + contraseña) de clientes eleva mucho el riesgo legal y de seguridad.

### Cited Findings
- Web service de Descarga Masiva v1.5 en producción desde el 30-may-2025 — [ElConta](https://elconta.mx/descarga-masiva-de-xml-web-service-sat-version-1-5-resumen/); [ContadorMx](https://contadormx.com/nuevo-web-service-del-sat-1-5-descarga-masiva-de-xml/) **[CAMBIO RECIENTE]**
- La autenticación sigue con e.firma (WS-Security v1.0) — [ElConta](https://elconta.mx/descarga-masiva-de-xml-web-service-sat-version-1-5-resumen/)
- En v1.5, de los CFDI recibidos cancelados solo se descarga la metadata, no el XML. Hay consulta de estatus de solicitud y de identificadores de paquete — [ContadorMx](https://contadormx.com/nuevo-web-service-del-sat-1-5-descarga-masiva-de-xml/)
- Nueva operación SolicitaDescargaFolio: descarga de un CFDI específico por UUID — [ElConta](https://elconta.mx/descarga-masiva-de-xml-web-service-sat-version-1-5-resumen/)
- Se reportan demoras del SAT en las solicitudes; el servicio es asíncrono — [ContadorMx](https://contadormx.com/nuevo-web-service-del-sat-1-5-descarga-masiva-de-xml/); hay artículos sobre problemas de colapso en [El Contribuyente, sep-2025](https://www.elcontribuyente.mx/2025/09/descarga-masiva-que-no-colapsa/)
- Recomiendan respaldar CFDI anteriores a 2019 porque podrían quedar fuera del nuevo límite — [ContadorMx](https://contadormx.com/nuevo-web-service-del-sat-1-5-descarga-masiva-de-xml/)
- El Anexo 29 (modificación DOF 3-nov-2025) trata los servicios para PACs (LCO/LRFC), no la descarga de terceros — [SAT Anexo 29](https://www.sat.gob.mx/minisitio/NormatividadRMFyRGCE/documentos2025/rmf/anexos/Primera_Modificacion_Anexo29_DOF-03112025.pdf)
- Software comercial (Siigo, Edifact y otros) ya ofrece descarga masiva de XML, lo que muestra que el modelo con terceros existe en el mercado — [Siigo](https://www.siigo.com/mx/blog/contabilidad-y-finanzas/descarga-masiva-xml-sat-mexico/); [Edifact](https://www.edifact.com.mx/masinfo/descargar-facturas-electronicas-sat)
- Cancelación: el receptor debe aceptar la cancelación en ciertos supuestos, y el plazo para cancelar llega hasta el mes de la declaración anual (reforma 2026) — [IDC](https://idconline.mx/fiscal-contable/2025/11/11/alerta-fiscal-publican-reformas-2026-de-cff-y-liesps); [FAQ cancelación SAT 2026](https://www.sat.gob.mx/minisitio/Factura/documentos/PreguntasFrecuentes_CancelacionFactura25082026.pdf)

### Inferences
- **MVP recomendado**: validar cada XML descargado contra el servicio público de verificación de estatus (no requiere credenciales) y revalidar periódicamente para detectar cancelaciones.
- **Descarga masiva**: es técnicamente viable para un tercero y existen precedentes comerciales. Aun así, guardar la e.firma, que tiene la misma validez legal que la firma autógrafa, convierte al servicio en un blanco de alto valor y crea responsabilidad contractual y de datos personales. Alternativas menos riesgosas: (a) que el usuario use su propia e.firma en el cliente o dispositivo, sin custodia en servidor; (b) ofrecer la descarga masiva solo como función premium para PyMEs, con cifrado HSM/KMS y consentimiento expreso; (c) usar SolicitaDescargaFolio solo para recuperar facturas puntuales.
- Que v1.5 solo entregue metadata de los cancelados refuerza el valor de guardar el XML en Drive del usuario apenas se emite.

### Gaps
- No obtuve la documentación técnica oficial del SAT de v1.5 ni los límites de solicitudes diarias.
- No encontré una regla del SAT que prohíba expresamente a terceros usar la e.firma de un contribuyente con su autorización, ni una que lo regule. El riesgo lo infiero de la naturaleza de la e.firma (art. 17-D CFF), no de un pronunciamiento específico.
- No verifiqué si el servicio público de verificación tiene CAPTCHA en su versión web (la versión SOAP para consulta de estatus históricamente no lo tenía; no confirmado en esta sesión).

## 4. Protección de datos (nueva LFPDPPP 2025), credenciales de terceros y secreto fiscal

### Takeaway
La nueva LFPDPPP (DOF 20-mar-2025, vigente desde el 21-mar-2025) mantiene en lo esencial los principios, los derechos ARCO y las multas de 100 a 320,000 UMAs (que se duplican con datos sensibles). La autoridad cambió del INAI, que se extinguió, a la Secretaría Anticorrupción y Buen Gobierno. El producto es "responsable" del tratamiento de RFC, CSF, tickets y credenciales, y necesita aviso de privacidad, consentimiento, medidas de seguridad y un proceso ARCO. Google, el LLM y Telegram actúan como encargados o terceros.

### Cited Findings
- Publicada en el DOF el 20-mar-2025, vigente desde el día siguiente; abrogó la ley de 2010 — [KPMG](https://kpmg.com/mx/es/tendencias/2025/04/flash-nueva-ley-federal-de-proteccion-de-datos-personales-en-posesion-de-los-particulares.html); [EY](https://www.ey.com/es_mx/technical/tax/boletines-fiscales/nueva-ley-federal-proteccion-datos-personal-posesion-particulares); [texto en Diputados](https://www.diputados.gob.mx/LeyesBiblio/pdf/LFPDPPP.pdf) **[CAMBIO RECIENTE]**
- El INAI se extinguió y sus funciones pasaron a la Secretaría Anticorrupción y Buen Gobierno, que vigila, verifica, interpreta, resuelve procedimientos de protección de derechos y sanciona (art. 39) — [Littler](https://www.littler.com/news-analysis/asap/mexico-tiene-nueva-ley-en-materia-de-proteccion-de-datos-personales); [Hogan Lovells](https://www.hoganlovells.com/es/publications/mexicos-new-federal-data-protection-law-what-it-means-for-companies)
- Aviso de privacidad (art. 15): el contenido mínimo ya no incluye expresamente las transferencias, lo que ha generado confusión. El consentimiento puede ser expreso o tácito — [IDC, ajustes al aviso](https://idconline.mx/corporativo/2025/03/31/ajustes-en-el-aviso-de-privacidad-con-la-ley-de-proteccion-de-datos); [Garrigues](https://www.garrigues.com/es_ES/noticia/mexico-nueva-ley-federal-proteccion-datos-personales-posesion-particulares-introduce)
- Multas de 100 a 320,000 UMAs, sin cambios frente a la ley anterior — [Littler](https://www.littler.com/news-analysis/asap/mexico-tiene-nueva-ley-en-materia-de-proteccion-de-datos-personales). Se duplican con datos sensibles — [Legiscope](https://www.legiscope.com/blog/lfpdppp-mexico-guia-cumplimiento.html)
- Las resoluciones de la Secretaría se impugnan por amparo ante jueces especializados (ya no hay juicio de nulidad ante el TFJA) — [Littler](https://www.littler.com/news-analysis/asap/mexico-tiene-nueva-ley-en-materia-de-proteccion-de-datos-personales); [Greenberg Traurig](https://www.gtlaw.com/es/insights/2025/3/nueva-ley-general-proteccion-de-datos)

### Inferences
- **Obligaciones mínimas del producto**: aviso de privacidad integral, accesible desde el bot (`/privacidad`) y el sitio, que identifique al responsable, las finalidades (primarias: facturar y almacenar; secundarias: analítica y marketing, con opción de oposición), los encargados (Google Drive/Sheets, proveedor de LLM, Telegram, hosting) y el mecanismo ARCO. Además: consentimiento **expreso** para datos patrimoniales y financieros. Los tickets revelan hábitos de consumo, y los de farmacia u hospital pueden revelar datos de salud, es decir, **datos sensibles** con multa duplicada.
- **Credenciales de portales**: no hay una norma mexicana específica sobre custodiar contraseñas de terceros. El estándar exigible son las "medidas de seguridad administrativas, técnicas y físicas" de la LFPDPPP (principio de responsabilidad, previsto en la ley anterior y mantenido según los despachos citados). Recomendaciones: cifrado por usuario con KMS, nunca en logs (el repo tiene `bot.log` modificado; revisar que no se filtren credenciales), borrado al solicitarlo, y preferir portales que no exigen cuenta (la mayoría factura con folio del ticket sin login).
- **Transferencias internacionales**: enviar fotos de tickets a un LLM fuera de México (o usar llava local con Ollama, como hace hoy el repo) cambia el análisis. El modelo local minimiza el riesgo de transferencia.
- **Secreto fiscal** (art. 69 CFF): obliga al personal del SAT, no a particulares, así que no aplica al producto. Las obligaciones de confidencialidad del producto vienen de la LFPDPPP y del contrato. (Inferencia basada en conocimiento general del CFF; no verificado con fuente en esta sesión.)

### Gaps
- No leí el texto completo de la LFPDPPP 2025 para confirmar artículos de transferencias, remisiones a encargados y plazos ARCO (20 días en la ley anterior).
- No encontré si el Reglamento de la nueva ley ya se publicó en 2025-2026 ni lineamientos nuevos de la Secretaría.
- No encontré criterios de la autoridad sobre almacenamiento de contraseñas de terceros.

## 5. Legalidad de automatizar portales de terceros (ToS, bloqueos, CAPTCHAs, precedentes)

### Takeaway
No encontré ley ni jurisprudencia mexicana que prohíba expresamente que un usuario, o un agente que actúa en su nombre y con sus propios datos, use un portal de autofacturación. El riesgo principal es contractual: los términos de uso de cada portal pueden prohibir bots, y su violación puede llevar a bloqueos de IP o de cuenta. El riesgo legal (derecho sui generis sobre bases de datos o acceso no autorizado) es bajo mientras solo se recuperen los CFDI del propio usuario. Hay competidores comerciales operando el mismo modelo, lo que indica tolerancia de facto.

### Cited Findings
- La legalidad del scraping depende de cómo, qué y para qué; ninguna herramienta lo vuelve legal o ilegal por sí misma — [iubenda](https://www.iubenda.com/es/blog/is-web-scraping-legal-what-you-need-to-know-3/); [Octoparse](https://www.octoparse.com/docs/es/academy/is-web-scraping-legal)
- Iniciar sesión implica haber aceptado los términos del sitio, que pueden prohibir la automatización — [AIMultiple](https://aimultiple.com/es/is-web-scraping-legal); [Universidad Externado](https://revistas.uexternado.edu.co/index.php/propin/article/view/9706)
- México protege bases de datos no originales con un régimen sui generis (LFDA), relevante si se extraen compilaciones — [UNAM, revista jurídica](https://revistas-colaboracion.juridicas.unam.mx/index.php/decoin/article/download/33054/30018)
- Competidores que operan el mismo modelo: **Fotofacturas** (foto → CFDI; gasolina, casetas, restaurantes, tiendas) — [App Store](https://apps.apple.com/mx/app/fotofacturas-factura-f%C3%A1cil/id1590322939). **Tocino** (robot con IA que busca el portal del comercio y genera la factura) — [App Store](https://apps.apple.com/us/app/tocino/id6473308280). **FacturIA** (llena el portal por ti vía WhatsApp; $99 MXN/mes; Walmart, OXXO, Pemex) — [ComparaSoftware](https://www.comparasoftware.com/facturia). **4autofactura** — [App Store](https://apps.apple.com/bw/app/4autofactura/id1450291380). YoFacturo y facturaYa en lista de espera — [YoFacturo](https://yo-facturo.com/blog/como-facturar-en-oxxo-walmart-y-tiendas-2026/)
- Las gasolineras tienen un portal por franquicia y piden número de estación y folio, lo que implica muchos portales distintos — [Edifact/guías](https://www.edifact.com.mx/masinfo/facturar-ticket-oxxo); [yo-facturo](https://yo-facturo.com/blog/como-facturar-en-oxxo-walmart-y-tiendas-2026/)
- OXXO Gas publicó un comunicado propio sobre su migración a CFDI 4.0, así que cada portal cambia por su cuenta — [OXXO Gas](https://facturacion.oxxogas.com/resources/downloads/ComunicadoCFDI4_V3.1.pdf)

### Inferences
- **Postura defendible**: el agente actúa como mandatario del usuario y solo pide los CFDI que el comercio está obligado a emitirle (ver sección 1), con los datos del propio usuario. El SAT considera indebido negarse a facturar. Es muy distinto a extraer datos de terceros.
- **CAPTCHAs**: resolverlos con servicios de terceros o eludirlos puede violar los ToS y cruza una línea de "evasión de medidas de protección". Recomendación de diseño: si aparece un CAPTCHA, pasarlo al usuario (human-in-the-loop, enviar captura por Telegram) en lugar de usar solvers automatizados. También conviene priorizar portales sin CAPTCHA, limitar la tasa de peticiones y usar user-agent honesto.
- **Riesgo comercial**: un comercio grande puede bloquear rangos de IP de nube o cambiar el portal. La mitigación es diversificar con un fallback a "enlace + datos precargados para que el usuario lo haga en 1 clic".
- Competidores como FacturIA ($99/mes) fijan un ancla de precio y validan la demanda.

### Gaps
- No pude leer los términos de uso específicos de los portales de Walmart, OXXO, Pemex ni de ningún comercio concreto. Hay que revisarlos portal por portal.
- No encontré jurisprudencia mexicana sobre scraping ni acceso automatizado, ni casos de comercios que hayan demandado a apps de autofacturación.
- No encontré si el Código Penal Federal (acceso ilícito a sistemas, arts. 211 bis 1 y ss.) se ha aplicado a scraping con credenciales del propio titular. Mi inferencia es que no aplica, porque hay autorización del titular, pero no está verificada.

## 6. Términos de Telegram y WhatsApp Business para bots comerciales con IA

### Takeaway
Telegram permite bots comerciales con requisitos ligeros: política de privacidad propia en @BotFather, minimización de datos y no hacer mal uso de los datos. WhatsApp Business API prohíbe desde el 15-ene-2026 los chatbots de IA de propósito general, pero permite la IA usada dentro del servicio de una empresa. Un bot acotado a facturación encaja en lo permitido, aunque WhatsApp exige verificación de negocio y cobra por conversación.

### Cited Findings
- Telegram: los desarrolladores deben dar a sus bots una política de privacidad accesible que detalle qué datos guardan, cómo y para qué. Si no la tienen, aplica la Standard Policy de Telegram. La política se configura en @BotFather y no puede contradecir los ToS de Telegram — [Telegram Bot Developer ToS](https://telegram.org/tos/bot-developers)
- Telegram: los bots deben guardar solo los datos necesarios. Los que hacen mal uso de datos o violan su propia política son expulsados de la plataforma y pueden enfrentar acciones legales — [Telegram Bot Developer ToS](https://telegram.org/tos/bot-developers)
- Telegram: los pagos en bots los procesan proveedores terceros y Telegram no guarda tarjetas — [Terms of Service for Bots](https://telegram.org/tos/bots)
- WhatsApp: nuevos términos de la API de WhatsApp Business. Aplican a usuarios nuevos desde el 15-oct-2025 y a todos desde el 15-ene-2026; prohíben a los proveedores de chatbots de IA de propósito general (ChatGPT, Perplexity, Luzia, Copilot) — [TechCrunch](https://techcrunch.com/2025/10/18/whatssapp-changes-its-terms-to-bar-general-purpose-chatbots-from-its-platform/?source_type=web); [respond.io](https://respond.io/es/blog/whatsapp-general-purpose-chatbots-ban); [Xataka](https://www.xataka.com/aplicaciones/whatsapp-prohibe-acceso-a-chatgpt-a-luzia-a-todos-chatbots-generalistas-solo-sobrevive-uno/amp) **[CAMBIO RECIENTE]**
- La prohibición no aplica a empresas que usan IA dentro de su servicio (atención al cliente, flujos de negocio) — [respond.io, política 2026](https://respond.io/es/blog/whatsapp-chatbot-policy-2026); [Chattigo](https://blog.chattigo.com/whatsapp-business/whatsapp-ia-2026)
- Hay reacción antimonopolio contra la medida de Meta — [Marketing4ecommerce](https://marketing4ecommerce.net/meta-destierra-chatbots-whatsapp/)

### Inferences
- El bot debe quedar claramente acotado a facturación: rechazar preguntas abiertas y no exponerse como "asistente IA general". Así cumple la política de WhatsApp si se migra a ese canal.
- Telegram es el canal de menor fricción para el MVP. WhatsApp tiene mayor penetración en México, pero exige Meta Business verification, plantillas aprobadas para mensajes iniciados por la empresa (p. ej. "tu factura está lista") y costo por conversación. Competidores como FacturIA ya operan por WhatsApp.
- Hay que configurar la política de privacidad propia en @BotFather alineada al aviso LFPDPPP (sección 4).

### Gaps
- No leí el texto oficial de la WhatsApp Business Solution Terms ni el de la política de Meta sobre IA, solo coberturas de prensa y de proveedores.
- No verifiqué los precios 2026 por conversación de WhatsApp en México ni los requisitos actuales de verificación de negocio.

## 7. Registros requeridos y facturación del propio servicio

### Takeaway
El servicio no timbra, así que no necesita autorización como PAC. No encontré ningún registro obligatorio específico para un "intermediario de autofacturación". Sí debe estar inscrito en el RFC y emitir CFDI por su suscripción a sus clientes. Si se presta desde o hacia plataformas digitales, puede quedar alcanzado por las reglas de servicios digitales, incluido el nuevo art. 30-B CFF.

### Cited Findings
- Art. 30-B CFF (nuevo, 2026): los prestadores de servicios digitales deben dar al SAT acceso en línea y en tiempo real a su información fiscal, bajo pena de bloqueo temporal — [IDC](https://idconline.mx/fiscal-contable/2025/11/11/alerta-fiscal-publican-reformas-2026-de-cff-y-liesps) **[CAMBIO RECIENTE]**
- Desde el 1-abr-2026 las plataformas digitales que operan en México deben dar al SAT acceso a la información de transacciones — [Cronista](https://www.cronista.com/mexico/finanzas-economia/el-sat-vigilara-mas-que-nunca-habra-control-en-tiempo-real-de-todas-las-operaciones-y-mas-multas) (fuente periodística)
- La reforma sanciona a las plataformas digitales que permitan anunciar compraventa de CFDI falsos (resumen de cambios, por verificar en el decreto) — [Ibero, documento docente](https://extbox.ibero.mx/portaldocentes/url/FACTURAS_FALSAS_Y_VIGILANCIA_REFORMA_CODIGO_FISCAL_2026.pdf)

### Inferences
- Necesario: RFC (persona física con actividad empresarial o RESICO, o persona moral), CSD para emitir CFDI a cada suscriptor (o factura global para clientes sin RFC), IVA 16 % sobre la suscripción y aviso de privacidad. No se requiere registro como PAC, proveedor de certificación ni proveedor de servicios contables, ya que no existe tal registro obligatorio para software de gestión (inferencia; no hallé fuente que lo afirme o niegue).
- Si el servicio evoluciona a "contador IA" que presenta declaraciones, entra en otro terreno: uso de la e.firma o contraseña del contribuyente y posible responsabilidad solidaria como asesor. Conviene mantener el producto como herramienta de gestión documental.
- Que el art. 30-B alcance a un SaaS nacional de facturación dependerá de la definición de "prestador de servicios digitales" del art. 18-B LIVA (intermediación y descarga). Una suscripción SaaS podría encajar como "servicio digital". Hay que revisarlo con un fiscalista.

### Gaps
- No encontré fuente que confirme o descarte un registro especial (CONDUSEF, Secretaría de Economía, SAT) para este tipo de servicio.
- No verifiqué el alcance exacto del art. 30-B (¿solo residentes en el extranjero, o también nacionales?).

## 8. Riesgos técnicos: cambios de portales, CAPTCHAs, tasas de éxito

### Takeaway
No hay datos públicos confiables sobre tasas de éxito de la automatización de portales de facturación en México. El riesgo técnico se ve en la estructura del mercado: cientos de portales heterogéneos (uno por franquicia de gasolinera), cambios unilaterales (p. ej. migraciones CFDI 4.0) y CAPTCHAs. Los competidores hacen marketing con "cero captchas", lo que confirma que es el dolor central.

### Cited Findings
- Cada franquicia de gasolinera tiene su propio portal y pide número de estación y folio — [yo-facturo](https://yo-facturo.com/blog/como-facturar-en-oxxo-walmart-y-tiendas-2026/); [TrámiteCaDigital](https://www.tramitecadigital.com/sat-impuestos-y-empresas/declaraciones-y-facturas/facturar-ticket/)
- Sin los datos impresos del ticket no se puede facturar: hay que guardar el ticket o tomarle foto — [yo-facturo](https://yo-facturo.com/blog/como-facturar-en-oxxo-walmart-y-tiendas-2026/)
- facturaYa promete "cero portales, cero captchas, puro AI" (marketing sin producto verificable) — [yo-facturo / búsqueda](https://yo-facturo.com/blog/como-facturar-en-oxxo-walmart-y-tiendas-2026/)
- Los portales cambian por su cuenta (p. ej. comunicados de migración a CFDI 4.0 de OXXO Gas) — [OXXO Gas](https://facturacion.oxxogas.com/resources/downloads/ComunicadoCFDI4_V3.1.pdf)
- La descarga masiva del SAT tiene demoras y es asíncrona, lo que también afecta cualquier fallback vía SAT — [ContadorMx](https://contadormx.com/nuevo-web-service-del-sat-1-5-descarga-masiva-de-xml/)

### Inferences
- Arquitectura recomendada: un adaptador por portal (encaja con la arquitectura hexagonal en Go), tests sintéticos diarios ("canarios") por portal, métricas de éxito por comercio, cola de reintentos, human-in-the-loop para CAPTCHA y un fallback de "link precargado".
- El catálogo de comercios es el activo competitivo y también el costo de mantenimiento recurrente. Conviene priorizar el top 20 de comercios por volumen de tickets.
- Ventana temporal: si el portal falla varios días a fin de mes, el ticket puede pasar a la factura global y se pierde la factura (sección 1). Se necesitan alertas de SLA por fecha de corte.

### Gaps
- No encontré ninguna tasa de éxito publicada (ni de competidores ni de terceros) para la automatización de portales de facturación.
- No encontré datos sobre la frecuencia de cambios de los portales principales, ni sobre qué portales usan reCAPTCHA, hCaptcha u otros.
- No encontré reportes de bloqueos de IP o cuentas a apps de autofacturación.
