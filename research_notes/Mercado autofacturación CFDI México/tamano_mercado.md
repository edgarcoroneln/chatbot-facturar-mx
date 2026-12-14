# Tamaño de mercado y uso de la autofacturación CFDI en México (para TAM/SAM/SOM)

Fecha de las notas: 14-dic-2026. Alcance: solo México, con prioridad a datos de 2024-2026. Los datos más antiguos llevan la marca **[ANTIGUO]**. Las estimaciones propias aparecen siempre en "Inferences".

---

## 1. Volumen de CFDI emitidos al año y proporción de ingreso a público (retail, gasolineras, restaurantes)

### Takeaway
El SAT reportó más de 10,323 millones de CFDI en 2023 (327 por segundo). Para ene-oct 2025, un medio especializado atribuye al SAT más de 28,500 millones, con una proyección de más de 33,000 millones al cierre del año. El salto de 2023 a 2025 es enorme y no tiene explicación metodológica, así que la cifra de 2025 debe usarse con cautela. No encontré ningún desglose público de CFDI por tipo (ingreso, egreso, nómina, pago) ni por sector (retail, gasolineras, restaurantes).

### Cited Findings
- 2023: "más de 10 mil 323 millones de facturas electrónicas", un promedio de 327 por segundo (comunicado del SAT replicado por el IMCP) — [IMCP Noticias Fiscales 2024-53](https://imcp.org.mx/noticias-fiscales-2024-53-sat-contribuyentes-emiten-mas-de-10-mil-millones-de-facturas-electronicas-en-2023/); [El Contribuyente, mar-2024](https://www.elcontribuyente.mx/2024/03/sat-rompe-record-327-facturas-por-segundo-durante-2023/)
- 2023: el esquema sumó 758,369 nuevos emisores, +6.3% en el total de emisores. El número absoluto de emisores no aparece en el resumen — [El Contribuyente, mar-2024](https://www.elcontribuyente.mx/2024/03/sat-rompe-record-327-facturas-por-segundo-durante-2023/)
- Ene-oct 2025: "más de 28.5 mil millones de CFDI" atribuidos al SAT, con tendencia a "superar los 33 mil millones al cierre del año" (esta proyección es del propio medio) — [IDC Online, 2-ene-2026](https://idconline.mx/fiscal-contable/2026/01/02/cierre-fiscal-2025-presiona-a-despachos-y-empresas-ante-el-crecimiento-historico-de-cfdi); misma cifra en [Portal ERP](https://portalerp.com/mx/noticia/cierre-fiscal-2025-el-volumen-record-de-informacion-obliga-a-empresas-a-digitalizarse). Ambas notas parecen salir del mismo comunicado corporativo, cuya fuente es un documento de Prezly.
- Según los fragmentos de búsqueda, el IMCP ("Indicadores fiscales y de cumplimiento tributario", abril 2026) dice que la emisión mensual de CFDI en dic-2025 superó "un billón" de comprobantes. El documento incluye una serie anual 2021-2025 con fuente SAT, pero no pude abrir el PDF (HTTP 403) — [IMCP, abril 2026](https://imcp.org.mx/wp-content/uploads/2026/04/Indicadores-fiscales-y-de-cumplimiento-tributario-ABRIL-2026.pdf). **Conflicto:** unos 1,000 millones al mes equivalen a unos 12,000 millones al año, lo que contradice los 28,500 millones de ene-oct 2025 (unos 2,850 millones al mes).
- Sovos, un proveedor privado, repite la cifra de "más de 10 mil millones de CFDI en 2023" — [Sovos](https://sovos.com/mx/blog/iva/facturacion-electronica-en-mexico/)
- Factura global: es un CFDI que agrupa las ventas a clientes que no pidieron factura individual. Usa el RFC genérico XAXX010101000 y puede emitirse de forma diaria, semanal o mensual (regla 2.7.1.21 de la RMF, según fuentes comerciales) — [EdiFactMx](https://www.edifact.com.mx/masinfo/factura-global-para-ventas-de-mostrador.html); [Facturama](https://facturama.mx/docs/es/cfdi40/factura-global); [IDC, jul-2025, CFDI global en RESICO](https://idconline.mx/fiscal-contable/2025/07/21/cfdi-global-en-el-resico-claves-para-cumplir-con-el-sat)

### Inferences
- Para el TAM es más prudente usar una base de unos 10,000 a 12,000 millones de CFDI al año (dato duro de 2023 y orden de magnitud coherente con el IMCP de dic-2025). Los 28,500 a 33,000 millones de 2025 deben tratarse como un techo no verificado. La diferencia podría venir de contar CFDI de pago, nómina o retenciones, o CFDI emitidos más recibidos, pero no lo pude confirmar.
- Los tickets que el consumidor convierte en factura nominativa equivalen a la parte de las ventas de mostrador que *no* termina en la factura global. Como el SAT no publica cuántos CFDI llevan el RFC XAXX010101000 ni su monto, no se puede medir directamente la "brecha" de tickets sin facturar.

### Gaps
- No hay una cifra oficial del SAT para todo 2024 ni para todo 2025. Los Informes Tributarios y de Gestión no aparecieron en las búsquedas, y una columna de El CEO afirma que el SAT ha dejado de publicarlos — [El CEO](https://elceo.com/opinion/informacionconfidencial-sat-pide-mas-a-contribuyentes-pero-evita-la-transparencia/).
- No encontré un desglose de CFDI por tipo de comprobante ni por sector SCIAN (comercio al por menor, gasolineras, restaurantes, autoservicio). Tampoco encontré el número de CFDI de factura global ni su monto. Faltan además el número absoluto de emisores en 2024-2025 y el porcentaje de CFDI de ingreso B2C emitidos desde portales de autofacturación.

---

## 2. Contribuyentes activos por tipo (PF empresarial/profesional, RESICO, asalariados, personas morales)

### Takeaway
El padrón del RFC a dic-2025 suma unos 87.6-87.7 millones de registros: 52.67 millones de asalariados (60%), 32.35 millones de personas físicas en otros regímenes (36.9%) y 2.61 millones de personas morales (3%). RESICO llegó a 4.4 millones en abril de 2026. Según el IMCP, alrededor del 6% de las personas físicas tributa en actividades empresariales y profesionales.

### Cited Findings
- Padrón RFC a dic-2025, por tipo: 32,351,343 personas físicas (36.86%), 52,673,672 asalariados (60.01%) y 2,606,085 personas morales (2.97%). Incluye 126,881 grandes contribuyentes personas físicas y 15,646 grandes contribuyentes personas morales (tabla del IMCP con datos del SAT, vista solo en fragmento de búsqueda) — [IMCP, Indicadores fiscales abril 2026](https://imcp.org.mx/wp-content/uploads/2026/04/Indicadores-fiscales-y-de-cumplimiento-tributario-ABRIL-2026.pdf)
- Padrón cercano a 88 millones, con unos 97% de personas físicas y 3% de morales. Más del 60% de las personas físicas está en sueldos y salarios y un 6% en actividades empresariales y profesionales (fragmento de búsqueda) — [IMCP](https://imcp.org.mx/?p=167962)
- Oct-2025: 52.4 millones de asalariados y 32.3 millones de personas físicas — [El CEO](https://elceo.com/economia/trabajadores-mexicanos-pagaran-menos-isr-en-2026-el-impuesto-que-mas-dinero-le-deja-al-sat/)
- Según Reforma, el padrón activo de 2025 fue de 87.7 millones, con un crecimiento de solo 0.97%. El SAT respondió que entre oct-2018 y jul-2026 el padrón creció 28.5% y los contribuyentes activos 24.4% — [El Contribuyente, sep-2026](https://www.elcontribuyente.mx/2026/09/sat-rechaza-que-el-padron-de-contribuyentes-apenas-crezca-reporta-aumento-de-285-desde-2018/); [Crónica, 5-sep-2026](https://www.cronica.com.mx/nacional/2026/09/05/sat-defiende-crecimiento-del-padron-de-contribuyentes-y-reporta-alza-de-285-desde-2018/)
- Abril 2025: el padrón activo bajó de unos 87.5 millones a 86,260,602 (-1.24 millones en personas físicas y +5,010 en morales). El golpe se concentró en asalariados, independientes y RESICO — [El Contribuyente, jul-2025](https://www.elcontribuyente.mx/2025/07/un-millon-de-contribuyentes-desaparecen-del-sat-en-un-mes/); [El Cronista](https://www.cronista.com/mexico/actualidad-mx/un-millon-de-contribuyentes-desapareceran-del-sat-en-un-mes-como-chequear-si-estas-en-peligro)
- RESICO: 4.4 millones de contribuyentes a abril de 2026 (registros del SAT). El RIF tenía 3.5 millones en dic-2021 **[ANTIGUO]** y 382,014 en abril de 2026. El Repeco tuvo 3.8 millones en 2010-2013 **[ANTIGUO]**. El tope de ingresos es de 3.5 millones de pesos al año, y la informalidad laboral fue de 54.8% al 1T-2026 (INEGI) — [Expansión, 25-jun-2026](https://expansion.mx/economia/2026/06/25/resico-4-millones-mismo-poblacion-de-panama)
- RESICO PF está exento de presentar la declaración anual, salvo excepciones — [Expansión, dic-2025](https://expansion.mx/finanzas-personales/2025/12/10/sat-exenta-a-resico-presentar-declaracion-anual); [El Imparcial, ene-2025](https://www.elimparcial.com/dinero/2025/01/22/sat-anuncia-que-contribuyentes-del-resico-no-presentaran-declaracion-anual/)
- Censos Económicos 2024: el 97.6% de las unidades económicas grandes usa sistemas contables, mientras que el 74.9% de los micronegocios *no* los usa (resumen de búsqueda del boletín CE2024 del INEGI) — [INEGI CE2024 resultados definitivos](https://www.inegi.org.mx/contenidos/saladeprensa/boletines/2025/ce/CE2024_def_RR.pdf)

### Inferences
- Si el 6% aplica sobre el total de personas físicas (unos 85 millones), habría unos 5 millones de PF con actividad empresarial o profesional. La base del porcentaje no está clara: sobre los 32.35 millones de PF no asalariadas serían unos 1.9 millones. Hay que tratarlo como un rango de 2 a 5 millones.
- Núcleo B2C con necesidad recurrente de facturar gastos deducibles: unos 4.4 millones de RESICO PF (que deducen poco, porque RESICO PF tributa sobre ingresos y no sobre utilidades, lo que reduce su incentivo a facturar gastos para ISR, aunque sí acreditan IVA), más 2 a 5 millones de PF empresariales y profesionales, más 2.6 millones de personas morales.

### Gaps
- No hay un desglose oficial del SAT de PF por régimen fiscal (612 actividad empresarial y profesional, 625 RESICO, 606 arrendamiento, etc.) a 2025, ni del número de "contribuyentes activos" frente a "padrón total" por tipo. ENAPROCE no apareció en las búsquedas: su última edición es de 2018 **[ANTIGUO]**.

---

## 3. Declaraciones anuales con deducciones personales y saldos a favor devueltos

### Takeaway
Cada año entre 10.8 y 11.4 millones de personas físicas presentan la declaración anual, y alrededor del 73-74% sale con saldo a favor. El SAT devuelve más de 35,000 millones de pesos por ejercicio. Es el segmento al que más le importa facturar gastos personales (médicos, colegiaturas, intereses hipotecarios), porque la deducción solo procede con CFDI.

### Cited Findings
- Ejercicio 2023 (presentado en 2024) **[ANTIGUO]**: el 74% de los declarantes tuvo saldo a favor — [Expansión, 9-may-2024](https://expansion.mx/economia/2024/05/09/74-de-las-personas-tuvieron-saldo-a-favor-declaracion-anual). El monto autorizado fue de 37,310 millones de pesos, +24.3% anual — [IDC, 10-may-2024](https://idconline.mx/fiscal-contable/2024/05/10/pediste-tu-devolucion-sat-regresara-37-310-millones-de-pesos)
- Ejercicio 2024 (presentado en 2025): 11,440,243 declaraciones de PF, un récord con +7% anual, y devoluciones por 35,335 millones de pesos, "5% más que el año anterior" — [El Imparcial, 13-may-2025](https://www.elimparcial.com/dinero/2025/05/13/sat-registra-nuevo-record-al-recibir-mas-de-11-millones-de-declaraciones-de-personas-fisicas-en-2025/); [El Contribuyente, may-2025](https://www.elcontribuyente.mx/2025/05/record-historico-en-declaraciones-anuales-2024-mas-mexicanos-cumplen-con-el-sat/). Al 30-abr-2025 había 10,789,894 declaraciones. Corte parcial de abril: 22,456 millones devueltos, con el 67.9% de las solicitudes revisadas — [La Silla Rota, 28-abr-2025](https://lasillarota.com/negocios/2025/4/28/sat-devuelve-22456-mdp-contribuyentes-en-la-declaracion-anual-2024-533646.html). **Conflicto:** "35,335 = +5%" no cuadra con los 37,310 del año previo. Probablemente uno es monto *autorizado* y el otro monto *pagado* a cierto corte.
- Ejercicio 2025 (presentado en 2026): 10,783,158 declaraciones, de las cuales 7,903,206 salieron con saldo a favor de ISR (73.3%). Al 7-abr-2026 se habían devuelto 2,179 millones de pesos a 608,119 contribuyentes, con un tiempo promedio de depósito de 3.9 días — [El Imparcial, 7-abr-2026](https://www.elimparcial.com/dinero/2026/04/07/sat-hizo-devoluciones-por-2-mil-179-millones-de-pesos-de-isr-en-solo-tres-dias-a-contribuyentes-que-cumplieron-con-su-declaracion-anual-aunque-la-ley-permite-que-se-hagan-hasta-en-40-dias/). No hay cifra final de devoluciones del ciclo 2026.
- La devolución automática aplica a saldos a favor menores a 150,000 pesos. Quedan fuera, por ejemplo, quienes cobran salario de más de un patrón o tienen intereses o dividendos — [El Imparcial, 27-abr-2026](https://www.elimparcial.com/dinero/2026/04/27/quienes-reciben-devolucion-automatica-del-sat-y-quienes-no-reglas-clave-para-la-declaracion-anual-2025/)
- Tope de deducciones personales: el menor entre 5 UMA anuales (198,032 pesos) y el 15% de los ingresos. Colegiaturas, gastos médicos por incapacidad y aportaciones voluntarias al retiro quedan excluidos del tope — [resumen de búsqueda, El Contribuyente](https://www.elcontribuyente.mx/2025/05/record-historico-en-declaraciones-anuales-2024-mas-mexicanos-cumplen-con-el-sat/)
- Expansión (mar-2025) reportó que 2025 fue el año con más personas obligadas a presentar la declaración — [Expansión, 27-mar-2025](https://expansion.mx/economia/2025/03/27/2025-ano-mas-personas-obligadas-presentar-declaracion-anual)

### Inferences
- Devolución promedio aproximada: 35,335 millones / unos 8 millones de declaraciones con saldo a favor ≈ 4,400 pesos por contribuyente (mezcla el monto del ejercicio 2024 con la tasa de saldo a favor del ciclo siguiente; es solo un orden de magnitud).
- Un SAM B2C plausible es de 8 a 11 millones de declarantes anuales, sobre todo asalariados con deducciones personales. Su uso de la autofacturación es estacional (hospitales, farmacias, colegiaturas y gasolina solo para PF con actividad) y se concentra en gastos médicos, no en tickets de retail.

### Gaps
- El SAT no publica (o no lo encontré) el número de declarantes que *aplicaron deducciones personales*, ni el monto total deducido por concepto. No hay cifra final de devoluciones del ejercicio 2025.

---

## 4. Qué tan común es pedir factura de tickets: tiempo perdido, gastos sin facturar, factura global

### Takeaway
No encontré ninguna encuesta pública y confiable que mida cuántos consumidores o PyMEs piden factura de sus tickets, cuánto tiempo pierden en ello o qué porcentaje de gastos queda sin facturar. La evidencia disponible es cualitativa (contadores, blogs de proveedores y tesis académicas). Es un vacío de datos importante para el SOM.

### Cited Findings
- El Colegio de Contadores Públicos de México ilustra que un gasto sin factura no es deducible y que, en su ejemplo, el impacto fiscal se duplica (de 8 a 16 pesos) — [Forbes México, "Facturación para empresarios: ¿8 horas o 15 minutos?"](https://www.forbes.com.mx/facturacion-para-empresarios-le-dedicas-8-horas-o-solo-15-minutos/) (artículo con el encuadre "8 horas" frente a "15 minutos" en su título; no verifiqué el cuerpo de la nota)
- Las guías para facturar tickets advierten que un ticket ilegible o perdido ya no se puede facturar, y recomiendan fotografiarlo — [Trámite Digital](https://www.tramitecadigital.com/sat-impuestos-y-empresas/declaraciones-y-facturas/facturar-ticket/)
- Una tesis de la UASLP concluye que la factura electrónica no ha reducido las cargas administrativas de los contribuyentes **[ANTIGUO, 2020]** — [UASLP](https://repositorioinstitucional.uaslp.mx/xmlui/bitstream/handle/i/7431/Tesis%20p%C3%BAblica.M.FCA.2020.Evoluci%C3%B3n.Aguilar.pdf?sequence=1)
- El costo de cumplir con las obligaciones fiscales incluye honorarios del contador, transporte, papelería y el tiempo del contribuyente. El Universal no da una cifra de horas — [El Universal](https://www.eluniversal.com.mx/cartera/aumenta-el-gasto-para-cumplir-con-obligacion-fiscal/)
- Caso de fricción: hubo quejas por la falta de facturas en Uber — [Eje Central](https://www.ejecentral.com.mx/sin-facturas-uber-golpea-a-su-clientela)
- CE 2024: el 74.9% de los micronegocios no usa sistemas contables, un indicador indirecto de baja digitalización administrativa — [INEGI CE2024](https://www.inegi.org.mx/contenidos/saladeprensa/boletines/2025/ce/CE2024_def_RR.pdf)

### Inferences
- La factura global a "público en general" es el indicador conceptual correcto de los tickets no facturados, pero no hay datos públicos para cuantificarla.

### Gaps
- No encontré encuestas (AMVO, IMCO, CONDUSEF, COPARMEX, proveedores como Konfío, Contpaqi o Facturama) sobre horas al mes dedicadas a facturar tickets, porcentaje de tickets facturados ni plazo promedio del ticket a la factura. La cifra del Forbes sobre "8 horas" no quedó verificada. Habría que hacer investigación primaria (encuesta propia) o pedir datos a un PAC.

---

## 5. Gasto empresarial en viáticos y viajes de negocio; empleados que comprueban gastos

### Takeaway
No hay una cifra pública de libre acceso del gasto en viajes de negocio exclusiva de México para 2025. GBTA estima el gasto global en 1.57 billones de dólares (2025) y destaca a México como uno de los mercados más dinámicos de LATAM.

### Cited Findings
- Gasto global en viajes de negocio en 2025: 1.57 billones de dólares (GBTA BTI, 72 países). Amadeus, citando a GBTA, da 1.64 billones de dólares en 2025 frente a 1.48 billones en 2024 — [GBTA BTI Outlook 2025](https://gbta.org/es/research/2025-business-travel-index-outlook-bti/); [Amadeus](https://amadeus.com/es/sala-de-prensa/notas-de-prensa/tendencias-de-viajes-corporativos-2025-amadeus-cytric-globetrender)
- El 44% de los profesionales de LATAM prevé que el gasto de su empresa en viajes suba 12% en 2026, y México figura entre los mercados más dinámicos — [Publimetro, 16-jun-2026](https://www.publimetro.com.mx/plus/2026/06/16/viajes-de-negocios-aceleran-su-transformacion-digital-en-america-latina/)
- SAP Concur y GBTA publicaron un addendum para México de su encuesta global a viajeros de negocio de 2025 — [SAP Concur GBTS 2025 MX](https://www.concur.com.mx/sites/mx/files/acn/2025-10/SAP%20Concur_GBTS%202025_ADDENDUM_ALL%20TRAVELER%20DATA_FINAL_ES-MX.pdf)
- Aeroméxico concentra el 65.47% del gasto aéreo de negocio en México (año no confirmado) — [Forbes México](https://forbes.com.mx/?p=1287712)

### Gaps
- Faltan el gasto en viáticos de México en MXN o USD (2024-2025) y el número de empleados que comprueban gastos. Podría aproximarse con la cuenta de viajes de negocio de la Cuenta Satélite de Turismo del INEGI o con el reporte de pago de GBTA, ninguno de los cuales consulté.

---

## 6. Contadores públicos y despachos contables (canal B2B2C)

### Takeaway
En México hay entre 440,000 y 470,000 personas ocupadas como "contadores y auditores" (ENOE, 4T-2025 a 1T-2026), o unas 542,000 si se suma a especialistas en finanzas y economía. Los establecimientos de la rama 5412 (contabilidad y auditoría) son unos 17,000 según DENUE y los Censos Económicos.

### Cited Findings
- Contadores y auditores: 470,000 en el 1T-2026 y 441,000 en el 4T-2025, con 9.3% de informalidad (ENOE vía Data México, Secretaría de Economía) — [Data México, Contadores y Auditores](https://www.economia.gob.mx/datamexico/es/profile/occupation/contadores-y-auditores)
- 541,956 personas ocupadas como "Contadores, Auditores, Especialistas en Finanzas y en Economía" en el 1T-2025 (ENOE), con el 44.4% en Edomex, CDMX y Jalisco. El artículo dice que los contadores ganan casi como el salario mínimo — [Expansión, 1-abr-2026](https://expansion.mx/carrera/2026/04/01/contadores-en-mexico-ganan-casi-como-el-salario-minimo-pese-a-manejar-finanzas-e-impuestos)
- Rama 5412 "Servicios de contabilidad, auditoría y relacionados": 16,924 unidades económicas en DENUE (mayo 2026), encabezadas por CDMX (1,246), Jalisco (1,241) y Veracruz (1,029). En los Censos Económicos 2019 **[ANTIGUO]** eran 17,263 (resumen de búsqueda de Data México) — [Data México, industria 5412](https://www.economia.gob.mx/datamexico/es/profile/industry/accounting-tax-preparation-bookkeeping-and-payroll-services). Data México también muestra 51,087 unidades para CE2014 **[ANTIGUO]**, una cifra que no es comparable (probablemente por un cambio de clasificación) — [Data México 5412](https://www.economia.gob.mx/es/profile/industry/5412)

### Inferences
- La cifra de unos 17,000 establecimientos probablemente subestima el canal, porque muchos contadores trabajan como personas físicas independientes, sin un establecimiento censado. Un rango razonable de "despachos o contadores independientes que atienden PyMEs y PF" iría de decenas de miles a más de 100,000. Es una estimación sin fuente directa.
- Que los contadores ganen poco (Expansión) sugiere sensibilidad al precio, pero también interés en automatizar tareas de bajo valor como facturar tickets de sus clientes.

### Gaps
- Faltan la cifra de unidades económicas de la clase 541211 en los Censos Económicos 2024, la membresía del IMCP o de los colegios, y el número de cédulas profesionales de contador público (SEP).

---

## 7. Penetración de internet, smartphone, WhatsApp y Telegram

### Takeaway
En 2025 México tenía 104.9 millones de usuarios de internet (86.1% de la población de 6 años o más) y 103.2 millones de usuarios de celular, de los cuales el 97% usa smartphone. La mensajería instantánea es el uso número uno (90-93%). WhatsApp es casi universal. Telegram es minoritario pero relevante: alrededor del 34% de penetración según una fuente no oficial y 12.86 millones de instalaciones.

### Cited Findings
- ENDUTIH 2025: 104.9 millones de usuarios de internet (86.1%), con 88.9% en zonas urbanas y 75.2% en rurales — [INEGI ENDUTIH 2025, comunicado](https://www.inegi.org.mx/contenidos/saladeprensa/boletines/2026/endutih/ENDUTIH_25.pdf); [Yucatán, 16-jun-2026](https://www.yucatan.com.mx/mexico/2026/06/16/mexico-alcanza-86-1-de-usuarios-de-internet-suma-43-millones-en-una-decada-inegi.html)
- 103.2 millones de usuarios de celular (alrededor del 84% de la población), de los cuales el 97% tiene smartphone. La mensajería instantánea es el principal uso del celular (90.6%), seguida de redes sociales (80.4%) y audio y video (77.8%). Otras notas dan 93% de mensajería sobre el uso de internet en general — [Unotv](https://www.unotv.com/ciencia-y-tecnologia/quienes-utilizan-mas-internet-en-mexico-inegi-responde/); [Crónica, 16-jun-2026](https://www.cronica.com.mx/nacional/2026/06/16/mexico-cada-vez-mas-conectado-internet-transforma-la-vida-de-millones-de-personas-pero-aun-enfrenta-desafios/). Las cifras vienen de prensa y no las verifiqué en el PDF del INEGI (no se pudo extraer el texto).
- Asociación de Internet MX y Offerwise (estudio no oficial): el 67% de los internautas usa WhatsApp o Telegram y el 97.2% usa smartphone. El Imparcial reporta 100.2 millones de internautas según esta fuente — [El Imparcial, 19-may-2026](https://www.elimparcial.com/locurioso/2026/05/19/mexico-alcanza-los-1002-millones-de-internautas-segun-el-inegi-un-avance-digital-donde-los-ciudadanos-promedian-seis-horas-diarias-conectados-mediante-smartphones-mientras-aumentan-los-riesgos-de-fraude-y-robo-de-datos/)
- Telegram: México está entre los 10 mercados con más instalaciones (12.86 millones de descargas, no usuarios activos), y Telegram tiene unos 1,000 millones de usuarios activos mensuales en el mundo (mar-2025) — [Expansión, 8-abr-2026](https://expansion.mx/tecnologia/2026/04/08/telegram-es-una-maquina-de-marketing-que-conecta-hasta-con-200-000-personas). La penetración de Telegram en México sería de 34% (DemandSage, citado por agregadores; año y método no verificados) — [Thunderbit](https://thunderbit.com/es/blog/telegram-stats)
- DataReportal: 99.0 millones de identidades activas en redes sociales en México (oct-2025) — [DataReportal Digital 2026 Mexico](https://datareportal.com/reports/digital-2026-mexico)
- MOCIBA 2025: WhatsApp fue el principal medio de ciberacoso, lo que confirma que es el canal dominante — [INEGI MOCIBA 2025](https://www.inegi.org.mx/contenidos/programas/mociba/2025/doc/mociba2025_resultados.pdf)

### Inferences
- Con unos 100 millones de usuarios de smartphone y un 90% que usa mensajería, el canal conversacional no es una barrera. Sin embargo, Telegram (alrededor del 34%) recorta el mercado direccionable frente a WhatsApp (más del 90%). Un SOM basado solo en Telegram debe aplicar un factor aproximado de 0.3-0.4, o plantear una versión para WhatsApp (WhatsApp Business API).

### Gaps
- Faltan cifras oficiales por aplicación (WhatsApp o Telegram) en México. ENDUTIH no pregunta por marca y no pude acceder al desglose por plataforma de DataReportal.

---

## 8. Mercado de software de facturación electrónica y contabilidad en México

### Takeaway
IMARC valúa el mercado mexicano de e-invoicing en 219.6 millones de dólares en 2025 y proyecta 797.2 millones para 2034 (CAGR de 14.94% en 2026-2034). No encontré una cifra específica de México para software contable ni ningún reporte de Mordor sobre México.

### Cited Findings
- E-invoicing en México: 219.6 millones de dólares (2025), 797.2 millones de dólares (2034) y CAGR de 14.94% (2026-2034). El reporte segmenta por canal (B2B, B2C), despliegue (nube u on-premise) y aplicación (energía, FMCG, e-commerce, BFSI, gobierno) — [IMARC, Mexico E-Invoicing Market](https://www.imarcgroup.com/report/es/mexico-e-invoicing-market)
- Software contable en LATAM (regional, no solo México): 1,249.16 millones de dólares en 2025 y 2,984.46 millones de dólares en 2035 — [Informes de Expertos](https://informesdeexpertos.com/informes/mercado-de-software-de-contabilidad-en-america-latina)
- Software total en México: 9,800 millones de dólares (2025) y unos 24,800 millones de dólares en 2035 — [Informes de Expertos](https://informesdeexpertos.com/informes/mercado-de-software-en-mexico)
- Software contable y de presupuestos a nivel mundial: 18,700 millones de dólares (2023) y 54,200 millones de dólares (2032) — [GMI](https://www.gminsights.com/es/industry-analysis/accounting-and-budgeting-software-market)

### Inferences
- El nicho de "recepción y gestión de facturas de gastos" (lado del receptor, no del emisor) no está medido por separado. Lo que hacen los PAC y facturadores corresponde al lado emisor del mercado de IMARC. Un asistente de autofacturación compite en un subsegmento B2C y de PyMEs que podría valer un pequeño porcentaje de esos unos 220 millones de dólares, o crear una categoría nueva de gestión de gastos.

### Gaps
- Faltan una cifra de Mordor o Statista para el software contable y de facturación de México y los ingresos de jugadores locales (Contpaqi, Aspel/Siigo, Facturama, Konfío, Alegra). Tampoco hay datos de precio promedio por usuario.

