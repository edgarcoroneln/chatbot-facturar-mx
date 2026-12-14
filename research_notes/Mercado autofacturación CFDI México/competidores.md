# Mapa competitivo: autofacturación de tickets (ticket → CFDI) en México

Fecha de consulta de todas las fuentes: 14-dic-2026. Precios en MXN tal como los publica cada proveedor. Si no se dice otra cosa, las cifras de usuarios, cobertura y tasa de éxito las declara la propia empresa y nadie las ha verificado.

## 1. ¿Qué apps/servicios en México hacen "ticket → factura" automáticamente?

### Takeaway
El nicho está lleno de jugadores, casi todos pequeños y recientes (2023-2026). Hay unas 15 apps o servicios activos que reciben la foto del ticket y piden el CFDI en el portal del comercio. Casi todos combinan automatización (OCR/LLM + bots de portal) con respaldo humano para los comercios no soportados. Los canales dominantes son la app móvil, la web y WhatsApp. No encontré ningún competidor que use Telegram como canal de entrada.

### Cited Findings

**Fotofacturas (Softwerk S. de R.L. de C.V.): el líder de nicho más visible para consumidor/PyME**
- Se toma foto al ticket y la empresa gestiona el CFDI con el comercio "por su portal, correo o teléfono". Entrega PDF/XML en la app y por correo. En las notas de versión se mencionan "agentes" y soporte humano, lo que sugiere un modelo híbrido. Cubre gasolina, casetas, restaurantes, súper, farmacias y estacionamientos, y declara "casi cualquier ticket" con 95% de recuperación — [App Store MX](https://apps.apple.com/mx/app/fotofacturas-factura-f%C3%A1cil/id1590322939)
- Precios IAP en App Store MX: Premium Ahorro $99; Acceso Premium $259; Premium Individual $299; Premium Empresarial $999; anuales de $1,089, $3,249 y $10,999. Incluye prueba de 7 días — [App Store MX](https://apps.apple.com/mx/app/fotofacturas-factura-f%C3%A1cil/id1590322939)
- Su blog publica los planes Starter $99/mes (10 tickets), Pro $299/mes (60 tickets) y $999 (100 tickets). También tiene WhatsApp con un agente llamado "Factu" y API/SDK. Declara operar desde 2021, "+15,000 usuarios" y entrega en <24 h — [Fotofacturas blog, actualizado 3-jul-2026](https://fotofacturas.ai/blog/mejores-apps-para-facturar-tickets-mexico/)
- Calificación en App Store MX: 4.5/5 con 48 calificaciones. Las 6 reseñas visibles son positivas (sencillez, rapidez, soporte), así que no se ven quejas en esa muestra — [App Store MX](https://apps.apple.com/mx/app/fotofacturas-factura-f%C3%A1cil/id1590322939). Otra fuente cita 4.2/5 con 29 reseñas y ">10,000 usuarios", probablemente un snapshot anterior — [resultado de búsqueda sobre App Store / Crunchbase](https://www.crunchbase.com/organization/fotofacturas)
- Crunchbase lo lista con Diego Pérez Cham como cofundador. No encontré rondas de inversión publicadas — [Crunchbase](https://www.crunchbase.com/organization/fotofacturas)
- Usa SEO agresivo: tiene guías por comercio (casetas, KFC, Casa Ley, autopistas) — [Fotofacturas blog casetas](https://fotofacturas.ai/blog/como-facturar-casetas-de-autopista-en-mexico/)

**Zumma: B2B por WhatsApp, el jugador con más tracción y financiamiento confirmados**
- El usuario manda la foto por WhatsApp. Agentes de IA extraen los datos, entran al portal y llenan los campos fiscales. Si hace falta, contactan al comercio por correo, WhatsApp o teléfono y dan seguimiento. Entregan PDF/XML, un dashboard para empresas e integración con ERP, y guardan los documentos 5 años — [Mobile Time, 16-oct-2026](https://mobiletime.la/noticias/16/10/2026/zumma-facturas-por-whatsapp-ia/)
- Tiene más de 700 empresas clientes y obtiene ">95%" de las facturas. Hay clientes que pasaron de facturar ~50% a >80% de sus viáticos — [Mobile Time](https://mobiletime.la/noticias/16/10/2026/zumma-facturas-por-whatsapp-ia/)
- Ronda de US$1.3M liderada por Wollef, con Epic Angels, Ferter, Adem Capital, Alamo Angels y Outside VC. Cofundadoras: Daniela Lascurain y Fernanda de la Colina. Planea agentes para conciliaciones, CxP y CxC — [Mobile Time](https://mobiletime.la/noticias/16/10/2026/zumma-facturas-por-whatsapp-ia/)
- No publica precios; los planes de negocio requieren demo. Está en App Store desde marzo de 2023 — [Fotofacturas blog (fuente competidora)](https://fotofacturas.ai/blog/mejores-apps-para-facturar-tickets-mexico/)

**Facturín: web, con suscripción por bloques de tickets**
- Se sube la foto, Facturín opera el portal del comercio y entrega un CFDI 4.0 por correo. Declara "30+ comercios con facturación automática" (OXXO, Walmart, McDonald's, Alsuper, CAPUFE, Soriana, Home Depot, KFC). Los comercios no soportados los factura un humano en 24-48 h. El WhatsApp es solo de soporte — [facturin.mx](https://facturin.mx/)
- Precios: Gratis (3 tickets una vez); Básico $99/mes (10 tickets); Pro $250/mes (30 tickets, 2 RFC); Business $700/mes (100 tickets, RFC ilimitados); ticket extra $12. Segmentos: profesionistas, transportistas/flotillas (casetas) y despachos — [facturin.mx](https://facturin.mx/)
- No publica cifras de tracción. El contacto es un correo @magiobus.com, lo que sugiere un proyecto pequeño o de un solo desarrollador — [facturin.mx](https://facturin.mx/)

**Kaptik ("Kia"): WhatsApp con pago por uso, la propuesta más parecida al producto evaluado**
- Se manda la foto por WhatsApp y "Kia" pide la factura en el portal y regresa PDF y XML. Hay 34 comercios con portal automatizado; los demás se hacen a mano. No pide la contraseña del SAT ni la e.firma — [kaptik.com.mx](https://kaptik.com.mx/)
- Precios: pago por uso $3.99 por factura entregada; Personal $99/mes (la calculadora muestra $118.95, inconsistente); Pro $299/mes; Despacho $999/mes (250 facturas). No publica tracción ni menciona integración con Drive o Sheets — [kaptik.com.mx](https://kaptik.com.mx/)

**Notu: web, prepago por ticket**
- Se sube la foto en app.notu.mx y el servicio procesa el ticket en el portal del emisor. Si falla, hay revisión manual; si aún así falla, devuelven el crédito — [notu.mx](https://www.notu.mx/)
- Desde $2.97 por ticket en paquetes de 100 o más, solo prepago y con 10 tickets gratis. Tracción: ">30 clientes", ">1,000 tickets" y 47.86 s de tiempo promedio. Está en beta privada con lista de espera (©2025) — [notu.mx](https://www.notu.mx/)

**Facturapp (facturappmx.com): agentes de IA para empresas**
- Web (carga de 1 a 100 fotos), WhatsApp y API en todos los planes. Los agentes detectan el comercio, llenan el portal y timbran. Piden autorización humana antes de timbrar, porque es irreversible — [facturappmx.com](https://facturappmx.com/)
- Precios (+IVA, con 50% de descuento el primer mes): Essential $732 (25 facturas); Equipo $1,315 (50); Motor $1,939 (100); Turbo $3,266 (200). Incluye multi-RFC y usuarios ilimitados. Su panel demo muestra una tasa de éxito de 79-83%, lo que sugiere que admiten fallas del ~20% — [facturappmx.com](https://facturappmx.com/)

**Ticket 2 Factura: CFO y despachos**
- Web, app, carga en lote, WhatsApp y correo. Usa OCR/LLM multimodal y tramita en el portal del emisor. En los planes Enterprise y Partner, un analista humano atiende las fallas (portal caído, CAPTCHA, rechazos) — [ticket2factura.com](https://www.ticket2factura.com/)
- Precios (+IVA): Starter $99/mes (15 tickets); Pro $199/mes (35 tickets, 2 RFC); Enterprise desde $20,000/mes; Partner Contable a la medida; 5 tickets de bienvenida. Exporta ZIP, Excel conciliado y reporte ejecutivo PDF. No publica integraciones ERP — [ticket2factura.com](https://www.ticket2factura.com/)
- Conflicto de precios: el blog de Fotofacturas dice "8 tickets gratis/mes; Pro $199 por 100 tickets" — [Fotofacturas blog](https://fotofacturas.ai/blog/mejores-apps-para-facturar-tickets-mexico/). El sitio oficial actual dice 35 tickets por $199. Hay que tomar el sitio oficial como vigente.

**FacturaGPT: API B2B (infraestructura, no app de consumo)**
- Endpoint `POST /api/v1/get_factura` (respuesta 202 asíncrona) y webhook `factura.completed` con URLs de XML y PDF. Opera portal, correo o WhatsApp del comercio. Se dirige a plataformas de gastos, tarjetas corporativas, ERP y despachos — [facturagpt.com.mx](https://www.facturagpt.com.mx/)
- $4 + IVA por CFDI exitoso (solo cobra el éxito), con descuentos por volumen. Declara "+1,000 comercios" y "+10,000 CFDI generados en producción" — [facturagpt.com.mx](https://www.facturagpt.com.mx/)

**Otros identificados (menos información)**
- **Tocino** (Concent / Sistemas y aplicaciones corptech SA de CV): solo iOS. La IA extrae los datos y busca la página de facturación del comercio; incluye módulo de gastos. IAP: "Hay" $9; "Wood 25" $499; "Wood 50" $850; "Brick 100" $1,400; "Brick 500" $5,299; "Brick 1000" $9,299, aparentemente paquetes de tickets. Calificación 5.0 con solo 4 calificaciones — [App Store MX](https://apps.apple.com/mx/app/tocino/id6473308280)
- **Zeros:** app (App Store desde dic-2023). Solo comercios con sitio de facturación; entrega en hasta 5 días hábiles; $15 por ticket o paquetes de $199 (20), $349 (40) y $549 (80); 4 perfiles fiscales — [Fotofacturas blog](https://fotofacturas.ai/blog/mejores-apps-para-facturar-tickets-mexico/); ficha: [App Store](https://apps.apple.com/app/zeros/id6463450168)
- **Fiscalify:** app (App Store desde dic-2025). Catálogo de 28+ cadenas (OXXO, Walmart, Costco, Starbucks) con facturación en segundos, sin soporte fuera del catálogo y "gratis para empezar". Esto solo lo afirma un competidor; no encontré fuente independiente — [Fotofacturas blog](https://fotofacturas.ai/blog/mejores-apps-para-facturar-tickets-mexico/)
- **Factura por mí** (me.facturax.app, Google Play): lee el comercio, folio, monto y fecha; guarda el RFC; tiene plan gratis y suscripción — [Google Play (vía resultado de búsqueda)](https://play.google.com/store/apps/details?id=me.facturax.app&hl=en_US). No pude cargar la ficha para ver descargas ni reseñas.
- **FacturaTickets:** IA lee el ticket. Según su sitio solo automatiza GoGas; para Walmart, Oxxo, Oxxo Gas y Costco guarda el ticket y el usuario sube el XML después — [facturatickets.mx (vía resultado de búsqueda)](https://facturatickets.mx/)
- **Tiketo** (Google Play): "obtiene la factura sin entrar al sitio de cada tienda" — [Google Play](https://play.google.com/store/apps/details?id=mx.tiketo.app)
- **FacturIA:** CFDI 4.0 desde la foto del ticket, $99/mes por 20 tickets — [ComparaSoftware](https://www.comparasoftware.com/facturia)
- **Dedukta:** desde $350/mes. No se confirmó que tramite facturas ante el comercio — [Capterra](https://www.capterra.es/software/1322293/Dedukta)
- **"Deducible", "Billify", "FacturaYa", "Getfactura", "Mi Ticket Facturado", "Facturazo", "Factubot":** no encontré evidencia de que existan como servicios ticket→CFDI en México (búsqueda dirigida a "Deducible" sin resultados relevantes) — [búsqueda sin resultados; ver Gaps]

### Inferences
- El mercado está fragmentado y muy comoditizado en precio. El ancla de consumo es **~$99/mes por 10-20 tickets** (Fotofacturas, Facturín, Ticket2Factura, FacturIA, Kaptik). El piso por unidad está en **~$3-4 por CFDI** (Notu $2.97, Kaptik $3.99, FacturaGPT $4 B2B).
- Sin excepción, todos combinan automatización con humano. Los que publican números concretos automatizan solo **~28-34 comercios** (Facturín, Kaptik, Fiscalify). Las cifras de "1,000+ comercios" o "cualquier ticket" probablemente incluyen el respaldo manual.
- La ventaja diferencial del producto evaluado no está en el núcleo ticket→portal→CFDI, que ya está resuelto por varios. Estaría en **Telegram** (nadie lo usa), en la **integración nativa con Google Drive y Google Sheets** (nadie la menciona; solo exportan ZIP o Excel, o integran ERP) y en el **reporte diario**.
- FacturaGPT vende infraestructura a terceros. Construir en vez de comprar se puede contrastar con su costo de $4 por CFDI.

### Gaps
- No pude obtener número de descargas en Google Play ni reseñas negativas de ningún competidor. Las fichas de Play no cargaron y las de App Store tienen muy pocas reseñas.
- No pude verificar Fiscalify, Zeros ni Ticket2Factura fuera del blog de Fotofacturas, que es un competidor y por tanto una fuente sesgada.
- No encontré hilos de Reddit (r/mexico, r/MexicoFinanciero) ni Product Hunt con experiencias de usuarios.
- No hay datos de financiamiento para Fotofacturas, Kaptik, Facturín, Notu, Facturapp, Ticket2Factura, Tocino ni FacturaGPT.

## 2. Tarjetas corporativas y plataformas de gastos con autofacturación

### Takeaway
**Clara** es el incumbente que ya integra la recuperación de facturas por WhatsApp con IA ("Recuperafacturas", mayo 2025), además de una Fleet Card con CFDI consolidado de combustible. **Jeeves** lanzó una función "Facturas" en México (ago 2025). Las plataformas globales (SAP Concur, Rydoo) validan CFDI, pero no hay evidencia de que pidan la factura al comercio a partir de un ticket.

### Cited Findings
- **Clara:** lanzó en mayo de 2025 un agente de IA por WhatsApp para recuperar facturas CFDI. La nota menciona más de 20,000 clientes — [Descubre.vc, 19-may-2025](https://www.descubre.vc/noticia/clara-lanza-asistente-de-ia-para-recuperaci-n-de-facturas-v-a-whatsapp-2025-05-19)
- Clara también lanzó en junio de 2025 un antifraude con IA para tickets por WhatsApp, que verifica la autenticidad con la autoridad fiscal — [Descubre.vc, 23-jun-2025](https://www.descubre.vc/noticia/clara-lanza-soluci-n-antifraude-de-ia-para-tickets-v-a-whatsapp-2025-06-23)
- La landing de Clara afirma que "recupera automáticamente los CFDI y valida su deducibilidad ante el SAT". Su página de mid-market promete convertir tickets en facturas vía WhatsApp, correo o plataforma — [Clara](https://www.clara.com/landing/choose-clara); [Clara mid-market (vía resultado de búsqueda; la página devolvió 403 al hacer fetch)](https://clara.com/solutions/mid-market)
- Precio: el plan Clara Pro cuesta $5,000/mes e incluye conciliación automática de CFDI con el SAT (según el resumen del buscador de la página de precios; no se verificó con fetch) — [Clara pricing](https://www.clara.com/pricing)
- Según un competidor, "Recuperafacturas (Clara)" cubre 200+ comercios, entrega en <24 h "en la mayoría de casos", anuncia un plan básico gratis sin detalles y no tiene dashboard público — [Fotofacturas blog](https://fotofacturas.ai/blog/mejores-apps-para-facturar-tickets-mexico/)
- La **Clara Fleet Card** (Mastercard) registra cada carga de combustible y emite una factura mensual consolidada CFDI 4.0 con Complemento de Hidrocarburos — [DPL News](https://dplnews.com/clara-lanza-fleet-card/); [El Cronista](https://www.cronista.com/mexico/finanzas-economia/sat-autoriza-a-clara-el-nuevo-metodo-para-deducir-100-de-gasolina-sin-acumular-facturas/)
- Clara se reporta como unicornio con más de 10,000 empresas (Ámbito). La cifra no coincide con los "20,000 clientes" de Descubre — [Ámbito](https://www.ambito.com/mexico/economia/el-unicornio-tecnologico-mexicano-que-ya-vale-mas-1000-millones-dolares-y-ya-le-brinda-servicios-mas-10000-empresas-n6179125/amp)
- **Jeeves:** lanzó en México una función "Facturas" que genera facturas automáticas por foto e integración con el SAT, junto con un modelo SaaS — [Descubre.vc, 15-ago-2025](https://www.descubre.vc/noticia/jeeves-lanza-modelo-saas-y-facturas-espec-fico-para-m-xico-2025-08-15). En ene-2026 obtuvo una línea de deuda de US$100M de CIM (US$175M en total). México es su mayor mercado; clientes: SmartFit, BMW, Kueski, Nubank — [Ecosistema Startup, 22-ene-2026](https://ecosistemastartup.com/jeeves-acelera-expansion-y-automatizacion-financiera-en-mexico/)
- **SAP Concur:** prellena gastos con facturas electrónicas de aerolíneas, hoteles, renta de autos y taxis. La validación de CFDI la hacen socios como Detecno. Los tickets en papel solo se fotografían y categorizan — [Concur CFDI compliance](https://concur.com/cfdi-compliance); [Concur MX guía](https://www.concur.com.mx/sites/mx/files/acn/mx_intes_sap_concur_guide_expense_automation_1123_rc.pdf)
- **Rydoo:** tiene validación de XML para México y envía el CFDI a un PAC socio — [Rydoo Help](https://help.rydoo.com/hc/en-be/articles/8279975405212--XML-validation-Mexico-ES)

### Inferences
- Las tarjetas corporativas tratan la autofacturación como función gancho incluida en su plataforma, no como producto independiente. Para PyMEs que ya usan Clara o Jeeves, el producto evaluado compite contra algo "gratis" dentro de su tarjeta.
- Hay un posible camino B2B2C: vender la capa de recuperación como API a tarjetas o fintechs sin esta función, como hace FacturaGPT.

### Gaps
- No encontré información sobre autofacturación en **Cuenca, Fondeadora/Kapital, Tribal, Spendesk ni Expensya** para México.
- Falta el detalle técnico de Recuperafacturas de Clara (si es bot o humano, cuántos comercios automatiza) y el precio de Jeeves "Facturas".

## 3. Servicios contables con app que piden facturas por ti

### Takeaway
No encontré evidencia de que **Heru, Contalink, Konta, Contabilizate ni Fiscal Fácil** soliciten facturas al comercio a partir de un ticket. Sus apps se enfocan en emitir facturas, declaraciones y contabilidad.

### Cited Findings
- La app de **Contalink** permite emitir facturas desde el celular, pero no menciona la solicitud de facturas de tickets — [App Store Contalink](https://apps.apple.com/mx/app/contalink-app/id6511208548)
- **Heru** se describe como plataforma para "ponerse al día con el SAT", con herramientas fiscales y financieras, sin mención de facturación de tickets — [Uber Match / Heru](https://earn.uber.com/es-MX/offer/462menje499ekatakvw792mrem)
- La búsqueda dirigida no arrojó la función "pedir factura al comercio" para Konta, Fiscal Fácil ni Contabilizate — [búsqueda sin resultados]

### Inferences
- Los despachos contables y las apps contables son un **canal de distribución** probable, no competidores directos. Varios competidores (Facturín, Kaptik "Despacho", Ticket2Factura "Partner Contable") ya tienen planes para despachos.

### Gaps
- No verifiqué los precios ni las funciones actuales de Heru y Konta en sus sitios oficiales (no hubo fetch).

## 4. Plataformas de facturación (Facturama, Facturapi, Factura.com) con autofacturación del lado receptor

### Takeaway
No encontré evidencia de que Facturama, Facturapi ni Factura.com ofrezcan recuperación de facturas para el receptor. Son PAC o APIs del lado emisor. Su autofacturación es el portal que el comercio ofrece a sus clientes, o sea, la infraestructura que los competidores automatizan.

### Cited Findings
- Facturama promociona una API de facturación automática para emisores — [Facturama API](https://facturama.mx/api-facturacion-electronica)
- La única API del lado receptor que encontré es FacturaGPT ($4 + IVA por CFDI exitoso) — [facturagpt.com.mx](https://www.facturagpt.com.mx/)

### Inferences
- Los PAC y plataformas emisoras alimentan los portales de autofacturación de los comercios. Una alianza con ellos podría dar acceso a APIs en vez de scraping, aunque no encontré evidencia de que exista algo así.

### Gaps
- No consulté directamente Facturapi, Factura.com ni Gigstack por límite de llamadas.

## 5. Startups que hayan cerrado en este espacio

### Takeaway
No encontré reportes de startups mexicanas de ticket→CFDI que hayan cerrado. La mayoría de los jugadores tienen sitios con copyright 2025-2026 y siguen activos.

### Cited Findings
- La búsqueda de "cerró / dejó de operar" no arrojó cierres. Solo apareció la ronda de Zumma — [Mobile Time](https://mobiletime.la/noticias/16/10/2026/zumma-facturas-por-whatsapp-ia/)
- Notu sigue en beta privada con lista de espera, con apenas >30 clientes — [notu.mx](https://www.notu.mx/)

### Inferences
- Muchos jugadores son microproyectos con muy pocas reseñas (Tocino: 4 calificaciones; Notu: 30 clientes). Es probable que haya cierres silenciosos sin cobertura de prensa.

### Gaps
- Sin fuentes sobre cierres. Haría falta revisar dominios caídos o apps retiradas de las tiendas, cosa que no se hizo.

## 6. Brechas que dejan los competidores

### Takeaway
Las brechas documentadas son seis. (1) Pocos comercios realmente automatizados (~30). (2) Dependencia de humanos y latencia de 24 h a 5 días. (3) Tasas de éxito del ~80% en el propio panel de un competidor. (4) Ausencia de Telegram y de integraciones de almacenamiento y hojas de cálculo. (5) Precios por suscripción que castigan el uso esporádico. (6) Tickets sin portal en línea (Zeros, Ticket2Factura y FacturaTickets solo cubren comercios con portal).

### Cited Findings
- Cobertura automática limitada: Facturín 30+, Kaptik 34, Fiscalify 28+; el resto es manual — [facturin.mx](https://facturin.mx/); [kaptik.com.mx](https://kaptik.com.mx/); [Fotofacturas blog](https://fotofacturas.ai/blog/mejores-apps-para-facturar-tickets-mexico/)
- Latencia: Facturín asistido 24-48 h; Zeros hasta 5 días hábiles; Fotofacturas <24 h — [facturin.mx](https://facturin.mx/); [Fotofacturas blog](https://fotofacturas.ai/blog/mejores-apps-para-facturar-tickets-mexico/)
- Tasa de éxito en el panel demo de Facturapp: 79-83% — [facturappmx.com](https://facturappmx.com/)
- Fallas típicas que requieren humano: portal caído, CAPTCHA y rechazos — [ticket2factura.com](https://www.ticket2factura.com/)
- FacturaTickets solo automatiza GoGas; en Walmart, Oxxo y Costco el usuario debe subir el XML — [facturatickets.mx](https://facturatickets.mx/)
- El plazo para facturar lo marca el ticket (a menudo el mismo mes), y pasado ese tiempo se pierde la deducción. Esto crea urgencia y una penalización por la latencia — [IDC Online](https://idconline.mx/fiscal-contable/2025/03/31/tecnologia-aliada-para-la-recuperacion-de-facturas); [Fotofacturas casetas](https://fotofacturas.ai/blog/como-facturar-casetas-de-autopista-en-mexico/)
- Ningún competidor revisado menciona integración con Google Drive o Sheets. Las exportaciones son ZIP, Excel o API — [ticket2factura.com](https://www.ticket2factura.com/); [kaptik.com.mx](https://kaptik.com.mx/); [facturappmx.com](https://facturappmx.com/)

### Inferences
- El producto evaluado compite de frente en el núcleo con al menos cinco jugadores activos. Sus diferenciadores defendibles serían: Telegram como canal, Drive y Sheets nativos, reporte diario y, posiblemente, mayor cobertura automática con navegación agéntica genérica (Playwright + LLM) en lugar de bots por comercio. La afirmación de "cualquier portal sin integración específica" es la apuesta técnica clave. Es justo donde los competidores declaran fallas (CAPTCHA, portales caídos).
- Los CAPTCHAs de los portales son un riesgo operativo y de cumplimiento que los competidores resuelven con humanos.

### Gaps
- No hay reseñas independientes (tiendas o Reddit) que cuantifiquen quejas reales de usuarios. Las brechas salen de lo que los propios proveedores declaran.
